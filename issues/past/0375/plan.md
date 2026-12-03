# Plan d'MCA-375 : ajouter le conseil de mise à jour des images, geste par geste

Ce document dit exactement quoi modifier, dans quel ordre et avec quelles vérifications, pour qu'un agent d'exécution réalise `specification.md` sans rien avoir à décider ; le moyen retenu est justifié dans `design.md`, et `supervision.md` dit qui fait quoi et comment on le vérifie. Ce plan n'est pas un feu vert : rien ne s'exécute sans l'accord explicite de l'utilisateur.

GitHub (`https://github.com/brainztorm/mca.git`, distant `origin`) reçoit le suivi sur `main` et le code sur `mca-375-conseil-images`. Forgejo (`forgejostudio:fire/mca.git`, distant `forgejo-legacy`) sert à consulter la livraison historique. Les étapes de création initiale du lot A restent la référence de ce qui a été livré. Pour vérifier le lot A corrigé, suivre `supervision.md` §4.3.

## 0. Ce qu'il faut savoir avant de commencer

### 0.1 Le résultat attendu

Quand `bin/check_all.sh` échoue et que le cache d'images du dossier (`.local/offline-images/`) ne correspond plus aux sources, sa sortie se termine par ces trois lignes, la deuxième et la troisième étant nouvelles :

```text
AU MOINS UN CONTRÔLE EN ÉCHEC
Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh
(Internet nécessaire ; peut télécharger ou reconstruire des images)
```

Dans tous les autres cas, rien ne change. La liste complète des cas est dans `specification.md` §3 et §4.

### 0.2 Cinq fichiers changent, et aucun autre

| Fichier | Ce qui change | Étape |
|---|---|---|
| `code/tests/test_lancer_controles.py` | une classe de tests ajoutée, `ConseilCacheTests` (5 tests) | 1 |
| `code/mca/tools/lancer_controles.py` | en-tête, un `import`, deux constantes, deux fonctions, deux lignes dans `main` | 2 |
| `code/tests/test_download_script_helpers.sh` | trois cas de test ajoutés ; l'appel sur le vrai cache passe par une nouvelle fonction `controle_cache_reel` | 3 et 4 |
| `docs/testing/strategy.md` | un paragraphe ajouté, un commentaire précisé | 5 |
| `docs/manuals/commands/all-commands.md` | une phrase ajoutée dans la ligne de `bin/check_all.sh` | 5 |

### 0.3 Ce qui ne doit jamais être modifié

- `bin/offline_images_download_script_kiac_mca.sh`, `bin/check_all.sh`, `AGENTS.md`.
- Les sources des images : tout `code/images/`, `code/mca_core.py`, `code/mca_controller.py`, `code/mca/workers/`. Les toucher rendrait périmé le cache de l'atelier et ferait échouer la validation finale.
- Le cache d'images d'un dossier d'atelier (`/Users/fire/code/projects/arm/mca/.local/offline-images/`) : ni créé, ni modifié, ni supprimé. Le lot A ne va jamais dans le dossier d'atelier.
- Aucun test existant n'est modifié, assoupli ni supprimé. Aucune directive `# shellcheck disable=` n'est ajoutée.

### 0.4 Deux lots

- **Lot A, l'exécution** (§1 à §12) : tout se passe dans des clones sous `/tmp`, sur MacStudio1. Durée indicative : 1 h.
- **Lot B, la validation finale** (§13) : le contrôle complet dans le dossier d'atelier de MacStudio1, fait par le superviseur. Durée indicative : 30 min, dont 11 min de contrôle complet.

### 0.5 Les ancres

Ce plan a été écrit sur `main` au commit `b9ed31ef`. Les numéros de ligne cités sont ceux de ce commit et ne servent qu'à se repérer. Chaque modification se place par une **ancre** : une ligne ou un morceau de texte qui existe exactement une fois dans le fichier. Avant chaque modification, la commande `grep -c` donnée doit répondre `1`. Si elle répond autre chose, le fichier a changé depuis ce plan : on s'arrête (§14).

Les blocs de code de ce plan se recopient **au caractère près**. Les espaces avant `:` et avant `;` dans les deux lignes du conseil sont des espaces ordinaires, jamais des espaces insécables.

## 1. Règles du lot A

1. **Les tests d'abord.** Chaque test nouveau est écrit et vu en échec avant le code qui le fait passer (étapes 1 puis 2, étapes 3 puis 4). Le résultat « rouge » attendu est écrit à chaque étape : s'il est différent, on s'arrête (§14).
2. **Rien d'autre que ce plan.** Aucune amélioration, aucun renommage, aucune correction d'un défaut voisin, même évident. Un défaut remarqué se note dans le compte rendu.
3. **Pas de contrôle complet.** `bin/check_all.sh` n'est lancé à aucun moment du lot A, ni avec `--cible`. Seuls les contrôles du §8 sont joués. Le contrôle complet est le lot B.
4. **Le code va sur la branche `mca-375-conseil-images`, jamais sur `main`.** Le ticket (le fil `comments.md`, les étiquettes) va sur `main`. Pour ne jamais se tromper : deux clones, un par branche (§2).
5. **Un seul commit de code initial**, à l'étape 7, avec les tests, le code et les documents ensemble. Aucune fusion, aucun `--force`, aucun `git stash`, aucun `git restore`, aucun `git checkout -- …`, aucun `git reset --hard`.
6. **À tout arrêt**, même sur une panne : tout est commité et poussé (§14), puis `git status --short` et `git log @{u}..` sont vides dans les deux clones.
7. **Aucun secret lu**, aucun cluster touché, aucun `sudo`, rien d'installé.

## 2. Préparation

### 2.1 L'environnement

Toutes les commandes de ce plan sont écrites pour `/bin/bash`. Créer une fois ce fichier, puis commencer **chaque** bloc de commandes par `. /tmp/mca-375-env.sh` (les blocs du plan le font déjà) : certains outils d'agent ne gardent pas l'environnement d'une commande à l'autre.

```bash
mkdir -p /tmp/mca-375-journaux
cat > /tmp/mca-375-env.sh <<'EOF'
export PATH=/opt/homebrew/bin:$PATH
export PYTHONDONTWRITEBYTECODE=1
unset MCA_TEST_CONTROLLER_IMAGE MCA_VENV_CONSOLE MCA_CHECK_PROCESSUS MCA_CHECK_CACHE_REFUSE MCA_ETAT_FICHIER
SIGNATURE="Co-Authored-By: TON NOM ET TON MODÈLE <noreply@ton-fournisseur>"
EOF
```

Remplacer la ligne `SIGNATURE=` par ta vraie signature (exemple de forme : `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`). Puis vérifier :

```bash
. /tmp/mca-375-env.sh
python3 -c 'import sys; assert sys.version_info >= (3, 11); print(sys.version.split()[0])'
command -v shellcheck
scutil --get LocalHostName
```

Attendu : une version de Python au moins égale à 3.11 (3.15.0 le jour du plan), `/opt/homebrew/bin/shellcheck`, `MacStudio1`. Autre chose : arrêt (§14).

Toutes les commandes de ce plan se lancent **hors de tout bac à sable** (réseau local vers la forge, écriture dans `/tmp`, sous-processus) : le prompt le dit, et le §14 dit quoi faire si une commande est refusée.

### 2.2 Ouvrir le ticket, sur `main`

Ces gestes ne se font que si le prompt reçu contient la phrase d'accord de l'utilisateur (elle commence par « J'autorise le passage d'MCA-375 dans present/ »). Sans elle : arrêt.

