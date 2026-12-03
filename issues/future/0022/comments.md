## 2026-10-30 14:50 — Claude (Opus 5.5, reprise)
Ligne de l'ancien suivi, telle qu'au moment de la reprise : Tests neutralisés dans un diff : diff rejeté ; ❔ ; Pas de reproduction réelle (il faudrait que l'agent produise lui-même un diff neutralisant un test). Contrôle prouvé au niveau du contrôleur par 3 tests d'intégration (`it.skip`, `process.exit(0)`, `npm test ;  ; true` dans un fichier autorisé) : /api/worker/patch répond 422 « neutralisation suspecte », escalade, aucun commit publié

## 2026-11-07 11:28 — utilisateur
Réponse à la question 2 du bilan du projet du 07/11/2026 (fichier local `.local/BILAN.md` : regrouper les tickets qui vont ensemble ; option 2.1, un ticket par chantier, de 104 à 36 tickets), citée mot pour mot : « 2.1 oui ».

## 2026-11-07 11:28 — Claude (Opus 5.5)
Regroupement appliqué à cette issue, sur `main` (règle du 07/11/2026, MCA-341). Elle reprend MCA-144 et MCA-145, fermées comme doublons d'elle par trois commits (fil, déplacement seul, étiquette) ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Titre élargi au chantier : « Preuves réelles restantes : tests neutralisés, mise à jour aux tests cassés, correctif de plus de 24 h ». Documentation seule : contrôle des règles, aucun test de code.
