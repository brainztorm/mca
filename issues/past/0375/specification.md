# Spécification d'MCA-375 : le conseil de mise à jour des images locales en fin de contrôle complet

Ce document dit ce que doit faire le changement d'MCA-375 : ce que l'utilisateur verra, dans quels cas, sous quelles contraintes, et à quoi on reconnaîtra qu'il est réussi. Il fait foi pour la conception, le plan et l'exécution ; il n'autorise aucune implémentation.

Organisation décidée par l'utilisateur le 18/11/2026 (citée dans `comments.md`) : cette spécification, puis la conception de l'implémentation par un autre agent, puis l'exécution par un autre agent. Les faits sont dans `research.md` (§9 pour ceux qu'ajoute cette spécification) ; `design.md` est une proposition de conception antérieure, à confirmer ou à réviser au regard de ce document (§9).

## 1. Le besoin

- **Demande** (utilisateur, 17/11/2026) : « ça doit etre plus claire dans le retour des tests … faire simple : a la suite des tests le user doit avroi le message "mettre a jour ... via offline_image ..." ».
- **Situation** : le code se met à jour par Git, mais le cache d'images `.local/offline-images/`, ignoré par Git, ne suit pas. Quand les sources d'une image construite sur place changent, le contrôle complet refuse le cache par des lignes `KO  archive périmée : …`, sans dire quoi faire. Cas réel : MacStudio2, 17/11/2026, trois images refusées (fil d'MCA-374) ; la commande sans option les a remises à jour en 34 s (fil d'MCA-376).
- **But** : quand un contrôle complet échoue parce que le cache est refusé, l'utilisateur lit à la fin la commande à lancer.
- **Limites** (`issue.md`, Contexte) : un changement de restitution, rien d'autre. Ni réparation automatique, ni nouveau contrôle, ni changement des règles de validation du cache, ni changement du script de préparation du cache.

## 2. Vocabulaire

- **Contrôle complet** : `bin/check_all.sh` sans option ou avec `--sequentiel`, et `--cible` quand il se replie sur le contrôle complet (sans carte des tests, ou avec `--sequentiel` : `research.md` §9, point 7) ; lancé dans un terminal, vers un journal ou depuis la console. Son verdict d'échec est la ligne `AU MOINS UN CONTRÔLE EN ÉCHEC`.
- **Contrôle ciblé** : `bin/check_all.sh --cible` avec une carte des tests ; ses verdicts commencent par `CONTRÔLE CIBLÉ`.
- **Cache réel** : le dossier `.local/offline-images/` du dossier contrôlé.
- **Refus du cache réel** : l'appel de `controle_archives_locales` sur `.local/offline-images` (`code/tests/test_download_script_helpers.sh:232`) rend 1. Le dossier existe et, pour au moins une image construite sur place (contrôleur, ci-tools, repair-node ; ui-runner si un projet déclare un bloc `ui`), l'archive des sources actuelles manque, ou son étiquette diffère de la ligne `SRC` du verrou `versions.lock`, ou cette ligne manque.
- **Signal** : ce par quoi le lanceur apprend, à la fin du contrôle, que le cache réel a été refusé ; son moyen est à la conception (§5).
- **Conseil** : les deux lignes de E1.

## 3. Ce que verra l'utilisateur

**E1 — Le texte et sa place.** Quand un contrôle complet se termine sur son verdict d'échec et que le cache réel a été refusé pendant ce contrôle, la sortie se termine exactement par :

```text
AU MOINS UN CONTRÔLE EN ÉCHEC
Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh
(Internet nécessaire ; peut télécharger ou reconstruire des images)
```

- La deuxième ligne est le texte de l'« Attendu », au caractère près ; la troisième en reprend la précision, au caractère près, entre parenthèses. Espace ordinaire avant `:` et avant `;` (`research.md` §9, point 11), UTF-8, sans couleur ni code de contrôle.
- Les deux lignes suivent immédiatement la ligne du verdict, sur le même canal, la sortie standard (`research.md` §9, point 6 : sur deux canaux, l'ordre n'est pas garanti dans un journal), et rien ne s'écrit après elles. Le verdict garde son texte et sa place ; aucun lecteur ne dépend de ce qu'il soit la dernière ligne en cas d'échec (`research.md` §9, points 8 et 9).
- La commande est donnée sans option, par son chemin depuis la racine du projet : `--only controller` ne traite pas les images refusées sur MacStudio2 (`research.md` §5).