Le clone de suivi `/tmp/mca-375-suivi` a été créé par la première commande du prompt (`supervision.md` §4.2) : c'est là que ce plan a été lu. Il reste sur `main` pendant tout le lot.

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375-suivi && git pull -q --ff-only
git branch --show-current
ls -d issues/*/0375
grep -n '^labels:' issues/*/0375/issue.md
git ls-remote --heads origin 'mca-375*'
```

Attendu : `main` ; `issues/future/0375` ; `labels: [enhancement, question]` ; aucune branche `mca-375…` sur `origin`.

- Si l'issue est déjà dans `issues/present/0375` avec `labels: [enhancement, in progress]` : les trois gestes ci-dessous sont déjà faits, passer au §2.3.
- Si une branche `mca-375…` existe déjà sur `origin` : c'est une reprise, voir §14.
- Toute autre réponse : arrêt (§14).

Geste 1, l'accord cité et l'étiquette `question` retirée (la phrase entre guillemets est celle du prompt, mot pour mot) :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375-suivi
printf '\n## %s — utilisateur\n\n%s\n' "$(date '+%Y-%m-%d %H:%M')" "« J'autorise le passage d'MCA-375 dans present/ et l'exécution du lot A de son plan (conseil de mise à jour des images locales après le verdict d'échec du contrôle complet), avec ses tests, ses documents et ses preuves P1 et P2, et rien d'autre. »" >> issues/future/0375/comments.md
sed -i '' 's/^labels: \[enhancement, question\]$/labels: [enhancement]/' issues/future/0375/issue.md
grep -n '^labels:' issues/future/0375/issue.md
python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && git add issues/future/0375 && git commit -q -m "MCA-375 : accord d'exécution cité, étiquette question retirée" -m "$SIGNATURE" && git push -q && git log -1 --format='%h %s'
```

Attendu : `labels: [enhancement]`, puis la ligne du commit.

Geste 2, le déplacement, seul dans son commit (`PROJECT_RULES.md` §4.1) :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375-suivi
git mv issues/future/0375 issues/present/0375 && git status --short | grep -vc '^R'
git commit -q -m "MCA-375 : issue déplacée de future/ à present/" -m "$SIGNATURE" && git push -q && git log -1 --format='%h %s'
```

Attendu : `0` (toutes les lignes de `git status --short` commencent par `R`, des renommages purs), puis la ligne du commit.

Geste 3, l'étiquette `in progress` :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375-suivi
sed -i '' 's/^labels: \[enhancement\]$/labels: [enhancement, in progress]/' issues/present/0375/issue.md
grep -n '^labels:' issues/present/0375/issue.md
python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && git commit -q -am "MCA-375 : étiquette in progress" -m "$SIGNATURE" && git push -q && git log -1 --format='%h %s'
git status --short; git log @{u}.. --oneline
```

Attendu : `labels: [enhancement, in progress]`, la ligne du commit, puis rien (tout est poussé).

### 2.3 Le clone de travail et la branche

```bash
. /tmp/mca-375-env.sh
test ! -e /tmp/mca-375 || echo "STOP : /tmp/mca-375 existe déjà"
git clone -q https://github.com/brainztorm/mca.git /tmp/mca-375 && cd /tmp/mca-375
test -d issues/present/0375 && echo "ticket dans present : oui"
git switch -q -c mca-375-conseil-images && git push -q -u origin mca-375-conseil-images
git branch -vv | grep '^\*'
```

Attendu : `ticket dans present : oui`, puis une ligne `* mca-375-conseil-images … [origin/mca-375-conseil-images] …`.

À partir d'ici : le code se modifie **seulement** dans `/tmp/mca-375` ; `/tmp/mca-375-suivi` reste sur `main` et ne reçoit que l'entrée du fil (§12).

### 2.4 Le relevé de départ

Avant toute modification, les deux contrôles que ce ticket touche doivent être verts :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
code/tests/test_download_script_helpers.sh > /tmp/mca-375-journaux/depart-script.log 2>&1; echo "EXIT=$?"; tail -1 /tmp/mca-375-journaux/depart-script.log
PYTHONPATH=code/tests python3 -m unittest test_lancer_controles 2>&1 | tail -3
```

Attendu (mesuré le jour du plan, dans un clone neuf) : `EXIT=0` puis `OK` (7 s) ; `Ran 56 tests in …`, une ligne vide, `OK` (16 s). Un rouge ici n'est pas causé par ce ticket : arrêt (§14).

## 3. Étape 1 — les tests du lanceur, vus en échec

Fichier : `code/tests/test_lancer_controles.py`. Ancre : la ligne `class EtatDuMacTests(AvecOutil):` (ligne 202).

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
grep -c '^class EtatDuMacTests(AvecOutil):$' code/tests/test_lancer_controles.py
```

Attendu : `1`. Insérer la classe ci-dessous **juste avant** cette ligne, en laissant deux lignes vides entre la fin de la nouvelle classe et `class EtatDuMacTests`. Rien d'autre ne change dans ce fichier (`os` et `shlex` y sont déjà importés).

```python
class ConseilCacheTests(AvecOutil):
    """MCA-375 : après le verdict d'échec du contrôle complet, le conseil de mise à jour des images locales s'affiche une seule fois quand un
    contrôle a créé le fichier témoin dont le lanceur lui donne le chemin (MCA_CHECK_CACHE_REFUSE). Faux contrôles : aucun vrai cache n'est lu."""

    VERDICT = "AU MOINS UN CONTRÔLE EN ÉCHEC"
    CONSEIL = ["Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh",
               "(Internet nécessaire ; peut télécharger ou reconstruire des images)"]
    REFUS = ': > "$MCA_CHECK_CACHE_REFUSE"; echo detail-du-refus; exit 1'      # faux contrôle du cache : lève le signal, puis échoue
    AUTRE = "echo moteur-indisponible; exit 2"                                    # faux contrôle sans rapport avec le cache

    def test_cache_refuse_le_conseil_suit_le_verdict_une_seule_fois(self):
        for sequentiel in (False, True):
            with self.subTest(sequentiel=sequentiel):
                code, sortie = self.lancer("--shell", "Cache", self.REFUS, "--shell", "Bon", "true", sequentiel=sequentiel)
                self.assertEqual(code, 1, sortie)
                self.assertEqual(sortie.strip().splitlines()[-3:], [self.VERDICT, *self.CONSEIL], sortie)
                self.assertEqual([sortie.count(ligne) for ligne in self.CONSEIL], [1, 1], sortie)
                self.assertIn("detail-du-refus", sortie)
                self.assertIn("  ÉCHEC  Cache", sortie)
                self.assertIn("  OK  Bon", sortie)
                self.assertEqual(sortie.count("ÉCHEC IMMÉDIAT"), 0 if sequentiel else 1, sortie)

    def test_cache_refuse_et_autre_echec_le_conseil_s_affiche_et_l_autre_echec_reste(self):
        for sequentiel in (False, True):
            with self.subTest(sequentiel=sequentiel):
                code, sortie = self.lancer("--shell", "Cache", self.REFUS, "--shell", "Moteur", self.AUTRE, sequentiel=sequentiel)
                self.assertEqual(code, 1, sortie)
                self.assertEqual(sortie.strip().splitlines()[-3:], [self.VERDICT, *self.CONSEIL], sortie)
                self.assertEqual([sortie.count(ligne) for ligne in self.CONSEIL], [1, 1], sortie)
                self.assertIn("moteur-indisponible", sortie)
                self.assertIn("  ÉCHEC  Moteur", sortie)
                self.assertIn("  ÉCHEC  Cache", sortie)

    def test_echec_sans_rapport_avec_le_cache_aucun_conseil(self):
        for sequentiel in (False, True):
            with self.subTest(sequentiel=sequentiel):
                code, sortie = self.lancer("--shell", "Moteur", self.AUTRE, "--shell", "Bon", "true", sequentiel=sequentiel)
                self.assertEqual(code, 1, sortie)
                self.assertEqual(sortie.strip().splitlines()[-1], self.VERDICT, sortie)
                for ligne in self.CONSEIL:
                    self.assertNotIn(ligne, sortie)

    def test_signal_leve_mais_verdict_vert_aucun_conseil(self):
        for sequentiel in (False, True):
            with self.subTest(sequentiel=sequentiel):
                code, sortie = self.lancer("--shell", "Cache", ': > "$MCA_CHECK_CACHE_REFUSE" && test -f "$MCA_CHECK_CACHE_REFUSE"',
                                          sequentiel=sequentiel)
                self.assertEqual(code, 0, sortie)                                  # le faux contrôle ne réussit que s'il a vraiment créé le témoin
                self.assertEqual(sortie.strip().splitlines()[-1], "TOUS LES CONTRÔLES SONT VERTS", sortie)
                for ligne in self.CONSEIL:
                    self.assertNotIn(ligne, sortie)

    def test_un_signal_herite_n_est_ni_lu_ni_modifie_et_rien_ne_reste(self):
        herite = os.path.join(self.racine, "temoin-herite")
        recu = os.path.join(self.racine, "recu.txt")
        self.ecrire("temoin-herite", "laissé par l'appelant")
        for sequentiel in (False, True):
            with self.subTest(sequentiel=sequentiel):
                code, sortie = self.lancer("--shell", "Moteur", f'printf %s "$MCA_CHECK_CACHE_REFUSE" > {shlex.quote(recu)}; exit 2',
                                          sequentiel=sequentiel, env=dict(self.env, MCA_CHECK_CACHE_REFUSE=herite))
                self.assertEqual(code, 1, sortie)
                self.assertEqual(sortie.strip().splitlines()[-1], self.VERDICT, sortie)    # le témoin hérité existe, mais il n'est pas lu
                for ligne in self.CONSEIL:
                    self.assertNotIn(ligne, sortie)
                with open(recu, encoding="utf-8") as f:
                    chemin = f.read()
                self.assertTrue(os.path.isabs(chemin), f"chemin de témoin reçu par le contrôle : {chemin!r}")
                self.assertNotEqual(chemin, herite)                                        # le lanceur a posé son propre chemin
                self.assertFalse(os.path.exists(os.path.dirname(chemin)), chemin)          # son dossier jetable a disparu avec lui
                with open(herite, encoding="utf-8") as f:
                    self.assertEqual(f.read(), "laissé par l'appelant")                     # celui de l'appelant est intact
```

