## 2026-11-01 07:31 — utilisateur
Question posée (revue d'MCA-313) : « Faut-il changer la commande de contrôle d'`AGENTS.md` §3 pour que chaque agent écrive dans son propre fichier de journal ? 7.1 (recommandé) : oui, avec la forme `mktemp`, commitée sur `main` ; 7.2 : non. » Réponse : « 7.1 ok ».

## 2026-11-01 07:31 — Claude (Opus 5.5, revue)
Règle de l'utilisateur écrite aussitôt (MCA-321), sur `main` (exception d'MCA-323 pour les règles) : `AGENTS.md` §3, commande `L=$(mktemp /tmp/check.XXXXXX); bin/check_all.sh > "$L" 2>&1; …; grep … "$L"` ; même commande dans `docs/manuals/commands/cheatsheet.md` §10, avec une phrase d'explication ; règle et raison dans `.claude/rules/checks-and-tests.md`. Pour rester sous 15 000 octets : le chemin de la skill `cluster-health` retiré du §2 (son nom suffit, comme pour les autres skills) ; `wc -c AGENTS.md` → 14 965. Documentation seule : contrôle des règles, aucun test de code.
