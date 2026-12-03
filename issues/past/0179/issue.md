---
title: "Incident : un test a lancé l'ancien pace_mca.sh contre le vrai cluster (mode accéléré activé 47 min)"
labels: [bug]
---
## Contexte
Pour prouver qu'un test échouait avec l'ancienne version de `pace_mca.sh`, l'agent a lancé cette ancienne version, qui ne connaissait pas les doublures passées par le test : elle a appelé le vrai script et le vrai cluster, et a réellement activé le mode accéléré pendant 47 minutes. Le mode a été annulé et l'incident noté au journal (`legacy/PLAN_AND_REVIEW.md` §8.2).

Règle qui en résulte (`AGENTS.md`, pièges) : copie dans un dossier jetable, faux scripts à côté de la copie, faux `kubectl`, `kiac` et `sudo` en tête du `PATH`.

## Attendu
- [x] Règle inscrite dans `AGENTS.md`