Ce que couvre chaque test (numéros de `specification.md` §6) : le premier, T1 (parallèle) et T2 (`--sequentiel`) ; le deuxième, T3 ; le troisième, T4 ; le quatrième, T5 ; le cinquième, T6.

Voir le rouge :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
PYTHONPATH=code/tests python3 -m unittest -v test_lancer_controles.ConseilCacheTests > /tmp/mca-375-journaux/rouge-lanceur.log 2>&1; echo "EXIT=$?"
grep -E '^(Ran |FAILED|OK)' /tmp/mca-375-journaux/rouge-lanceur.log
grep -c '^FAIL: ' /tmp/mca-375-journaux/rouge-lanceur.log
grep -c '^ERROR: ' /tmp/mca-375-journaux/rouge-lanceur.log
grep ' \.\.\. ok$' /tmp/mca-375-journaux/rouge-lanceur.log | cut -c1-60
```

Attendu (mesuré le jour du plan contre le lanceur non modifié) : `EXIT=1` ; `Ran 5 tests in …` ; `FAILED (failures=8)` ; `8` ; `0` ; une seule ligne `ok`, celle de `test_echec_sans_rapport_avec_le_cache_aucun_conseil`.

- Ce test-là est vert avant le code, et c'est normal : il vérifie une absence de conseil. Son utilité est prouvée à l'étape 8 (mutant).
- S'il y a des `ERROR` (erreur de syntaxe, nom inconnu) : ta copie de la classe diffère du plan. Compare-la au plan, corrige ta copie, rejoue. Ne modifie pas le sens d'un test.
- Tout autre résultat : arrêt (§14).

## 4. Étape 2 — le lanceur

Fichier : `code/mca/tools/lancer_controles.py`. Cinq modifications, de haut en bas. Vérifier d'abord les ancres :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
F=code/mca/tools/lancer_controles.py
grep -c 'coupe le relevé (mesure de son coût)\.$' "$F"
grep -c '^import ast$' "$F"
grep -c '^SCRIPT_SHELL = ' "$F"
grep -c '^def main(argv=None):$' "$F"
grep -c '^    verrou = prendre_verrou()$' "$F"
grep -c '^    print("AU MOINS UN CONTRÔLE EN ÉCHEC")$' "$F"
```

Attendu : six fois `1`.

**Modification 1, l'en-tête.** La chaîne de documentation du début du fichier se termine par la ligne `des tests pour équilibrer les paquets). `MCA_CARTE=0` coupe le relevé (mesure de son coût).` (ligne 16), suivie de la ligne `"""`. Entre les deux, insérer une ligne vide puis ce paragraphe :

```text
Conseil de mise à jour des images locales (MCA-375) : quand le contrôle complet finit sur `AU MOINS UN CONTRÔLE EN ÉCHEC` et que le contrôle
du cache réel (`code/tests/test_download_script_helpers.sh`, fonction `controle_cache_reel`) a refusé `.local/offline-images/`, deux lignes
suivent le verdict, une seule fois, sur la sortie standard : la commande `bin/offline_images_download_script_kiac_mca.sh` et sa précision.
Rien n'est lancé : c'est un conseil. Le signal est un fichier témoin : après la prise du verrou, le lanceur crée un dossier jetable dans le
dossier temporaire du système, donne le chemin du témoin à ses contrôles par `MCA_CHECK_CACHE_REFUSE` et supprime le dossier à sa sortie.
Cette variable est interne : le lanceur la repose à chaque lancement, sans jamais lire la valeur héritée (ni celle de l'utilisateur, ni celle
d'un contrôle complet qui l'entoure quand un test lance un lanceur). Aucun conseil en contrôle ciblé, sur un verdict vert ou après une interruption.
```

**Modification 2, l'import.** Juste après la ligne `import ast`, ajouter la ligne :

```python
import atexit
```

**Modification 3, les constantes.** Juste après la ligne qui commence par `SCRIPT_SHELL = ` (ligne 49), ajouter ces trois lignes :

```python
VARIABLE_TEMOIN_CACHE = "MCA_CHECK_CACHE_REFUSE"   # variable interne : chemin du fichier témoin donné aux contrôles (MCA-375)
CONSEIL_CACHE = ("Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh\n"
                 "(Internet nécessaire ; peut télécharger ou reconstruire des images)")
```

**Modification 4, les deux fonctions.** Juste avant la ligne `def main(argv=None):`, insérer ces deux fonctions, en gardant deux lignes vides avant chaque `def` :

```python
def poser_temoin_cache():
    """Donne aux contrôles de ce lancement le chemin d'un fichier témoin, dans un dossier jetable supprimé à la sortie du lanceur (MCA-375).
    Le chemin est toujours reposé : une valeur héritée (utilisateur, contrôle complet qui entoure un lanceur lancé par un test) n'est jamais lue."""
    dossier = tempfile.mkdtemp(prefix="mca-check-")
    atexit.register(shutil.rmtree, dossier, ignore_errors=True)
    temoin = os.path.join(dossier, "cache-refuse")
    os.environ[VARIABLE_TEMOIN_CACHE] = temoin
    return temoin


def afficher_conseil_cache(temoin):
    """Après le verdict d'échec du contrôle complet : le conseil, une seule fois, si le contrôle du cache réel a créé le témoin (MCA-375)."""
    if os.path.exists(temoin):
        print(CONSEIL_CACHE)
```

**Modification 5, deux lignes dans `main`.** Juste après la ligne `    verrou = prendre_verrou()`, ajouter, avec la même indentation de quatre espaces :

```python
    temoin_cache = poser_temoin_cache()
```

Et juste après la ligne `    print("AU MOINS UN CONTRÔLE EN ÉCHEC")` (la dernière du fichier avant `    return 1`), ajouter :

```python
    afficher_conseil_cache(temoin_cache)
```

Ne rien changer d'autre : ni la fonction `lancer_cible` (le contrôle ciblé n'affiche jamais le conseil), ni la ligne `print(f"AU MOINS UN CONTRÔLE EN ÉCHEC : verrou …` de `prendre_verrou`, ni le verdict vert.

Vérifier la forme, puis voir le vert :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
F=code/mca/tools/lancer_controles.py
python3 -c "import ast, sys; ast.parse(open(sys.argv[1], encoding='utf-8').read()); print('syntaxe ok')" "$F"
grep -n -A1 '^    verrou = prendre_verrou()$' "$F"
grep -n -A2 '^    print("AU MOINS UN CONTRÔLE EN ÉCHEC")$' "$F"
grep -c 'poser_temoin_cache\|afficher_conseil_cache' "$F"
PYTHONPATH=code/tests python3 -m unittest test_lancer_controles.ConseilCacheTests 2>&1 | tail -3
PYTHONPATH=code/tests python3 -m unittest test_lancer_controles 2>&1 | tail -3
```

Attendu : `syntaxe ok` ; la ligne `temoin_cache = poser_temoin_cache()` sous `verrou = prendre_verrou()` ; les lignes `afficher_conseil_cache(temoin_cache)` puis `return 1` sous le verdict ; `4` ; `Ran 5 tests in …` puis `OK` ; `Ran 61 tests in …` puis `OK` (les 56 d'avant et les 5 nouveaux ; les tests existants des verdicts, T9, n'ont pas été modifiés et restent verts).

## 5. Étape 3 — les tests du script du cache, vus en échec

Fichier : `code/tests/test_download_script_helpers.sh`. Ancre : la ligne `rm -rf "${CACHE_JETABLE:?}"` (ligne 239).

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
grep -cF 'rm -rf "${CACHE_JETABLE:?}"' code/tests/test_download_script_helpers.sh
```

