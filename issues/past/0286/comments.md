## 2026-10-30 14:50 — Claude (Opus 5.5, reprise)
Constat mineur du point d'étape (MCA-241, `report.md` §4), maintenu après contradiction ; non rejoué sur le cluster réel. Le rapport annonce 52 constats mineurs ; 51 s'y distinguent, le détail des verdicts n'étant pas dans le dépôt.

## 2026-11-07 11:02 — Claude (Opus 5.5)
Clôture décidée par l'utilisateur le 07/11/2026, en réponse au bilan du projet (fichier local `.local/BILAN.md`, non versionné), citée mot pour mot : « "16 tickets ne décrivent plus le réel. 11 sont déjà corrigés et 5 visent des archives figées. Ils pourraient être fermés sans travail (§5.2)." ok fait le ». Vérification en lecture seule sur FastBookPro, `main` au commit `8f90363` (code, historique git et, quand c'est dit, plateforme `mca-cluster`) ; documentation seule : aucun test de code.

Le constat n'est plus vrai : le préflight de l'IA locale (`code/mca/workers/llm_preflight.py`) a ses tests, `code/tests/test_llm_preflight.py`, 6 tests avec un serveur HTTP local, créés par MCA-313, commit `c806e7c` (« clé oMLX sans saut de ligne »). Le fil d'MCA-313 note sur l'ancien code 4 échecs sur 6.

Case 1 : ces tests sont la correction que demandait l'issue. Case 2 : contrôle complet vert sur le code actuel, noté dans le fil d'MCA-367 (FastBookPro : 1 445 tests dont un sauté, 311 tests d'écran, « TOUS LES CONTRÔLES SONT VERTS ») ; `bin`, `code`, `config` et `docs` sont identiques entre ce contrôle (`d62682b`) et `8f90363` (`git diff --stat` vide). Cases cochées sur ces preuves ; l'issue passe dans `past/` par un commit de déplacement seul.
