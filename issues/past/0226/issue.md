---
title: "Place disque d'une production qui tourne longtemps : à décider avec l'utilisateur"
labels: [duplicate]
---
## Contexte
Partie de : MCA-225.
Doublon de : MCA-69.

- **Preuve** : MCA-204, `design.md` (ligne 370) « ## 11. Pourquoi une production qui tourne « mange » des Go — analyse du 27/10 (à voir ensemble) ». Ce point n'apparaît que comme incise dans la ligne MCA-203, legacy/PLAN_AND_REVIEW.md:244 (« place disque d'une production longue à voir ensemble, §11 »), et au registre legacy/ARCHITECTURE_ET_DECISIONS.md:204 (« Reste à voir ensemble : la place disque d'une production qui tourne longtemps »). Aucune fiche Dxx, aucune mention dans §4.2 « Trois arbitrages ouverts ».
- **Impact** : Une question d'exploitation (le disque du Mac se remplit en Production, cause établie dans MCA-204, `research.md`) est rangée dans une décision déclarée « RÉALISÉ ». Elle risque d'être oubliée demain, puisque §4.2 n'en annonce que trois.
- **Proposition** (rien n'est fait) : Ouvrir une fiche Dxx au format d'AGENTS.md §7 (options tirées de §11.3), l'ajouter au tableau §5 et à §4.2. Ensuite, MCA-204, `research.md` (cause trouvée, réponse apportée par MCA-203) peut partir dans legacy/.

## Attendu
- [ ] Question rédigée avec ses options dans `design.md`, puis décision de l'utilisateur