Attendu : `1`. Insérer les onze lignes ci-dessous **juste avant** cette ligne (donc après le cas « cache présent sans archive à jour », qui a créé le dossier `$CACHE_JETABLE/present`) :

```bash
# MCA-375 : le témoin du lanceur n'est créé que par un refus, jamais pour un cache absent, et rien ne s'écrit quand aucun témoin n'est donné.
# Chaque cas donne son propre témoin, ou aucun : celui du lanceur qui joue ce script n'est jamais touché par ces cas simulés. Le piège ERR,
# hérité du script de préparation chargé plus haut, est retiré dans chaque sous-shell : un refus attendu n'est pas une préparation interrompue.
TEMOIN="$CACHE_JETABLE/temoin"
RC_CACHE=0; OUT_CACHE="$(trap - ERR; MCA_CHECK_CACHE_REFUSE="$TEMOIN" controle_cache_reel "$CACHE_JETABLE/present")" || RC_CACHE=$?
[ "$RC_CACHE" -eq 1 ] && [ -f "$TEMOIN" ] && echo "  ok  cache refusé : code 1 et témoin du lanceur créé" || { echo "  KO  cache refusé : code $RC_CACHE ou témoin absent $OUT_CACHE"; FAIL=1; }
rm -f "$TEMOIN"
RC_CACHE=0; OUT_CACHE="$(trap - ERR; MCA_CHECK_CACHE_REFUSE="$TEMOIN" controle_cache_reel "$CACHE_JETABLE/absent")" || RC_CACHE=$?
[ "$RC_CACHE" -eq 0 ] && [ ! -e "$TEMOIN" ] && echo "  ok  cache absent : code 0 et aucun témoin" || { echo "  KO  cache absent : code $RC_CACHE ou témoin créé $OUT_CACHE"; FAIL=1; }
OUT_CACHE="$(trap - ERR; unset MCA_CHECK_CACHE_REFUSE; RC=0; controle_cache_reel "$CACHE_JETABLE/present" >/dev/null || RC=$?; echo "code=$RC")" || true
[ "$OUT_CACHE" = "code=1" ] && [ ! -e "$TEMOIN" ] && echo "  ok  cache refusé sans témoin donné (script lancé seul) : code 1, rien n'est écrit" || { echo "  KO  cache refusé sans témoin donné : $OUT_CACHE"; FAIL=1; }
```

Ce que couvre chaque cas : le premier, T7 ; le deuxième, T8 ; le troisième, T7 bis, ajouté par `design.md` §4 (le script lancé seul, variable absente, ne s'interrompt pas et n'écrit rien).

Voir le rouge (la fonction `controle_cache_reel` n'existe pas encore) :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
/bin/bash -n code/tests/test_download_script_helpers.sh; echo "SYNTAXE=$?"
code/tests/test_download_script_helpers.sh > /tmp/mca-375-journaux/rouge-script.log 2>&1; echo "EXIT=$?"
tail -1 /tmp/mca-375-journaux/rouge-script.log
grep '^  KO  ' /tmp/mca-375-journaux/rouge-script.log
grep -c 'controle_cache_reel: command not found' /tmp/mca-375-journaux/rouge-script.log
```

Attendu (formes mesurées le jour du plan, §16) : `SYNTAXE=0` ; `EXIT=1` ; `ÉCHEC` ; trois lignes `KO` :

```text
  KO  cache refusé : code 127 ou témoin absent 
  KO  cache absent : code 127 ou témoin créé 
  KO  cache refusé sans témoin donné : code=127
```

puis `3`. Tout autre résultat : arrêt (§14).

## 6. Étape 4 — le script du cache

Même fichier. Ancre : la ligne `controle_archives_locales .local/offline-images || FAIL=1` (ligne 232), seul appel sur le vrai cache.

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
grep -c '^controle_archives_locales .local/offline-images || FAIL=1$' code/tests/test_download_script_helpers.sh
```

Attendu : `1`. **Remplacer** cette ligne, et elle seule, par les dix lignes ci-dessous. La fonction `controle_archives_locales`, juste au-dessus, ne change pas ; les deux cas simulés existants, juste en dessous, non plus.

```bash
# Le vrai cache du dossier (MCA-375). Seul cet appel lève le signal du lanceur : en cas de refus, il crée le fichier témoin dont le lanceur a
# donné le chemin (MCA_CHECK_CACHE_REFUSE, variable interne, absente quand ce script est lancé seul), et le lanceur affiche alors, après
# son verdict d'échec, la commande de mise à jour des images. Les cas simulés plus bas ne doivent jamais lever ce signal.
controle_cache_reel() { # DOSSIER_CACHE : même sortie et même code que controle_archives_locales ; un refus crée en plus le témoin, s'il y en a un
    local RC=0
    controle_archives_locales "$1" || RC=$?
    if [ "$RC" -ne 0 ] && [ -n "${MCA_CHECK_CACHE_REFUSE:-}" ]; then : > "$MCA_CHECK_CACHE_REFUSE" || true; fi
    return "$RC"
}
controle_cache_reel .local/offline-images || FAIL=1
```

Trois points à ne pas « améliorer » :

- `${MCA_CHECK_CACHE_REFUSE:-}` avec `:-` : le script tourne sous `set -u`, et la variable est absente quand il est lancé seul. Sans `:-`, le script s'interromprait (c'est ce que vérifie T7 bis).
- `|| true` après la création du témoin : si le témoin ne peut pas être créé, le verdict du script ne change pas.
- Les commentaires ne citent aucun chemin de fichier du projet : la carte des tests lit les chemins cités dans les scripts.

Vérifier la forme, puis voir le vert :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
S=code/tests/test_download_script_helpers.sh
grep -c '^controle_archives_locales .local/offline-images || FAIL=1$' "$S"
grep -c '^controle_cache_reel .local/offline-images || FAIL=1$' "$S"
/bin/bash -n "$S"; echo "SYNTAXE=$?"
shellcheck "$S"; echo "SHELLCHECK=$?"
"$S" > /tmp/mca-375-journaux/vert-script.log 2>&1; echo "EXIT=$?"
tail -1 /tmp/mca-375-journaux/vert-script.log
grep -c '^  KO  ' /tmp/mca-375-journaux/vert-script.log
grep -E '^  ok  cache (refusé|absent)' /tmp/mca-375-journaux/vert-script.log
grep -c 'préparation interrompue' /tmp/mca-375-journaux/vert-script.log
```

Attendu : `0` ; `1` ; `SYNTAXE=0` ; aucune ligne de `shellcheck` et `SHELLCHECK=0` ; `EXIT=0` ; `OK` ; `0` ; les trois lignes `ok` ci-dessous ; puis `1` (la ligne « préparation interrompue » qui existait déjà avant ce ticket, `design.md` §6 : les nouveaux cas n'en ajoutent pas).

```text
  ok  cache refusé : code 1 et témoin du lanceur créé
  ok  cache absent : code 0 et aucun témoin
  ok  cache refusé sans témoin donné (script lancé seul) : code 1, rien n'est écrit
```

Si `shellcheck` écrit un avertissement : ta copie diffère du plan (les formes du plan ont été vérifiées avec `shellcheck` 0.11.0 et le `.shellcheckrc` du projet). Compare, corrige ta copie. N'ajoute jamais de `# shellcheck disable=`.

## 7. Étape 5 — les documents

### 7.1 `docs/testing/strategy.md` : un paragraphe ajouté

