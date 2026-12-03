## 2026-10-31 13:40 — utilisateur
Réponse à la question 33 d'MCA-313 (sauvegarder Forgejo avant de désinstaller) : « 33. Bonne question. Pour l'instant non, mais ça devrait être une fonctionnalité pour plus tard. fait une isssue dans main a ce sujet : sauvegarde et réinstallation de la base de données Forgejo. »

## 2026-10-31 13:40 — Claude (Opus 5.5, prise de note)
Issue créée dans `future/` sur `main`, comme demandé. Constats en lecture seule : en-têtes de `bin/dump.sh` (sauvegarde complète par `forgejo dump`, défaut `.local/backups/forgejo-dump.zip`) et de `bin/restore.sh` (remplacement complet, « Prévu pour restaurer une sauvegarde de LA MÊME installation ») ; MCA-174 (restauration par remplacement complet), MCA-307 (sauvegarde vérifiée complète), MCA-10 (campagne d'exploitation, sauvegarde et restauration sur une même installation). Documentation seule : aucun contrôle complet.

## 2026-11-07 11:29 — Claude (Opus 5.5)
Regroupée dans MCA-337 (« Effacer et reprendre : tout effacer en une commande, garder les données de Forgejo, un seul dossier par cluster de test ») sur la décision de l'utilisateur du 07/11/2026, réponse à la question 2 du bilan du projet, citée mot pour mot : « 2.1 oui ». MCA-337 reprend ce travail sous la case « MCA-314 : sauvegarder Forgejo avant une désinstallation et le remettre dans la nouvelle installation » ; le détail reste ici. L'issue passe dans `past/` par un commit de déplacement seul, puis reçoit l'étiquette `duplicate` et la ligne « Doublon de : MCA-337. ». Documentation seule : contrôle des règles, aucun test de code.
