## 2026-10-30 14:50 — Claude (Opus 5.5, reprise)
Constat mineur du point d'étape (MCA-241, `report.md` §4), maintenu après contradiction ; non rejoué sur le cluster réel. Le rapport annonce 52 constats mineurs ; 51 s'y distinguent, le détail des verdicts n'étant pas dans le dépôt.

## 2026-11-07 11:02 — Claude (Opus 5.5)
Clôture décidée par l'utilisateur le 07/11/2026, en réponse au bilan du projet (fichier local `.local/BILAN.md`, non versionné), citée mot pour mot : « "16 tickets ne décrivent plus le réel. 11 sont déjà corrigés et 5 visent des archives figées. Ils pourraient être fermés sans travail (§5.2)." ok fait le ». Vérification en lecture seule sur FastBookPro, `main` au commit `8f90363` (code, historique git et, quand c'est dit, plateforme `mca-cluster`) ; documentation seule : aucun test de code.

Sans objet : la phrase visée est dans `legacy/MANUEL_ADMINISTRATEUR.md` (ligne 768), une archive figée. Dans les documents vivants, les options de `bin/check_all.sh` sont décrites (`docs/testing/strategy.md` : `--cible` et `--sequentiel`) et aucun ne dit que la commande n'a pas d'option (recherche du 07/11/2026). Il n'y a rien à corriger hors de l'archive, et une archive de `legacy/` ne se met plus à jour (`AGENTS.md`). L'issue passe dans `past/` par un commit de déplacement seul, puis reçoit l'étiquette `wontfix` : une étiquette de clôture n'est permise que dans `past/`.
