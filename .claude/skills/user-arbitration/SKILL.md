---
name: user-arbitration
description: Prépare une demande d'arbitrage à l'utilisateur : présentation fonctionnelle obligatoire (de quoi on parle, quel problème et quand il arrive, ce qu'on veut résoudre, réponses fonctionnelles), `design.md` de l'issue concernée et question numérotée posée dans le chat.
---
# Demander un arbitrage à l'utilisateur

Cette procédure dit comment préparer une demande d'arbitrage : le `design.md` de l'issue concernée, puis la question posée dans le chat (`AGENTS.md` §7).

**Toute question posée à l'utilisateur suit cette procédure** (MCA-330) : pas seulement les grands arbitrages, mais aussi une question posée à la fin d'une revue, d'une étude ou d'un compte rendu. Ses rubriques vont dans le `design.md` de l'issue concernée ; sans issue concernée, elles restent dans le chat, car aucune issue `question` ne se crée sans demande de l'utilisateur (règle n° 5 d'`AGENTS.md`). Ce qui ne mérite pas ce format ne mérite pas d'être demandé : les conventions du projet le tranchent. Proposer une issue se fait en une ligne numérotée : ce qu'elle couvrirait et ce qui se passe sans elle.

**Réutiliser l'accord du ticket** (MCA-62). Avant de poser une question, relire les instructions de l'utilisateur et les décisions consignées dans le fil. Un oui à l'exécution du plan couvre ses étapes, leurs vérifications et les reprises nécessaires dans le périmètre approuvé. Réserver un nouvel arbitrage à une décision réellement ouverte qui change ce périmètre ou ses effets.

**Trancher d'abord par le but du projet, puis expliquer de façon adaptée** :
- avant toute question, la confronter au but de MCA (`docs/vision.md` : preuve de concept mono-plateforme 100 % Go, faite proprement sans sur-ingénierie, fiable sur la boucle MCO/MCS complète), à la philosophie GitOps et aux décisions déjà prises. Si une option s'en déduit, la retenir, le dire et avancer ;
- une question qui reste part de ce que l'utilisateur verra ou devra faire, en mots de tous les jours. Les règles internes (R11, R12…), les numéros d'issues et les noms de fonctions vont dans les *Détails techniques pour l'agent*, jamais comme sujet de la question ;
- une revue qui trouve des défauts propose la correction qui sert ce but ; elle ne demande que les choix qui changent ce que l'utilisateur verra.

## Présentation fonctionnelle obligatoire avant les options (16/11/2026)

Avant toute liste d'options, écrire ces quatre volets en langage courant du point de vue de l'utilisateur, sans noms de fonctions, de variables ni de codes internes :
1. **De quoi parle-t-on fonctionnellement ?** Le parcours, l'écran ou le geste concret côté utilisateur / administrateur.
2. **Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?** Séparer les sujets (**Problème A**, **Problème B**…), en distinguant ce qui marche déjà, ce que voit l'utilisateur et dans quel cas précis cela arrive.
3. **Quel problème veut-on résoudre ?** Le comportement concret attendu une fois le sujet réglé.
4. **Quelles sont, fonctionnellement, les réponses proposées ?** Pour chaque option numérotée (`N.1`, `N.2`…), ce qui change concrètement à l'usage avant le tableau comparatif, l'effet sans réponse et la recommandation.

## Rubriques obligatoires de `design.md`

1. **Situation actuelle** : ce que fait le projet aujourd'hui, avec preuve dans *Détails techniques pour l'agent*.
2. **Question** précise, et pourquoi c'est à l'utilisateur de décider (périmètre, architecture, sécurité, coût, irréversible).
3. **Options réalistes** (2 à 4), chacune décrivant : *Ce qui se passe*, *Pour les développeurs*, *Pour l'administrateur*, *Pour les applications qui passent dans la chaîne*, *Coût* et *réversibilité*.
4. **Si l'utilisateur ne décide pas** : état par défaut et risques persistants.
5. **Recommandation** et justification — une recommandation n'est jamais une décision approuvée.
6. **Tâches bloquées** et **tâches qui peuvent avancer**.

## Dans le chat

- Commencer par les quatre volets de présentation fonctionnelle, puis résumer chaque option selon les trois points de vue (développeurs, administrateur, applications), l'effet sans réponse et la recommandation.
- **Toute question se suffit à elle-même** (21/10/2026) : jamais un identifiant seul (`MCA-180`), jamais de question déjà tranchée.
- **Une question = une seule décision** (MCA-389).
- **Questions numérotées 1, 2, 3…** (30/10/2026), conservant leur numéro tant qu'elles restent ouvertes ; options numérotées `1.1`, `1.2`…
- Une fois tranchée : citer la réponse mot pour mot dans le fil, retirer l'étiquette `question`, reporter la règle dans `docs/` ou `AGENTS.md` et mettre à jour manuels et tests dans le même commit.
