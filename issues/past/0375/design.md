# Conception d'MCA-375 : un fichier témoin entre le contrôle du cache et le lanceur

Ce document dit par quel moyen le contrôle complet sait, à sa fin, que le vrai cache d'images a été refusé, et pourquoi ce moyen respecte `specification.md`, qui fait foi ; les gestes exacts sont dans `plan.md`, leur découpage en lots dans `supervision.md`. Il n'autorise aucune implémentation.

**État : conception confirmée le 18/11/2026.** La proposition antérieure à la spécification (un fichier témoin) est gardée ; ce document la précise là où la spécification laissait le choix (§4) et dit ce qui a changé (§5). Les faits sont dans `research.md`.

## 1. Le moyen retenu

Trois pièces, et rien d'autre :

1. **Le lanceur pose un témoin** (`code/mca/tools/lancer_controles.py`). Juste après la prise du verrou, il crée un dossier jetable dans le dossier temporaire du système (préfixe `mca-check-`), met dans son environnement `MCA_CHECK_CACHE_REFUSE=<dossier>/cache-refuse`, et fait supprimer le dossier à sa sortie. Ses contrôles héritent de cette variable. Le fichier `cache-refuse` n'existe pas tant que personne ne le crée.
2. **Le contrôle du vrai cache lève le signal** (`code/tests/test_download_script_helpers.sh`). Une fonction `controle_cache_reel` appelle `controle_archives_locales` ; si elle refuse le cache et que la variable est définie et non vide, elle crée le fichier témoin. Elle remplace le seul appel sur le vrai cache (ligne 232). Les cas simulés continuent d'appeler `controle_archives_locales` : ils ne créent jamais le témoin.
3. **Le lanceur affiche le conseil** : juste après la ligne `AU MOINS UN CONTRÔLE EN ÉCHEC` du contrôle complet, sur la sortie standard, il écrit les deux lignes du conseil si le fichier témoin existe.

`bin/check_all.sh` et `bin/offline_images_download_script_kiac_mca.sh` ne changent pas.

## 2. Pourquoi ce moyen

- Un marqueur dans la sortie du script ne serait pas lu avec `--sequentiel`, où le lanceur ne capture pas la sortie des contrôles (`research.md` §3).
- Un code de sortie particulier est perdu par le tube `tee … | tail -1 | grep` de `bin/check_all.sh` (`research.md` §3).
- Chercher « archive périmée » dans les sorties confondrait le vrai cache et les cas simulés (`research.md` §2).
- Un fichier dont le chemin passe par l'environnement traverse le tube, marche dans les deux modes, et son existence se teste en une ligne des deux côtés.

## 3. Respect des exigences de `specification.md`

| Exigence | Comment elle est tenue |
|---|---|
| E1 texte et place | les deux lignes sont une constante du lanceur, écrites par `print` juste après le verdict, sur la sortie standard ; plus rien n'est écrit ensuite |
| E2 une seule fois | seul le lanceur écrit le conseil, à un seul endroit ; un fichier existe ou n'existe pas, quel que soit le nombre d'images refusées |
| E3 détails et verdict | verdict, code de sortie, blocs des contrôles et annonce `ÉCHEC IMMÉDIAT` ne sont pas touchés |
| E4 un conseil, pas un geste | créer un fichier vide dans un dossier temporaire est la seule action ajoutée |
| E5 cas sans conseil | a, b : la fonction rend 0, pas de témoin ; c : les cas simulés n'appellent pas `controle_cache_reel` sur le témoin du lanceur ; d, e : aucun autre contrôle ni aucune autre vérification du script ne crée le témoin ; f : l'affichage n'est appelé que sur le verdict d'échec ; g : ces sorties ne passent pas par le verdict ; h : le mode ciblé a son propre verdict, sans affichage ; i : sans lanceur, la variable est absente et rien n'est écrit |
| E6 bon déclencheur | le témoin n'est créé que par l'appel sur `.local/offline-images` ; aucun texte ni code de sortie n'est interprété |
| E7 deux modes | l'environnement est hérité de la même façon en parallèle et avec `--sequentiel` |
| E8 un signal par lancement | le lanceur repose toujours son propre chemin et ne lit jamais la valeur héritée : un lanceur lancé par un test a son témoin à lui ; celui de l'appelant n'est ni lu ni modifié |
| E9 écritures | un dossier dans le dossier temporaire du système, supprimé à la sortie du lanceur |
| E10 environnement | `/bin/bash` 3.2 et `shellcheck` vérifiés sur les formes d'écriture employées (`plan.md` §16) ; Python standard (`atexit`, `tempfile`, `shutil`) |
| E11 fichiers intouchés | cinq fichiers changent (`plan.md` §0.2) ; aucun des fichiers interdits |

