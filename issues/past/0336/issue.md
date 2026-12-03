---
title: Quelle limite de taille pour AGENTS.md, maintenant qu'elle est atteinte
labels: [documentation]
---
## Contexte
Partie de : MCA-313.

`AGENTS.md` doit rester sous 15 000 octets (`PROJECT_RULES.md` §8, contrôlé par `code/mca/tools/check_project_rules.py`). Il en fait 14 980 sur `main`, et la fusion de `main` dans la branche d'MCA-313 l'amène à 15 000 sans même la ligne qui cite la commande d'installation : chaque nouvelle règle oblige à raccourcir une autre phrase. La question est dans `design.md`.

## Attendu
- [x] Question 11 de `design.md` tranchée par l'utilisateur, réponse citée dans le fil : options 11.1 et 11.4
- [x] Limite de 15 Ko gardée ; les pièges connus quittent `AGENTS.md` : ceux du cluster dans la skill `cluster-health`, ceux des scripts et des tests dans `.claude/rules/checks-and-tests.md` ; `AGENTS.md` §5 garde une ligne de renvoi (option 11.1)
- [x] Les interdits d'`AGENTS.md` deviennent des règles de permission de `.claude/settings.json` : refusés (`deny`) quand ils ne souffrent aucune exception, soumis à l'accord de l'utilisateur à l'écran (`ask`) quand ils sont permis sur sa demande explicite ; leur texte reste dans `AGENTS.md` en filet de sécurité, avec une ligne qui renvoie à ces blocages (option 11.4)
- [x] `AGENTS.md` dans la limite (contrôle des règles), et `PROJECT_RULES.md` §8 dit où vont les pièges et les interdits
- [x] `bin/check_all.sh` vert (`.claude/settings.json` est de la configuration)