Ancre : le paragraphe d'une seule ligne qui commence par `Un contrôle qui échoue s'annonce aussitôt` (ligne 10).

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
grep -c "^Un contrôle qui échoue s'annonce aussitôt" docs/testing/strategy.md
```

Attendu : `1`. Juste **après** ce paragraphe, insérer une ligne vide puis le texte ci-dessous, de sorte qu'une ligne vide le sépare aussi du paragraphe suivant (« Le contrôle `CheckAllTests`… »). Le texte à insérer va de `Quand le contrôle complet` à `(tail -3 "$L").` ; il contient un bloc de code de trois lignes, à garder tel quel avec ses lignes de trois accents graves.

````text
Quand le contrôle complet finit sur `AU MOINS UN CONTRÔLE EN ÉCHEC` et que le contrôle d'intégrité du cache d'images (`code/tests/test_download_script_helpers.sh`) a refusé le cache du dossier (`.local/offline-images/` existe, et l'archive d'une image construite sur place manque ou ne correspond plus aux sources), deux lignes suivent le verdict, une seule fois, en parallèle comme avec `--sequentiel` :

```text
AU MOINS UN CONTRÔLE EN ÉCHEC
Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh
(Internet nécessaire ; peut télécharger ou reconstruire des images)
```

C'est un conseil : le contrôle ne lance pas cette commande, ne télécharge rien, ne construit rien et ne démarre pas le moteur de conteneurs. Il ne s'affiche pas pour un cache conforme, pour un clone sans cache (« non vérifiable »), pour les caches simulés par les tests, pour un échec sans rapport avec le cache, en contrôle ciblé, ni quand le script de test est lancé seul. Il ne promet pas de réparer une panne du moteur de conteneurs, ni une archive illisible ou qui n'est pas en arm64 : la commande s'arrête sur une telle archive sans la remplacer. Les détails du refus (lignes `KO  archive périmée : …`) restent affichés dans le bloc du contrôle en échec. Le filtre `grep` des journaux (`AGENTS.md` §3) ne retient pas ces deux lignes : elles se lisent à la fin du journal (`tail -3 "$L"`).
````

### 7.2 `docs/testing/strategy.md` : un commentaire précisé

Ancre : le morceau de texte `(il échoue toujours si le dossier existe et qu'une archive est périmée)` (ligne 99, dans un bloc de code, sur une ligne de commentaire qui commence par `# `).

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
grep -c "(il échoue toujours si le dossier existe et qu'une archive est périmée)" docs/testing/strategy.md
```

Attendu : `1`. Remplacer ce morceau, et lui seul, par :

```text
(il échoue toujours si le dossier existe et qu'une archive est périmée : le contrôle complet affiche alors, après son verdict d'échec, la commande de mise à jour des images)
```

Le reste de la ligne (`, et une préparation impossible des tests d'écran fait échouer le contrôle.`) ne change pas.

### 7.3 `docs/manuals/commands/all-commands.md` : une phrase ajoutée

Ce fichier est lu par la console : il se traite comme du code. Ancre : la phrase `` Dernière ligne attendue : `TOUS LES CONTRÔLES SONT VERTS` (code 0). `` dans la très longue ligne du tableau qui décrit `bin/check_all.sh` (ligne 649).

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
grep -c 'Dernière ligne attendue : `TOUS LES CONTRÔLES SONT VERTS` (code 0)\.' docs/manuals/commands/all-commands.md
```

Attendu : `1`. Juste **après** cette phrase et son point, sur la même ligne, insérer une espace puis ce texte (une seule ligne, sans retour à la ligne, sans barre verticale) :

```text
En cas d'échec, le verdict est `AU MOINS UN CONTRÔLE EN ÉCHEC` (code 1) ; si le cache d'images du dossier (`.local/offline-images/`) a été refusé parce qu'il ne correspond plus aux sources, deux lignes suivent ce verdict, une seule fois : `Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh` puis `(Internet nécessaire ; peut télécharger ou reconstruire des images)` ; c'est un conseil, rien n'est lancé (détail : `docs/testing/strategy.md`).
```

La phrase suivante de la ligne (`Un seul `bin/check_all.sh` à la fois sur la machine…`) reste où elle est, séparée du texte ajouté par une espace.

### 7.4 Vérifier les documents

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
grep -c 'Mettre à jour les images locales via : bin/offline_images_download_script_kiac_mca.sh' docs/testing/strategy.md docs/manuals/commands/all-commands.md
grep -c '(Internet nécessaire ; peut télécharger ou reconstruire des images)' docs/testing/strategy.md docs/manuals/commands/all-commands.md
grep -c "le contrôle complet affiche alors, après son verdict d'échec, la commande de mise à jour des images" docs/testing/strategy.md
git diff --stat -- docs | tail -1
grep '^| `bin/check_all.sh` | \*\*Point' docs/manuals/commands/all-commands.md | tr -cd '|' | wc -c
git show HEAD:docs/manuals/commands/all-commands.md | grep '^| `bin/check_all.sh` | \*\*Point' | tr -cd '|' | wc -c
grep -rln "AU MOINS UN CONTRÔLE EN ÉCHEC" --include='*.md' README.md AGENTS.md docs .claude
```

Attendu : `1` pour chacun des deux fichiers, deux fois ; `1` ; `2 files changed, …` ; deux nombres **identiques** (la ligne du tableau garde le même nombre de barres verticales : la phrase ajoutée n'a pas créé de colonne) ; puis exactement `docs/testing/strategy.md` et `docs/manuals/commands/all-commands.md`.

Aucun autre document n'est à modifier : la recherche de la skill `doc-check` a été faite pour ce plan (§16). L'en-tête du lanceur a été mis à jour à l'étape 2.

## 8. Étape 6 — les contrôles touchés

Tout le lot A se vérifie par ces commandes, et par elles seules (`AGENTS.md` §3 : pendant le travail, seulement ce qui est touché) :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
/bin/bash -n code/tests/test_download_script_helpers.sh; echo "1 SYNTAXE=$?"
shellcheck code/tests/test_download_script_helpers.sh; echo "2 SHELLCHECK=$?"
code/tests/test_download_script_helpers.sh > /tmp/mca-375-journaux/controle-script.log 2>&1; echo "3 EXIT=$? $(tail -1 /tmp/mca-375-journaux/controle-script.log)"
PYTHONPATH=code/tests python3 -m unittest test_lancer_controles > /tmp/mca-375-journaux/controle-lanceur.log 2>&1; echo "4 EXIT=$? $(tail -3 /tmp/mca-375-journaux/controle-lanceur.log | tr '\n' ' ')"
PYTHONPATH=code/tests python3 -m unittest test_check_all_cibles test_carte_des_tests test_console_catalogue > /tmp/mca-375-journaux/controle-autres.log 2>&1; echo "5 EXIT=$? $(tail -3 /tmp/mca-375-journaux/controle-autres.log | tr '\n' ' ')"
python3 code/mca/tools/check_project_rules.py | tail -1
git diff --check; echo "7 DIFF=$?"
NB="$(printf '\302\240')"; NN="$(printf '\342\200\257')"; git diff --name-only | while read -r F; do echo "$F : $(grep -c "$NB\|$NN" "$F")"; done
git status --short
```

Attendu :

1. `1 SYNTAXE=0`
2. `2 SHELLCHECK=0`, sans aucune ligne d'avertissement avant
3. `3 EXIT=0 OK`
4. `4 EXIT=0 Ran 61 tests in …  OK`
5. `5 EXIT=0 Ran 97 tests in …  OK` (29 + 29 + 39 le jour du plan ; ce qui compte : `EXIT=0` et `OK`)
6. `RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours)`
7. aucune ligne, puis `7 DIFF=0`
8. cinq lignes, une par fichier modifié, chacune finissant par ` : 0` (aucune espace insécable)
9. exactement cinq lignes, chacune ` M ` suivie d'un des cinq fichiers du §0.2

`test_console_ui` (tests d'écran) n'est pas joué ici : il est joué en entier par le contrôle complet du lot B (`design.md` §4, point 8).

## 9. Étape 7 — le commit et la poussée

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
git branch --show-current
git add code/tests/test_lancer_controles.py code/mca/tools/lancer_controles.py code/tests/test_download_script_helpers.sh docs/testing/strategy.md docs/manuals/commands/all-commands.md
git status --short
M="MCA-375 : conseil de mise à jour des images après le verdict d'échec"; n=$(printf '%s' "$M" | wc -m); [ "$n" -le 72 ] && git commit -q -m "$M" -m "Après AU MOINS UN CONTRÔLE EN ÉCHEC, le contrôle complet donne une fois la commande de mise à jour des images quand le cache réel est refusé : fichier témoin posé par le lanceur, créé par le contrôle du cache. Tests, stratégie de tests et manuel des commandes à jour." -m "$SIGNATURE" || echo "COMMIT REFUSÉ ($n)"
git push -q; git status --short; git log @{u}.. --oneline; git log -1 --format='%H %s'
```

