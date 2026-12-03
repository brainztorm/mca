# Fichiers `.md` lus par la console : les traiter comme du code, comme de la documentation, ou les séparer ?

Document de la question MCA-223 : la fiche d'arbitrage d'origine, recopiée telle quelle depuis `legacy/PLAN_AND_REVIEW.md` §5 (ses renvois et ses identifiants datent de son écriture).

## Fiche d'origine — Trois fichiers `.md` sont lus par la console : les traiter comme du code, comme de la documentation, ou les séparer ? — **reporté** (29/10/2026 : *« garde ça pour plus tard, c'est pas grave pour l'instant »* ; règle A en vigueur d'ici là)

**Situation actuelle.** Règle du 28/10/2026 (`AGENTS.md` §3) : une modification de documentation ou de suivi ne déclenche **aucun** contrôle. Vérification faite dans le code : trois fichiers `.md` ne sont pas de la simple documentation, la console les lit elle-même ; ils sont donc pour l'instant traités comme du code (contrôle complet, ≈ 7 min, avant le commit) :
- **`ALL_COMMANDS.md`** (page de manuel de toutes nos commandes) : la console y lit, pour chaque commande, sa pastille de risque (🟢 🟠 🔴), son rôle et le paragraphe d'explication qu'elle affiche (`mca/console/manuel.py`) ; le catalogue des commandes de la console (`commandes.toml`) est vérifié contre lui.
- **`USER_ACCEPTANCE_TEST_PLAN.md`** (plan de recette) : la console y lit la liste des tests affichés sur sa page « Recette » (les titres des scénarios), et les étapes du Quick Start renvoient à ses numéros d'étape ; un titre ou un numéro renommé peut faire disparaître un test de la page ou empêcher le Quick Start de se charger (`mca/console/scenario.py`).
- **`mca/console/API_TEXTUAL.md`** : fichier **généré** par un outil (« ne pas le modifier à la main ») ; liste des noms de la bibliothèque d'écran (Textual) que la console a le droit d'employer, vérifiée par les tests d'écran (`test_console_ui.py`).

**Question.** Comment traiter ces trois fichiers ? C'est à l'utilisateur de décider : cela touche la façon de travailler (contrôles, temps) et la robustesse de la console.

**Options.**
- **A — Les garder tels quels, traités comme du code (règle actuelle).** Toute modification de l'un d'eux passe par le contrôle complet avant commit (≈ 7 min). *Pour l'utilisateur* : rien ne change à l'usage ; une simple correction de texte dans le manuel des commandes ou le plan de recette coûte quelques minutes de contrôle. *Risque* : aucun. *Coût* : nul.
- **B — Les traiter comme de la documentation : aucun contrôle.** *Pour l'utilisateur* : plus rapide. *Risque* : un titre ou une ancre renommés casse la console sans que personne ne le voie (aide d'une commande vide, test absent de la page « Recette », Quick Start qui ne se charge plus) jusqu'au prochain contrôle complet lancé pour du code, ou jusqu'à ce que l'utilisateur s'en aperçoive à l'écran. *Coût* : nul.
- **C — Séparer les données de la documentation.** Ce que la console lit passe dans des fichiers de données à elle (par exemple pastilles, rôles et explications dans le catalogue `commandes.toml` ou un fichier voisin ; liste des tests de recette dans un fichier de scénarios ; `API_TEXTUAL` sous forme de données) ; les `.md` redeviennent de la pure documentation, sans contrôle. *Pour l'utilisateur* : la règle devient simple (un `.md` n'est jamais contrôlé) ; mais une même information peut exister à deux endroits (le manuel et les données de la console), à garder d'accord : un test de cohérence serait nécessaire, ou le manuel serait généré à partir des données. *Coût* : environ 1 à 2 jours de code et de tests (réalisation sur accord). *Réversibilité* : bonne.
- **D — Comme A, mais avec un contrôle plus court** : pour ces trois fichiers, ne jouer que les tests de la console qui les lisent. *Gain faible* : ce sont justement les tests d'écran de la console, qui forment l'essentiel des ≈ 7 min.

**Si l'utilisateur ne décide pas.** A reste en vigueur : contrôle complet avant tout commit qui touche l'un de ces trois fichiers.

**Recommandation : A pour l'instant.** Ces trois fichiers changent rarement, et le contrôle protège la console d'une panne silencieuse. C vaut la peine seulement si on veut une règle « un `.md` n'est jamais contrôlé » sans exception. Une recommandation n'est pas une décision.

**Tâches bloquées** : aucune. **Tâches qui peuvent avancer** : toutes.

**Complément du 29/10/2026 (T84)** : un quatrième fichier `.md` est désormais lu par un test : `CONTROLEUR_MCA.md` (le catalogue des routes et le diagramme des états sont comparés au code par `test_controleur_doc.py`, critère d'acceptation de T84 réalisé sur l'accord de l'utilisateur). Il suit la règle A en vigueur : contrôle complet avant tout commit qui le touche ; les options B, C et D s'y appliqueraient de la même façon.

*Détails techniques pour l'agent* : `mca/console/manuel.py` (`lire`, lignes d'index et paragraphes par ancre), `mca/console/catalogue.py` et `commandes.toml` ; `mca/console/scenario.py` (`CHEMIN_PLAN`, `titres_du_plan`, `valider` : ancres et lignes d'étape du plan) ; `mca/console/outils/generer_api_textual.py`, `test_console_ui.py` (noms importés absents d'`API_TEXTUAL.md`) ; règle : `AGENTS.md` §3 « Documentation seule ».
