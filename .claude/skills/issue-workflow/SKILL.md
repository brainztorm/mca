---
name: issue-workflow
description: Crée, fait avancer et termine une issue de MCA (dossiers `future/`, `present/`, `past/`, étiquettes, cases d'« Attendu ») et écrit son fil `comments.md`.
---
# Travailler une issue

Cette procédure reprend les gestes d'une issue (créer, décider, commencer, terminer), le format d'une entrée de fil et la discipline de travail d'`AGENTS.md` §6 ; `PROJECT_RULES.md` §4 reste la référence.

## Les gestes (`PROJECT_RULES.md` §4.1)

- **Créer** : **seulement à la demande ou sur l'accord explicite de l'utilisateur, pour cette issue précise** (règle n° 5 d'`AGENTS.md`) : ni dans `future/`, ni pour prendre note, ni par un prompt rédigé par un agent. Un constat ou un défaut se note au fil de l'issue en cours et se signale à l'utilisateur, qui décide. **Concentrer les sujets** : un sujet nouveau va d'abord dans l'issue ouverte la plus proche ; une nouvelle issue ne se propose que si aucune ne convient, et ne se crée que sur autorisation explicite. L'issue demandée naît dans `future/`, sur `main`, puis est commitée et poussée : **les tickets vivent sur `main`**, seule leur implémentation a sa branche `mca-<n>-<sujet>` (MCA-341, `PROJECT_RULES.md` §4.1).
- **Attendre une décision** : quand une issue de `future/` attend la décision ou une information de l'utilisateur (plan prêt, question posée), elle porte l'étiquette `question`, retirée une fois la décision prise.
- **Décider de faire** = déplacer le dossier de `future/` à `present/`, **uniquement sur l'accord explicite de l'utilisateur** (règle n° 3 d'`AGENTS.md`). L'accord est cité mot pour mot, avec l'option retenue, dans le fil de l'issue (§4.4). Si l'option retenue change le travail, la section « Attendu » est corrigée avant le déplacement.
- **Planifier l'implémentation** : quand l'utilisateur prend une issue en main et demande que son implémentation soit travaillée (dans `future/` comme dans `present/`), l'agent rédige, sans qu'on le lui demande, le `plan.md` **et** son `supervision.md`, lots pour l'agent d'exécution (MCA-342, `PROJECT_RULES.md` §4.3, skill `supervision-plan`). Seulement pour cette issue : aucune autre n'est complétée d'avance.
- **Commencer** : l'agent pose l'étiquette `in progress` sur l'issue de `present/` qu'il travaille ; il la retire en la terminant.
- **Terminer** = déplacer le dossier dans `past/` :
  - **fait** : toutes les cases d'« Attendu » sont cochées, le travail est vérifié ;
  - **abandonné** : étiquette `wontfix`, raison écrite dans le fil ;
  - **doublon** : étiquette `duplicate`, et la ligne `Doublon de : MCA-n.` (§4.5).
- **Chemin direct** : quand l'utilisateur ordonne un petit changement clair et immédiat, il se rattache à l'issue en cours, l'ordre cité dans son fil. Sans issue en cours, l'agent demande s'il en crée une (règle n° 5) ; si oui, elle naît directement dans `past/`, dans le même commit que le travail.
- **Un déplacement est un commit qui ne fait que déplacer** : aucun fichier de l'issue n'y est modifié (sinon git perd la trace de `issue.md`). Les écritures se font dans un commit à part.
- **Une issue de `past/` ne se réécrit pas.** Si le sujet revient, l'agent propose à l'utilisateur une nouvelle issue, qui citera l'ancienne.
- **Jamais de relecture obligatoire par l'utilisateur** (MCA-329, `PROJECT_RULES.md` §4.1) : aucune case d'« Attendu » ne la demande ; documents et choix de l'agent restent dans l'issue, à sa disposition. Ses décisions et ses accords restent nécessaires.

## Le fil `comments.md` (`PROJECT_RULES.md` §4.4)

- **Une entrée par commentaire**, ajoutée à la fin, **jamais modifiée ni supprimée**. Chaque entrée commence par `## AAAA-MM-JJ HH:MM — utilisateur` ou `## AAAA-MM-JJ HH:MM — <agent>`.
- On y écrit : l'accord de l'utilisateur cité mot pour mot (et l'option retenue) ; les preuves de vérification (commande → résultat, sans secret) ; les modifications temporaires du cluster et leur annulation ; les blocages ; la raison d'une fermeture.
- **On n'y écrit pas un simple avis demandé par une question** (27/11/2026) : il reste dans la conversation, sans entrée de fil ni commit, sauf demande ; seule une relecture, un avis commandé ou une étude s'enregistre dans son ticket (**tous les avis et revues dans `reviews.md`** pour les tickets présents et futurs, sans toucher aux anciens tickets ni aux avis déjà consignés ; 03/12/2026).
- Chaque entrée fait au plus **65 536 caractères** et suit les règles de rédaction du §4.6 (un paragraphe = une seule ligne, aucun chemin `issues/<temps>/<num>`).

## Discipline de travail (`AGENTS.md` §6, points 0, 1, 3, 4 et 5)

0. Lire `PROJECT_RULES.md` §4 (les issues : temps, étiquettes, fil) et les décisions prises (`docs/manuals/administrator/business-rules.md`, `docs/architecture/overview.md`) : une décision qui n'est ni dans la référence ni citée mot pour mot dans le fil de son issue n'est **pas** prise. Ce qui est décidé est dans `issues/present/` ; ce qui attend l'utilisateur porte l'étiquette `question` dans `issues/future/`.
1. Avant une tâche : vérifier les prérequis et l'état local (`git status`, santé du cluster si la tâche le touche) ; poser l'étiquette `in progress` sur l'issue (`PROJECT_RULES.md` §4.1). **Le ticket se lit et s'écrit sur `main`** (MCA-341). **Avant de reprendre l'implémentation d'une issue, chercher sa branche** (MCA-322) : `git fetch --all`, puis `git branch -r | grep -E 'mca-<n>(-|$)'` et `git log --oneline main..origin/<branche>`.
3. **Reprendre les accords déjà donnés (§1, règle n° 1)**. Après un feu vert, poursuivre le plan, ses contrôles, corrections et publications autorisées. Les agents et les reprises héritent du périmètre que le superviseur leur confie ; s'arrêter sur toute décision non approuvée ou tout écart qui invalide le plan : le noter dans le fil et rendre la main.
4. Noter dans le fil (`comments.md`) les validations **réellement effectuées** (commande + résultat, sans secret). Une preuve réelle nomme sa machine, son cluster et son commit ; rien d'utile à une reprise n'est seulement dans `/tmp` (`PROJECT_RULES.md` §4.4, MCA-361).
5. Passer une issue dans `past/` seulement si **toutes** ses cases d'« Attendu » sont cochées et vérifiées ; sinon elle reste dans `present/`, l'écart décrit dans son fil.
