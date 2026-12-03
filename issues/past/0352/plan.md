# Plan — un verdict clair à la fin de `--verify`

Ce document dit ce qu'il faut faire pour réaliser MCA-352 (`design.md` §2), dans quel ordre, dans quels fichiers, et comment on prouve
que c'est fait ; `supervision.md` dit qui le fait et comment on le vérifie. Rien n'est réalisé sans le feu vert de l'utilisateur
(`AGENTS.md`, règles n° 1 à 3).

## 1. Ce que fait ce plan, et ce qu'il ne fait pas

Fait : le verdict de `design.md` §2, en mode `verify` seulement ; ses tests ; la documentation de `--verify` ; un essai réel.

Ne fait pas : tout le reste de `design.md` §3 et §7 (contrôles, rubriques, autres textes, autres modes, console) ne change pas.

## 2. Ordre de réalisation

### 2.1 Les tests d'abord : `code/tests/test_day0_generation.sh`

Ce test charge le script sans l'exécuter (`MCA_SOURCE_ONLY=1`). Un bloc nouveau, « verdict de --verify (MCA-352) », appelle
`print_summary` dans un sous-shell, `MODE` et les tableaux `ST_TESTED`, `ST_PENDING`, `ST_FAILED` posés dans ce sous-shell, sa
sortie gardée dans un fichier. Cinq cas :

1. `MODE=verify`, 3 contrôles réussis, ni point en attente ni échec : la dernière ligne est faite de 73 signes `=`, celle d'avant est
   exactement ` ✔ VERDICT : TOUT FONCTIONNE — 3 contrôles réussis, aucun échec.`
2. Le même avec 1 point en attente : ` ✔ VERDICT : TOUT FONCTIONNE — 3 contrôles réussis, aucun échec ; 1 point à connaître dans « EN ATTENTE D'AMORÇAGE » ci-dessus.` ;
   avec 2 points : « 2 points à connaître ».
3. 3 réussis et 2 échecs : ` ✗ VERDICT : LA PLATEFORME NE FONCTIONNE PAS ENTIÈREMENT — 2 contrôles en échec sur 5, détail dans « ÉCHECS / NON CONCLUANT » ci-dessus.` ;
   avec 1 échec : « 1 contrôle en échec sur 4 » ; avec 1 seul contrôle réussi et aucun échec : « 1 contrôle réussi ».
4. `MODE=install`, mêmes tableaux : aucune ligne ne contient `VERDICT`.
5. `MODE=verify`, 5 échecs, mots de passe par défaut (`ADMIN_PASS=ChangeMe123!`) : dans les 20 dernières lignes, la ligne
   `ÉCHECS / NON CONCLUANT :` et les 5 points d'échec.

Preuve que les cas 1 à 3 échouent avec l'ancien script (`.claude/rules/checks-and-tests.md`, MCA-179) : copie jetable du dépôt au
commit de départ (`git archive`), le nouveau test copié dedans et lancé là. Attendu : une ligne `KO` pour chacun des cas 1, 2 et 3,
et pour eux seuls (4 et 5 passent déjà : l'ancien script n'a pas de verdict) ; le test finit en échec.

### 2.2 Le code : `print_summary` (`bin/mca-init-day0-kiac_mca.sh:2814`)

À la fin de la fonction, après l'aide au jeton Woodpecker :

- `[ "$MODE" = "verify" ] || return 0` (la variable vaut toujours quelque chose : `install` par défaut, ligne 30) ;
- les trois nombres, puis le bloc de `design.md` §2 : une ligne vide, 73 signes `=`, la ligne de verdict, 73 signes `=` ;
- singulier pour 1, pluriel au-delà, comme au §2.1 ; écriture compatible avec le bash d'origine du Mac (3.2) : ni `${var^^}`, ni
  tableau associatif.

Rien d'autre : ni l'ordre ni le texte des rubriques, ni le code de sortie (ligne 3082), ni les autres modes.

### 2.3 Les documents

- `docs/manuals/commands/all-commands.md`, §2.3 (`--verify`, ligne 132) : un paragraphe « Lire la fin » qui donne les trois verdicts,
  leur code de sortie, et où lire le détail (rubriques « ÉCHECS / NON CONCLUANT » et « EN ATTENTE D'AMORÇAGE »). Document lu par le
  code : contrôle complet.
- Skill `doc-check` pour le reste (manuels qui décrivent la fin de `--verify`).

### 2.4 Contrôle, commit, poussée

- Pendant le travail : `bin/check_all.sh --cible` (il ne vaut jamais pour un commit).
- Juste avant le commit : contrôle complet. Attendu : `EXIT=0`, « TOUS LES CONTRÔLES SONT VERTS », deux lignes `Ran N tests`
  suivies de `OK`, aucune ligne « SAUTÉS ».
- Un commit, poussé aussitôt : `MCA-352 : verdict clair à la fin de --verify`.
- Une entrée dans le fil : commit de départ, lignes `KO` de l'ancien script, verdict du test, dernière ligne du contrôle complet.

### 2.5 L'essai réel

Prérequis : `bin/platform_mca.sh status` → « EN PAUSE » ou « EN PRODUCTION » ; jamais une plateforme arrêtée, jamais pendant le
lot B d'MCA-351 (`--verify` démarrerait la plateforme). Depuis le clone d'exécution, où le superviseur a copié le cache d'images
utile (`supervision.md` §1.4) :

- `bin/mca-init-day0-kiac_mca.sh --verify > /tmp/mca352-verify.log 2>&1; echo "EXIT=$?"; tail -4 /tmp/mca352-verify.log`
- Attendu : le verdict est la dernière chose affichée ; ✔ si `EXIT=0`, ✗ si `EXIT=1` ; ses nombres sont ceux des lignes des
  rubriques « TESTÉ », « EN ATTENTE D'AMORÇAGE » et « ÉCHECS / NON CONCLUANT » du journal.
- Ce clone n'a ni les secrets ni le jeton Woodpecker de l'installation : un contrôle peut y échouer pour cette raison. L'essai prouve
  le message, pas la santé de la plateforme ; un échec est décrit dans le fil, sans correctif.

### 2.6 Clôture

- Cases d'« Attendu » cochées, chacune avec sa preuve du fil ; étiquette `in progress` retirée ; issue déplacée dans `past/` (un
  commit qui ne fait que déplacer).
- Fusion de cette branche dans `main` proposée, jamais lancée sans l'accord de l'utilisateur.

## 3. Fichiers touchés

| Fichier | Pourquoi |
|---|---|
| `code/tests/test_day0_generation.sh` | les cinq cas du §2.1 |
| `bin/mca-init-day0-kiac_mca.sh` | `print_summary` : le verdict, en mode `verify` seulement |
| `docs/manuals/commands/all-commands.md` | §2.3 : lire la fin de `--verify` (document lu par le code) |
| fichiers de l'issue | fil (`comments.md`), cases d'« Attendu » (`issue.md`) |

## 4. Risques et parades

- Fenêtre de 20 lignes de la console : le cas 5 du §2.1 la garde (`design.md` §4).
- MCA-351 touche aussi `bin/mca-init-day0-kiac_mca.sh` (ligne 277) et `docs/manuals/commands/all-commands.md` (ligne 600) : autres
  lignes, autres branches ; la seconde fusion dans `main` se vérifie par le contrôle complet.
