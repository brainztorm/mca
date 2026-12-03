## 2026-10-29 22:30 — Claude (Opus 5.5)
**MCA-230 réalisée → `TERMINÉE`** (accord de l'utilisateur pour la « partie 1 ») : ménage de la documentation après l'audit du 28/10, constat par constat (détail dans la fiche MCA-230) ; nouvelles fiches **MCA-237** (options en français restées dans trois scripts) et **MCA-238** (directive `shellcheck` affichée par `./platform_mca.sh --help`), trouvées en vérifiant ; controleur-3 tranché par R1 (documenté, pas une question) ; etudes-6 laissé à voir avec l'utilisateur

Fichiers : `AGENTS.md`, `legacy/PLAN_AND_REVIEW.md`, `legacy/ARCHITECTURE_ET_DECISIONS.md`, `docs/manuals/commands/all-commands.md`, `docs/testing/acceptance/user-acceptance-plan.md` (INST-8, SEC-12, registre, annexe B, CI-8, SEC-6), `docs/testing/acceptance/agent-acceptance-plan.md`, `docs/architecture/controller.md` (§1.6, §2.8, §2.9), `docs/manuals/administrator/`, `docs/manuals/developer/`, `docs/manuals/commands/cheatsheet.md`, `legacy/readme_mca.md`, `README.md`, MCA-239, `agent-choices.md`, MCA-160, `research.md`, MCA-180, `design.md`, MCA-183, `plan.md`, MCA-202, `design.md`, MCA-204, `design.md`, MCA-204, `plan.md`, MCA-229, `design.md`, `legacy/README.md`, `legacy/ARBITRAGES_2026-10-22.md` (nouveau : fiche MCA-162), 12 études déplacées dans `legacy/` ; `test_console_scenario.py`, `test_console_ui.py` (page « Recette » : 38 entrées)

Vérifications : 1er `./check_all.sh` → EXIT=1 : 2 tests de la console attendaient 36 entrées (conséquence des 2 nouveaux scénarios), attendu mis à jour ; `./check_all.sh` → EXIT=0, TOUS LES CONTRÔLES SONT VERTS (`Ran 1100 tests` OK ; tests d'écran `Ran 267 tests` OK) ; grep des anciens noms de commandes hors `legacy/` et hors études annotées : plus aucun dans les documents de référence

Résultat : Partie 1 terminée.

## 2026-10-30 14:50 — Claude (Opus 5.5, reprise)
Fiche d'origine, telle qu'au moment de la reprise :

**MCA-238 — L'aide de `./platform_mca.sh --help` affiche une directive interne `shellcheck disable=SC2016 …` — `PRÊTE` (constat du 29/10/2026 pendant MCA-230 ; cosmétique ; **réalisation sur accord explicite**)**
- **Constat [Vérifié]** : `./platform_mca.sh --help | grep -n shellcheck` → ligne 20 : « shellcheck disable=SC2016  # filtres jq : les $x sont des variables jq (--arg), jamais des expansions du shell » : l'aide est imprimée depuis les commentaires d'en-tête du script, et la directive (`platform_mca.sh:21`) est dans ce bloc.
- **À faire** : sortir la directive du bloc d'aide (ou arrêter l'impression avant elle) ; test dans `test_plateforme.sh` : l'aide ne contient pas « shellcheck ».
- **Estimation** : 15 min.

Attend l'accord de l'utilisateur pour passer dans `present/` (règle n° 1 d'`AGENTS.md`).

## 2026-11-07 11:28 — Claude (Opus 5.5)
Regroupée dans MCA-256 (« Finitions des scripts : recette, états, restauration et Day-0 ») sur la décision de l'utilisateur du 07/11/2026, réponse à la question 2 du bilan du projet, citée mot pour mot : « 2.1 oui ». MCA-256 reprend ce travail sous la case « MCA-238 : l'aide de platform_mca.sh n'affiche plus de note interne » ; le détail reste ici. L'issue passe dans `past/` par un commit de déplacement seul, puis reçoit l'étiquette `duplicate` et la ligne « Doublon de : MCA-256. ». L'étiquette `question` est retirée : la décision est prise. Documentation seule : contrôle des règles, aucun test de code.