**E2 — Une seule fois.** Le lanceur écrit le conseil une seule fois, après le verdict, quel que soit le nombre d'images refusées, en parallèle comme avec `--sequentiel`. Aucun autre élément du contrôle ne l'écrit : ni le script de test, ni l'annonce `ÉCHEC IMMÉDIAT`, ni le bloc du contrôle en échec, ni la sortie en direct du mode séquentiel.

**E3 — Les détails et le verdict restent.** Code de sortie 1 ; texte du verdict inchangé ; lignes `KO  archive périmée : …` et `ÉCHEC` du script de test toujours visibles, dans le bloc du contrôle en échec (en parallèle) ou en direct (en séquentiel) ; annonce `ÉCHEC IMMÉDIAT` inchangée.

**E4 — Un conseil, pas un geste.** Ni le contrôle complet ni le conseil ne lancent la commande, ne téléchargent, ne construisent, ne démarrent le moteur de conteneurs ni ne modifient un cache. Les deux appels actuels du script de préparation par le script de test (`--only repair-node`, refusé, et `--help`) restent tels quels (`research.md` §9, point 4).

## 4. Quand le conseil ne s'affiche pas

**E5.** Dans chacun des cas suivants, le contrôle complet n'affiche pas le conseil : sa sortie se termine par le verdict, comme aujourd'hui.

| Cas | Raison |
|---|---|
| a. Cache réel conforme | rien à mettre à jour |
| b. Pas de dossier `.local/offline-images/`, « non vérifiable » (clone neuf) | décision MCA-313 (59.1), reprise par l'« Attendu » |
| c. Seuls des cas simulés ont refusé un cache : dossiers jetables du script de test (lignes 233-238, et ceux que ce ticket ajoutera), faux contrôles des tests du lanceur | ce n'est pas le cache réel (E8) |
| d. Échec d'un autre contrôle, sans refus du cache réel : suite YAML (moteur indisponible, ou aucune image du contrôleur dans le moteur), syntaxe Bash, `shellcheck`, fichier d'état du Mac écrit par un test… | sans rapport avec le cache ; la commande ne répare pas une panne du moteur |
| e. Autre échec du script de test lui-même : archive illisible ou qui n'est pas en arm64 (ligne `KO  .local/offline-images/….tar`, boucle des lignes 160-167), ou toute autre de ses vérifications | la commande s'arrêterait sur une archive abîmée sans la remplacer (`research.md` §9, point 2) |
| f. Verdict vert | aucun échec |
| g. Interruption (`INTERROMPU`), verrou jamais obtenu, préparation de la console en échec, option inconnue | aucun verdict de fin de contrôle complet |
| h. Contrôle ciblé | l'« Attendu » ne vise que le contrôle complet (§8) |
| i. Script de test lancé seul (`code/tests/test_download_script_helpers.sh`) | le conseil appartient au contrôle complet |

Quand le cache réel est refusé et qu'un autre contrôle échoue aussi (MacStudio2 : moteur indisponible et cache refusé), le conseil s'affiche (E1) : il ne parle que des images et ne promet rien pour l'autre échec.

## 5. Contraintes pour la conception

Ces exigences laissent le moyen à la conception ; elles disent ce que tout moyen doit respecter.

**E6 — Le bon déclencheur.** Seul le refus du cache réel (§2) lève le signal. Il ne se déduit ni d'un texte de la sortie (« archive périmée » figure aussi dans les cas simulés : `research.md` §2), ni d'un code de sortie particulier du script (perdu par le tube de `bin/check_all.sh:79` : `research.md` §3).

**E7 — Les deux modes.** Le signal se lit aussi avec `--sequentiel`, où le lanceur ne capture pas la sortie des contrôles (`research.md` §3).

