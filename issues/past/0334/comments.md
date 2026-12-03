## 2026-11-01 08:20 — utilisateur
« on est pas encore en production. Mais ça dans le futur, il faudra faire un audit de sécurité lorsqu'on passera en production, et l'agent qui fera ça pourra regarder ce ticket dans futur. »

## 2026-11-01 08:20 — Claude (Opus 5.5)
Issue créée pour prendre note de cette décision (convention d'`AGENTS.md` §1, règle n° 3) ; aucun audit n'est lancé. Liste des issues `security` de `future/` relevée sur `origin/main` le 01/11/2026, plus MCA-333 (encore sur sa branche `mca-333-jeton-admin-separe`). Documentation seule : aucun contrôle.

## 2026-11-07 11:28 — utilisateur
Réponse à la question 2 du bilan du projet du 07/11/2026 (fichier local `.local/BILAN.md` : regrouper les tickets qui vont ensemble ; option 2.1, un ticket par chantier, de 104 à 36 tickets), citée mot pour mot : « 2.1 oui ».

## 2026-11-07 11:28 — Claude (Opus 5.5)
Regroupement appliqué à cette issue, sur `main` (règle du 07/11/2026, MCA-341). Elle reprend MCA-54, MCA-55, MCA-107, MCA-246, MCA-247, MCA-248, MCA-251, MCA-252, MCA-265, MCA-266, MCA-267, MCA-268, MCA-269, MCA-271, MCA-272, MCA-275, MCA-276, MCA-327 et MCA-333, fermées comme doublons d'elle par trois commits (fil, déplacement seul, étiquette) ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Documentation seule : contrôle des règles, aucun test de code.

## 2026-11-09 12:44 — utilisateur
Réponse à la question 2 du bilan du 09/11/2026 (« que faire de la fiche de suivi de l'audit de sécurité avant production ? » ; options 2.1 abandonner, 2.2 garder en `future/`), citée mot pour mot : « 2.1 »

## 2026-11-09 12:44 — Claude (Sonnet 5.5)
Décision : abandon (option 2.1), contraire à la recommandation de l'agent (2.2), qui est consignée ici sans l'appliquer. Raison : la plateforme est une preuve de concept, sans passage en production prévu (règle n° 4 d'`AGENTS.md`, MCA-347). Conséquence à connaître : la liste regroupée des 19 points de sécurité n'est plus tenue à jour dans une issue ouverte ; le détail de chacun reste dans le fil des issues fermées comme doublons de celle-ci (MCA-54, MCA-55, MCA-107, MCA-246, MCA-247, MCA-248, MCA-251, MCA-252, MCA-265, MCA-266, MCA-267, MCA-268, MCA-269, MCA-271, MCA-272, MCA-275, MCA-276, MCA-327 et MCA-333). Étiquette `wontfix` posée après le déplacement. Si un passage en production est décidé, l'utilisateur sera sollicité pour une nouvelle issue qui citera celle-ci. Documentation seule : aucun contrôle de code.
