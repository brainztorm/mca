## 2026-10-31 23:03 — utilisateur
« Pousse quand c'est nécessaire. Si je viens de te dire un truc et que je te dis que c'est une règle et ben tu le pousses »

## 2026-10-31 23:05 — utilisateur
« "Faut-il reporter dès maintenant la règle « 1 issue = 1 branche » sur main ?" C'est une blague ? Je viens de te dire que c'était une règle absolue !!! »

## 2026-10-31 23:08 — Claude (Opus 5.5, exécution)
Chemin direct (ordre de l'utilisateur, `PROJECT_RULES.md` §4.1). Règle d'MCA-317 reportée sur `main` par le commit `069c4de` (`AGENTS.md` ligne « Commit et push » et skill `commit-and-push`, texte de la décision 54.1 repris de la branche `mca-313-setup`). Nouvelle règle écrite dans `AGENTS.md` §6 point 8 ; pour rester sous la limite de 15 000 octets d'`AGENTS.md`, trois chemins de skills redondants retirés (`controller-short-cycle`, `issue-workflow`, `doc-check` : le nom du skill reste, la carte en tête du fichier dit où sont les skills). `python3 code/mca/tools/check_project_rules.py` → « RÈGLES DU PROJET : CONFORMES ». Documentation seule : aucun contrôle complet.