Attendu : `mca-375-conseil-images` ; cinq lignes `M  …` ; aucun « COMMIT REFUSÉ » ; puis rien pour `git status --short` et `git log @{u}..` ; puis l'identifiant complet du commit et son sujet. **Noter cet identifiant** : c'est le « commit livré » des preuves et du compte rendu.

## 10. Étape 8 — l'épreuve du mutant

Deux familles de tests vérifient une **absence** de conseil et sont donc vertes avant comme après le code : le test T4 (`test_echec_sans_rapport_avec_le_cache_aucun_conseil`) et les tests existants des verdicts (T9). Pour prouver qu'elles détecteraient un conseil affiché à tort, on fabrique un lanceur fautif **dans une copie jetable**, jamais dans le clone de travail :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375
MUTANT="$(mktemp -d /tmp/mca-375-mutant.XXXXXX)" && git archive HEAD | tar -x -C "$MUTANT"
sed -i '' 's/^    if os.path.exists(temoin):$/    if True:/' "$MUTANT/code/mca/tools/lancer_controles.py"
grep -c '^    if True:$' "$MUTANT/code/mca/tools/lancer_controles.py"
( cd "$MUTANT" && PYTHONPATH=code/tests python3 -m unittest test_lancer_controles.ConseilCacheTests test_lancer_controles.VerdictTests > /tmp/mca-375-journaux/mutant.log 2>&1; echo "EXIT=$?" )
tail -1 /tmp/mca-375-journaux/mutant.log
grep -c '^FAIL: test_echec_sans_rapport_avec_le_cache_aucun_conseil' /tmp/mca-375-journaux/mutant.log
grep -c '^FAIL: test_un_echec_est_signale_avec_sa_sortie_en_entier_et_un_code_non_nul' /tmp/mca-375-journaux/mutant.log
git status --short
```

Attendu : `1` (la copie est bien devenue fautive : elle affiche toujours le conseil après le verdict d'échec) ; `EXIT=1` ; une dernière ligne qui commence par `FAILED` ; un nombre au moins égal à `1` pour chacun des deux `grep -c` (par raisonnement : `2` et `1`, et `FAILED (failures=6)` ; ces nombres n'ont pas été mesurés, seul « au moins 1 » fait foi) ; puis rien pour `git status --short` (le clone de travail n'a pas été touché).

Si la dernière ligne est `OK` : les tests ne détectent pas un conseil affiché à tort. Arrêt (§14).

## 11. Étape 9 — les preuves réelles P2 et P1

Dans un troisième clone, fait pour la preuve, pris sur la branche poussée. Pour une reprise de supervision, utiliser le protocole avec un `TMPDIR` par passage décrit dans `supervision.md` §4.3, point 8. Le vrai lanceur y joue la vraie commande du contrôle du cache, celle que déclare `bin/check_all.sh`. Ces commandes prennent le verrou des contrôles de la machine : si un autre `bin/check_all.sh` tourne sur le Mac, elles l'attendent (message `un autre bin/check_all.sh est en cours : attente…`) ; c'est normal, il suffit d'attendre.

```bash
. /tmp/mca-375-env.sh
test ! -e /tmp/mca-375-preuve || echo "STOP : /tmp/mca-375-preuve existe déjà"
git clone -q -b mca-375-conseil-images https://github.com/brainztorm/mca.git /tmp/mca-375-preuve && cd /tmp/mca-375-preuve
git rev-parse HEAD
test ! -e .local/offline-images && echo "aucun cache dans ce clone"
CMD="$(sed -n "s/^CONTROLES+=(--shell \"Fonctions du script 1 (test_download_script_helpers.sh)\" '\(.*\)')\$/\1/p" bin/check_all.sh)"; printf '%s\n' "$CMD"
```

Attendu : l'identifiant du commit livré (étape 7) ; `aucun cache dans ce clone` ; puis exactement :

```text
code/tests/test_download_script_helpers.sh | tee /dev/stderr | tail -1 | grep -qx "OK"
```

**P2, cache absent : vert, aucun conseil.**

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375-preuve
CMD="$(sed -n "s/^CONTROLES+=(--shell \"Fonctions du script 1 (test_download_script_helpers.sh)\" '\(.*\)')\$/\1/p" bin/check_all.sh)"
python3 code/mca/tools/lancer_controles.py --racine "$PWD" --shell "Fonctions du script 1 (test_download_script_helpers.sh)" "$CMD" > /tmp/mca-375-journaux/p2.log 2>&1; echo "EXIT=$?"
tail -1 /tmp/mca-375-journaux/p2.log
grep -c 'Mettre à jour les images locales' /tmp/mca-375-journaux/p2.log
```

Attendu : `EXIT=0` ; `TOUS LES CONTRÔLES SONT VERTS` ; `0`.

**P1, cache refusé : verdict puis conseil, une seule fois, en parallèle puis avec `--sequentiel`.** Le dossier de cache créé ici est vide et n'existe que dans le clone de preuve.

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375-preuve
mkdir -p .local/offline-images && ls -A .local/offline-images | wc -l
CMD="$(sed -n "s/^CONTROLES+=(--shell \"Fonctions du script 1 (test_download_script_helpers.sh)\" '\(.*\)')\$/\1/p" bin/check_all.sh)"
python3 code/mca/tools/lancer_controles.py --racine "$PWD" --shell "Fonctions du script 1 (test_download_script_helpers.sh)" "$CMD" > /tmp/mca-375-journaux/p1-parallele.log 2>&1; echo "EXIT=$?"
tail -3 /tmp/mca-375-journaux/p1-parallele.log
grep -c 'Mettre à jour les images locales via' /tmp/mca-375-journaux/p1-parallele.log
grep -c 'KO  archive périmée' /tmp/mca-375-journaux/p1-parallele.log
grep -c 'ÉCHEC IMMÉDIAT' /tmp/mca-375-journaux/p1-parallele.log
python3 code/mca/tools/lancer_controles.py --racine "$PWD" --sequentiel --shell "Fonctions du script 1 (test_download_script_helpers.sh)" "$CMD" > /tmp/mca-375-journaux/p1-sequentiel.log 2>&1; echo "EXIT=$?"
tail -3 /tmp/mca-375-journaux/p1-sequentiel.log
grep -c 'Mettre à jour les images locales via' /tmp/mca-375-journaux/p1-sequentiel.log
grep -c 'KO  archive périmée' /tmp/mca-375-journaux/p1-sequentiel.log
git status --short
```

Attendu : `0` (dossier vide) ; puis, pour le passage en parallèle : `EXIT=1`, les trois lignes du §0.1 exactement, `1`, `3`, `1` ; pour le passage séquentiel : `EXIT=1`, les trois mêmes lignes, `1`, `3` ; puis rien pour `git status --short`.

Les trois lignes `KO  archive périmée` sont celles du contrôleur, de ci-tools et de repair-node (mesuré le jour du plan avec un cache vide, §16). Ne pas supprimer le dossier de cache du clone de preuve ; laisser `/tmp/mca-375-preuve` en place.

Si le conseil manque, s'affiche deux fois, ou n'est pas à la fin : arrêt (§14), sans rien corriger.

## 12. Étape 10 — le compte rendu au fil, sur `main`

L'entrée s'écrit une seule fois, à la fin du lot (ou à un arrêt, §14), dans le clone de suivi. La rédiger d'abord dans `/tmp/mca-375-journaux/entree.md`, puis l'ajouter au fil :

```bash
. /tmp/mca-375-env.sh && cd /tmp/mca-375-suivi && git pull -q --ff-only
printf '\n' >> issues/present/0375/comments.md && cat /tmp/mca-375-journaux/entree.md >> issues/present/0375/comments.md
python3 code/mca/tools/check_project_rules.py | grep -q CONFORMES && git diff --check && git add issues/present/0375/comments.md && git commit -q -m "MCA-375 : compte rendu d'exécution du lot A" -m "$SIGNATURE" && git push -q && git log -1 --format='%h %s'
git status --short; git log @{u}.. --oneline
```

Forme de l'entrée (`PROJECT_RULES.md` §4.4 et §4.6) :

- première ligne : `## AAAA-MM-JJ HH:MM — <ton nom> (<ton modèle>, exécution)`, avec la sortie de `date '+%Y-%m-%d %H:%M'` ;
- **un paragraphe = une seule ligne**, une ligne vide entre deux paragraphes ; pas de liste à puces sur plusieurs niveaux, pas de tableau large ;
- jamais de chemin `issues/…` suivi d'un numéro, jamais `#` suivi d'un numéro, jamais `@` suivi d'un nom ; aucun secret ;
- jamais la lettre T ou la lettre D collée à deux chiffres : le contrôle des règles y voit une ancienne référence et refuse le fil. Les tests se citent T1 à T9 et « T7 bis » ; pour `git log @{u}..`, écrire en mots « rien à pousser » ;
- chaque vérification s'écrit « commande → résultat ».

