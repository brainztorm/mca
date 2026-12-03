# Spécifications d'implémentation — MCA-392 : Version rapide mains libres du Quick Start MCA MCS + interface

> **Objet** : spécifications détaillées, fichier par fichier et ligne par ligne, prêtes à exécuter pour livrer le renommage de `quick-start`, le nouveau scénario mains libres `quick-start-mcs-ui-rapide` placé en 3e position du menu Tests, l'ouverture automatique d'un nouvel onglet par étape clé (profil persistant, jamais de rafraîchissement), la mise en Pause automatique sans suppression en fin de parcours (option 5.1), les tests unitaires/UI et la documentation.

Ce document applique strictement les décisions consignées dans `design.md`. Il ne constitue pas un feu vert d'exécution (`AGENTS.md`, règles n° 1 à 3).

---

## 1. Vue d'ensemble, invariants et ordre du menu

### 1.1 Quatre invariants non négociables

1. **Aucun scénario existant modifié dans son comportement** :
   - `quick-start` ne change que son libellé (« Mise en Condition de Sécurité automatique » au lieu de « la raison d'être du projet »).
   - `quick-start-mcs-ui` (version longue) reste strictement identique.
   - `quick-start-gitops*` n'est pas touché.
2. **Mécanismes génériques et déclaratifs dans le noyau** :
   - Trois champs booléens facultatifs dans `[test]` (`ouverture_auto`, `fin_pause_auto`, `continu_par_defaut`, tous `False` par défaut).
   - Un champ booléen facultatif `ouvrir = true` sur chaque entrée de `[[etape]].liens`.
3. **Un nouvel onglet par étape clé, jamais de rafraîchissement** :
   - `navigateurs.Gestionnaire.ouvrir(plateforme, url, ...)` réutilise le profil Chromium persistant `.local/navigateurs/<plateforme>/` (les cookies de connexion Forgejo, Woodpecker et SonarQube persistent d'une démo à l'autre) et passe `--new-tab` à chaque ouverture.
   - Rouvrir la même URL de PR ou d'issue de dette à une étape ultérieure crée un **nouvel onglet** sans rafraîchir ni écraser les onglets précédents.
   - Quitter `TestScreen` (`Échap`) ferme la fenêtre Chromium via `TestScreen.on_unmount()` → `app.fermer_navigateurs()` (déjà en place) tout en préservant les cookies du profil.
4. **Pause automatique sans suppression en fin de démo (option 5.1) + « Quitter le test » toujours disponible** :
   - Dès que le déroulé s'arrête après `tempo-on` (verdict OK, échec ou interruption hors clic explicite « Quitter le test »), `_proposer_fin()` lance automatiquement `tempo-off` (`bin/pace_mca.sh off` → `bin/acceptance_mca.sh fast off`) **sans question** et **sans timer de 5 min (`scheduled-end`)** : les délais normaux sont rétablis et la plateforme passe en état `pause` sans supprimer `demo-mcs-ui`.
   - Les attributs `self.tempo_pose = False` et `self.pause_fin_faite = True` permettent de relancer immédiatement `quick-start-mcs-ui-rapide` après `Échap` (plateforme en `pause`, et la remise à zéro du lancement suivant retire `demo-mcs-ui`) **tout en gardant actif** le bouton « Quitter le test » sur `TestScreen` fini (pour retirer `demo-mcs-ui` en un clic et remettre la gouvernance « À JOUR » avant de lancer `MCA GitOps`).

### 1.2 Ordre du menu Tests

Ordre final, lorsque les entrées des trois tickets sont présentes. Les sept recettes complètes gardent leur ordre relatif, leurs titres et leur comportement, sous réserve du renommage de `quick-start` au §2.1.

| Rang | Identifiant | Entrée |
|---:|---|---|
| 1 | `quick-start-gitops-rapide` | MCA GitOps 1 Mac rapide (MCA-393) |
| 2 | `quick-start-gitops-lan-rapide` | MCA GitOps 2 Mac LAN rapide (MCA-394) |
| 3 | `quick-start-mcs-ui-rapide` | Recette rapide MCA MCS + interface (version rapide) |
| 4 | `quick-start-gitops` | MCA GitOps 1 Mac |
| 5 | `quick-start` | MCA MCS / Quick Start UAT |
| 6 | `quick-start-gitops-lan` | MCA GitOps 2 Mac LAN |
| 7 | `quick-start-ui` | Interface |
| 8 | `quick-start-mcs-ui` | MCA MCS + interface |
| 9 | `quick-start-gitops-admin` | MCA GitOps administrateur |
| 10 | `quick-start-gitops-lan-admin` | MCA GitOps 2 Mac LAN administrateur |

Les 37 scénarios du plan suivent ces dix entrées, soit 47 entrées au total. MCA-392 ajoute uniquement `quick-start-mcs-ui-rapide`, juste avant `quick-start-gitops`, première des recettes complètes. Les deux démonstrations GitOps relèvent d’MCA-393 et d’MCA-394. Sur la branche isolée de départ, le total avec MCA-392 seul est de 45. À la reprise, relever les identifiants présents sur la branche, vérifier le gain d’une entrée et l’ordre exact correspondant à cette base. Le rang 3 se vérifie sur un arbre contenant les trois démonstrations.

### 1.3 Cycle de vie complet de `quick-start-mcs-ui-rapide`

```text
[Menu Tests : indice 2 après réunion des trois démonstrations]
   └─► PresentationScreen (continu_par_defaut=True, ouverture_auto=True)
         • Touches 1..3 : ouvrent Forgejo / Woodpecker / SonarQube dans le navigateur habituel ; on se connecte dans les onglets de la fenêtre de démonstration (option 6.2)
         • Bouton principal : « Lancer la démonstration rapide » (vérifie navigateur disponible, lance TestScreen(pas_a_pas=False))
         └─► TestScreen (zéro question bloquante)
               1. Prérequis : demarrer (si arrêtée) → diagnostiquer → remise-a-zero → verifier-navigateur → tempo-on
               2. État de départ vérifié → ajouter-demo-break (t0)
               3. Suivi + ouverture automatique d'un nouvel onglet (--new-tab) à chaque étape clé :
                    5.1  → nouvel onglet : issue de dette ouverte (2 failles marked)
                    5.2  → nouvel onglet : PR de sécurité ouverte par Renovate
                    5.4  → nouvel onglet : pipeline Woodpecker rouge (regression)
                    5.5  → (suivi fil : IA locale appelée)
                    5.6  → nouvel onglet : PR de sécurité (1re correction IA publiée)
                    I.1  → nouvel onglet : pipeline Woodpecker rouge (playwright-fixed)
                    I.2  → nouvel onglet : PR de sécurité (2e correction IA publiée)
                    5.7a → nouveaux onglets : SonarQube + pipelines Woodpecker verts
                    5.7  → nouvel onglet : PR de sécurité fusionnée + prod en ligne
                    5.7c → nouvel onglet : issue de dette mise à jour (marked sorti)
                    I.3  → preuve Chromium live + nouvel onglet : issue Forgejo (mesures + captures)
               4. Verdict OK → chapitre Rapports → _proposer_fin() :
                    • fin_pause_auto=True → lance tempo-off (délais normaux + état pause, demo-mcs-ui conservé)
                    • pause_fin_faite=True, tempo_pose=False, AUCUNE question, AUCUN scheduled-end
               5. Écran de fin :
                    • Tous les onglets restent ouverts et figés pour présentation
                    • Échap → ferme la fenêtre Chromium (profil gardé) → retour à la présentation pour relancer ; deuxième Échap → menu Tests
                    • Bouton « Quitter le test » actif → après confirmation, remise-a-zero-recette retire demo-mcs-ui avant MCA GitOps
```

---

## 2. Spécifications d'implémentation — Lot 1 (Noyau, scénario, renommage et tests unitaires)

### 2.1 Renommage de `quick-start`

#### Fichier `code/mca/console/scenarios/quick_start.toml` (ligne 8)
- **Avant** :
  ```toml
  titre = "Recette rapide MCA MCS / Quick Start UAT — la raison d'être du projet"
  ```
- **Après** :
  ```toml
  titre = "Recette rapide MCA MCS / Quick Start UAT — Mise en Condition de Sécurité automatique"
  ```

#### Fichier `docs/testing/acceptance/user-acceptance-plan.md` (ligne 48)
- **Avant** :
  ```markdown
  ## ⚡ Quick Start UAT MCA MCS — le test qui prouve la raison d'être du projet
  ```
- **Après** :
  ```markdown
  ## ⚡ Quick Start UAT MCA MCS — Mise en Condition de Sécurité automatique
  ```
- **Point de vigilance** : conserver exactement le préfixe `Quick Start UAT MCA MCS` avant ` — ` car `scenario.valider()` vérifie `[test].plan.titre == "Quick Start UAT MCA MCS"` contre les titres `##` (préfixe avant ` — `). Dans le Lot 1, **ne modifier que cette ligne 48** dans ce fichier (l'ajout de la note sur la version rapide est réservé au Lot 2).

---

### 2.2 Fichier `code/mca/console/plateforme.py`

1. **Ligne 419** (juste après `ID_QUICK_START_MCS_UI = "quick-start-mcs-ui"`) :
   ```python
   ID_QUICK_START_MCS_UI_RAPIDE = "quick-start-mcs-ui-rapide"
   ```
2. **Ligne 513** (dans `tableau_quick_start`, condition d'ajout de `GESTE_IA_LOCALE`) :
   - Inclure `ID_QUICK_START_MCS_UI_RAPIDE` avec `ID_QUICK_START` et `ID_QUICK_START_MCS_UI` :
   ```python
   if test_id in (ID_QUICK_START, ID_QUICK_START_MCS_UI, ID_QUICK_START_MCS_UI_RAPIDE):
   ```
   (Vérifier qu'aucune autre branche de `tableau_quick_start` ne bloque `ID_QUICK_START_MCS_UI_RAPIDE` lorsque la plateforme est en état `pause`.)

---

### 2.3 Fichier `code/mca/console/scenario.py`

1. **Constante** (juste après `ID_QUICK_START_MCS_UI`, ligne 20) :
   ```python
   ID_QUICK_START_MCS_UI_RAPIDE = "quick-start-mcs-ui-rapide"
   ```
2. **Tuple `QUICK_STARTS`** : ajouter uniquement la ligne suivante, immédiatement avant la ligne existante de `ID_QUICK_START_GITOPS` (la recette complète). Les deux démonstrations GitOps rapides précèdent la nouvelle entrée dans le menu final du §1.2. Conserver les sept couples existants au caractère près. Sur la branche isolée, le préfixe `QUICK_STARTS = (` figure sur la ligne du premier couple GitOps. L’insérer devant le nouveau premier couple et aligner l’ancien avec les autres. Mettre à jour la docstring de `liste_tests`.
   ```python
   (ID_QUICK_START_MCS_UI_RAPIDE, "Recette rapide MCA MCS + interface (version rapide)"),
   ```

3. **Champs booléens facultatifs de `[test]`** :
   - **Ligne 45** (`_CHAMPS_ENTETE_FACULTATIFS`) :
     ```python
     _CHAMPS_ENTETE_FACULTATIFS = {
         "projet": str,
         "releve": str,
         "ouverture_auto": bool,
         "fin_pause_auto": bool,
         "continu_par_defaut": bool,
     }
     ```
   - **CRITICAL — `lire_entete()` ligne 215** :
     Actuellement le contrôle fait `if isinstance(valeur, bool) or not isinstance(valeur, attendu):`, ce qui rejetterait un `bool` même quand `attendu is bool` !
     Remplacer par :
     ```python
     if (isinstance(valeur, bool) and attendu is not bool) or not isinstance(valeur, attendu):
     ```
     Ainsi `bool` reste rejeté pour `int`/`float`, mais est accepté pour `bool` (et toute valeur non booléenne sur un champ `bool` est rejetée).
   - **Dataclass `EnteteTest`** (lignes 53–64) : ajouter à la fin :
     ```python
     ouverture_auto: bool = False
     fin_pause_auto: bool = False
     continu_par_defaut: bool = False
     ```
   - **Propagation dans `lire_entete()`** : passer `ouverture_auto=bool(t.get("ouverture_auto", False))`, `fin_pause_auto=bool(t.get("fin_pause_auto", False))`, `continu_par_defaut=bool(t.get("continu_par_defaut", False))` au constructeur `EnteteTest(...)`.
   - **Dataclass `Scenario`** : ajouter les mêmes trois champs `ouverture_auto: bool = False`, `fin_pause_auto: bool = False`, `continu_par_defaut: bool = False` et les propager depuis `entete` dans `charger(...)`.

4. **Validation de `[[etape]].liens` dans `valider()` (lignes 603–608)** :
   Autoriser la clé facultative `"ouvrir"` de type `bool` tout en rejetant toute clé inconnue ou valeur non booléenne :
   ```python
   for j, lien in enumerate(liens):
       if not (isinstance(lien, dict) and isinstance(lien.get("objet"), str) and isinstance(lien.get("libelle"), str)):
           erreurs.append(f"{ou} : lien n° {j + 1} : « objet » et « libelle » sont obligatoires")
           continue
       inconnues = set(lien) - {"objet", "libelle", "ouvrir"}
       if inconnues:
           erreurs.append(f"{ou} : lien n° {j + 1} : clé(s) inconnue(s) : {', '.join(sorted(inconnues))}")
           continue
       if "ouvrir" in lien and not isinstance(lien["ouvrir"], bool):
           erreurs.append(f"{ou} : lien n° {j + 1} : « ouvrir » doit être un booléen")
           continue
       if lien["objet"] not in connus and lien["objet"] not in cond.LIENS_FIXES:
           erreurs.append(f"{ou} : lien n° {j + 1} : « {lien['objet']} » n'est ni un objet déclaré, ni une valeur de la condition, ni un lien fixe")
   ```

---

### 2.4 Fichiers `code/mca/console/conditions.py` et `code/mca/console/fil.py`

#### `code/mca/console/conditions.py` (`construire_liens`, lignes 501–513)
Lors de la construction de chaque lien retourné, si `d.get("ouvrir") is True`, conserver `"ouvrir": True` dans le dict :
```python
lien = {"libelle": interpoler(d.get("libelle") or nom, valeurs, objets, projet), "url": adresse}
if d.get("ouvrir") is True:
    lien["ouvrir"] = True
out.append(lien)
```

#### `code/mca/console/fil.py` (`Liens.numeroter`, lignes 73–84)
Dans la boucle qui copie les clés facultatives (`"platform"`, `"context"`, `"commande"`), ajouter `"ouvrir"` :
```python
if lien.get("ouvrir"):
    entree["ouvrir"] = True
```
(Ou inclure `"ouvrir"` dans la liste des clés booléennes/facultatives recopiées si vrai.)

---

### 2.5 Fichier `code/mca/console/deroule.py`

1. **Import** (ligne 43, après `import releve as releve_mod`) :
   ```python
   import scenario as scenario_mod
   ```
   *(Aucun import circulaire : `scenario.py` n'importe pas `deroule.py`.)*

2. **Constante** (ligne 46, juste après `COMMANDE_TEMPO = "tempo-on"`) :
   ```python
   COMMANDE_TEMPO_OFF = "tempo-off"
   ```

3. **Titre de l'action de Pause automatique dans `TITRES_ACTIONS`** (ligne 215, juste après `"quitter-le-test"`) :
   ```python
   "pause-fin": "Fin de la démonstration rapide : délais normaux et Pause",
   ```

4. **Attributs d'instance dans `Deroule.__init__`** (après `self.fin_programmee = False`, ligne 389) :
   ```python
   self.pause_fin_faite = False         # fin_pause_auto : tempo-off exécuté (Pause sans suppression de projet)
   self._identite_locale = None         # (plateforme, contexte) lus une fois par _plateforme_locale()
   self._ouverture_signalee = False     # « onglets non ouverts : identité non relevée » dit une seule fois
   ```

5. **Helper `_plateforme_locale(self)`** (à placer juste avant `_montrer_moteur`) :
   Lit l'identité de la plateforme locale dans l'état de la plateforme, seule source réelle : `bin/platform_mca.sh status --json` rend `identite.plateforme` et `identite.contexte` (`bin/platform_mca.sh` ligne 189), et l'écran lit déjà la même (`ecrans.plateforme_locale_du_lien`, ligne 153). Le premier résultat valide est gardé. Aucune autre source n'est devinée (ni relevé du projet, ni lecture de `config/mca.env`) :
   ```python
   def _plateforme_locale(self):
       """(plateforme, contexte) de la plateforme locale, lus une fois dans l'état de la plateforme ; (None, None) si l'identité n'est pas relevée."""
       if self._identite_locale is None and self.effets.etat_plateforme is not None:
           identite = (self._lire(self.effets.etat_plateforme) or {}).get("identite")
           if isinstance(identite, dict) and identite.get("plateforme"):
               self._identite_locale = (identite["plateforme"], identite.get("contexte") or identite["plateforme"] + "-context")
       return self._identite_locale or (None, None)
   ```
   Sans identité (rejeu, état illisible), aucun onglet ne s'ouvre tout seul et les liens restent cliquables dans le journal ; un déroulé réel le dit une seule fois (point 7).

6. **Dans `_lancer()` — deux ajustements ponctuels** :
   - **Ligne 607** (détection `ISSUE MCS-UI ...` sur `commande.id == "recette-mcs-ui-preuve"`) :
     ```python
     self._emettre("rapport", action.id, moteur.INFO, "Parcours des commits et captures dans Forgejo", [lien],
                   **({"fenetres": True} if self.scenario.ouverture_auto else {}))
     ```
     *(Quand `ouverture_auto=False` — scénario long `quick-start-mcs-ui` — la clé `fenetres` reste absente du JSON du rapport ; quand `ouverture_auto=True`, `fenetres=True` ouvre l'issue Forgejo dans un nouvel onglet.)*
   - **Ligne 625** (juste après `if reussie and commande.id in execution.COMMANDES_CONFIRMATION_RECETTE:`) :
     ```python
     if reussie and commande.id == COMMANDE_TEMPO_OFF:
         self.tempo_pose = False
     ```

7. **Dans `_montrer_moteur(self, ev)` (lignes 1229–1238)** :
   Avant `self._montrer(ev)`, ajouter :
   ```python
   if self.scenario.ouverture_auto and ev.type == "etape_faite" and any(l.get("ouvrir") for l in ev.liens):
       nom_plateforme, contexte = self._plateforme_locale()
       if nom_plateforme:
           liens = []
           for lien in ev.liens:
               if lien.get("ouvrir"):
                   enrichi = dict(lien, platform=nom_plateforme)
                   if contexte:
                       enrichi["context"] = contexte
                   liens.append(enrichi)
               else:
                   liens.append(lien)
           ev = dataclasses.replace(ev, liens=tuple(liens), donnees={**ev.donnees, "fenetres": True})
       elif self.effets.etat_plateforme is not None and not self._ouverture_signalee:
           self._ouverture_signalee = True
           self._emettre("imprevu", None, moteur.AVERTISSEMENT,
                         "Identité de la plateforme non relevée : les onglets ne s'ouvrent pas tout seuls ; les liens du journal restent cliquables")
   ```
   *(Important : seul le lien avec `ouvrir=True` reçoit `platform`/`context`, et `fenetres=True` est posé sur `ev.donnees`. Les autres liens de l'étape restent affichés et cliquables dans le journal sans ouvrir d'onglet automatique.)*

8. **Dans `_proposer_fin(self, libelle)` (lignes 842–865)** :
   Juste après `if self.remise_en_cours: return "echec"` (ligne 852), avant `heure = self._programmer_fin()` :
   ```python
   if self.scenario.fin_pause_auto:
       return self._pause_fin_automatique()
   ```
   Et ajouter la méthode dédiée `_pause_fin_automatique(self)` :
   ```python
   def _pause_fin_automatique(self):
       """Option 5.1 : rétablit les délais normaux et passe en Pause sans supprimer le projet ni poser de question."""
       projet = self.scenario.projet
       if COMMANDE_TEMPO_OFF not in self.commandes:
           self._emettre("imprevu", None, moteur.AVERTISSEMENT,
                         "Commande « %s » absente du catalogue : le tempo rapide reste actif" % COMMANDE_TEMPO_OFF,
                         details=["Lancez %s pour remettre les délais normaux et passer en Pause." % " ".join(COMMANDE_QUITTER)])
           return "gardee"
       action = scenario_mod.Action(
           id="pause-fin",
           commande=COMMANDE_TEMPO_OFF,
           quand="fin",
           explication=("Fin automatique de la démonstration rapide : rétablissement des délais normaux et passage en Pause "
                        "sans supprimer %s, afin de garder les pages figées et tous les onglets ouverts pour observation." % projet),
       )
       reussie, res, _lignes = self._lancer(action)
       if reussie:
           self.tempo_pose = False
           self.pause_fin_faite = True
           self._emettre("reponse", None, moteur.INFO,
                         "Fin de la démonstration rapide : délais normaux rétablis, plateforme en Pause",
                         details=[
                             "%s et tous vos onglets restent en place pour observation." % projet,
                             "Pour relancer cette démonstration rapide : appuyez sur Échap puis relancez directement.",
                             "Avant de lancer MCA GitOps : cliquez sur « Quitter le test » ci-dessous (après Échap : « Remettre les "
                             "tests à zéro » depuis l'accueil) pour retirer %s et remettre la gouvernance à jour." % projet,
                         ])
           return "pause"
       cause, commande = cause_echec(res)
       self._emettre("imprevu", None, moteur.AVERTISSEMENT,
                     "La mise en Pause automatique a échoué (%s) : le tempo rapide peut rester actif" % cause,
                     details=["À faire : %s" % (commande or " ".join(COMMANDE_QUITTER))])
       return "gardee"
   ```
   **Points vérifiés** :
   - Si l'utilisateur a cliqué sur « Quitter le test » **pendant** le déroulé (`self.quitter_demande == True`), `_arreter()` appelle `_quitter_demande()` avant `_proposer_fin()` → `recette-quitter` s'exécute normalement.
   - Si le test échoue ou est interrompu **après** `tempo-on` (et hors `quitter_demande` / `fermeture`), `_arreter()` appelle `_proposer_fin()` → `_pause_fin_automatique()` remet les délais normaux et passe en Pause automatiquement, sans rien laisser accéléré.
   - Si le test échoue **avant** `tempo-on`, `self.tempo_pose` est `False` → `_proposer_fin()` retourne `"sans_objet"` sans appeler `tempo-off`.
   - Fermer l'écran ou la console pendant le déroulé (`Échap` puis « Oui », `q`) garde le comportement existant (`self.fermeture`) : rien n'est lancé, la Pause automatique n'a pas lieu et le tempo rapide reste posé ; la relance suivante commence par sa remise à zéro, qui le défait.
   - « Quitter le test » n'existe sur l'accueil que pendant un test (`plateforme.py` lignes 95 et 108). Après la Pause automatique, l'accueil propose « Remettre les tests à zéro » (`remise-a-zero-recette`), qui retire aussi `demo-mcs-ui` et laisse la plateforme en Pause : les textes le disent ainsi.

9. **Deux textes existants à accorder** :
   - `Issue.remise` (commentaire du champ, ligne 272) : ajouter la valeur `"pause"` (fin automatique en Pause, projet conservé). Aucun autre module ne lit `issue.remise` (`grep -rn "\.remise" code/mca/console` : rien hors de `deroule.py`).
   - `_arret_motive` (ligne 813) : la phrase « (la question « Quitter le test » suit) » est fausse pour ce scénario. Quand `self.scenario.fin_pause_auto`, écrire à la place : « Le tempo rapide a été posé : la plateforme repasse d'elle-même en Pause, délais normaux rétablis. » ; garder le texte actuel sinon.

---

### 2.6 Fichier `code/mca/console/console.py` (mode CLI `--fil` / `--json`)

1. **Ligne 385** : activer le gestionnaire de navigateurs aussi quand `sc.ouverture_auto` est vrai :
   ```python
   if (sc.releve == "gouvernance" or sc.ouverture_auto) and not repondre_oui and rejeu is None:
   ```
2. **Lignes 399–405** (dans la fonction interne `afficher(ev)` de `_derouler`) :
   Lorsqu'un évènement `etape_faite` porte `ev.donnees.get("fenetres")`, filtrer sur `lien.get("ouvrir")` (pour les autres évènements `pas_a_pas`, `rapport`, `etat_depart`, conserver le comportement existant) :
   ```python
   if gestionnaire is not None and (ev.type == "pas_a_pas" or ev.donnees.get("fenetres")):
       liens_a_ouvrir = [l for l in ev.liens if l.get("ouvrir")] if sc.ouverture_auto and ev.type == "etape_faite" else ev.liens
       for lien in liens_a_ouvrir:
           if lien.get("platform"):
               contexte = {"contexte": lien["context"]} if sc.ouverture_auto and lien.get("context") else {}
               gestionnaire.ouvrir(lien["platform"], lien["url"], **contexte)
   ```
   *(L'ajout de la ligne d'aide dans `AIDE` en haut de `console.py` est fait au Lot 2 avec `bin/console_mca.sh` et la documentation.)*

---

### 2.7 Nouveau fichier : `code/mca/console/scenarios/quick_start_mcs_ui_rapide.toml`

Créer ce fichier exact (toutes les explications `[[action]]` dépassent 200 caractères, zéro `[[question]]`, zéro action `pas-a-pas`, zéro `en_pas_a_pas`, zéro `lever_retenue`, toutes les actions et étapes couvertes une seule fois dans l'ordre par les `[[chapitre]]` avec `arret = "aucun"` et moments ordonnés `preparation` → `mise-en-place` → `suivi` → `rapports` → `remise-en-etat`) :

```toml
# Scénario « Recette rapide MCA MCS + interface (version rapide) » (MCA-392).
# Version mains libres : zéro question bloquante après le lancement, ouverture automatique d'un nouvel onglet
# par étape clé dans le navigateur dédié (profil persistant, jamais de rafraîchissement), arrêt après la preuve
# visuelle I.3 avec mise en Pause automatique sans suppression de demo-mcs-ui (option 5.1).
# Aucun secret dans ce fichier : `mot_de_passe` ne porte que le NOM de la variable d'environnement.

[test]
id = "quick-start-mcs-ui-rapide"
titre = "Recette rapide MCA MCS + interface (version rapide)"
projet = "demo-mcs-ui"
duree_min = 14
limite_min = 35
plan = { titre = "Quick Start UAT MCA MCS + interface" }
ouverture_auto = true
fin_pause_auto = true
continu_par_defaut = true
prerequis_texte = "Plateforme installée ; IA locale démarrée (application oMLX) ; Node.js et Chromium disponibles sur le Mac ; idéalement déjà connecté une fois à Forgejo, Woodpecker et SonarQube dans le navigateur de la console."
identifiants = [
    { service = "Forgejo", adresse = "http://forgejo.local", identifiant = "ci-admin", mot_de_passe = "FORGEJO_ADMIN_PASSWORD", suivi_titre = "les pull requests de {projet}", suivi_adresse = "http://forgejo.local/ci-admin/{projet}/pulls" },
    { service = "Woodpecker", adresse = "http://woodpecker.local", identifiant = "connexion via Forgejo (bouton Login) : mêmes identifiants que Forgejo", mot_de_passe = "FORGEJO_ADMIN_PASSWORD", suivi_titre = "les pipelines Woodpecker", suivi_adresse = "http://woodpecker.local" },
    { service = "SonarQube", adresse = "http://sonarqube.local", identifiant = "admin", mot_de_passe = "SONAR_ADMIN_PASSWORD", suivi_titre = "l'analyse de sécurité de {projet}", suivi_adresse = "http://sonarqube.local/dashboard?id={projet}" },
]
but = """Démonstration rapide et mains libres de MCA MCS + interface sur demo-mcs-ui : la plateforme détecte la faille marked, ouvre la PR de sécurité, laisse l'IA locale réparer successivement les tests unitaires puis le défaut d'interface Playwright, valide et déploie en production, puis rejoue chaque état dans Chromium et publie les captures dans Forgejo. Un nouvel onglet s'ouvre automatiquement à chaque étape clé pour observer sans rien toucher."""
efface = """La remise à zéro préalable retire les projets de démonstration restés en place (demo-mcs-ui, demo-vuln) et remet demo-app à neuf (même code, sans PR, issue ni analyse SonarQube précédente). Elle rétablit les délais normaux et ne touche ni à l'installation, ni aux images, ni à la production de demo-app. À la fin de cette démonstration rapide, la plateforme repasse automatiquement en Pause sans effacer demo-mcs-ui : tous les onglets restent figés pour observation."""
texte_objectif = "Démonstration rapide MCA MCS + interface réussie : double réparation IA validée, production en ligne, failles marked sorties de la dette et preuve navigateur publiée dans Forgejo."
etape_finale = "I.3"
depart = [ { nom = "aucune_panne" }, { nom = "objet_absent", type = "pr" }, { nom = "production_absente" } ]

[objets]
pr_securite = { type = "pr", auteur = "renovate-bot", etiquette = "security" }
issue_dette = { type = "issue_dette" }
pipeline_reference = { type = "pipeline", evenement = "manual", branche = "main" }

# ------------------------------------------------------------------------------------------------------------------------------
# Actions (aucun --verify au départ ni à la fin ; aucune action pas-a-pas ; chaque explication >= 200 caractères).

[[action]]
id = "demarrer"
commande = "plateforme-demarrer"
quand = "prerequis"
si_arretee = true
explication = """Si la plateforme est arrêtée, je la démarre une seule fois après votre clic de lancement. Si l'écran vient déjà de la démarrer, je passe directement au diagnostic. En cas d'échec, le démarrage indique les causes et solutions exactes : aucune remise à zéro ni démonstration n'est lancée."""

[[action]]
id = "diagnostiquer"
commande = "plateforme-diagnostic"
quand = "prerequis"
parametres = { PARCOURS = "--for=quick-start" }
explication = """Je présente un diagnostic rapide de la plateforme avant la remise à zéro : pannes éventuelles, prérequis manquants et solutions. Les avertissements ne bloquent pas le lancement de la démonstration rapide ; une panne simulée ou une retenue résiduelle est levée par la remise à zéro qui suit."""

[[action]]
id = "remise-a-zero"
commande = "remise-a-zero-recette"
quand = "prerequis"
confirmation_recette = true
explication = """Je remets la plateforme dans l'état de départ propre de la démonstration (quelques secondes si la plateforme était déjà nettoyée, jusqu'à 2 minutes si demo-mcs-ui était resté en place depuis une démonstration précédente). Je retire les projets de démonstration, recrée demo-app à neuf et rétablis les délais normaux sans toucher ni à l'installation, ni aux images, ni à la production de demo-app."""

[[action]]
id = "verifier-navigateur"
quand = "prerequis"
commande = "recette-mcs-ui-preuve-check"
explication = """Je vérifie que Node.js, npm et Chromium sont disponibles sur le Mac, que le modèle d'interface répond dans oMLX et que la plateforme dispose de l'image nécessaire à Playwright. Si un de ces prérequis manque, la commande indique la cause exacte avant la création du projet demo-mcs-ui."""

[[action]]
id = "tempo-on"
commande = "tempo-on"
quand = "prerequis"
explication = """J'accélère les délais d'attente de la plateforme pour que toute la démonstration tienne en une quinzaine de minutes : Renovate passe toutes les minutes au lieu de 15, le contrôleur observe les PR toutes les 5 secondes au lieu de 60, et le scan de dette tourne toutes les 2 minutes au lieu de 6 heures. Les valeurs d'exploitation sont mémorisées et seront automatiquement rétablies en fin de démonstration."""

[[action]]
id = "ajouter-demo-break"
commande = "recette-projet-ajouter"
quand = "mise-en-place"
parametres = { NOM = "{projet}" }
explication = """Je crée dans Forgejo le dépôt demo-mcs-ui avec son code (bibliothèque marked volontairement en version 3.0.8 vulnérable), prépare sa configuration de production à 0 copie dans le dépôt GitOps et l'enregistre dans la chaîne (protection de main, pipelines Woodpecker, surveillance Renovate). Un premier scan de main détecte aussitôt les failles connues et ouvre l'issue de dette de sécurité."""

[[action]]
id = "renovate-lancer"
commande = "recette-renovate-lancer"
quand = "si-retard"
etape = "5.2"
explication = """Renovate n'a pas encore ouvert la PR de sécurité ; je déclenche un passage immédiat (Job Kubernetes renovate-recette) au lieu d'attendre la minute suivante. Il interroge la base publique des failles, constate que marked 3.0.8 est vulnérable et que la 4.0.10 corrige, puis ouvre la PR de sécurité dans Forgejo sans modifier aucun autre réglage de la plateforme."""

[[action]]
id = "preuve-navigateur"
quand = "apres-etape"
etape = "5.7c"
commande = "recette-mcs-ui-preuve"
explication = """Je rejoue en direct dans Chromium le commit de base et les commits de la PR fusionnée. Pour chaque état, l'IA locale remplit le formulaire, clique une fois sur Ajouter et compte les tâches avant et après rechargement. Je publie ensuite les assertions Playwright, les mesures Chromium, les digests complets et les captures dans une issue Forgejo qui s'ouvre automatiquement."""

[[action]]
id = "quitter-le-test"
commande = "recette-quitter"
quand = "fin"
confirmation_recette = true
explication = """Je quitte complètement le test sur votre clic explicite « Quitter le test » (3 à 6 minutes) : je retire le dépôt demo-mcs-ui, ses PR, ses pipelines, ses analyses SonarQube, son contrat et sa production, rétablis les délais normaux, remets demo-app à neuf et laisse la plateforme en Pause avec la gouvernance « À JOUR », prête pour enchaîner sur MCA GitOps."""

# ------------------------------------------------------------------------------------------------------------------------------
# Aucune [[question]] : déroulement 100 % mains libres après le clic de lancement.
# Étapes (cœur MCA MCS + interface, avec ouvrir = true sur chaque étape clé pour ouvrir un nouvel onglet dédié).

[[etape]]
id = "t0"
titre = "demo-mcs-ui est enregistré dans la chaîne"
condition = { nom = "commande_reussie", action = "ajouter-demo-break" }
obligatoire = true
reference = "Étape 3"
court = "{projet} enregistré (t0) : main contrôlé, failles connues détectées ; Renovate va proposer le correctif"
explication = """Le dépôt demo-mcs-ui est créé avec marked 3.0.8 et enregistré dans la chaîne : branche main protégée, pipelines Woodpecker actifs, surveillance Renovate en place et scan initial de main lancé. Aucune production ne tourne encore."""
liens = [ { objet = "prs", libelle = "PR du projet" }, { objet = "pipelines", libelle = "pipelines du projet" } ]

[[etape]]
id = "5.1"
titre = "La plateforme constate la faille"
apres = ["t0"]
condition = { nom = "toutes", conditions = [ { nom = "pipeline_objet", objet = "pipeline_reference", statut = "success" }, { nom = "dette", failles = 1, comparaison = ">=" }, { nom = "objet_existe", objet = "issue_dette" } ] }
obligatoire = true
duree_attendue_s = 60
reference = "5.1"
court = "pipeline de référence #{pipeline.numero} vert ; issue #{issue_dette.numero} « dette de sécurité » ouverte : {dette.failles} failles connues"
explication = """Le scan initial de main a détecté les failles connues de marked 3.0.8 et ouvert l'issue « MCA — dette de sécurité » dans Forgejo. Un nouvel onglet s'ouvre sur cette issue pour montrer le constat initial."""
liens = [ { objet = "issue_dette", libelle = "issue de dette #{issue_dette.numero}", ouvrir = true }, { objet = "pipeline", libelle = "pipeline #{pipeline.numero}" }, { objet = "pipelines", libelle = "pipelines du projet" } ]

[[etape]]
id = "5.2"
titre = "Renovate ouvre la PR de sécurité"
apres = ["t0"]
condition = { nom = "objet_existe", objet = "pr_securite" }
obligatoire = true
duree_attendue_s = 180
reference = "5.2"
court = "PR de sécurité #{pr_securite.numero} « {pr_securite.titre} » ouverte"
explication = """Renovate ouvre la Pull Request de mise à jour de marked (étiquettes renovate et security). Seuls package.json et package-lock.json changent. Un nouvel onglet s'ouvre sur la PR."""
liens = [ { objet = "pr_securite", libelle = "PR #{pr_securite.numero}", ouvrir = true }, { objet = "prs", libelle = "PR du projet" } ]

[[etape]]
id = "5.4"
titre = "Les tests unitaires de la PR de sécurité échouent"
apres = ["5.2"]
condition = { nom = "pipeline_pr", objet = "pr_securite", statut = "failure", etape = "regression" }
obligatoire = true
duree_attendue_s = 60
reference = "5.4"
court = "pipeline #{pipeline.numero} rouge sur « regression » (PR #{pr_securite.numero}) : marked v4 casse les tests unitaires"
explication = """Le pipeline de la PR échoue sur l'étape regression (TypeError: marked is not a function). Un nouvel onglet s'ouvre sur ce pipeline Woodpecker en échec."""
liens = [ { objet = "pipeline", libelle = "pipeline #{pipeline.numero}", ouvrir = true }, { objet = "pr_securite", libelle = "PR #{pr_securite.numero}" }, { objet = "pipelines", libelle = "pipelines du projet" } ]

[[etape]]
id = "5.5"
titre = "L'IA locale est appelée"
apres = ["5.4"]
condition = { nom = "commentaire", objet = "pr_securite", type = "reparation_lancee" }
obligatoire = true
duree_attendue_s = 60
reference = "5.5"
court = "réparation par l'IA locale lancée (tentative {commentaire.tentative}/3) sur la PR #{pr_securite.numero}"
explication = """Le contrôleur MCA classe l'échec comme un défaut de code, pose l'étiquette stop-updating et lance un agent de réparation isolé qui sollicite l'IA locale (oMLX)."""
liens = [ { objet = "commentaire", libelle = "commentaire MCA (PR #{pr_securite.numero})" }, { objet = "pr_securite", libelle = "PR #{pr_securite.numero}" } ]

[[etape]]
id = "5.6"
titre = "L'IA corrige les tests unitaires et publie le correctif"
apres = ["5.5"]
condition = { nom = "commentaire", objet = "pr_securite", type = "correction_publiee" }
obligatoire = true
duree_attendue_s = 180
relance_sur = { commentaire = "tentative_echouee" }
reference = "5.6"
court = "1re correction de l'IA publiée (tentative {commentaire.tentative}/3) sur la PR #{pr_securite.numero}"
explication = """L'agent publie le premier commit de correction sur la branche de la PR après avoir vérifié localement les tests unitaires et les chemins autorisés. Un nouvel onglet s'ouvre sur la PR mise à jour."""
liens = [ { objet = "pr_securite", libelle = "PR #{pr_securite.numero}", ouvrir = true }, { objet = "commentaire", libelle = "commentaire MCA (PR #{pr_securite.numero})" } ]

[[etape]]
id = "I.1"
titre = "Les tests repassent, le contrôle Playwright échoue"
apres = ["5.6"]
condition = { nom = "pipeline_pr", objet = "pr_securite", statut = "failure", etape = "playwright-fixed" }
obligatoire = true
duree_attendue_s = 300
reference = "I.1"
court = "l’étape playwright-fixed échoue dans le pipeline #{pipeline.numero}"
explication = """Les tests unitaires sont verts après la première correction, mais le contrôle d'interface Playwright en préproduction détecte un défaut sur le formulaire. Un nouvel onglet s'ouvre sur ce pipeline en échec."""
liens = [ { objet = "pipeline", libelle = "pipeline #{pipeline.numero}", ouvrir = true } ]

[[etape]]
id = "I.2"
titre = "L’IA publie une deuxième correction"
apres = ["I.1"]
condition = { nom = "commentaire", objet = "pr_securite", type = "correction_publiee", rang = 2 }
duree_attendue_s = 240
relance_sur = { commentaire = "tentative_echouee" }
obligatoire = true
reference = "I.2"
court = "deuxième correction de l'IA publiée sur la PR #{pr_securite.numero}"
explication = """L'IA locale corrige le défaut d'interface après rejeu Playwright local et publie un deuxième commit sur la même PR. Un nouvel onglet s'ouvre sur la PR mise à jour."""
liens = [ { objet = "pr_securite", libelle = "PR #{pr_securite.numero}", ouvrir = true }, { objet = "commentaire", libelle = "deuxième correction publiée sur la PR" } ]

[[etape]]
id = "5.7a"
titre = "La chaîne revérifie tout : la correction est validée"
apres = ["5.6"]
condition = { nom = "une_parmi", conditions = [ { nom = "commentaire", objet = "pr_securite", type = "candidat_valide" }, { nom = "commentaire", objet = "pr_securite", type = "candidat_valide_degrade" } ] }
obligatoire = true
duree_attendue_s = 240
reference = "5.7"
court = "PR #{pr_securite.numero} validée : tests, failles, SonarQube, préproduction et Playwright au vert"
explication = """Tous les contrôles sont verts sur la deuxième correction : tests unitaires, failles, qualité SonarQube, préproduction et contrôle Playwright. Deux nouveaux onglets s'ouvrent sur SonarQube et les pipelines Woodpecker."""
liens = [ { objet = "sonarqube", libelle = "SonarQube", ouvrir = true }, { objet = "pipelines", libelle = "pipelines du projet", ouvrir = true }, { objet = "pr_securite", libelle = "PR #{pr_securite.numero}" } ]

[[etape]]
id = "5.7"
titre = "La CI rejoue tout, la PR est fusionnée, la production tourne"
apres = ["5.6"]
condition = { nom = "toutes", conditions = [ { nom = "pr_etat", objet = "pr_securite", etat = "fusionnée" }, { nom = "production_prete", pods_min = 1 } ] }
obligatoire = true
duree_attendue_s = 360
reference = "5.7"
court = "PR #{pr_securite.numero} fusionnée ; production en ligne ({production.ready} pod) sur la version corrigée"
explication = """Le contrôleur fusionne la PR de sécurité et déclare dans le dépôt GitOps le digest exact validé en préproduction ; Argo CD met la production en ligne. Un nouvel onglet s'ouvre sur la PR fusionnée."""
liens = [ { objet = "pr_securite", libelle = "PR #{pr_securite.numero}", ouvrir = true }, { objet = "pipelines", libelle = "pipelines du projet" }, { objet = "sonarqube", libelle = "SonarQube" } ]

[[etape]]
id = "5.7c"
titre = "Les failles corrigées par la PR de sécurité quittent la dette"
apres = ["5.7"]
condition = { nom = "dette_sans_librairie", paquet = "marked" }
obligatoire = true
duree_attendue_s = 180
reference = "5.7"
court = "les failles de marked ont quitté la dette ; dette de main : {dette.failles} faille(s)"
explication = """La plateforme recalcule aussitôt la dette de sécurité de main : les failles de marked 3.0.8 en sont sorties. Un nouvel onglet s'ouvre sur l'issue de dette mise à jour."""
liens = [ { objet = "issue_dette", libelle = "issue de dette #{issue_dette.numero}", ouvrir = true }, { objet = "pr_securite", libelle = "PR #{pr_securite.numero}" } ]

[[etape]]
id = "I.3"
titre = "La preuve navigateur est publiée dans Forgejo"
apres = ["5.7c"]
condition = { nom = "commande_reussie", action = "preuve-navigateur" }
duree_attendue_s = 480
obligatoire = true
reference = "I.3"
court = "mesures et captures publiées dans l’issue Forgejo"
explication = """Chromium a rejoué la base et chaque commit de la PR en direct ; l'issue Forgejo contenant les assertions Playwright, les mesures Chromium, les digests complets et les captures s'ouvre automatiquement dans un nouvel onglet."""

# ------------------------------------------------------------------------------------------------------------------------------
# Chapitres (tous avec arret = "aucun" : barre de progression visible sans jamais bloquer l'utilisateur).

[[chapitre]]
id = "preparer"
titre = "Démonstration rapide mains libres"
moment = "preparation"
arret = "aucun"
fonctionnel = """La démonstration rapide s'enchaîne sans aucune question. Un nouvel onglet s'ouvre automatiquement dans le navigateur dédié de la console à chaque étape clé, sans rafraîchir les onglets précédents."""

[[chapitre]]
id = "remise-a-zero"
titre = "Repartir d'une plateforme propre"
moment = "mise-en-place"
arret = "aucun"
actions = ["demarrer", "diagnostiquer", "remise-a-zero"]
duree = "10 s à 2 min"
fonctionnel = """La plateforme efface tout ce que la démonstration précédente a laissé, sans toucher ni à l'installation, ni aux images, ni à la production de demo-app."""
technique = """Démarrage si nécessaire, diagnostic rapide puis remise à zéro de la recette (bin/reset_mca.sh acceptance)."""
sous_etapes = [
    { jalon = "retenue-levee", texte = "La retenue de démonstration d'un test précédent est levée" },
    { jalon = "renovate-pause", texte = "Le robot des mises à jour (Renovate) est mis en pause" },
    { jalon = "renovate-arret", texte = "Le passage de Renovate en cours est arrêté pour démarrer tout de suite" },
    { jalon = "retrait-projet", texte = "L'ancienne application de démonstration est retirée" },
    { jalon = "trim", texte = "La place libérée dans les machines virtuelles est rendue au Mac" },
    { jalon = "demo-app-neuf", texte = "demo-app est recréée à neuf (même code, aucun historique)" },
    { jalon = "traces", texte = "Les traces des tests précédents sont effacées (preuves, comptes de test)" },
    { jalon = "pannes-delais", texte = "Les pannes simulées et les délais accélérés sont annulés" },
]

[[chapitre]]
id = "sante-navigateur"
titre = "Contrôler le navigateur et l'IA d'interface"
moment = "mise-en-place"
arret = "aucun"
actions = ["verifier-navigateur"]
duree = "quelques secondes"
fonctionnel = """Contrôle rapide des prérequis spécifiques à la preuve d'interface (Node.js, Chromium, oMLX, image Playwright) sans lancer le contrôle complet --verify."""
technique = """bin/acceptance_mca.sh mcs-ui-proof --check."""

[[chapitre]]
id = "tempo"
titre = "Accélérer le temps"
moment = "mise-en-place"
arret = "aucun"
actions = ["tempo-on"]
duree = "moins d'une minute"
fonctionnel = """Passage en tempo rapide de recette : Renovate toutes les minutes, contrôleur toutes les 5 secondes, scan de dette toutes les 2 minutes."""
technique = """bin/pace_mca.sh on (les délais normaux seront automatiquement rétablis en fin de démonstration)."""
sous_etapes = [
    { jalon = "tempo-memorise", texte = "Les délais d'exploitation sont mémorisés" },
    { jalon = "tempo-pose", texte = "Les délais courts sont posés" },
    { jalon = "tempo-redemarrage", texte = "Le contrôleur redémarre avec les délais courts" },
]

[[chapitre]]
id = "arrivee"
titre = "Une application vulnérable arrive sur la plateforme"
moment = "mise-en-place"
arret = "aucun"
actions = ["ajouter-demo-break"]
etapes = ["t0", "5.1"]
duree = "30 s à 2 min"
fonctionnel = """Création et enregistrement de demo-mcs-ui (marked 3.0.8) : la plateforme détecte aussitôt les failles sur main et ouvre l'issue de dette dans un nouvel onglet."""
technique = """bin/acceptance_mca.sh project add {projet} ; scan initial de main et ouverture de l'issue « MCA — dette de sécurité »."""
sous_etapes = [
    { jalon = "ajout-depot", texte = "Le dépôt {projet} et son code sont créés dans Forgejo" },
    { jalon = "ajout-enregistrement", texte = "La branche main est protégée (seul MCA fusionne), les pipelines sont activés" },
    { jalon = "ajout-reference", texte = "La plateforme contrôle main et trouve les failles connues" },
    { jalon = "ajout-surveillance", texte = "Renovate le surveille désormais" },
]
liens = [ { objet = "issue_dette", libelle = "issue « dette de sécurité » #{issue_dette.numero}" }, { objet = "pipeline_reference", libelle = "pipeline de référence #{pipeline_reference.numero}" } ]

[[chapitre]]
id = "alerte"
titre = "Alerte de sécurité : Renovate propose le correctif"
moment = "suivi"
arret = "aucun"
etapes = ["5.2"]
duree = "1 à 2 min"
fonctionnel = """Renovate ouvre la Pull Request de sécurité marked v4 ; un nouvel onglet s'ouvre sur la PR."""
liens = [ { objet = "pr_securite", libelle = "PR de sécurité #{pr_securite.numero}" } ]

[[chapitre]]
id = "casse"
titre = "Le correctif casse les tests unitaires"
moment = "suivi"
arret = "aucun"
etapes = ["5.4"]
duree = "1 min"
fonctionnel = """Les tests unitaires échouent sur marked v4 ; un nouvel onglet s'ouvre sur le pipeline Woodpecker rouge."""
liens = [ { objet = "pipelines", libelle = "pipelines du projet" }, { objet = "pr_securite", libelle = "PR de sécurité #{pr_securite.numero}" } ]

[[chapitre]]
id = "reparation"
titre = "1re réparation par l'IA locale (tests unitaires)"
moment = "suivi"
arret = "aucun"
etapes = ["5.5", "5.6"]
duree = "1 à 3 min"
fonctionnel = """L'IA locale corrige le code pour marked v4 et publie son premier commit ; un nouvel onglet s'ouvre sur la PR mise à jour."""
liens = [ { objet = "pr_securite", libelle = "PR de sécurité #{pr_securite.numero}" } ]

[[chapitre]]
id = "defaut-interface"
titre = "Les tests repassent, le contrôle Playwright échoue"
moment = "suivi"
arret = "aucun"
etapes = ["I.1"]
duree = "2 à 3 min"
fonctionnel = """Les tests unitaires sont verts mais Playwright détecte le défaut d'interface en préproduction ; un nouvel onglet s'ouvre sur le pipeline rouge."""
liens = [ { objet = "pipelines", libelle = "pipelines du projet" } ]

[[chapitre]]
id = "reparation-interface"
titre = "2e réparation par l'IA locale (interface)"
moment = "suivi"
arret = "aucun"
etapes = ["I.2"]
duree = "1 à 3 min"
fonctionnel = """L'IA locale corrige le défaut d'interface et publie son second commit sur la PR ; un nouvel onglet s'ouvre sur la PR mise à jour."""
liens = [ { objet = "pr_securite", libelle = "PR de sécurité #{pr_securite.numero}" } ]

[[chapitre]]
id = "revalidation"
titre = "Validation complète : CI, SonarQube et Playwright au vert"
moment = "suivi"
arret = "aucun"
etapes = ["5.7a"]
duree = "2 à 3 min"
fonctionnel = """Tous les contrôles sont verts sur la PR ; de nouveaux onglets s'ouvrent sur SonarQube et les pipelines Woodpecker."""
liens = [ { objet = "sonarqube", libelle = "SonarQube" }, { objet = "pipelines", libelle = "pipelines du projet" }, { objet = "pr_securite", libelle = "PR de sécurité #{pr_securite.numero}" } ]

[[chapitre]]
id = "production"
titre = "Fusion, mise en production et mise à jour de la dette"
moment = "suivi"
arret = "aucun"
etapes = ["5.7", "5.7c"]
duree = "1 à 2 min"
fonctionnel = """La PR est fusionnée, l'image validée tourne en production et les failles marked sortent de la dette ; un nouvel onglet s'ouvre sur la PR fusionnée puis sur l'issue de dette mise à jour."""
liens = [ { objet = "pr_securite", libelle = "PR de sécurité #{pr_securite.numero}" }, { objet = "issue_dette", libelle = "issue « dette de sécurité » #{issue_dette.numero}" } ]

[[chapitre]]
id = "preuve-navigateur"
titre = "Preuve visuelle Chromium et rapport Forgejo"
moment = "suivi"
arret = "aucun"
etapes = ["I.3"]
duree = "1 à 2 min"
fonctionnel = """Rejeu en direct dans Chromium de la base et de chaque commit de la PR, puis ouverture automatique de l'issue Forgejo avec mesures et captures."""

[[chapitre]]
id = "rapports"
titre = "Observer les onglets ouverts"
moment = "rapports"
arret = "aucun"
fonctionnel = """La démonstration rapide est terminée : la plateforme repasse automatiquement en Pause sans effacer demo-mcs-ui, et tous vos onglets restent ouverts dans l'ordre chronologique. Appuyez sur Échap pour relancer directement, ou cliquez sur « Quitter le test » avant de passer à MCA GitOps."""
liens = [ { objet = "pr_securite", libelle = "PR de sécurité #{pr_securite.numero}" }, { objet = "issue_dette", libelle = "issue « dette de sécurité » #{issue_dette.numero}" }, { objet = "sonarqube", libelle = "SonarQube" } ]

[[chapitre]]
id = "remise-en-etat"
titre = "Quitter le test"
moment = "remise-en-etat"
arret = "aucun"
actions = ["quitter-le-test"]
duree = "3 à 6 min"
fonctionnel = """Déclenché uniquement sur votre clic explicite « Quitter le test » : retire demo-mcs-ui, remet demo-app à neuf, rétablit les délais normaux et laisse la plateforme en Pause avec la gouvernance « À JOUR »."""
technique = """bin/acceptance_mca.sh quit (remise à zéro complète de la recette puis Pause)."""
sous_etapes = [
    { jalon = "retenue-levee", texte = "La retenue de démonstration est levée" },
    { jalon = "renovate-pause", texte = "Le robot des mises à jour (Renovate) est mis en pause" },
    { jalon = "renovate-arret", texte = "Le passage de Renovate en cours est arrêté pour démarrer tout de suite" },
    { jalon = "retrait-projet", texte = "L'application de démonstration du test est retirée" },
    { jalon = "trim", texte = "La place libérée dans les machines virtuelles est rendue au Mac" },
    { jalon = "demo-app-neuf", texte = "demo-app est recréée à neuf" },
    { jalon = "traces", texte = "Les traces du test sont effacées" },
    { jalon = "pannes-delais", texte = "Les délais d'exploitation sont rétablis" },
]
```

---

### 2.8 Tests unitaires à mettre à jour et à ajouter (Lot 1)

#### A. Assertions existantes à mettre à jour dans `code/tests/test_console_scenario.py`

| Ligne(s) | Méthode | Mise à jour exacte |
|---|---|---|
| `168` | `test_vrai_quick_start` | `self.assertEqual(e.titre, "Recette rapide MCA MCS / Quick Start UAT — Mise en Condition de Sécurité automatique")` |
| `755–769` | `test_44_entrees_sept_recettes_rapides_en_tete_puis_bientot` (renommage optionnel en `...45_entrees_huit_recettes...`) | Vérifier le nombre total et le nombre d’identifiants distincts (base + 1), la liste ordonnée explicite du §1.2 pour la base vérifiée, le titre exact et le caractère lançable de la nouvelle entrée. Garder toutes les assertions sur les recettes complètes et les 37 scénarios suivants. |
| `793–797` | `test_sans_fichier_de_scenario_le_quick_start_est_bientot` | Ajouter le couple `("quick-start-mcs-ui-rapide", False)` juste avant celui de la recette complète `quick-start-gitops` dans la liste attendue. Vérifier pour chaque recette son titre par défaut et son fichier vide. |
| `809` | `test_le_fichier_d_une_recette_rapide_la_rend_lancable_avec_son_titre` | Insérer le même couple au même endroit. Vérifier par son identifiant le titre lu pour la seule recette complète GitOps présente dans le dossier factice. |

#### B. Nouveaux tests unitaires à ajouter (Lot 1)

1. **`code/tests/test_console_scenario.py`** :
   - `test_vrai_quick_start_mcs_ui_rapide` :
     - Charge `scenario.chemin_scenario(RACINE, "quick-start-mcs-ui-rapide")`, appelle `scenario.valider(sc, ...)` → `[]`.
     - Vérifie `sc.id == "quick-start-mcs-ui-rapide"`, `sc.titre == "Recette rapide MCA MCS + interface (version rapide)"`, `sc.projet == "demo-mcs-ui"`, `sc.ouverture_auto is True`, `sc.fin_pause_auto is True`, `sc.continu_par_defaut is True`, `sc.questions == ()`, `sc.etape_finale == "I.3"`, `all(c.arret == "aucun" for c in sc.chapitres)`.
     - Vérifie qu'aucune action n'a `commande == "day0-verify"`.
     - Vérifie que les étapes `5.1`, `5.2`, `5.4`, `5.6`, `I.1`, `I.2`, `5.7a`, `5.7`, `5.7c` ont toutes au moins un lien portant `"ouvrir": True` (exactement 2 sur `5.7a` : `sonarqube` et `pipelines`, et 1 sur chacune des 8 autres).
   - `test_entete_booleens_facultatifs_et_lien_ouvrir_invalide` :
     - Vérifie que les 3 champs booléens valent `False` par défaut, acceptent `true`/`false`, et rejettent un entier/chaîne (`ouverture_auto = 1` → `ErreurScenario`).
     - Vérifie que `valider()` rejette `ouvrir = "oui"` ou une clé inconnue (`foo = 1`) dans `[[etape]].liens`.

2. **`code/tests/test_console_plateforme.py`** :
   - `test_quick_start_mcs_ui_rapide_demande_de_lancer_l_ia_locale` :
     - Appelle `plateforme.tableau_quick_start("quick-start-mcs-ui-rapide", {"etat": "pause"})`.
     - Vérifie `tableau["geste"] == [plateforme.GESTE_IA_LOCALE]`, comme le test existant de `quick-start-mcs-ui` (ligne 375). Ce rappel ne bloque pas le lancement : la présentation et le déroulé ne s'arrêtent sur un geste que pour MCA GitOps (`ecrans.py` ligne 808, `deroule.py` ligne 1066).

3. **`code/tests/test_console_moteur.py`** (rapide et très utile) :
   - Vérifier que `quick-start-mcs-ui-rapide` joué sur `parcours_mcs_ui(True)` déclenche `action_etape` (`preuve-navigateur`) après `5.7c` puis termine en verdict `moteur.OK` dès que `preuve-navigateur` réussit (`I.3`), avec toutes les 12 étapes `FAITE` et aucun blocage sur `5.8`/`5.9`/`5.10`.
   - Rejouer aussi `parcours_mcs_ui(False)` (l'IA livre en une seule correction, la preuve rend le code 1) : verdict `moteur.NON_CONCLUANT` **avant** la durée limite, `5.7a`, `5.7` et `5.7c` faites, `I.1`, `I.2` et `I.3` non faites, comme la version longue (`VraiQuickStartMcsUiTests`, ligne 870). C'est ce cas qui interdit `apres = ["I.2"]` sur `5.7a` et `5.7` (piège n° 9).

4. **`code/tests/test_console_deroule.py`** :
   - `test_quick_start_mcs_ui_rapide_mains_libres_onglets_auto_et_pause_fin` :
     - Charge le vrai scénario `quick-start-mcs-ui-rapide` et le vrai `CATALOGUE`.
     - Utilise `Faux` avec `suivi=parcours_mcs_ui(True)`, `etat_pf={"etat": "pause", "identite": {"plateforme": "mca-cluster", "contexte": "mca-cluster-context"}}`, et `sorties={"bin/acceptance_mca.sh mcs-ui-proof": ["ISSUE MCS-UI mca-cluster mca-cluster-context : http://forgejo.local/ci-admin/demo-mcs-ui/issues/9"]}`.
     - Lance `jouer(faux, sc, mise_en_place_confirmee=True, pas_a_pas=False)` : c'est l'assistant du module (ligne 157), qui rend `(issue, d)` ; la méthode du déroulé s'appelle `derouler()`, il n'existe pas de `Deroule.jouer`.
     - Assertions :
       - `issue.verdict == moteur.OK`, `issue.code == 0`, `issue.remise == "pause"`.
       - Zéro évènement `question` dans `faux.evenements` et zéro `("ask", ...)` dans `faux.trace`.
       - Aucune exécution de `day0-verify` ni de `bin/acceptance_mca.sh scheduled-end` (`faux.detaches == []`) ni de `bin/acceptance_mca.sh quit`.
       - Exécution automatique de `bin/pace_mca.sh off` en fin de parcours ; `d.tempo_pose is False` et `d.pause_fin_faite is True`.
       - Pour chaque étape dans `("5.1", "5.2", "5.4", "5.6", "I.1", "I.2", "5.7a", "5.7", "5.7c")`, l'évènement `etape_faite` porte `ev.donnees.get("fenetres") is True`, et ses liens avec `ouvrir=True` portent `platform == "mca-cluster"` et `context == "mca-cluster-context"`, tandis que les liens sans `ouvrir` n'ont pas `ouvrir=True`.
       - L'évènement `rapport` de `preuve-navigateur` (`ISSUE MCS-UI ...`) porte `fenetres=True`.
   - `test_quick_start_mcs_ui_rapide_echec_apres_tempo_pose_repasse_en_pause_auto` :
     - Fait échouer `bin/acceptance_mca.sh project add demo-mcs-ui` (`codes={...: 1}`).
     - Vérifie que `bin/pace_mca.sh off` est exécuté automatiquement sans question ni `scheduled-end`, `issue.remise == "pause"`, `d.tempo_pose is False`, `d.pause_fin_faite is True`.
   - `test_quick_start_mcs_ui_rapide_quitter_demande_execute_recette_quitter` :
     - Lève `d.quitter_demande = True` pendant le suivi (ou sur `arret`).
     - Vérifie que `bin/acceptance_mca.sh quit` est bien exécuté (`issue.remise == "faite"`, `d.remise_faite is True`), et non `tempo-off`.

5. **Garde-fou durable, dans `code/tests/test_console_scenario.py`** — `test_les_scenarios_existants_n_activent_aucun_mode_de_la_version_rapide` : pour chacun des sept identifiants des recettes complètes du §1.2, `scenario.charger` rend `ouverture_auto`, `fin_pause_auto` et `continu_par_defaut` à `False`, et aucun lien d'étape ne porte la clé `ouvrir`.

6. **`code/tests/test_console_conditions.py`** et **`code/tests/test_console_fil.py`** : un test chacun. `construire_liens` garde `"ouvrir": True` sur le lien déclaré `ouvrir = true` et ne l'ajoute à aucun autre ; `Liens.numeroter` recopie `ouvrir` quand il est vrai et rend, pour un lien sans `ouvrir`, exactement le même dictionnaire qu'avant.

#### C. Tests d'écran décalés par le nouveau rang : dans le même lot (Lot 1)

L’ajout de la démonstration avant les recettes complètes décale `quick-start` : les quatre emplacements existants de `code/tests/test_console_ui.py` listés au §3.3.A se corrigent **dans le commit qui change `QUICK_STARTS`**, pour que la branche ne reste jamais avec des tests d'écran rouges entre deux lots. Rien d'autre n'est touché dans ce fichier au Lot 1 (les trois nouveaux tests d'écran sont du Lot 2).

#### D. Contrôles ciblés de fin de Lot 1

```bash
python3 code/mca/tools/check_project_rules.py
PYTHONPATH=code/tests python3 -m unittest test_console_scenario test_console_plateforme test_console_moteur test_console_deroule test_console_chapitres test_console_fil test_console_conditions test_console_catalogue test_console_navigateurs test_console_execution test_console_releve test_console_lancement test_console_confirmations test_console_identifiants
PYTHONPATH=code/tests "$MCA_VENV_CONSOLE/bin/python" -m unittest test_console_ui
```
Attendu : `RÈGLES DU PROJET : CONFORMES` (EXIT=0) et `OK` (EXIT=0) pour chaque commande, sans test en échec ni en erreur ; les nombres `Ran N tests` sont comparés au relevé de départ (§5.3).

---

## 3. Spécifications d'implémentation — Lot 2 (Interface Textual, lanceur CLI, documentation, tests UI, validation finale)

### 3.1 Fichier `code/mca/console/ui/ecrans.py`

#### A. `PresentationScreen` (lignes 790–960)

1. **`texte_onglets(self)` (lignes 790–802)** :
   Lorsque `self.entete.ouverture_auto` est vrai, adapter le texte pour refléter l'ouverture automatique d'un nouvel onglet par étape clé tout en conservant les touches `1` à `3` pour la connexion préalable :
   ```python
   if self.entete.ouverture_auto:
       lignes = [
           "Ouverture automatique : un nouvel onglet s'ouvrira tout seul à chaque étape clé dans la fenêtre de démonstration de la "
           "console (sans rafraîchir les onglets précédents). Connectez-vous dans cette fenêtre la première fois qu'une page le "
           "demande (Forgejo : cochez « Se souvenir de cet appareil »). Les touches 1 à %d ci-dessous ouvrent ces pages dans votre "
           "navigateur habituel, pas dans la fenêtre de démonstration :" % len(onglets)
       ]
       for rang, (service, titre, adresse) in enumerate(onglets, 1):
           lignes.append("  • %s onglet (touche %d) — %s%s :\n      %s" % (
               "1er" if rang == 1 else "%de" % rang, rang, service,
               (", " + titre) if titre else "", adresse))
       return "\n".join(lignes)
   ```
   **Pourquoi ce texte** : sur cet écran, les touches `1` à `3` passent par `ouvrir_lien_local` (`ecrans.py` ligne 165), qui ouvre le navigateur habituel de l'utilisateur dès que `/etc/hosts` est à jour, et la fenêtre dédiée seulement quand il est périmé (`docs/manuals/administrator/installation.md`, ligne 364). Une connexion faite par ces touches ne sert donc pas aux onglets ouverts automatiquement, qui vont toujours dans la fenêtre dédiée (`Gestionnaire.ouvrir`).
   **Décision de l'utilisateur du 2026-11-22 : option 6.2** (`design.md` §3). Aucune connexion préalable n'est ajoutée à l'écran de présentation : `action_ouvrir_adresse` et `PresentationScreen.ouvrir_liens_plateformes` ne changent pas. L'utilisateur se connecte dans les onglets de la fenêtre de démonstration pendant son premier essai.

2. **`construire_texte(self)` (lignes 827–869)** :
   Dans l’explication affichée lorsque le cluster est arrêté, citer le libellé du bouton principal. La démonstration avec `continu_par_defaut` affiche « Lancer la démonstration rapide ». Les recettes complètes affichent « Mettre en place le test ».
   Juste après le bloc `if self.test.id == scenario.ID_QUICK_START_UI:` (ligne 863), ajouter :
   ```python
   if e.continu_par_defaut:
       texte["deroule"] = (
           "Déroulé : « Lancer la démonstration rapide » enchaîne tout automatiquement sans aucune question (environ %s). "
           "Un nouvel onglet s'ouvre à chaque étape clé pour suivre les deux réparations IA, la mise en production et la preuve Chromium. "
           "À la fin, la plateforme rétablit les délais normaux et passe en Pause sans effacer %s : tous les onglets restent figés pour "
           "observation. Appuyez sur Échap pour relancer directement ; avant de lancer MCA GitOps, cliquez d'abord sur « Quitter le test »."
           % (formater_minutes(e.duree_min), e.projet)
       )
   ```

3. **`compose(self)` (lignes 876–879)** :
   ```python
   with Horizontal(id="actions"):
       if self.entete.continu_par_defaut:
           yield Button("Lancer la démonstration rapide", id="mettre-en-place", variant="success")
       else:
           yield Button("Mettre en place le test", id="mettre-en-place", variant="success")
           yield Button("En continu", id="mettre-en-place-continu")
       yield ZoneTexte("", id="message")
   ```
   *(Le bouton `#mettre-en-place` conserve `id="mettre-en-place"` et `variant="success"`, donc `on_mount` le focus automatiquement et `test_elements_colores_des_autres_ecrans` reste vert. Le libellé de la touche `Entrée` dans le pied de page (« Mettre en place le test ») et l'aide de l'écran ne sont pas changés : la touche `c` reste liée et lance le même déroulé continu.)*

4. **`action_mettre_en_place(self, pas_a_pas: bool = True)` (lignes 929–953)** :
   - Forcer `pas_a_pas = False` quand `self.entete.continu_par_defaut` est vrai :
     ```python
     if self.entete.continu_par_defaut:
         pas_a_pas = False
     ```
   - Vérifier le navigateur disponible aussi quand `self.entete.ouverture_auto` est vrai (ligne 938) :
     ```python
     if (self.test.id in scenario.IDS_GITOPS or self.entete.ouverture_auto) and self.app.navigateurs_gitops is not None:
         try:
             self.app.navigateurs_gitops.verifier_disponible()
         except ValueError as erreur:
             self.query_one("#message", ZoneTexte).mettre(str(erreur))
             return
     ```
   - `on_button_pressed` (ligne 958) : appelle `self.action_mettre_en_place(pas_a_pas=event.button.id != "mettre-en-place-continu")`, ce qui passe automatiquement à `pas_a_pas=False` grâce à la garde `if self.entete.continu_par_defaut: pas_a_pas = False` (y compris sur la touche `Entrée`).

#### B. `TestScreen` (lignes 1378–1379 et 1611–1620)

1. **`ecrire_evenement(self, evenement)` (lignes 1378–1379)** :
   - **Avant** :
     ```python
     if evenement.type == "pas_a_pas" or evenement.donnees.get("fenetres"):
         self.ouvrir_liens_plateformes(liens)
     ```
   - **Après** :
     ```python
     if evenement.type == "pas_a_pas" or evenement.donnees.get("fenetres"):
         liens_a_ouvrir = liens
         if self.entete.ouverture_auto and evenement.type == "etape_faite":
             liens_a_ouvrir = [lien for lien in liens if lien.get("ouvrir")]
         self.ouvrir_liens_plateformes(liens_a_ouvrir)
     ```
   *(Tous les liens de l'étape restent numérotés dans `self.urls`, mais seuls les liens portant `ouvrir=True` sont envoyés à `ouvrir_liens_plateformes` sur `etape_faite` ; `pas_a_pas`, `rapport` et `etat_depart` ouvrent toujours tous leurs liens avec `platform`.)*

2. **`quitter_possible(self)` (lignes 1611–1620)** :
   - **Avant** (ligne 1619) :
     ```python
     return not (self.fini and not d.tempo_pose)
     ```
   - **Après** :
     ```python
     return not (self.fini and not d.tempo_pose and not getattr(d, "pause_fin_faite", False))
     ```
   `on_unmount()` appelle déjà `app.fermer_navigateurs()` à la sortie de l’écran.

3. **`lancer_quitter_apres_la_fin(self)`**. Après la confirmation du bouton, sélectionner dans le catalogue `remise-a-zero-recette` si le déroulé a effectué sa Pause automatique (`getattr(self.deroule, "pause_fin_faite", False)`). Transmettre cette commande à `lancement.preparer_geste` et à `ExecutionScreen`. Elle lance `bin/reset_mca.sh acceptance` avec la confirmation du bouton et retire le projet déjà en Pause. La garde de `quitter_test` dans `bin/acceptance_mca.sh` renvoie un succès sans nettoyage lorsque le tempo est normal et que l’état est `pause`. Pendant un test et après la fin ordinaire « Rester pour regarder », le bouton utilise toujours `recette-quitter`. Le traitement de la gouvernance conserve sa priorité.

---

### 3.2 Lanceur CLI et documentation

1. **`bin/console_mca.sh`** :
   - En-tête (après ligne 8) et fonction `aide()` (après ligne 38) : ajouter la ligne :
     ```text
       bin/console_mca.sh recette quick-start-mcs-ui-rapide --fil | --json [...]  version rapide mains libres (onglets auto, Pause en fin)
     ```
2. **`code/mca/console/console.py`** (`AIDE`, après ligne 35) :
   - Ajouter la ligne :
     ```text
       console.py recette quick-start-mcs-ui-rapide --fil | --json [...]  version rapide mains libres de MCA MCS + interface (onglets auto, Pause en fin)
     ```
Pour les documents ci-dessous, indiquer le rang 3 lorsque les deux démonstrations GitOps rapides sont présentes. Sur la branche isolée, situer MCA-392 avant la première recette complète et qualifier le rang final comme au §1.2.

3. **`docs/manuals/commands/all-commands.md`** (§10, lignes 752 et 760) — **RÈGLE STRICTE `.claude/rules/docs-read-by-code.md` : ne toucher ni à l'index en tête de fichier ni à aucun titre/ancre existant** :
   - Ligne 752 (syntaxe) : ajouter `quick-start-mcs-ui-rapide` à la liste des identifiants `recette`.
   - Après la ligne de tableau `recette quick-start-mcs-ui --fil` / `--json` (ligne 760) : ajouter une ligne de tableau décrivant `bin/console_mca.sh recette quick-start-mcs-ui-rapide --fil` / `--json` (version rapide mains libres placée en 3e position du menu Tests, ouverture automatique d'un nouvel onglet par étape clé dans le navigateur dédié aux cookies persistants, mise en Pause automatique sans suppression de `demo-mcs-ui` en fin de parcours, bouton « Quitter le test » disponible pour nettoyer avant MCA GitOps).
4. **`docs/testing/acceptance/user-acceptance-plan.md`** :
   - À la fin de la section `## Quick Start UAT MCA MCS + interface` (lignes ~2035–2039), ajouter un court paragraphe mentionnant la variante rapide mains libres `quick-start-mcs-ui-rapide` (« Recette rapide MCA MCS + interface (version rapide) », 3e position du menu Tests : cœur double réparation IA + preuve visuelle `I.3`, ouverture automatique d'un nouvel onglet par étape clé, Pause automatique sans effacement en fin de parcours).
5. **`docs/manuals/commands/cheatsheet.md`** (ligne 255) :
   - Mentionner `bin/console_mca.sh recette quick-start-mcs-ui-rapide --fil` juste après `quick-start-mcs-ui` (version rapide mains libres, onglets auto, Pause en fin).
6. **`docs/architecture/overview.md`** (ligne 55) :
   - Décrire les démonstrations graphiques rapides présentes dans l’ordre du §1.2 puis les recettes complètes. Vérifier le nombre indiqué sur la version documentée.
7. **`docs/manuals/commands/all-commands.md`** (paragraphes du navigateur, lignes 920 et 933, sans toucher à l'index ni à un titre) :
   - Le paragraphe ne parle que du « parcours visuel MCA GitOps » : ajouter que la démonstration rapide MCA MCS + interface ouvre elle aussi ses onglets dans le profil dédié de la plateforme locale (`.local/navigateurs/<plateforme>/`), que la console ferme cette fenêtre dès le retour à la présentation et que le profil est conservé.
8. **`docs/manuals/administrator/installation.md`** (ligne 364) :
   - Après « lorsque `/etc/hosts` est à jour, l'ouverture habituelle est conservée » (vrai pour un lien cliqué), ajouter que les onglets ouverts automatiquement par la démonstration rapide vont toujours dans la fenêtre dédiée, où l'on se connecte la première fois.
9. **Passe `doc-check`** en fin de Lot 2 : `grep -rn "sept recettes\|Rester pour regarder\|quick-start-mcs-ui" docs README.md` et correction de tout ce qui est devenu faux, dans le même commit.

---

### 3.3 Tests UI à mettre à jour et à ajouter (`code/tests/test_console_ui.py`)

#### A. Quatre emplacements existants à mettre à jour (exhaustif) — faits au Lot 1 (§2.8 C)

| Ligne(s) | Méthode / classe | Mise à jour exacte |
|---|---|---|
| `364–366` | `BaseEcran.ouvrir_recette` (`mca=True`) | Sélectionner `quick-start` par son identifiant pour les appels avec `mca=True`. Respecter la destination des autres appels du helper (menu ou recette GitOps complète selon le test). |
| `1306–1326` | `TestRecette.test_44_entrees_les_sept_recettes_rapides_en_tete_avec_leurs_informations` | Contrôler le nombre d’entrées et les identifiants attendus selon le §1.2, ainsi que leur caractère lançable. Sélectionner `quick-start` par son identifiant avant de vérifier son panneau de détail. |
| `1363` | `TestRecette.test_presentation_d_une_recette_sans_projet_ne_cite_aucun_projet` | Dans la racine factice, seules les recettes complètes `quick-start` et `quick-start-gitops` disposent d’un fichier. Vérifier les statuts par identifiant et sélectionner explicitement `quick-start-gitops` avant Entrée. |
| `2165–2178` | `test_elements_colores_des_autres_ecrans` | Vérifier par identifiant les classes des entrées existantes et celle de `quick-start-mcs-ui-rapide`. Sélectionner la recette complète `quick-start` pour contrôler le bouton de présentation et le message existants. |

#### B. Nouveaux tests UI à ajouter dans `code/tests/test_console_ui.py`

1. **`test_presentation_mcs_ui_rapide_lance_en_continu_et_verifie_navigateur`** :
   - Ouvre `PresentationScreen` de `quick-start-mcs-ui-rapide` (3e entrée du menu Tests avec MCA-393 et MCA-394).
   - Vérifie : le bouton principal `#mettre-en-place` porte `"Lancer la démonstration rapide"`, le bouton `#mettre-en-place-continu` n'existe pas, le texte d'onglets mentionne l'ouverture automatique et les cookies conservés.
   - Si `app.navigateurs_gitops.verifier_disponible` lève `ValueError("Navigateur indisponible")`, le clic sur `#mettre-en-place` ne lance rien et affiche l'erreur dans `#message`.
   - Si le navigateur est disponible, le clic sur `#mettre-en-place` (ou `Entrée`) pousse `TestScreen` avec `pas_a_pas is False`.
2. **`test_screen_ouvre_un_nouvel_onglet_a_chaque_etape_marquee_meme_url_repetee`** :
   - Sur un `TestScreen` avec un mock `app.navigateurs_gitops` :
   - Appelle `ecrire_evenement` successivement avec 3 évènements `etape_faite` (`fenetres=True`) :
     1. `5.2` avec 2 liens : PR `#2` (`ouvrir=True`, `platform="mca-cluster"`, `context="mca-cluster-context"`) et `prs` (sans `ouvrir`).
     2. `5.6` avec la **même URL** de PR `#2` (`ouvrir=True`, `platform="mca-cluster"`, `context="mca-cluster-context"`) et commentaire (sans `ouvrir`).
     3. `5.7a` avec 2 liens marqués `ouvrir=True` (`sonarqube` et `pipelines`) et 1 non marqué (`pr_securite`).
   - Attend la fin des workers (`await app.workers.wait_for_complete()`).
   - Vérifie que `app.navigateurs_gitops.ouvrir` a été appelé exactement **4 fois** (PR `#2`, PR `#2` une 2e fois, SonarQube, pipelines), et **jamais** pour les liens non marqués `ouvrir=True`.
3. **`test_screen_rapide_garde_quitter_actif_apres_pause_fin_faite_et_ferme_navigateurs_sur_echap`** :
   - Sur un `TestScreen` terminé (`fini = True`, `demarre = True`, `deroule.tempo_pose = False`, `deroule.pause_fin_faite = True`, `deroule.remise_faite = False`, `deroule.remise_en_cours = False`, `deroule.quitter_demande = False`) :
   - Vérifie `screen.quitter_possible() is True` (bouton `#quitter-test` actif, sans classe `"inactif"`).
   - Dans ce même test, confirmer le bouton et relever la commande de l’écran d’exécution, son argv `["bin/reset_mca.sh", "acceptance"]` et la confirmation `CONFIRM_RECETTE=1` de son plan. Utiliser l’exécuteur de test. Vérifier aussi la fermeture de la fenêtre de démonstration par `app.fermer_navigateurs()` à la sortie de `TestScreen`.

---

### 3.4 Contrôles de validation finale (fin de Lot 2)

1. Contrôles ciblés pendant le développement :
   ```bash
   python3 code/mca/tools/check_project_rules.py
   PYTHONPATH=code/tests "$MCA_VENV_CONSOLE/bin/python" -m unittest test_console_ui test_console_catalogue test_console_scenario test_console_deroule test_console_plateforme test_console_moteur test_console_fil test_console_conditions test_console_chapitres test_console_navigateurs
   ```
2. Garde-fou complet obligatoire en fin de Lot 2 (validation du ticket avant proposition de fusion) :
   ```bash
   L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"
   ```
   Attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, `Ran N tests` puis `OK`.

---

### 3.5 Preuve réelle sur la plateforme de test (Lot 3, après les lots 1 et 2 verts)

Les tests automatiques ne lancent aucune vraie commande : ils ne prouvent ni la durée, ni l'enchaînement réel sans question, ni la Pause de fin. Avant de cocher les cases 3 et 5 d'« Attendu », le superviseur joue lui-même, au premier plan, la démonstration rapide sur la plateforme de test de ce Mac, depuis la branche (autonomie MCA-91 ; skill `cluster-health` d'abord ; l'état trouvé est rétabli à la fin) :

```bash
bin/platform_mca.sh status --json            # état trouvé, noté au fil
bin/console_mca.sh recette quick-start-mcs-ui-rapide --fil --repondre-oui ; echo "EXIT=$?"
bin/platform_mca.sh status --json            # attendu : "etat": "pause"
bin/acceptance_mca.sh status demo-mcs-ui --json   # attendu : projet toujours en place, PR de sécurité fusionnée
bin/console_mca.sh recette quick-start-mcs-ui-rapide --fil --repondre-oui ; echo "EXIT=$?"   # relance directe, sans rien nettoyer avant
bin/platform_mca.sh status --json            # seconde Pause automatique
bin/acceptance_mca.sh status demo-mcs-ui --json   # seconde PR de sécurité fusionnée, projet conservé
CONFIRM_RECETTE=1 bin/reset_mca.sh acceptance     # commande du bouton confirmé après la Pause automatique
bin/acceptance_mca.sh project list            # demo-mcs-ui disponible après retrait
bin/platform_mca.sh status --json             # comparer l’état et le verdict de gouvernance au relevé initial
```

Attendu, deux fois : `EXIT=0`, verdict OK, aucune question après « Lancer le test ? », `bin/pace_mca.sh off` joué en fin, aucune ligne `scheduled-end` ; la durée réelle de chaque déroulé est notée au fil et remplace l'estimation « 12 à 16 min » si elle s'en écarte. Si l'IA livre en une seule correction, le verdict NON CONCLUANT est attendu et le déroulé est rejoué. Le fil nomme la machine (`scutil --get LocalHostName`), le cluster et le commit lancé (`PROJECT_RULES.md` §4.4).

**Ce que cette preuve ne couvre pas** : `--repondre-oui` n'ouvre aucun navigateur. L'ouverture d'un onglet par étape est prouvée par les tests d'écran et par ceux du gestionnaire de fenêtres (`test_console_navigateurs.py`). La **conservation des connexions** à Forgejo, Woodpecker et SonarQube d'une démonstration à l'autre ne peut pas être prouvée par un agent (aucune session au nom de l'utilisateur, `AGENTS.md` §2) : elle dépend de chaque service, la console fermant la fenêtre dès la sortie de l’écran de test. Elle se constate au premier essai de l'utilisateur ; aucune case ne l'attend.

---

## 4. Hors périmètre explicite et pièges déjà neutralisés

### Hors périmètre
- Aucune modification des scénarios `quick-start-gitops*`, `quick-start-ui`, `quick-start-mcs-ui` ni des scripts MCA GitOps.
- Aucune modification de `bin/acceptance_mca.sh`, `bin/pace_mca.sh`, `bin/platform_mca.sh`, `code/mca/acceptance/mcs_ui_proof.py` ni `code/mca/console/navigateurs.py` (tout est déjà en place).
- Aucune exécution sur un cluster dans les lots 1 et 2 ; la preuve réelle du Lot 3 (§3.5) est jouée par le superviseur.

### Pièges déjà identifiés et neutralisés par ces spécifications
1. **`scenario.lire_entete()` ligne 215** : rejetait systématiquement `bool` avant `isinstance(valeur, attendu)` → corrigé explicitement au §2.3 (`attendu is not bool`).
2. **`quick_start_mcs_ui_rapide.toml` (`renovate-lancer`)** : ne **pas** recopier `en_pas_a_pas = "retenue-renovate"` de la version longue, sinon `scenario.valider()` échoue (aucune action `pas-a-pas` dans la version rapide).
3. **`deroule.py` import `scenario`** : `deroule.py` n'importe pas encore `scenario` → ajouter `import scenario as scenario_mod` pour construire l'action `pause-fin` dans `_pause_fin_automatique()`.
4. **`TITRES_ACTIONS` dans `deroule.py`** : indexé par `action.id` (`"pause-fin"`), pas par `commande.id` (`"tempo-off"`).
5. **`test_console_ui.py` ligne 365 (`ouvrir_recette`)** : faisait un seul `down` pour atteindre `quick-start` → doit sélectionner la recette par son identifiant, sinon >15 tests UI cassent.
6. **`test_console_ui.py` ligne 1363** : `racine_factice()` ne copie pas `quick_start_mcs_ui_rapide.toml` → vérifier par identifiant quels fichiers existent, puis ouvrir la recette complète GitOps.
7. **`docs/manuals/commands/all-commands.md`** : lu par `test_console_catalogue.py` et `test_console_ui.py` (il n'existe pas de module `test_console_manuel`) → ne toucher ni l'index ni aucun titre/ancre existant.
8. **Titres par défaut de `QUICK_STARTS`** : les 7 entrées existantes gardent leur texte exact (`scenario.py` lignes 26–32) ; aucun test ne compare ces textes un à un, un titre changé par erreur passerait donc inaperçu.
9. **`5.7a` et `5.7` gardent `apres = ["5.6"]`**, comme la version longue : avec `apres = ["I.2"]`, une livraison après une seule correction de l'IA laisse le suivi sans aucun verdict jusqu'à la durée limite (35 min), alors que la version longue conclut aussitôt NON CONCLUANT par sa preuve (vérifié par exécution du moteur sur `parcours_mcs_ui(False)`, voir le fil).
10. **`test_console_plateforme.py`** : `tableau_quick_start` range `GESTE_IA_LOCALE` dans `tableau["geste"]` ; l'assertion est `== [plateforme.GESTE_IA_LOCALE]`, jamais `== []`.
11. **`test_console_deroule.py`** : le déroulé se lance par l'assistant `jouer(faux, scenario, **kw)` du module ou par `Deroule.derouler()` ; `Deroule.jouer` n'existe pas.
12. **« Quitter le test » sur l'accueil** n'est proposé que pendant un test ; après la Pause automatique, c'est « Remettre les tests à zéro ». Aucun texte ne promet « Quitter le test depuis l'accueil ».
13. **Touches `1` à `3` de la présentation** : navigateur habituel quand `/etc/hosts` est à jour ; ne pas écrire qu'elles servent à se connecter dans la fenêtre de démonstration (option 6.2 retenue : ces touches ne changent pas).

---

## 5. Garde-fous de non-régression : ne rien casser d'autre

Ce ticket ajoute une entrée et trois réglages facultatifs. Tout ce qui existe (les sept autres recettes rapides, la recette de gouvernance, la liste des commandes, l'accueil) doit se comporter après comme avant. Les règles ci-dessous s'appliquent aux deux lots d'exécution ; le superviseur les rejoue.

### 5.1 Fichiers permis (liste fermée)

Tout chemin de `git diff --name-only origin/main..HEAD` absent de cette liste est un écart : l'exécuteur annule sa modification avant de rendre la main, ou la signale s'il la croit nécessaire.

- **Lot 1** : `code/mca/console/scenario.py`, `plateforme.py`, `conditions.py`, `fil.py`, `deroule.py`, `console.py` (fonction `_derouler` seulement) ; `code/mca/console/scenarios/quick_start.toml` (ligne 8 seulement) ; `code/mca/console/scenarios/quick_start_mcs_ui_rapide.toml` (nouveau) ; `docs/testing/acceptance/user-acceptance-plan.md` (ligne 48 seulement) ; `code/tests/test_console_scenario.py`, `test_console_plateforme.py`, `test_console_moteur.py`, `test_console_deroule.py`, `test_console_conditions.py`, `test_console_fil.py` ; `code/tests/test_console_ui.py` (les quatre emplacements du §3.3.A seulement).
- **Lot 2** : `code/mca/console/ui/ecrans.py` ; `code/mca/console/console.py` (texte `AIDE` seulement) ; `bin/console_mca.sh` (commentaire d'en-tête et fonction `aide` seulement) ; `docs/manuals/commands/all-commands.md`, `docs/manuals/commands/cheatsheet.md`, `docs/testing/acceptance/user-acceptance-plan.md`, `docs/architecture/overview.md`, `docs/manuals/administrator/installation.md` ; `code/tests/test_console_ui.py` (trois nouveaux tests).

### 5.2 Fichiers gelés (aucune ligne modifiée)

`code/mca/console/navigateurs.py`, `moteur.py`, `execution.py`, `releve.py`, `catalogue.py`, `chapitres.py`, `lancement.py`, `commandes.toml`, `ui/app.py` ; les six autres scénarios de `code/mca/console/scenarios/` ; tout `bin/` sauf `bin/console_mca.sh` ; `code/mca/acceptance/`, `code/gitops/`, `code/images/`, `code/demo-app/`, `config/`, `legacy/`, `issues/`, `.claude/`, `AGENTS.md`, `PROJECT_RULES.md`. Si une spécification semble exiger de toucher l'un d'eux, c'est la spécification qui est en cause : arrêt du geste et constat.

### 5.3 Tests : ce qui est permis et ce qui ne l'est pas

1. **Relevé de départ, avant toute modification**, sur la branche encore identique à `main` : lancer les deux commandes de tests du §2.8 D et noter chaque `Ran N tests` et `OK` dans le fichier de notes du lot. Un relevé de départ rouge arrête le lot : on ne construit pas sur des tests rouges.
2. **Tests existants modifiables : liste fermée.** Dans `test_console_scenario.py`, les quatre méthodes du §2.8 A ; dans `test_console_ui.py`, les quatre emplacements du §3.3.A. Aucun autre test existant n'est modifié, renommé, sauté ni supprimé.
3. **Un autre test existant qui échoue désigne un défaut du code écrit**, jamais du test : corriger le code. Si le code conforme à la spécification fait échouer un test existant hors liste, arrêt du geste et constat pour la supervision (test, message d'échec, instruction en cause). Jamais de `skip`, d'assertion affaiblie ni de valeur attendue retouchée pour « faire passer » (`.claude/rules/checks-and-tests.md`).
4. **Chaque nouveau test est vu échouer d'abord** : écrit avant le code qu'il prouve, lancé seul, son échec est noté (une ligne) ; puis le code, puis le vert. Un test qui passe sans le code ne prouve rien.
5. **À la fin du lot** : mêmes commandes, `OK` partout ; chaque `Ran N tests` vaut le relevé de départ plus le nombre de tests ajoutés, annoncé un par un dans le compte rendu. Un nombre plus petit signale un test perdu.

### 5.4 Preuves d'invariance (commandes et résultats attendus)

```bash
git diff --stat origin/main..HEAD -- code/mca/console/scenarios/
# attendu : quick_start.toml (1 ligne changée) et quick_start_mcs_ui_rapide.toml (nouveau), rien d'autre
git diff origin/main..HEAD -- code/mca/console/scenarios/quick_start.toml
# attendu : la seule ligne « titre = … »
git diff origin/main..HEAD -- code/mca/console/scenario.py
# attendu dans QUICK_STARTS : un seul couple ajouté, juste avant la première recette complète ; les sept couples existants sont identiques et dans le même ordre. Le préfixe de l’affectation passe au nouveau premier couple sur la branche isolée.
git diff --name-only origin/main..HEAD
# attendu : uniquement des chemins du §5.1
```

Quand le suivi sur `main` avance après la création de la branche, la commande à deux points inclut aussi les fichiers modifiés sur `main` seul. Rejouer les quatre commandes ci-dessus, puis attribuer ces écarts par `git diff --name-only origin/main...HEAD` (travail du lot depuis l’ancêtre commun) et `git diff --name-only HEAD...origin/main` (changements sur `main`). Seuls les chemins du §5.1 sont permis du côté du lot.

Le comportement des autres recettes est tenu par les tests existants, intacts et verts : la question de fin et la fin programmée (`test_console_deroule.py`, tests citant `FIN_PROGRAMMEE`), les onglets de MCA GitOps (`test_console_navigateurs.py`, tests d'écran de la gouvernance), la présentation à deux boutons (`test_console_ui.py`). Le nouveau test `test_les_scenarios_existants_n_activent_aucun_mode_de_la_version_rapide` (§2.8 B) garde cette frontière pour la suite.

### 5.5 Façon de travailler de l'exécuteur

- **Lire avant d'écrire.** Les numéros de ligne du plan sont ceux de `main` au commit `884fe727` : avant chaque modification, retrouver l'extrait « Avant » dans le fichier. S'il ne s'y trouve pas tel quel, ne rien improviser : arrêt de ce geste et constat.
- **Rien d'autre que la tâche** : ni refonte, ni renommage, ni remise en forme, ni correction d'un défaut voisin, ni dépendance nouvelle. Le noyau de la console n'importe que la bibliothèque standard ; seul `ui/` importe Textual.
- **Valeurs par défaut neutres** : les trois booléens valent `False` et la clé `ouvrir` est absente partout ailleurs ; aucun chemin de code existant ne change tant qu'ils ne sont pas posés.
- **Un sujet, un commit**, dans cet ordre au Lot 1 : (1) renommage de `quick-start` et ses deux lignes de test et de plan ; (2) champs facultatifs du scénario et validation des liens, avec leurs tests ; (3) propagation de `ouvrir` dans `conditions.py` et `fil.py`, avec leurs tests ; (4) scénario rapide, rang dans le menu, `plateforme.py` et tous les tests décalés (`test_console_scenario.py`, `test_console_plateforme.py`, `test_console_moteur.py`, quatre emplacements de `test_console_ui.py`) ; (5) déroulé et `console.py` (ouverture automatique, Pause de fin) avec les tests de déroulé, qui chargent le vrai scénario. Chaque commit laisse les contrôles du §2.8 D verts.
- **Aucune commande sur une plateforme** aux lots 1 et 2 : ni `bin/platform_mca.sh`, ni `bin/acceptance_mca.sh`, ni `kubectl`, ni lancement réel de la console.
---

## 6. Phase 2 — Accélération (×2 à ×3) et parcours visuel à chaque chapitre (retour essai utilisateur, 22/11/2026)

Après fusion de la première version dans `main` (`c1544a1d`) et essai en direct par l'utilisateur, deux défauts d'expérience ont été constatés : durée totale trop longue (16 min 08 s à 23 min 18 s sur `MacStudio1`), et absence d'ouverture de page web pendant les quatre premiers chapitres (« tunnel noir » de 3 min 20 s). L'utilisateur a explicitement demandé et autorisé l'implémentation et l'orchestration de ces évolutions : diviser la durée par 2 à 3 et ouvrir au moins une page web pertinente par chapitre.

### 6.1 Diagnostic mesuré sur `MacStudio1` (Lot 3 précédent)

| Poste | Durée mesurée (run2 / run4) | Cause exacte relevée dans les journaux | Levée prévue |
|---|---|---|---|
| Préparation avant `project add` | ~3 min 20 s (0 page ouverte) | `diagnose --for=quick-start` (~15–20 s, sonde des pairs LAN injoignables) + `reset_mca.sh acceptance` (~1 min 52 s : transaction GitOps, recréation complète de `demo-app`, `depots_a_neuf_si_historique`, `accelerer_off`, `fstrim` des 2 VM) | Supprimer `diagnostiquer` (redondant avec `verifier-navigateur`), utiliser une remise à zéro ciblée `MCA_REMISE_CIBLEE=demo-mcs-ui` (~3–5 s si absent, ~20–25 s si présent) |
| Attente Renovate (`5.2`) | 1 min à 1 min 30 s | `renovate-lancer` était en `quand = "si-retard"` (après 3 min) au lieu d'être déclenché aussitôt après `ajouter-demo-break` | Passer `renovate-lancer` en `quand = "mise-en-place"` (`renovate_lancer` crée le Job et rend la main en ~1 s) |
| 2e réparation IA (`I.2`, Playwright) | 6 min 40 s à 11 min 20 s (40–50 % du total) | Dans `code/mca/workers/mca_worker_common.py:252`, le prompt ne précise pas qu'`mca-ui-test` s'exécute au premier plan et seul : le LLM lance `mca-ui-test &`, `npm start &` et `npx playwright test` (qui tente de télécharger `playwright` hors ligne et boucle en timeouts) | Guidage explicite d'`mca-ui-test` dans `mca_worker_common.py` (ramène `I.2` vers ~1 min à 1 min 30 s, sous réserve de reconstruction de l'image `mca-ui-runner` après accord utilisateur) |
| Chaîne réelle incompressible | ~4 min 15 s à 4 min 40 s | 1re réparation IA (~40 s), pipelines `#2`/`#7`/`#9` + SonarQube + préproduction + Argo CD (~3 min), preuve Chromium `I.3` (~35 s) | Incompressible (vérité du banc) |

**Cible globale** : **~6 min 30 s à 7 min 30 s** avec l'image `mca-ui-runner` reconstruite (~2,2× à 3× plus rapide), et déjà **~2 min 30 s à 3 min 30 s gagnées immédiatement** avant même la reconstruction d'image, avec **zéro tunnel noir** (première page Forgejo ouverte à ~+2 s).

### 6.2 Lot 2.1 — Démarrage rapide ciblé et guidage de la 2e réparation IA

#### A. Prompt de réparation Playwright (`code/mca/workers/mca_worker_common.py`)
- À la ligne 252 (`if ui_replay_required(step, contract):`), remplacer la phrase unique par une consigne explicite et sans ambiguïté :
  - Exécuter **uniquement** `mca-ui-test` au premier plan (sans `&`) depuis la racine du dépôt : cette commande démarre elle-même l'application sur le bon port, exécute Playwright hors ligne puis arrête l'application et rend la main.
  - Interdiction explicite de lancer `npx playwright`, `npm start &`, `node server.js &` ou `mca-ui-test &` en arrière-plan (environnement strictement hors ligne sans accès npm).
  - En cas d'échec, lire la sortie d'`mca-ui-test`, corriger le fichier applicatif dans les chemins autorisés et relancer `mca-ui-test` au premier plan.
- **Test** (`code/tests/test_repair_prompt.py`) : ajouter un test (vu en échec d'abord) vérifiant que lorsque `ui_replay_required` est vrai, le prompt précise l'exécution au premier plan d'`mca-ui-test` et interdit `npx playwright` et le lancement en arrière-plan, sans casser aucun test existant (`test_browser_contract_explains_how_to_replay_in_the_job`, `test_ui_steps_replay_instruction_only_for_interface_repairs`, etc.).
- **Note cluster (`AGENTS.md` §2)** : `mca_worker_common.py` est embarqué dans `Dockerfile.ui-runner` et `Dockerfile.repair-node`. Mettre à jour l'image dans le cluster via `.local/offline-images/` est **interdit sans demande explicite de l'utilisateur**. Le code et les tests sont livrés dans le Lot 2.1 ; l'activation sur le cluster est soumise à arbitrage utilisateur avant ou pendant le Lot 2.3.

#### B. Remise à zéro ciblée au démarrage rapide (sans toucher `COMMANDES_CONFIRMATION_RECETTE` ni `commandes.toml`)
Contraintes vérifiées sur les tests existants : `test_console_execution.py:360` fige `COMMANDES_CONFIRMATION_RECETTE == frozenset({"remise-a-zero-recette", "recette-quitter"})` et interdit explicitement `CONFIRM_RECETTE` sur `recette-projet-retirer` ; `test_console_scenario.py:561` vérifie `_COMMANDES_CONFIRMEES == COMMANDES_CONFIRMATION_RECETTE`. On ne modifie donc **aucun** de ces deux ensembles ni `commandes.toml`.

1. **`code/mca/console/execution.py`** :
   - Ajouter la constante `VARIABLE_REMISE_CIBLEE = "MCA_REMISE_CIBLEE"` et le motif `_NOM_PROJET_CIBLE = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$")`.
   - Dans `environnement_herite(...)` (ligne 143) : retirer aussi `VARIABLE_REMISE_CIBLEE` de l'environnement hérité de l'utilisateur (une variable oubliée dans un terminal ne peut jamais court-circuiter un `reset` manuel).
   - Dans `verifier_env_sup(env_sup, argv=None, session=None)` (lignes 196–211) : autoriser `nom == VARIABLE_REMISE_CIBLEE` **uniquement** si `argv is not None and list(argv) == ["bin/reset_mca.sh", "acceptance"] and isinstance(valeur, str) and bool(_NOM_PROJET_CIBLE.fullmatch(valeur))`. Refuser toute autre commande (`platform`, `acceptance_mca.sh`, etc.) et toute valeur invalide.
2. **`code/mca/console/deroule.py`** (`_lancer`, vers lignes 545–552) :
   - Uniquement quand `self.scenario.continu_par_defaut and commande.id == "remise-a-zero-recette" and self.scenario.projet`, ajouter `env_sup[execution.VARIABLE_REMISE_CIBLEE] = self.scenario.projet` (les 7 autres recettes rapides ont `continu_par_defaut == False` et ne changent pas d'un octet).
3. **`bin/acceptance_mca.sh`** (`remise_a_zero`, lignes 1126–1141) :
   - Quand `MCA_REMISE_CIBLEE` est défini et non vide (hors sous-étape `MCA_GITOPS_RESET_OPERATION`), exécuter un chemin dédié `remise_a_zero_ciblee "$MCA_REMISE_CIBLEE"` :
     - Vérifier `confirmer_recette` (`CONFIRM_RECETTE=1` toujours exigé) et vérifier `recette_known "$N"` (liste fermée des projets de recette ; refus absolu de `demo-app` ou de tout autre nom).
     - `need_cluster_ou_demarrer`, `load_wp_token`, `retenue_lever_tout`, `panne off --all`.
     - Si `recette_traces "$N"` est non vide : `local -x CONFIRM_RECETTE=1 RECETTE_TRIM_DIFFERE=1` puis `projet_retirer "$N"`. Sinon : `ok "$N : absent, rien à retirer"`.
     - `renovate_reprise` et `jalon fin "Remise à zéro ciblée terminée"`.
     - Ne lance ni `gitops_reset`, ni `demo_app_a_neuf`, ni `depots_a_neuf_si_historique`, ni `trim_nodes`, ni `accelerer_off` (`tempo-on` suit aussitôt).
     - Note : `bin/reset_mca.sh` ligne 59 fait `CONFIRM_RECETTE=1 exec "$RECETTE" reset` et transmet déjà `MCA_REMISE_CIBLEE` sans modification. Le bouton « Quitter le test » après Pause (`bin/reset_mca.sh acceptance` sans `MCA_REMISE_CIBLEE`) et `bin/acceptance_mca.sh quit` conservent la remise à zéro **complète** intacte.
4. **Tests du Lot 2.1** (`code/tests/test_console_execution.py`, `code/tests/test_console_deroule.py`, et test shell ou unitaire existant si applicable) :
   - `verifier_env_sup` accepte `MCA_REMISE_CIBLEE=demo-mcs-ui` pour `["bin/reset_mca.sh", "acceptance"]`, la refuse pour `["bin/reset_mca.sh", "platform"]`, tout autre `argv`, ou une valeur invalide (`demo_bad`, `""`, `../x`).
   - `environnement_herite` retire `MCA_REMISE_CIBLEE` héritée de l'utilisateur.
   - `deroule` passe `MCA_REMISE_CIBLEE=demo-mcs-ui` pour `quick-start-mcs-ui-rapide`, et ne la passe **jamais** pour `quick-start` ni `quick-start-mcs-ui`.

### 6.3 Lot 2.2 — Au moins une page web ouverte automatiquement par chapitre, scénario rapide remanié, écrans et documentation

Contrainte vérifiée sur les tests existants : `test_console_conditions.py:424` vérifie l'égalité exacte de `conditions.liens_fixes(r)` sur `{"prs", "pipelines", "sonarqube"}`. On **ne modifie pas** `conditions.py` : `[[chapitre]].liens` gère déjà `{ url = "http://...", libelle = "..." }` avec interpolation `{projet}` et `{ objet = "...", libelle = "..." }`.

#### A. Mécanisme déclaratif d'ouverture de liens en début de chapitre (strictement conditionné à `ouverture_auto`)
1. **`code/mca/console/scenario.py`** (`_erreurs_chapitres`, lignes 726–731) :
   - Autoriser la clé facultative `"ouvrir"` (type `bool`) dans `[[chapitre]].liens` (aussi bien avec `"url"` qu'avec `"objet"`) :
     - Clés permises : `{cle, "libelle"}` ou `{cle, "libelle", "ouvrir"}`.
     - Si `"ouvrir"` est présent et `not isinstance(lien["ouvrir"], bool)` : ajouter une erreur explicite.
2. **`code/mca/console/deroule.py`** :
   - Extraire un helper `_enrichir_liens_ouverture(self, liens)` réutilisé par `_montrer_moteur` et `_chapitre_debut` : si `self.scenario.ouverture_auto` et au moins un lien porte `ouvrir=True`, résout `(nom_plateforme, contexte) = self._plateforme_locale()`, enrichit les seuls liens `ouvrir=True` avec `platform` (et `context`), et signale l'avertissement unique si l'identité manque.
   - Dans `_liens_chapitre(self, c, objets=None, donnees=None)` (lignes 1517–1533) : propager `"ouvrir": True` sur les liens `url` quand `x.get("ouvrir") is True` (pour les liens `objet`, `cond.construire_liens` le fait déjà).
   - Dans `_chapitre_debut(self, c)` (lignes 1442–1460) :
     - Lorsque `self.scenario.ouverture_auto` est `True` : résoudre `_, objets, donnees = self._valeurs_finales()` (qui rend `({}, {}, None)` avant le premier relevé — les liens `url` fonctionnent donc dès le chapitre 1 ! — et résout `pr_securite`, `issue_dette`, etc. pendant le suivi), appeler `liens = self._liens_chapitre(c, objets, donnees)`, puis `liens, fenetres = self._enrichir_liens_ouverture(liens)` ; passer `fenetres=True` dans `_emettre("chapitre_debut", ...)` si `fenetres` est vrai.
     - Lorsque `self.scenario.ouverture_auto` est `False` : comportement strictement inchangé (les 7 autres recettes ne changent en rien).
3. **`code/mca/console/ui/ecrans.py`** (ligne 1399) et **`code/mca/console/console.py`** (ligne 402) :
   - Remplacer `evenement.type == "etape_faite"` par `evenement.type in ("etape_faite", "chapitre_debut")` dans le filtrage `if self.entete.ouverture_auto` / `if sc.ouverture_auto` afin que seuls les liens marqués `ouvrir=True` d'un `chapitre_debut` soient ouverts automatiquement.

#### B. Remaniement de `code/mca/console/scenarios/quick_start_mcs_ui_rapide.toml`
- `[test]` : `duree_min = 7`, mise à jour de `but` et `efface` (remise à zéro ciblée de `demo-mcs-ui` au démarrage, remise à zéro complète conservée sur « Quitter le test » ; au moins une page web ouverte à chaque chapitre dès le lancement).
- Actions :
  - **Supprimer** `diagnostiquer` (gain ~15–20 s, prérequis couverts par `verifier-navigateur`).
  - **Conserver** `demarrer` (`prerequis`, `si_arretee = true`), `remise-a-zero` (`prerequis`, `remise-a-zero-recette`, `confirmation_recette = true` — reçoit automatiquement `MCA_REMISE_CIBLEE=demo-mcs-ui`), `verifier-navigateur` (`prerequis`), `tempo-on` (`prerequis`), `ajouter-demo-break` (`mise-en-place`).
  - **Déplacer** `renovate-lancer` en `quand = "mise-en-place"` (supprimer `etape = "5.2"`), immédiatement après `ajouter-demo-break` (gain ~60–90 s ; `renovate_lancer` ne bloque pas, ~1 s).
  - **Conserver** `preuve-navigateur` (`apres-etape`, `etape = "5.7c"`) et `quitter-le-test` (`fin`, `confirmation_recette = true`).
- Chapitres : regrouper les trois chapitres techniques de prérequis (`remise-a-zero`, `sante-navigateur`, `tempo`) en un seul chapitre rapide `mise-en-route`. Les **12 chapitres actifs** (plus `remise-en-etat` sur clic « Quitter le test ») ouvrent **chacun au moins une page web pertinente** :

| Rang | `id` chapitre | Moment | Actions / Étapes | Page(s) web ouverte(s) (`ouvrir = true` / fenêtre) | Déclencheur |
|---|---|---|---|---|---|
| 1 | `preparer` | `preparation` | — | Forgejo — espace `ci-admin` (`http://forgejo.local/ci-admin`) | `chapitre_debut` (~+2 s) |
| 2 | `mise-en-route` | `mise-en-place` | `demarrer`, `remise-a-zero`, `verifier-navigateur`, `tempo-on` | Argo CD (`http://argocd.local`) + Woodpecker (`http://woodpecker.local`) | `chapitre_debut` |
| 3 | `arrivee` | `mise-en-place` | `ajouter-demo-break`, `renovate-lancer` ; `t0`, `5.1` | `t0` → PR du projet (`prs`) + pipelines du projet (`pipelines`) ; `5.1` → issue de dette (`issue_dette`) | `etape_faite` (`t0`, `5.1`) |
| 4 | `alerte` | `suivi` | `5.2` | PR de sécurité (`pr_securite`) | `etape_faite` (`5.2`) |
| 5 | `casse` | `suivi` | `5.4` | Pipeline Woodpecker rouge `regression` (`pipeline`) | `etape_faite` (`5.4`) |
| 6 | `reparation` | `suivi` | `5.5`, `5.6` | `5.5` → PR de sécurité (IA lancée) ; `5.6` → PR de sécurité (1er correctif) | `etape_faite` (`5.5`, `5.6`) |
| 7 | `defaut-interface` | `suivi` | `I.1` | Pipeline Woodpecker rouge `playwright-fixed` (`pipeline`) | `etape_faite` (`I.1`) |
| 8 | `reparation-interface` | `suivi` | `I.2` | `chapitre_debut` → PR de sécurité ; `I.2` → PR de sécurité (2e correctif) | `chapitre_debut` + `etape_faite` (`I.2`) |
| 9 | `revalidation` | `suivi` | `5.7a` | SonarQube (`sonarqube`) + pipelines Woodpecker (`pipelines`) | `etape_faite` (`5.7a`) |
| 10 | `production` | `suivi` | `5.7`, `5.7c` | `chapitre_debut` → Argo CD `prod-demo-mcs-ui` (`http://argocd.local/applications/argocd/prod-{projet}`) ; `5.7` → PR fusionnée ; `5.7c` → issue de dette (0 faille) | `chapitre_debut` + `etape_faite` (`5.7`, `5.7c`) |
| 11 | `preuve-navigateur` | `suivi` | action `preuve-navigateur`, `I.3` | Fenêtre Chromium en direct (`mcs_ui_proof.py`, profil `-ui`) + rapport Forgejo (`ISSUE MCS-UI`) | pendant `preuve-navigateur` + `rapport` |
| 12 | `rapports` | `rapports` | — | Dépôt final `{projet}` dans Forgejo (`http://forgejo.local/ci-admin/{projet}`) | `chapitre_debut` |

*(Aucun conflit de profil navigateur au chapitre 11 : la console utilise `.local/navigateurs/<plateforme>/` et `mcs_ui_proof.py` utilise `.local/navigateurs/<plateforme>-ui/`.)*

#### C. Tests et documentation du Lot 2.2
- **`code/tests/test_console_scenario.py`** :
  - Mettre à jour `test_vrai_quick_start_mcs_ui_rapide` (nouvelles étapes `t0` et `5.5` marquées `ouvrir=True`, présence de `renovate-lancer` en `mise-en-place`, absence de `diagnostiquer`, présence d'au moins un lien `ouvrir=True` ou de la preuve navigateur dans chacun des 12 chapitres actifs).
  - Ajouter un test validant `[[chapitre]].liens` avec `ouvrir` booléen accepté et non-booléen refusé.
- **`code/tests/test_console_deroule.py`** :
  - Mettre à jour `test_quick_start_mcs_ui_rapide_mains_libres_onglets_auto_et_pause_fin` : vérifier l'émission de `chapitre_debut` avec `fenetres=True` et liens `ouvrir=True` enrichis `(platform, context)` dès `preparer` et `mise-en-route` (avant tout relevé), puis sur `reparation-interface`, `production`, `rapports`, ainsi que les étapes `t0`, `5.1`, `5.2`, `5.4`, `5.5`, `5.6`, `I.1`, `I.2`, `5.7a`, `5.7`, `5.7c` et le `rapport` `I.3`. Vérifier qu'`MCA_REMISE_CIBLEE=demo-mcs-ui` est bien transmise à `remise-a-zero-recette` et jamais aux autres scénarios.
- **`code/tests/test_console_ui.py`** :
  - Ajouter un test vérifiant que `TestScreen.ecrire_evenement` sur un évènement `chapitre_debut` (`fenetres=True`) avec `ouverture_auto=True` n'ouvre que les liens `ouvrir=True` via `app.navigateurs_gitops.ouvrir`, et n'ouvre rien si `ouverture_auto=False`.
- **Documentation** (au même commit, `.claude/rules/docs-read-by-code.md` respecté : **ne toucher ni l'index ni aucun titre/ancre** d'`all-commands.md` ni d'`user-acceptance-plan.md`) :
  - `docs/manuals/commands/all-commands.md`, `docs/testing/acceptance/user-acceptance-plan.md`, `docs/manuals/commands/cheatsheet.md` : actualiser la durée attendue et mentionner la remise à zéro ciblée au démarrage et l'ouverture d'au moins une page web par chapitre dès le lancement.
- **Validation finale du Lot 2.2** : unique `bin/check_all.sh` (`EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, provenance `MCA_VENV_CONSOLE`, aucun nouveau `skipped`).

### 6.4 Fichiers permis et gelés en Phase 2 (liste fermée)

- **Lot 2.1** : `code/mca/workers/mca_worker_common.py`, `code/tests/test_repair_prompt.py`, `code/mca/console/execution.py`, `code/mca/console/deroule.py`, `bin/acceptance_mca.sh`, `code/tests/test_console_execution.py`, `code/tests/test_console_deroule.py`.
- **Lot 2.2** : `code/mca/console/scenario.py`, `code/mca/console/deroule.py`, `code/mca/console/ui/ecrans.py`, `code/mca/console/console.py`, `code/mca/console/scenarios/quick_start_mcs_ui_rapide.toml`, `code/tests/test_console_scenario.py`, `code/tests/test_console_deroule.py`, `code/tests/test_console_ui.py`, `docs/manuals/commands/all-commands.md`, `docs/testing/acceptance/user-acceptance-plan.md`, `docs/manuals/commands/cheatsheet.md`.
- **Fichiers gelés en Phase 2** : `code/mca/console/conditions.py`, `navigateurs.py`, `moteur.py`, `releve.py`, `catalogue.py`, `chapitres.py`, `lancement.py`, `commandes.toml`, `ui/app.py` ; tous les autres scénarios de `code/mca/console/scenarios/` ; `bin/reset_mca.sh`, `bin/pace_mca.sh`, `bin/platform_mca.sh` ; `config/`, `legacy/`, `.claude/`.

### 6.5 Lot 2.3 — Preuve réelle sur `MacStudio1` et point d'arbitrage sur l'image `mca-ui-runner`

1. **Arbitrage préalable sur l'image `mca-ui-runner`** : le gain principal sur la 2e réparation IA (`I.2` : 6 min 40 s → ~1 min 30 s) vient de `mca_worker_common.py`, embarqué dans `mca-ui-runner`. Comme reconstruire `.local/offline-images/` est interdit sans accord explicite (`AGENTS.md` §2), le superviseur demande explicitement à l'utilisateur s'il autorise la reconstruction + chargement sur le cluster de l'image `mca-ui-runner` (via `controller-short-cycle` / script de build local) **ou** s'il préfère mesurer d'abord sans reconstruire l'image.
2. **Preuve réelle détachée** (lancer via `nohup` dans `.local/state/mca392-phase2/` + timer `schedule` pour ne jamais heurter le plafond outil de 600 s) :
   - Noter l'état initial (et préserver / nettoyer proprement selon l'état trouvé sur `MacStudio1`).
   - Jouer 2 passages enchaînés de `bin/console_mca.sh recette quick-start-mcs-ui-rapide --fil --repondre-oui` (le 2e directement après Pause, sans nettoyage préalable) et un troisième en mode `--json` ou relever `deroule.log` pour attester la durée de chaque chapitre et l'émission des évènements `fenetres=True` dès le chapitre 1.
   - Jouer `CONFIRM_RECETTE=1 bin/reset_mca.sh acceptance` après la seconde Pause et vérifier le retour exact à l'état initial (4 projets, 8 apps Argo CD, gouvernance « À JOUR », `config/projects.yaml` propre).
3. **Proposer la fusion dans `main` sans la lancer.**

### 6.6 Lot 2.2bis (option 8.1 retenue, 2026-11-22) — Préchargement non bloquant du modèle oMLX en tâche de fond

- **Objectif** : dès le contrôle de départ `verifier-navigateur` (`bin/acceptance_mca.sh mcs-ui-proof --check`, exécuté au chapitre 2 `mise-en-route` pendant la préparation de `demo-mcs-ui`), réveiller en tâche de fond le modèle IA local configuré (`OMLX_UI_MODEL` et, s'il diffère, `OMLX_CODE_MODEL`) afin qu'il soit déjà chargé en mémoire vive au moment de la 1re réparation IA, sans jamais ralentir ni faire échouer `--check`.
- **Fichiers permis (liste fermée)** :
  - `code/mca/acceptance/mcs_ui_proof.py` :
    - Ajouter une option interne `--warmup-omlx` qui lit la clé depuis `--key-file` (jamais passée en argument de ligne de commande), envoie un appel minimal `POST <omlx_url>/chat/completions` (`model`, `messages=[{"role": "user", "content": "ok"}]`, `max_tokens=1`, timeout borné 60 s) pour chaque modèle unique demandé (`--model` et éventuellement `OMLX_CODE_MODEL`), ignore silencieusement toute erreur réseau/HTTP et retourne `0`.
    - Ajouter un helper `lancer_prechauffage_omlx(args)` appelé à la fin de `preflight(args)` (une fois tous les contrôles passés) : lance `subprocess.Popen([sys.executable, __file__, "--warmup-omlx", "--omlx-url", args.omlx_url, "--key-file", args.key_file, "--model", args.model], stdin=DEVNULL, stdout=DEVNULL, stderr=DEVNULL, start_new_session=True)` ; toute `OSError` est ignorée silencieusement afin de ne jamais bloquer ni casser `--check`.
  - `code/tests/test_mcs_ui_proof.py` :
    - Ajouter des tests unitaires prouvant que : (1) `preflight` lance le sous-processus détaché `--warmup-omlx` sans jamais exposer le secret dans `argv` et reste vert si `Popen` lève `OSError` ; (2) `--warmup-omlx` envoie bien `POST .../chat/completions` avec `max_tokens=1` et la clé lue depuis `key_file`, déduplique `OMLX_CODE_MODEL == args.model`, et rend `0` sans erreur si oMLX est injoignable.
  - Documentation (au même commit, aucun titre `#` touché) : mentionner le préchargement silencieux du modèle oMLX dans la ligne `quick-start-mcs-ui-rapide` de `docs/manuals/commands/all-commands.md` et dans `docs/testing/acceptance/user-acceptance-plan.md`.
- **Impact images** : **aucun** (`mcs_ui_proof.py` s'exécute sur le Mac, pas dans une image Docker).
- **Validation** : tests ciblés `test_mcs_ui_proof`, puis unique `bin/check_all.sh` vert (`EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, provenance `MCA_VENV_CONSOLE`, aucun nouveau `skipped`).

