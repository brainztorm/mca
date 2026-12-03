## 2026-11-25 12:40 — Claude (Opus 5.5)

Création sur la demande explicite de l'utilisateur, réponse à la question 25 d'MCA-389, citée mot pour mot : « 25 : 2, gardé le code et le lié ,via une branche, idniqué dans une nouvelle issue dans futur "Terminer la ré-écriture des tests/recettes/UAT en GO" »

Le titre est celui de l'utilisateur. Création de la branche `mca-404-tests-go`, demandée par l'utilisateur (« via une branche »). Elle est faite à `347fe8339f61303e82443ca74c8cee9b414ad909`, tête de `mca-389-tube-migration` le 2026-11-25, par `git push origin 347fe833:refs/heads/mca-404-tests-go`, sans aucun commit nouveau. La branche d'MCA-389 garde le même code, hors réception (option 25.2).

Rien n'est implémenté : l'issue reste dans `future/` (`AGENTS.md`, règles n° 1 et 3).

Relevé fait pour la décrire, en lecture seule à `347fe833` : `git ls-tree` et `wc -l`. On compte 23 fichiers Go pour le kit de recette et les six fichiers de scénario de la console, tests compris.

## 2026-11-25 14:00 — Claude (Opus 5.5, arbitrages)

Périmètre aligné sur la relecture du code faite dans MCA-389 (`tests-perimeter.md`, « Corrections du 2026-11-25 ») : seize contrats sortis au lieu de treize (C-078, C-094, C-096 et C-116 s'ajoutent, C-071 devient mixte), et la liste des contrats mixtes est complétée. La remise à zéro des tests dépend de la question 27 d'MCA-389. Documentation seule, rien n'est implémenté.

## 2026-11-25 14:35 — Claude (Opus 5.5, arbitrages)

Décision 27.1 d'MCA-389, mot pour mot : « 27. 1 ». MCA-389 porte la remise à zéro des tests pour l'arrêt seulement ; ses commandes et ses entrées de console restent ici.

## 2026-11-25 19:59 — utilisateur et Claude (Opus 5.5), renvoi à MCA-389

Ordre de l'utilisateur, mot pour mot : « "MCA-404 Tests et recettes en Go" je n'ai pas permis ça. ça reviens dans le 389 ! je suis le seul a pouvoir déciser si on fait une branche ou pas. »

Cet ordre remplace la réponse à la question 25 d'MCA-389, citée à la création de cette issue, que l'utilisateur dit ne pas avoir donnée comme une permission ; l'écart lui est signalé. L'issue est refermée comme doublon d'MCA-389, qui reprend son contenu ; le détail reste ici. La branche `mca-404-tests-go` (`347fe833`) n'a aucun commit propre : elle est un ancêtre d'`mca-389-tube-migration`. Elle n'est pas supprimée, faute de demande ; plus rien ne s'y fait. Documentation seule : contrôle des règles, aucun test de code.