**E8 — Un signal propre à chaque lancement.** Les lanceurs lancés par les tests héritent de l'environnement du contrôle complet qui les entoure (`research.md` §9, point 10). Le signal d'un lancement n'est ni lu ni levé par un autre : un refus du cache réel pendant le contrôle englobant ne fait pas afficher le conseil à un lanceur testé (sinon les tests actuels du verdict échoueraient, justement sur un Mac au cache refusé) ; un faux contrôle d'un test ne le fait pas afficher au contrôle englobant ; ce que l'environnement de l'utilisateur contiendrait est sans effet.

**E9 — Écritures.** Seulement dans le dossier temporaire du système (`$TMPDIR`, `/tmp`) ou dans `.local/test-tmp/` (`.claude/rules/checks-and-tests.md`), et rien ne reste après la fin du lanceur, quelle qu'en soit la cause, sauf mort brutale (`kill -9`). Jamais dans `.local/offline-images/` (`AGENTS.md` §2) ni dans `.local/state/`.

**E10 — Environnement.** Scripts sous `/bin/bash` 3.2 ; `shellcheck` sans avertissement et sans nouvelle directive de neutralisation ; lanceur en Python standard, sans dépendance.

**E11 — Fichiers à ne pas modifier.** `bin/offline_images_download_script_kiac_mca.sh` ; les sources des images (`research.md` §9, point 12 : les toucher rendrait périmé le cache de l'atelier et ferait échouer le contrôle complet final) ; `AGENTS.md`. `bin/check_all.sh` ne change que si la conception le justifie.

## 6. Critères d'acceptation

Tests automatiques, chacun vu en échec avant le code (`.claude/rules/checks-and-tests.md`) ; leur emplacement revient à la conception, avec les bancs existants (`research.md` §7).

| N° | Situation | Attendu | Exigences |
|---|---|---|---|
| T1 | Contrôle complet en parallèle ; un contrôle lève le signal et échoue | code 1 ; les trois dernières lignes sont celles de E1 ; la ligne du conseil figure une fois dans la sortie | E1, E2, E3 |
| T2 | Même chose avec `--sequentiel` | idem | E1, E2, E7 |
| T3 | Signal levé, et échec d'un autre contrôle sans rapport | idem ; l'autre échec reste affiché | E1, E2, E3 |
| T4 | Échec sans signal, en parallèle et en séquentiel | dernière ligne : le verdict ; aucun conseil | E5 d |
| T5 | Un contrôle lève le signal, mais tout est vert | dernière ligne `TOUS LES CONTRÔLES SONT VERTS` ; aucun conseil | E5 f |
| T6 | L'appelant (contrôle englobant, utilisateur) a déjà levé son propre signal quand il lance le lanceur, qui échoue sans signal | aucun conseil ; ce que l'appelant a laissé n'est ni lu ni modifié ; rien ne reste du lanceur après sa fin | E8, E9 |
| T7 | Script de test : cache jetable présent et vide, signal dirigé vers un endroit jetable | refus (code 1) et signal levé | E6 |
| T8 | Script de test : cache jetable absent | code 0 ; aucun signal | E5 b |
| T9 | Tests actuels des verdicts (`test_lancer_controles.py:115`, `:133`, `:166`) et du mode ciblé (`test_check_all_cibles.py:376`) | verts sans modification | E3, E5 h |

Preuves réelles, chacune notée dans le fil avec sa machine, son dossier et son commit, et chaque commande avec son résultat :

- **P1 — refus, de bout en bout** : dans un clone jetable de la branche sous `/tmp` (`git clone`, jamais un worktree), avec un dossier `.local/offline-images/` vide créé dans ce clone, le vrai lanceur et la vraie commande du contrôle du cache déclarée dans `bin/check_all.sh` (ligne 79 aujourd'hui), en parallèle puis avec `--sequentiel` : code 1, verdict puis conseil, une seule fois.
- **P2 — cache absent** : même clone, sans dossier de cache : vert, aucun conseil. Le script entier y tourne, ses cas simulés compris (dont un cache jetable refusé) : P2 prouve aussi E5 c.
- **P3 — cache conforme** : le contrôle complet final, avant fusion, dans le dossier d'atelier de MacStudio1, dont le cache est conforme (`research.md` §6) : aucun conseil.
- Pour ces preuves, le cache réel d'aucun dossier d'atelier n'est créé, modifié ni supprimé (`AGENTS.md` §2).

## 7. Documents à mettre à jour, au même commit que le code

- `docs/testing/strategy.md` : le message, quand il s'affiche et quand il ne s'affiche pas, ce qu'il signifie (un conseil, pas une réparation garantie : ni d'une panne du moteur, ni d'une archive abîmée) ; précision dans le commentaire des lignes 96-99.
- `docs/manuals/commands/all-commands.md`, ligne de `bin/check_all.sh` : une phrase sur le conseil. Document lu par la console (`.claude/rules/docs-read-by-code.md`) : ses tests (`test_console_catalogue`, `test_console_ui`) font partie des contrôles touchés.
- En-tête de `code/mca/tools/lancer_controles.py` : le conseil et son signal ; un réglage interne s'y documente, jamais parmi les variables que l'utilisateur règle.
- Tout autre document que la recherche du skill `doc-check` trouverait devenu faux ou incomplet.

## 8. Hors périmètre

Conformément à « faire simple » (demande de l'utilisateur) et à l'« Attendu », ce ticket ne fait pas :

1. **Le conseil en contrôle ciblé** : un outil facultatif pendant le travail ; le contrôle complet, exigé avant toute fusion, donne le conseil.
2. **Le conseil dans le filtre des journaux des agents** (`AGENTS.md` §3, `docs/manuals/commands/cheatsheet.md` §10) : ce filtre ne retient pas la ligne du conseil, qui reste lisible en fin de journal (`tail -3 "$L"`). Le changer modifierait une règle d'`AGENTS.md`, à 29 octets de sa limite de taille (14 971 octets pour 15 000).
3. **Le conseil quand la suite YAML ne trouve aucune image du contrôleur dans le moteur** : une autre cause (le magasin du moteur, pas le cache), dont le message dit déjà quoi faire.
4. **Un conseil pour une archive abîmée** : il faudrait un autre geste (retirer l'archive, puis relancer la commande).
5. **Le contrôle de fraîcheur de l'image sonar-scanner** : un constat (`research.md` §9, point 3), hors du sujet.

Aucun de ces points n'est nécessaire à l'« Attendu », et aucun ne demande de décision pour ce ticket.

## 9. Pour les agents suivants

- **Conception de l'implémentation.** Lire `AGENTS.md`, `PROJECT_RULES.md` §4, puis ce document, qui fait foi, `research.md` et `design.md`. Relue au regard de ce document, la proposition de `design.md` (fichier témoin créé seulement par l'appel sur le vrai cache, chemin toujours reposé par le lanceur, conseil affiché après le verdict du contrôle complet) respecte E1 à E11, y compris les cas E5 e, g et h ; il lui manque T3 et P3. La conception la confirme ou la remplace, puis rédige `plan.md` et `supervision.md` (règle MCA-342).
- **Contrôles touchés**, à confirmer par le plan : `test_lancer_controles` ; `code/tests/test_download_script_helpers.sh`, avec `bash -n` et `shellcheck` ; `test_check_all_cibles` et `test_carte_des_tests` si leur chemin est touché ; `test_console_catalogue` et `test_console_ui` si `all-commands.md` change ; le contrôle des règles du projet. Puis le contrôle complet, avant fusion (`AGENTS.md` §3).
- **Exécution** : sur l'accord explicite de l'utilisateur seulement ; code sur une branche `mca-375-<sujet>` partie de `main`, ticket sur `main` ; aucune fusion sans son accord.

## 10. Correspondance avec l'« Attendu »

| Case de l'« Attendu » | Exigences | Preuves |
|---|---|---|
| 1. Conseil une seule fois, à la fin, à côté du verdict, quand le cache réel est refusé | E1, E2, E6, E7, E8 | T1, T2, T3, T6, T7, P1 |
| 2. Commande sans option, et sa précision | E1 | T1, P1 |
| 3. Détails techniques et verdict conservés ; aucune action automatique | E3, E4 | T1 à T3, T9 |
| 4. Aucun conseil hors refus du cache réel ; aucune promesse pour une panne du moteur | E5 | T4, T5, T8, P2, P3 |
| 5. Cas utiles couverts ; stratégie de tests à jour | §6, §7 | toutes |
