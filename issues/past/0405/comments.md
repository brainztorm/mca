## 2026-11-25 23:04 — utilisateur et Claude (Sonnet 5.5), création

Demande de l'utilisateur, mot pour mot : « est-ce qu'il y aun ticket pour ça ? sinon tu en fais un dans présent », après le constat signalé au fil d'MCA-123.

Recherche d'un ticket ouvert : aucun. MCA-266 est fermée comme doublon d'MCA-334, et MCA-334 abandonnée (`wontfix`) le 09/11/2026. L'issue naît dans `future/` et passe dans `present/` par un commit de déplacement seul, sur cette demande. Rien n'est corrigé ni implémenté. Tests non lancés (suivi seul).

## 2026-11-25 23:44 — Claude (Opus 5.5, supervision), refermée comme doublon d'MCA-123

Décision de l'utilisateur, mot pour mot (fil d'MCA-123, entrée de 23:30, réponse 10) : « 10. ok fusionne met tout dans ce ticket et supprime l'autre alors ». Le sujet est réuni dans MCA-123, qui reprend les cinq cases d'« Attendu » de cette issue. Une issue ne se supprime jamais (`PROJECT_RULES.md` §4.1, précédent MCA-404) : elle est refermée comme doublon, étiquette `duplicate` et ligne « Doublon de : MCA-123. », après un déplacement seul dans `past/`. Rien n'a été corrigé ici ; la correction et ses preuves sont dans MCA-123. Documentation seule : contrôle des règles, aucun test de code.