Contenu obligatoire, dans cet ordre :

1. Le banc : `scutil --get LocalHostName`, les trois dossiers sous `/tmp`, la branche, l'identifiant complet du commit livré.
2. Le relevé de départ (§2.4).
3. Le rouge des tests du lanceur (§3) : `Ran 5 tests`, `FAILED (failures=8)`, le seul test vert.
4. Le vert après le lanceur (§4) : `Ran 5 tests`, `OK` ; `Ran 61 tests`, `OK`.
5. Le rouge des cas du script (§5) : `ÉCHEC`, les trois lignes `KO`.
6. Le vert après le script (§6) : `OK`, les trois lignes `ok`, `shellcheck` sans avertissement.
7. Les contrôles touchés (§8), ligne par ligne.
8. Le mutant (§10) : dernière ligne du journal et les deux nombres.
9. P2 puis P1 (§11) : pour chaque passage, la commande, `EXIT`, les dernières lignes recopiées, les nombres.
10. Chaque fichier modifié et pourquoi (les cinq du §0.2).
11. Ce qui n'a **pas** été fait : contrôle complet non lancé, `test_console_ui` non joué, preuve P3 non faite (lot B) ; aucune case d'« Attendu » cochée.
12. L'état de git : rien à commiter et rien à pousser dans `/tmp/mca-375` et `/tmp/mca-375-suivi`.
13. Tout défaut remarqué en chemin et non corrigé.

Le lot A s'arrête ici. Les cases d'« Attendu » ne se cochent pas au lot A.

## 13. Lot B — la validation finale, par le superviseur

Le lot B ne commence que si la vérification du lot A est entièrement conforme (`supervision.md` §4) et si l'utilisateur a autorisé, pour ce lot, la bascule temporaire de son dossier d'atelier (`supervision.md` §1.2). Il se fait sur MacStudio1, dans `/Users/fire/code/projects/arm/mca`, dont le cache d'images est conforme (`research.md` §6) : c'est la preuve P3.

### 13.1 Prérequis

```bash
cd /Users/fire/code/projects/arm/mca
scutil --get LocalHostName
git branch --show-current; git status --porcelain | wc -l
pgrep -fl 'check_all.sh|lancer_controles.py'
container system status | sed -n 2p
test -d .local/offline-images && echo "cache présent"
git fetch -q origin && git pull -q --ff-only
SHA_LIVRE="$(git rev-parse origin/mca-375-conseil-images)"; echo "$SHA_LIVRE"
git diff --quiet "$(git merge-base origin/main "$SHA_LIVRE")" origin/main -- . ':(exclude)issues' && echo "main n'a bougé que par le suivi"
```

Attendu : `MacStudio1` ; `main` et `0` ; aucune ligne de `pgrep` ; `status running` ; `cache présent` ; l'identifiant du commit livré, vérifié au lot A ; `main n'a bougé que par le suivi`.

- Atelier non propre, autre branche, ou autre contrôle en cours : arrêt, on le dit à l'utilisateur.
- Moteur arrêté : le démarrer par `container system start`, le noter, et le remettre dans l'état trouvé après le contrôle (`container system stop`).
- `main` a bougé ailleurs que dans `issues/` depuis le départ de la branche : l'arbre contrôlé ne serait pas celui de la fusion. Arrêt et question à l'utilisateur (reprendre `main` dans la branche est une fusion : son accord est nécessaire).

### 13.2 Le contrôle complet sur le commit livré, puis le retour sur `main`

```bash
cd /Users/fire/code/projects/arm/mca
export PATH=/opt/homebrew/bin:$PATH PYTHONDONTWRITEBYTECODE=1
unset MCA_TEST_CONTROLLER_IMAGE MCA_VENV_CONSOLE MCA_CHECK_PROCESSUS MCA_CHECK_CACHE_REFUSE
SHA_INIT="$(git rev-parse HEAD)"; SHA_LIVRE="$(git rev-parse origin/mca-375-conseil-images)"
git switch -q --detach "$SHA_LIVRE" && git log -1 --format='%H %s'
ETAT_JETABLE="$(mktemp /tmp/mca375-etat.XXXXXX)"; rm -f "$ETAT_JETABLE"
mkdir -p .local/state/validation-mca375; L="$PWD/.local/state/validation-mca375/check-all-${SHA_LIVRE:0:8}.log"
MCA_ETAT_FICHIER="$ETAT_JETABLE" bin/check_all.sh > "$L" 2>&1; RC=$?; rm -f "$ETAT_JETABLE"
git switch -q main; test "$(git rev-parse HEAD)" = "$SHA_INIT" && echo "atelier revenu sur main"; git status --short
echo "EXIT=$RC JOURNAL=$L"; grep -E "Environnement de la console|ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |sauté|SAUT" "$L"; tail -1 "$L"
grep -c 'Mettre à jour les images locales' "$L"
```

Le contrôle complet dure environ 11 minutes sur ce Mac (647 s au dernier passage, fil d'MCA-378) : prévoir un délai d'au moins 30 minutes pour cette commande, sans la relancer. Le retour sur `main` se fait **dans tous les cas**, même si le contrôle est rouge.

Attendu : `atelier revenu sur main`, rien pour `git status --short` ; `EXIT=0` ; deux lignes `Ran N tests in …` (les tests Python, puis les tests d'écran), chacune suivie de `OK` ; dernière ligne `TOUS LES CONTRÔLES SONT VERTS` ; puis `0` : aucun conseil avec un cache conforme (P3).

- **Rouge** : on ne corrige rien. Le journal est gardé, les lignes `ÉCHEC` sont recopiées au fil, question à l'utilisateur.
- **Rouge avec le conseil à la fin** : le cache de l'atelier n'est plus conforme (les sources d'une image ont changé depuis `research.md` §6). Le conseil dit vrai, mais P3 n'est pas faite. La commande conseillée modifie `.local/offline-images/`, ce qu'`AGENTS.md` §2 interdit sans demande explicite : arrêt et question à l'utilisateur.

### 13.3 Le suivi, sur `main`

Après un lot B conforme : l'entrée de supervision au fil (machine, dossier, commit livré, commande, `EXIT`, lignes `Ran`, dernière ligne, nombre de conseils), puis les cinq cases d'« Attendu » cochées, chacune étant prouvée par les lots A et B (`specification.md` §10) :

```bash
cd /Users/fire/code/projects/arm/mca && git pull -q --ff-only
sed -i '' 's/^- \[ \] /- [x] /' issues/present/0375/issue.md
grep -c '^- \[x\] ' issues/present/0375/issue.md; grep -c '^- \[ \] ' issues/present/0375/issue.md
```

Attendu : `5` puis `0`. Contrôle des règles (`CONFORMES`), un commit `MCA-375 : validation finale, cases d'Attendu cochées`, poussé. La fusion est **proposée, jamais lancée** (`supervision.md` §6).

## 14. Si quelque chose ne se passe pas comme prévu

