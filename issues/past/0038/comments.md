## 2026-10-14 20:46 — Claude (Sonnet 5.5, exécution)
Tâche : MCA-38. §2.1 réécrit et daté (synthèse, verdict, évolution des constats C-03 à C-17, défauts trouvés pendant l'exécution, limite d'environnement) ; tests recomptés (264) dans `legacy/readme_mca.md`, `docs/manuals/administrator/`, `AGENTS.md` ; MCA-39, `results.md` (SF1, SF3, SF5, SF7, SD, MCA-56, MCA-102, MCA-104) et §8.4

Vérifications : `./check_all.sh` → TOUS LES CONTRÔLES SONT VERTS (264 tests)

Résultat : Clôture finale après MCA-10 (cycle d'exploitation à froid, avec l'utilisateur)

## 2026-10-30 14:50 — Claude (Opus 5.5, reprise)
Fiche d'origine, telle qu'au moment de la reprise :

**MCA-38 — Clôture : état final du projet — `PARTIELLEMENT TERMINÉE` (§2.1 réécrit et daté le 14/10 en fin de MCA-88 ; clôture finale après MCA-10, avec les écarts que l'utilisateur observera en suivant le Quick Start)**
- **Objectif observable** : un lecteur sait, sans ouvrir le journal, ce qui est **installé / configuré / testé en réel / couvert par tests seulement / non fait**, à une date donnée.
- **Périmètre** : §2 de ce document (synthèse et constats : réécrire l'état, dater), `legacy/readme_mca.md` (en-tête « État d'avancement », §8.3, tableau MCA-9 de MCA-9), `docs/manuals/administrator/readiness-checklist.md` (checklist « Système prêt à l'emploi »). **Exclu** : code.
- **Actions** : recompter les tests (`./check_all.sh`, ligne `Ran N tests`) ; relever `--verify` (si MCA-91) ; relire chaque constat C-xx et le passer à « corrigé le … (Txx) » ou le laisser ouvert ; lister ce qui reste non prouvé (MCA-22, MCA-62 si jamais revu, SF non reproductibles) ; mettre à jour le tableau récapitulatif du §5 (décisions prises) ; compte rendu final au format du §0.6.
- **Validation** : `./check_all.sh` vert ; aucun lien mort (`grep -n '](' …` et existence des cibles) ; relecture croisée §2 ↔ MCA-39, `results.md` (mêmes verdicts).
- **Critères d'acceptation** : §2 daté et cohérent avec le journal ; readme et manuel cohérents avec §2 ; aucune affirmation « prouvé » sans ligne de journal correspondante.

## 2026-11-07 11:29 — Claude (Opus 5.5)
Regroupée dans MCA-10 (« Recette jouée par l'utilisateur : exploitation, raison d'être et console, puis clôture du projet ») sur la décision de l'utilisateur du 07/11/2026, réponse à la question 2 du bilan du projet, citée mot pour mot : « 2.1 oui ». MCA-10 reprend ce travail sous la case « MCA-38 : clôture, état final du projet, après cette recette » ; le détail reste ici. L'issue passe dans `past/` par un commit de déplacement seul, puis reçoit l'étiquette `duplicate` et la ligne « Doublon de : MCA-10. ». Documentation seule : contrôle des règles, aucun test de code.
