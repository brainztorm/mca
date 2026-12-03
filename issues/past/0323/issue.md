---
title: Chaque agent travaille sur sa propre branche, jamais sur main, sauf pour une nouvelle règle
labels: [documentation]
---
## Contexte
Le 31/10/2026, deux sessions de Claude ont commité en même temps sur `main` : l'une a dû annuler sur `main` une revue périmée (`f59fada`, MCA-322), l'autre a vu son push refusé. Règle absolue de l'utilisateur, qui complète « 1 issue = 1 branche » (MCA-317, décidée sur la branche `mca-313-setup`) : chaque agent travaille sur sa branche ; seule exception, l'ajout d'une nouvelle règle se fait sur `main`.

## Attendu
- [x] `AGENTS.md` §1 (ligne « Commit et push ») : chaque agent travaille sur sa propre branche, jamais sur `main`, règle absolue ; seule exception : une nouvelle règle se commite sur `main`
- [x] Skill `commit-and-push` : la règle détaillée (dès la création de l'issue, prise de notes comprise ; deux agents jamais sur la même branche ; exception des règles)
- [x] `PROJECT_RULES.md` §4.1 et skill `issue-workflow` : une issue se crée sur sa branche `mca-<n>-<sujet>`