Règle générale : on s'arrête, on ne corrige pas « à peu près », on ne contourne pas. À l'arrêt :

1. Le travail en cours dans `/tmp/mca-375` se commite et se pousse sur la branche, même non vérifié :

   ```bash
   . /tmp/mca-375-env.sh && cd /tmp/mca-375 && git branch --show-current && git add -A && git commit -q -m "MCA-375 : WIP, non validé : <ce qui était en cours>" -m "$SIGNATURE" && git push -q; git status --short; git log @{u}.. --oneline
   ```

2. Le constat s'écrit au fil (§12, même forme) : l'étape, la commande, le résultat obtenu, le résultat attendu, et « non validé ».
3. La question se pose à l'utilisateur au format de la skill `user-arbitration` : numérotée, compréhensible sans ce plan, avec ce qui se passe s'il ne répond pas.

Cas prévus, déjà tranchés :

| Situation | Quoi faire |
|---|---|
| Une ancre répond `0` ou plus de `1` | Le fichier a changé depuis ce plan. Arrêt, sans modifier ce fichier. |
| Le relevé de départ (§2.4) est rouge | Ce n'est pas ce ticket. Arrêt avant toute modification. |
| Un rouge attendu montre des `ERROR`, ou un vert attendu échoue | Comparer sa copie au plan, caractère par caractère (guillemets droits, indentation de quatre espaces, pas d'espace insécable). Corriger sa copie et rejouer. Si la copie est identique au plan et que le résultat reste différent : arrêt. |
| `shellcheck` donne un avertissement | Même démarche. Jamais de `# shellcheck disable=`. |
| Un test existant devient rouge | Ne pas le modifier. Arrêt. |
| `git clone`, `fetch`, `pull`, `push` ou `ls-remote` échoue (« Could not resolve hostname », « Operation not permitted », « Connection refused », « Could not read from remote repository ») | La commande a tourné dans un bac à sable sans réseau : la relancer hors du bac à sable, avec les pleins accès (la publication utilise GitHub et la lecture de l’archive Forgejo passe par SSH). Ce n'est pas un arrêt. Arrêt seulement si elle échoue encore hors du bac à sable ; le travail reste commité localement, et le compte rendu donne la commande et le message exact. |
| Un test échoue sur un processus, un signal, un verrou ou un fichier de `/tmp` refusé (« Operation not permitted ») | Même cause : rejouer la commande hors du bac à sable avant de conclure quoi que ce soit. |
| Un dossier `/tmp/mca-375…` existe déjà | Ne pas le supprimer : il peut être celui d'un autre agent. Si c'est une reprise de ton propre travail (branche `mca-375-conseil-images` déjà sur `origin`) : `git -C /tmp/mca-375 status --short` doit être vide et `git -C /tmp/mca-375 pull --ff-only` réussir ; lire `git log --oneline origin/main..HEAD` et la dernière entrée du fil, reprendre à l'étape qui suit le dernier travail poussé. Dans le doute : arrêt. |
| Le message `un autre bin/check_all.sh est en cours : attente…` | Normal : attendre (jusqu'à 15 minutes). |
| L'envie d'améliorer autre chose (la ligne « préparation interrompue », le filtre des journaux, le contrôle ciblé…) | Hors périmètre (`specification.md` §8, `design.md` §6). Le noter au compte rendu, ne rien changer. |

## 15. Correspondance avec `specification.md`

| Preuve | Où dans ce plan | Vue en échec avant le code |
|---|---|---|
| T1, T2 | §3, `test_cache_refuse_le_conseil_suit_le_verdict_une_seule_fois` | oui (§3) |
| T3 | §3, `test_cache_refuse_et_autre_echec_le_conseil_s_affiche_et_l_autre_echec_reste` | oui (§3) |
| T4 | §3, `test_echec_sans_rapport_avec_le_cache_aucun_conseil` | absence : mutant (§10) |
| T5 | §3, `test_signal_leve_mais_verdict_vert_aucun_conseil` | oui (§3) |
| T6 | §3, `test_un_signal_herite_n_est_ni_lu_ni_modifie_et_rien_ne_reste` | oui (§3) |
| T7, T8 | §5, premier et deuxième cas | oui (§5) |
| T9 | tests existants, non modifiés : §4 (`Ran 61 tests`, `OK`) et §8 (`test_check_all_cibles`) | absence : mutant (§10) |
| T7 bis (ajouté par `design.md`) | §5, troisième cas | oui (§5) |
| P1 | §11 | — |
| P2 | §11 | — |
| P3 | §13.2 | — |
| Documents (`specification.md` §7) | §4 modification 1, §7 | — |

## 16. Ce qui a été mesuré pour écrire ce plan, et ce qui ne l'a pas été

Mesures du 18/11/2026 sur MacStudio1, `main` à `b9ed31ef`, dans un clone jetable de `forgejostudio:fire/mca.git` sous `/tmp` et dans des fichiers d'essai jetables, supprimés ensuite. Aucun fichier du dépôt ni de l'atelier n'a été modifié ; aucune branche créée ; le correctif n'a été assemblé nulle part.

Mesuré :

- **Outils** : `/bin/bash` 3.2.57 ; `shellcheck` 0.11.0 ; `/opt/homebrew/bin/python3` 3.15.0 (le `python3` par défaut de certains terminaux de ce Mac est un autre Python, 3.12 : d'où le `PATH` du §2.1).
- **Relevé de départ, clone neuf sans cache** : script du cache `OK` en 7 s ; `test_lancer_controles` 56 tests `OK` en 16 s ; `test_check_all_cibles` 29 `OK` ; `test_carte_des_tests` 29 `OK` ; `test_console_catalogue` 39 `OK` ; `bash -n` et `shellcheck` du script sans remarque ; règles du projet `CONFORMES`.
- **Cache vide dans ce clone** : le script rend 1, `ÉCHEC`, avec exactement trois lignes `KO  archive périmée` (contrôleur, ci-tools, repair-node), lignes 24 à 26 d'une sortie de 61 lignes.
- **Rouge des tests du lanceur** : la classe du §3, jouée telle quelle contre le lanceur non modifié : `Ran 5 tests`, `FAILED (failures=8)`, seul `test_echec_sans_rapport_avec_le_cache_aucun_conseil` vert.
- **Formes shell des §5 et §6**, dans un fichier d'essai qui charge le vrai script de préparation (donc avec son piège `ERR`) et la vraie fonction `controle_archives_locales` : les trois cas verts avec la fonction, rouges sans elle (`code 127`, `ÉCHEC`) ; témoin créé par l'appel réel sur un cache vide ; témoin d'un lanceur englobant jamais créé par les cas simulés ; script lancé seul sans interruption ; `shellcheck` sans avertissement ; mutant sans `:-` détecté par le troisième cas.
- **Piège hérité** : le cas simulé existant écrit « Erreur : préparation interrompue (code 1, ligne 237). » à chaque passage, une fois ; avec `trap - ERR`, les nouveaux cas n'en écrivent pas.
- **Ancres** : chacune existe une seule fois ; aucune espace insécable dans les cinq fichiers.
- **Documents** (recherche de la skill `doc-check`) : `AU MOINS UN CONTRÔLE EN ÉCHEC`, « archive périmée », « non vérifiable », `ÉCHEC IMMÉDIAT`, `test_download_script_helpers` et `controle_archives_locales` cherchés dans `docs/`, `README.md`, `AGENTS.md`, `PROJECT_RULES.md` et `.claude/`. Seuls `docs/testing/strategy.md` et `docs/manuals/commands/all-commands.md` sont à modifier ; `docs/architecture/inventory.md`, `docs/manuals/administrator/operating-principles.md` et `docs/manuals/commands/cheatsheet.md` restent vrais (ils n'attendent une dernière ligne que pour le verdict vert).
- **Lecteurs** : aucun test n'appelle `main` du lanceur dans son propre processus ; aucun test ne compare la ligne de `bin/check_all.sh` du manuel ; aucun inventaire de variables d'environnement à tenir.

Non mesuré, donc à voir pendant le lot A :

- le vert des tests une fois le lanceur et le script modifiés (§4, §6, §8) ;
- les nombres exacts du mutant (§10) ;
- les preuves P1 et P2 avec le code livré (§11) ;
- le contrôle complet et P3 (§13).