## 4. Décisions de détail

Ce que la spécification laissait à la conception, tranché ici pour que l'exécution n'ait rien à choisir.

1. **Le témoin est posé à chaque lancement, quel que soit le mode** (complet, séquentiel, ciblé), et affiché seulement après le verdict d'échec du contrôle complet. Le poser aussi en mode ciblé garantit qu'un lanceur ciblé lancé par un test ne transmet jamais à ses contrôles le témoin du contrôle complet qui l'entoure (E8).
2. **Le dossier jetable va dans le dossier temporaire du système**, pas dans `.local/test-tmp/` : un test existant (`test_interruption_laisse_l_ancienne_carte_intacte_et_aucun_dossier_provisoire`) vérifie que ce dossier ne garde rien d'autre que la carte après une interruption.
3. **La suppression passe par `atexit`** : elle a lieu à toute fin normale du lanceur, y compris après Ctrl+C ou `SIGTERM` (le lanceur les intercepte et sort par son `return`), une préparation de console en échec ou un `sys.exit`.
4. **Si le témoin ne peut pas être créé** (dossier disparu), le script garde son verdict, bash écrit son message d'erreur, et le conseil ne s'affiche pas : jamais d'échec ajouté par le signal lui-même.
5. **La variable est interne** : documentée dans l'en-tête du lanceur et dans un commentaire du script de test, jamais parmi les variables que l'utilisateur règle.
6. **Tests** : T1 à T9 de la spécification, plus T7 bis, ajouté par cette conception : le script lancé seul (variable absente, sous `set -u`) refuse le cache sans s'interrompre et sans rien écrire (cas E5 i). T5 emploie un faux contrôle qui ne réussit que s'il a vraiment créé le témoin : il est donc rouge avant le code. T4 et T9 décrivent une absence de conseil : ils sont verts avant comme après le code, et leur utilité se prouve par un mutant (le conseil affiché à tort), dans une copie jetable.
7. **Les cas simulés ajoutés au script retirent le piège d'erreur dans leur sous-shell** (`trap - ERR`) : le script de test hérite du piège du script de préparation qu'il charge, qui écrirait sinon un faux « préparation interrompue » (`.claude/rules/checks-and-tests.md`, pièges connus).
8. **`test_console_ui` n'est pas joué pendant l'exécution** : la phrase ajoutée à `all-commands.md` est dans une cellule du tableau du §7, qu'aucun test d'écran ne compare ; `test_console_catalogue`, qui lit le même fichier, est joué. `test_console_ui` est joué en entier par le contrôle complet de la validation finale, avant toute fusion.
9. **Deux lots** : A, l'exécution (tests, code, documents, preuves P1 et P2, dans des clones sous `/tmp`) ; B, la validation finale (contrôle complet dans le dossier d'atelier de MacStudio1, preuve P3), qui demande un geste sur l'atelier et forme donc un lot à lui seul.

## 5. Ce qui change par rapport à la proposition antérieure

- Ajouts : T3 (cache refusé et autre échec) et P3 (cache conforme au contrôle complet final), que la spécification demandait ; T7 bis ; l'épreuve du mutant ; le retrait du piège d'erreur dans les cas simulés.
- Précisions : moment et lieu de création du témoin, moyen de suppression, noms des fonctions et de la classe de tests (`plan.md`).
- Retiré : la liste « reste à faire » (faite : `plan.md` et `supervision.md` existent) et les « perfectionnements possibles », désormais dans `specification.md` §8, hors périmètre.

## 6. Limites connues, acceptées

- **Mort brutale du lanceur** (`kill -9`, ou un signal qu'il n'intercepte pas) : le dossier jetable, vide ou presque, reste dans le dossier temporaire du système, que macOS nettoie. C'est l'exception prévue par E9.
- **Constat hors périmètre, non corrigé ici** : le cas simulé existant « cache présent et périmé » du script de test (ligne 237) écrit à chaque passage, sur la sortie d'erreur, « Erreur : préparation interrompue (code 1, ligne 237). », à cause du piège hérité (point 7). Cette ligne trompeuse se lit dans le bloc du contrôle quand il échoue, donc juste au-dessus du conseil. Elle existait avant ce ticket ; la retirer serait une modification de plus, à la décision de l'utilisateur.
