## 2026-11-01 08:06 — Claude (Opus 5.5)
Issue créée pour prendre note (convention d'`AGENTS.md` §1, règle n° 3), sans aucune implémentation ; écart constaté en écrivant `docs/architecture/controller.md` (§2.13, MCA-214), revérifié ce jour dans le code. Documentation seule : aucun contrôle.

## 2026-11-01 08:20 — utilisateur
« on est pas encore en production. Mais ça dans le futur, il faudra faire un audit de sécurité lorsqu'on passera en production, et l'agent qui fera ça pourra regarder ce ticket dans futur. »

## 2026-11-01 08:20 — Claude (Opus 5.5)
Décision de l'utilisateur ci-dessus : l'issue reste dans `future/`, sans correction pour l'instant ; elle sera examinée par l'audit de sécurité qui précédera le passage en production (MCA-334, créé pour en prendre note).

## 2026-11-07 11:28 — Claude (Opus 5.5)
Regroupée dans MCA-334 (« Audit de sécurité de la plateforme avant son passage en production ») sur la décision de l'utilisateur du 07/11/2026, réponse à la question 2 du bilan du projet, citée mot pour mot : « 2.1 oui ». MCA-334 reprend ce travail sous la case « MCA-333 : le jeton des pipelines n'ouvre pas l'administration du contrôleur » ; le détail reste ici. L'issue passe dans `past/` par un commit de déplacement seul, puis reçoit l'étiquette `duplicate` et la ligne « Doublon de : MCA-334. ». Documentation seule : contrôle des règles, aucun test de code.
