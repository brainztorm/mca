# PROJECT_RULES_IMPLEMENTATION.md — Plan de mise en place des règles du projet

> **Objet** : dire à l'agent qui finit la mise en place, tâche par tâche, comment rendre le projet conforme à
> [`PROJECT_RULES.md`](PROJECT_RULES.md). Chaque tâche est petite, dit ce qu'elle touche, comment la vérifier et quand s'arrêter.
> **Statut** : lots 0 à 5 faits, vérifiés et poussés (cases cochées dans l'issue MCA-308, preuves dans son fil) ; restent les lots 6
> et 7, chacun sur un nouvel accord explicite de l'utilisateur, sur la branche `project-rules-migration`. Écrit pour un modèle de taille moyenne : **ne rien deviner, ne rien enchaîner au-delà d'un point d'arrêt**.
> À la fin (lot 7), ce fichier devient le `plan.md` de l'issue de la mise en place, MCA-308.

---

## 0. Prompt à donner à l'agent qui reprend (à copier tel quel dans un nouveau fil)

```text
Tu reprends la mise en place des règles du projet MCA (issue MCA-308), dans /Users/fire/code/projects/arm/mca, branche
project-rules-migration (vérifie : `git branch --show-current` ; `git status --short` et `git log @{u}..` vides). Ne commite jamais
sur main : la fusion (tâche 7.7) attend un « fusionne » écrit de l'utilisateur.

OÙ EN EST LE TRAVAIL. Les lots 0 à 5 sont faits, vérifiés et poussés. Le lot en cours est le premier dont la case n'est pas cochée dans
issues/present/0308/issue.md. En te donnant ce prompt, l'utilisateur t'autorise à faire CE lot en entier, tâche après tâche, sans
redemander. Au point d'arrêt ⏸ du lot, tu rends compte et tu t'arrêtes, sans demander « voulez-vous que je continue ? ».

À LIRE, DANS CET ORDRE : AGENTS.md ; PROJECT_RULES.md §4 et §8 ; dans PROJECT_RULES_IMPLEMENTATION.md (« le plan », qui prime sur
ce prompt) : §1, le lot en cours au §4 en entier, puis §6 ; enfin les trois dernières entrées de issues/present/0308/comments.md.
Reprends à la première tâche du lot dont le fil ne parle pas.

LES CHOIX SONT FAITS dans le plan (formats, budgets, contenus, messages de commit) : applique-les tels quels. Ne pose une question
que si la réalité contredit le plan (fichier absent, test rouge que tu ne comprends pas, écart inattendu du contrôle des règles) :
alors arrête-toi, décris ce que tu vois, ne contourne rien, laisse les modifications non commitées en l'état.

CONTRÔLES, ni plus ni moins :
- avant chaque commit : `python3 code/mca/tools/check_project_rules.py` → CONFORMES ;
- `bin/check_all.sh > /tmp/check.log 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|EN ÉCHEC|^Ran " /tmp/check.log`, au premier plan,
  délai 600000 ms, seulement avant un commit qui touche du code, un test, une configuration (dont .claude/settings.json) ou l'un des
  quatre documents lus par le code (AGENTS.md §3). Attendu : EXIT=0, TOUS LES CONTRÔLES SONT VERTS, Ran 1158 puis Ran 267 au moins ;
- jamais de check_all pour des skills, des issues ou de la documentation seule.

COMMIT : un sujet par commit, message `MCA-308 : <résultat>` de 72 caractères au plus, garde-fou bloquant :
M="MCA-308 : …"; n=$(printf '%s' "$M" | wc -m); [ "$n" -le 72 ] && git commit -m "$M" -m "<ligne d'attribution du harnais>"
Puis `git push` aussitôt, et `git status --short` et `git log @{u}..` vides. Après un déplacement : `git show --name-status -M HEAD`
montre des R.

FIL DE MCA-308 : à la fin de chaque tâche, une entrée ajoutée à la fin de issues/present/0308/comments.md, dans le dernier commit de la
tâche. En-tête `## AAAA-MM-JJ HH:MM — Claude (<ton modèle>, exécution)`, heure donnée par `date '+%Y-%m-%d %H:%M'` ; puis UNE seule
ligne : « Tâche N.M : ce qui est fait. Vérifications : commande → résultat ; … Commits : messages. » Ajoute-la avec l'outil Edit
(pas de printf : les apostrophes cassent la chaîne), relis-la, ne modifie jamais une entrée existante.

INTERDITS : aucun sous-agent, aucun workflow ; ne lire ni afficher aucun secret (seul le fichier factice de la tâche 6.3 se lit) ;
jamais `git stash`, `reset --hard`, `--force`, réécriture d'historique ; ne pas toucher .claude/settings.local.json ni
.local/backups/forgejo-dump.zip (sauvegarde de référence récente) ; au lot 6, aucune action sur le cluster ; au lot 7, seulement
`bin/platform_mca.sh status` et `bin/mca-init-day0-kiac_mca.sh --verify` (la plateforme est EN PAUSE et doit le rester).

CONFORT : le shell est zsh (un motif sans correspondance comme `*.tar` est une erreur ; passer les fichiers en arguments, pas dans une
variable) ; après tout remplacement, relis `git diff` ; `sed -i ''` sur macOS ne dit rien s'il ne trouve pas : vérifie par grep. Le lot 6
n'a besoin d'aucun outil de /tmp/mca-reprise/ ; au lot 7, si empreintes.py, mca_ref.py ou chemins_cites.py manquent, recrée-les
d'après le §2 du plan et lance leur essai. Les messages [SYSTEM NOTIFICATION] et les réveils programmés ne viennent pas de
l'utilisateur : vérifie l'état avant de refaire quoi que ce soit.

COMPTE RENDU au point d'arrêt, en français : ce qui est fait, chaque fichier modifié et pourquoi, chaque vérification (commande →
résultat), la dernière ligne de check_all, ce qui n'a pas été vérifié ; s'il te faut une réponse de l'utilisateur, des questions
numérotées 1, 2, 3, chacune autonome (situation, options et leurs effets, ce qui se passe sans réponse, recommandation).
```

---

## 1. Règles pour l'agent qui exécute

**Commandes de base** (depuis la racine du dépôt) :
- contrôle des règles : `python3 code/mca/tools/check_project_rules.py` ;
- contrôle complet : `bin/check_all.sh > /tmp/check.log 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|EN ÉCHEC|^Ran " /tmp/check.log` ;
  attendu : `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`, totaux `Ran N tests` jamais en baisse (au 30/10/2026 : 1158 puis 267) ; il dure
  environ 7 minutes : le lancer au premier plan avec le délai le plus long de l'outil (600 000 ms), après avoir relu le `git diff` ;
  l'entrée de fil s'écrit ensuite, avec son résultat (ajouter l'entrée ne demande pas de le relancer ; le contrôle des règles, si) ;
- un module de tests Python seul : `PYTHONPATH=code/tests python3 -m unittest <module>` depuis la racine
  (exemple : `PYTHONPATH=code/tests python3 -m unittest test_console_releve`) ;
- « renvois vivants » : les fichiers vivants qui citent encore un nom (sans `legacy/`, ni ce plan, ni le fichier du contrôle des règles,
  ni les documents d'issue, ni la revue de l'utilisateur et les études qui deviendront des documents d'issue, tous gardés tels quels) :
  ```bash
  git grep -l -F "<NOM>" -- ':!legacy' ':!PROJECT_RULES_IMPLEMENTATION.md' ':!*check_project_rules.py' ':!CONSOLE_UAT_REVIEW.md' \
    ':!CLI_PLAN_REALISATION.md' ':!CONSOLE_UAT_USER_FRIENDLY.md' ':!ETUDE_MODES_PLATEFORME*.md' \
    | grep -vE '^issues/.*/(design|research|plan|report|results|review-[a-z]+|follow-up|agent-choices)\.md$'
  ```
- le fichier du contrôle des règles (`check_project_rules.py`) n'est jamais modifié par un remplacement de noms : ses exceptions sont des
  noms de fichiers, retirées à la main quand il les dit inutiles ;
- `mca/console/API_TEXTUAL.md` est **généré** : ne jamais l'éditer à la main ; modifier son générateur
  (`mca/console/outils/generer_api_textual.py`), puis régénérer avec la commande écrite en tête du générateur ; `git diff` ne doit
  montrer que le changement voulu (et la date de génération).

**Écarts du contrôle des règles.** Avant chaque commit, aucun écart, sauf des lignes « exception devenue inutile ». Celles-ci viennent
d'un déplacement ; on les retire de la liste `EXCEPTIONS` du fichier du contrôle dans le prochain commit qui passe par `./check_all.sh`
(le test `test_check_project_rules` exige zéro écart), au plus tard à la fin du lot.

**Commits.** Première ligne `MCA-308 : <résultat>`, 72 caractères au plus ; terminer par les lignes d'attribution que demande le
harnais ; pousser aussitôt. Un sujet par commit.

**Déplacer avec `git mv`.**
- Une **issue** : un commit qui ne fait que déplacer (aucun autre fichier modifié), les écritures dans un commit à part
  (`PROJECT_RULES.md` §4.1).
- Un **document** que l'on déplace entier (sans le découper) : de préférence un commit qui ne fait que déplacer, puis les corrections ;
  mais si le déplacement seul ferait apparaître un écart autre qu'une exception inutile (par exemple une ancienne référence dans un
  fichier de `docs/`), déplacement et corrections vont dans le même commit.
- Du **code** (et les documents lus par le code) : déplacement et modifications de chemins qu'il rend nécessaires dans **un même
  commit**, qui passe `./check_all.sh`.
- Après chaque commit de déplacement : `git show --stat -M HEAD` doit montrer des renommages (`{ancien => nouveau}` ou
  `ancien => nouveau`), pas une suppression et une création.

**Ne rien supprimer.** Un fichier remplacé va dans `legacy/`. Les archives que citent les issues (`legacy/PLAN_AND_REVIEW.md`,
`legacy/MCA_review.md`, `legacy/ARBITRAGES_*.md`, `legacy/ARCHITECTURE_ET_DECISIONS.md` après le lot 2) ne sont jamais retirées ni
modifiées. Seules exceptions, autorisées par l'utilisateur : les fichiers régénérables du lot 5.

**Découper un document.** Copier chaque partie telle quelle dans son fichier cible ; ajouter en tête un titre `#` et une phrase qui dit
l'objet du fichier ; réécrire les renvois internes (« voir §4.2 » → le fichier où se trouve désormais ce §) ; puis l'original va dans
`legacy/` tel quel. Ne pas réécrire le fond. Les lignes qui commencent par `#` **dans un bloc de code** (entre ```) ne sont pas des
titres. Vérification du découpage : `grep -cv '^\s*$' <original>` contre la somme pour les fichiers créés (`cat <fichiers> | grep -cv
'^\s*$'`) : à quelques lignes près (titres et phrases ajoutés), rien ne manque.

**Anciennes références** (`T89`, `D29`, `U6`, `RF-1`, et les familles ambiguës `F4`, `B12`, `C4`, `G9`, `P3`…) : dans le contenu
vivant (tout, sauf `legacy/` et les documents d'issue `design.md`, `report.md`, `results.md`…), elles deviennent `MCA-n`.
- `T`, `D` (deux chiffres), `U1` à `U7`, `RF-n` : outil `mca_replace.py` (§2), puis relire. Le contrôle des règles les signale.
- Familles ambiguës : à la main, d'après `issues/present/0308/ambiguous-references.md` (verdict par occurrence ; ses numéros de ligne
  datent du 30/10 : chercher le jeton dans le fichier, `grep -n '\bF3\b' <fichier>`). Le contrôle ne les voit pas : relire. Une
  occurrence de la liste qu'on ne retrouve plus a déjà été traitée (celles d'`AGENTS.md`, au lot 1) : ce n'est pas un blocage, continuer.
- Restent tels quels : règles de gestion R1 à R10, touches F1 et F5, nœuds de schémas Mermaid, points E et principes P des documents
  de la console, scénarios `SEC-n`, `CI-n`, `INST-n`, `CD-n`, `PANNE-n`, `UC-n`, et les anciennes références écrites exprès dans
  `test_check_project_rules.py`.
- Dans une citation « … » de l'utilisateur, l'ancien numéro devient `[MCA-n]` (l'outil le fait).

**Renvois vers un document déplacé.** Outil `renvois.py` (§2). Règle de la cible : si l'original est allé tel quel dans `legacy/`,
écrire `legacy/<nom>` ; s'il a été déplacé entier, son nouveau chemin ; s'il est devenu un document d'issue, `MCA-n, \`doc.md\``
(son seul nom dans sa propre issue) ; s'il a été découpé, le fichier de `docs/` qui porte le passage cité (à la main) ou, faute de
mieux, `legacy/<nom>`. **Jamais** de chemin `issues/<temps>/NNNN/` dans un document Markdown (le contrôle le refuse).

**Le fil de MCA-308** (`issues/present/0308/comments.md`). À la fin de chaque tâche, une entrée ajoutée à la fin :
```
## AAAA-MM-JJ HH:MM — Claude (<modèle>, exécution)
Tâche N.M : <ce qui est fait, en une ou deux phrases>. Vérifications : <commande> → <résultat> ; … Commits : <messages courts>.
```
L'heure vient de `date '+%Y-%m-%d %H:%M'`. **Un paragraphe = une seule ligne** ; pas de lien relatif, pas de `#n`, pas d'ancienne
référence (le contrôle des règles le vérifie). Les commits de la tâche se citent par leur message (l'identifiant n'est pas connu avant
le commit qui contient l'entrée).

**Cluster de test** : seulement ce que permet `AGENTS.md` §2. C'est l'agent qui rallume la plateforme (tâche 4.0). Si `/etc/hosts` doit
changer, il donne à l'utilisateur la commande exacte à lancer dans son terminal, puis attend. À la fin du lot 7, la plateforme revient
à l'état trouvé.

**Blocage** (deux essais sans succès sur la même étape, action interdite, observation contraire au plan) : ne rien contourner, ne rien
annuler par `git stash` ou `checkout` ; laisser les modifications non commitées en l'état, écrire le blocage dans la réponse à
l'utilisateur (et dans le fil au commit suivant), rendre la main.

**Pièges appris au lot 4.**
- Le shell de l'outil Bash est zsh : une variable qui contient une liste de fichiers n'est pas découpée en mots ; utiliser un tableau, ou
  passer les fichiers directement en arguments (les motifs `issues/future/*/issue.md` s'étendent bien).
- Après tout remplacement (perl, sed, script), relire `git diff` : un remplacement sur `mca/projects.yaml` a failli abîmer
  `/etc/mca/projects.yaml`, chemin dans le pod qui ne change pas.
- Un remplacement de chemin peut rendre un test vide sans le faire échouer : vérifier qu'il lit bien des fichiers qui existent.
- `shellcheck` : une variable définie mais inutilisée (SC2034) fait échouer le contrôle ; un `# shellcheck disable` ne couvre que la
  commande qui le suit immédiatement.
- Tout commit sans entrée de fil est un trou dans le suivi : chaque commit de la tâche est cité dans son entrée.

---

## 2. Outils jetables (à recréer dans `/tmp/mca-reprise/` au début de chaque fil ; jamais commités)

Créer chaque fichier avec son contenu exact (outil d'écriture de fichier), puis faire l'essai indiqué.

**`/tmp/mca-reprise/mca_ref.py`** — ancienne référence → `MCA-n` (lu dans les lignes « Reprise de » des issues) :
```python
#!/usr/bin/env python3
"""Usage, depuis la racine du dépôt : python3 /tmp/mca-reprise/mca_ref.py [REF …]   (sans argument : toute la table)"""
import glob, re, sys
table = {}
for f in glob.glob("issues/*/[0-9][0-9][0-9][0-9]/issue.md"):
    n = int(f.split("/")[2])
    for l in open(f, encoding="utf-8"):
        if l.startswith("Reprise de "):
            for r in re.findall(r"(?:RF|DR)-\d+|[A-Z]\d{1,2}", l):
                table[r] = n
for r in (sys.argv[1:] or sorted(table)):
    print(r, f"MCA-{table[r]}" if r in table else "INCONNUE")
```
Essai : `python3 /tmp/mca-reprise/mca_ref.py T89 F4 D24` → `T89 MCA-229`, `F4 MCA-56`, `D24 MCA-213`.

**`/tmp/mca-reprise/mca_replace.py`** — remplace les anciennes références sans homonyme (`T` ou `D` suivis de deux chiffres, `U1` à
`U7`, `RF-n`) par `MCA-n` ; dans une citation « … », écrit `[MCA-n]` ; affiche chaque remplacement ; ne touche pas aux familles
ambiguës :
```python
#!/usr/bin/env python3
"""Usage : python3 /tmp/mca-reprise/mca_replace.py [--essai] FICHIER …   (--essai : affiche sans écrire)"""
import glob, re, sys
table = {}
for f in glob.glob("issues/*/[0-9][0-9][0-9][0-9]/issue.md"):
    n = int(f.split("/")[2])
    for l in open(f, encoding="utf-8"):
        if l.startswith("Reprise de "):
            for r in re.findall(r"(?:RF|DR)-\d+|[A-Z]\d{1,2}", l):
                table[r] = n
REF = re.compile(r"(?<![\w-])(T\d\d|D\d\d|U[1-7]|RF-\d)(?![\w-])")
essai = "--essai" in sys.argv
for f in [a for a in sys.argv[1:] if a != "--essai"]:
    lignes = open(f, encoding="utf-8").read().split("\n")
    for i, l in enumerate(lignes):
        def un(m, crochets):
            r = m.group(1)
            if r not in table:
                print(f"{f}:{i + 1} : {r} INCONNUE, laissée"); return r
            print(f"{f}:{i + 1} : {r} → MCA-{table[r]}")
            return f"[MCA-{table[r]}]" if crochets else f"MCA-{table[r]}"
        l = re.sub(r"«[^»]*»", lambda q: REF.sub(lambda m: un(m, True), q.group(0)), l)
        lignes[i] = REF.sub(lambda m: un(m, False), l)
    if not essai:
        open(f, "w", encoding="utf-8").write("\n".join(lignes))
```
Essai : écrire `Voir T85 et « T88 : ok », D99` dans `/tmp/mca-reprise/essai.txt`, puis
`python3 /tmp/mca-reprise/mca_replace.py --essai /tmp/mca-reprise/essai.txt` → `T88 → MCA-228`, `T85 → MCA-215`, `D99 INCONNUE, laissée`.

**`/tmp/mca-reprise/renvois.py`** — remplace le nom d'un document déplacé par son nouvel emplacement :
```python
#!/usr/bin/env python3
"""Usage, depuis la racine du dépôt :
  python3 /tmp/mca-reprise/renvois.py [--essai] [--avec-lus-par-le-code] ANCIEN=CIBLE [FICHIER …]
  CIBLE = un chemin (docs/product/requirements.md, legacy/MANUEL_DEVELOPPEUR.md…) ou un document d'issue : MCA-183:plan.md
Sans FICHIER : AGENTS.md, README.md, PROJECT_RULES.md, MANUEL_ADMINISTRATEUR.md, readme_mca.md, docs/**/*.md et les issue.md et
comments.md des issues ; jamais legacy/, le plan, les documents d'issue, CONSOLE_UAT_REVIEW.md ni les études qui deviendront des
documents d'issue ; les documents lus par le code seulement avec --avec-lus-par-le-code (le commit passe alors par ./check_all.sh).
Avec FICHIER : seulement ces fichiers (du code compris). --essai : affiche sans écrire."""
import glob, os, re, sys
LUS_PAR_LE_CODE = {"ALL_COMMANDS.md", "USER_ACCEPTANCE_TEST_PLAN.md", "CONTROLEUR_MCA.md", "mca/console/API_TEXTUAL.md",
                   "docs/manuals/commands/all-commands.md", "docs/testing/acceptance/user-acceptance-plan.md",
                   "docs/architecture/controller.md", "mca/console/api-textual.md", "code/mca/console/api-textual.md"}
args = sys.argv[1:]
essai, avec_lus = "--essai" in args, "--avec-lus-par-le-code" in args
args = [a for a in args if not a.startswith("--")]
ancien, cible = args[0].split("=", 1)
fichiers = args[1:]
if not fichiers:
    fichiers = ["AGENTS.md", "README.md", "PROJECT_RULES.md", "MANUEL_ADMINISTRATEUR.md", "readme_mca.md"]
    fichiers += glob.glob("docs/**/*.md", recursive=True)
    fichiers += [f for f in glob.glob("issues/*/[0-9][0-9][0-9][0-9]/*.md") if f.endswith(("/issue.md", "/comments.md"))]
    fichiers = [f for f in fichiers if os.path.isfile(f) and f not in LUS_PAR_LE_CODE]
    if avec_lus:
        fichiers += [f for f in LUS_PAR_LE_CODE if os.path.isfile(f)]
motif = re.compile(r"`?(?<![\w/.-])" + re.escape(ancien) + r"(?![\w/-])`?")
total = 0
for f in sorted(set(fichiers)):
    nouveau = None
    if cible.startswith("MCA-") and ":" in cible:
        numero, doc = cible.split(":", 1)
        parties = f.split("/")
        propre = len(parties) > 2 and parties[0] == "issues" and parties[2].lstrip("0") == numero[4:]
        nouveau = f"`{doc}`" if propre else f"{numero}, `{doc}`"
    lignes = open(f, encoding="utf-8").read().split("\n")
    for i, l in enumerate(lignes):
        def un(m):
            global total
            total += 1
            fait = nouveau or (f"`{cible}`" if m.group(0).startswith("`") else cible)
            print(f"{f}:{i + 1} : {m.group(0)} → {fait}")
            return fait
        lignes[i] = motif.sub(un, l)
    if not essai:
        open(f, "w", encoding="utf-8").write("\n".join(lignes))
print(f"{total} remplacement(s)" + (" (essai : rien n'est écrit)" if essai else ""))
```
Essai (rien n'est écrit) : `python3 /tmp/mca-reprise/renvois.py --essai 'plan_mca.md=docs/product/requirements.md'` → quelques
remplacements dans des issues et des documents, puis `N remplacement(s) (essai : rien n'est écrit)` ; `git status --short` reste vide.

**`/tmp/mca-reprise/chemins_cites.py`** — chemins du dépôt cités entre accents graves qui n'existent pas (« MCA-n, `doc.md` » est
cherché dans le dossier de l'issue n) :
```python
#!/usr/bin/env python3
"""Usage : python3 /tmp/mca-reprise/chemins_cites.py"""
import glob, os, re, sys
dossier = {int(d.split("/")[2]): d for d in glob.glob("issues/*/[0-9][0-9][0-9][0-9]")}
manque = 0
fichiers = [f for f in glob.glob("issues/*/*/*.md") if f.endswith(("issue.md", "comments.md"))]
fichiers += glob.glob("docs/**/*.md", recursive=True) + ["AGENTS.md", "README.md", "PROJECT_RULES.md"]
for f in fichiers:
    texte = open(f, encoding="utf-8").read()
    for m in re.finditer(r"(?:MCA-(\d+), )?`([\w./-]+\.(?:md|py|sh|toml|yaml|json|drawio|txt))`", texte):
        n, c = m.group(1), m.group(2)
        bases = [dossier.get(int(n), "")] if n else [os.path.dirname(f), "."]
        if not any(os.path.exists(os.path.join(b, c)) for b in bases):
            manque += 1; print(f"{f} : {m.group(0)}")
print(f"{manque} chemin(s) introuvable(s)")
```
Il signale aussi des mentions génériques (un nom de fichier sans son dossier, comme `ecrans.py`, ou un exemple des règles) : seuls les
vrais renvois cassés sont à corriger.

**`/tmp/mca-reprise/empreintes.py`** — les contenus qui entrent dans les images, le GitOps et les projets de démonstration, et les
fichiers que le Day-0 lit directement, doivent garder les mêmes octets quand on les déplace (lot 4) :
```python
#!/usr/bin/env python3
"""Usage : python3 /tmp/mca-reprise/empreintes.py [COMMIT]   (défaut : f2813e6). Code 0 si tout est identique.
Pour chaque fichier surveillé (chemins tels qu'au COMMIT), un fichier suivi d'aujourd'hui doit porter le même nom de base et le même
contenu, où qu'il ait été déplacé : marche à toutes les étapes du lot 4."""
import collections, hashlib, os, subprocess, sys
REF = sys.argv[1] if len(sys.argv) > 1 else "f2813e6"
SURVEILLES = ["mca/build", "mca/gitops", "mca/demo-app", "mca/recette/demo-break", "mca/recette/demo-vuln",
              "mca/workers", "mca/renovate", "mca/projects.yaml", "mca_controller.py", "mca_core.py",
              "forgejo-values.yaml", "mca.env"]
def git(*args):
    return subprocess.run(["git", *args], capture_output=True, check=True).stdout
anciens = [l for l in git("ls-tree", "-r", "--name-only", REF, "--", *SURVEILLES).decode().split("\n") if l]
actuels = collections.defaultdict(set)
for chemin in git("ls-files").decode().split("\n"):
    if chemin and os.path.isfile(chemin):
        actuels[os.path.basename(chemin)].add(hashlib.sha256(open(chemin, "rb").read()).hexdigest())
ecarts = 0
for chemin in anciens:
    if hashlib.sha256(git("show", f"{REF}:{chemin}")).hexdigest() not in actuels.get(os.path.basename(chemin), set()):
        ecarts += 1; print(f"DIFFÉRENT OU INTROUVABLE : {chemin}")
print(f"{len(anciens)} fichiers comparés à {REF} : " + ("EMPREINTES IDENTIQUES" if not ecarts else f"{ecarts} ÉCART(S)"))
sys.exit(1 if ecarts else 0)
```
Essai : `python3 /tmp/mca-reprise/empreintes.py` → `93 fichiers comparés à f2813e6 : EMPREINTES IDENTIQUES` tant que le lot 3 n'a pas
changé ces fichiers. Pendant le lot 4, on compare au commit de début du lot 4 (noté dans le fil à la tâche 4.0) :
`python3 /tmp/mca-reprise/empreintes.py <commit>`.

---

## 3. État au début du lot 2 (30/10/2026)

- **Fait** : lot 0 (contrôle des règles et son test) ; lot 1 (308 issues numérotées 0001 à 0308 : 209 dans `past/`, 14 dans `present/`,
  85 dans `future/` ; `PLAN_AND_REVIEW.md` dans `legacy/` ; `AGENTS.md` passé aux issues). Détail et preuves : fil de MCA-308.
- **Décisions de l'utilisateur à respecter** : manuels découpés en un fichier par chapitre ; un seul glossaire
  `docs/manuals/glossary.md` ; `.local/` en sous-dossiers par nature ; issues passées sans fil (`PROJECT_RULES.md` §10) ; `.DS_Store`
  seul toléré à la racine.
- **Contrôle complet de référence** : `EXIT=0`, `Ran 1157 tests` OK, `Ran 267 tests` OK.
- **Contrôle des règles** : `CONFORMES (135 exception(s) de la reprise en cours)`. Chaque exception dit le lot qui la retire : la liste
  sert de liste de contrôle (`grep -n '_lot("lot' mca/outils/check_project_rules.py`).
- **Issues utiles** (`ls -d issues/*/NNNN` pour les retrouver) : 0039 recette du cahier des charges ; 0121 recette de l'agent ; 0183
  réalisation de la console ; 0202 Quick Start guidé ; 0204 états de la plateforme ; 0220 revue du Quick Start par l'utilisateur ; 0223
  fichiers `.md` lus par la console ; 0240 campagne Quick Start du 28/10 ; 0308 la mise en place.
- **Documents lus par le code** (ils se modifient comme du code) : `ALL_COMMANDS.md` (lu par `mca/console/manuel.py`),
  `USER_ACCEPTANCE_TEST_PLAN.md` (lu par `mca/console/scenario.py`), `CONTROLEUR_MCA.md` (lu par `test_controleur_doc.py`),
  `mca/console/API_TEXTUAL.md` (lu par `test_console_ui.py`). Aucun autre document n'est lu par le code ; ceux du lot 2 ne sont cités
  que par la liste d'exceptions du contrôle.

---

## 4. Les tâches

Chaque tâche : **Fichiers**, **Étapes**, **Vérification**, **Commit**. À la fin de chaque lot, cocher sa case dans
`issues/present/0308/issue.md` (commit d'issue seule) puis s'arrêter au ⏸.

### Lot 2 — La référence (`docs/`) : documents que le code ne lit pas

Dans ce lot, **ne pas modifier les documents lus par le code** (liste au §3) : leurs renvois vers les documents du lot 2 seront mis à
jour au lot 3 (tâche 3.9). Les commits du lot 2 sont de la documentation : pas de `check_all`, sauf en 2.9 (exceptions retirées).

**2.1 Cahier des charges.** `mkdir -p docs/product` ; `git mv plan_mca.md docs/product/requirements.md` ; commit
`MCA-308 : cahier des charges dans docs/product/ (déplacement)`. Puis : sous le titre, une phrase d'objet (« Cahier des charges d'origine
d'MCA : ce que la plateforme devait faire et comment la recette le prouve. ») ; `python3 /tmp/mca-reprise/mca_replace.py
docs/product/requirements.md` ; `python3 /tmp/mca-reprise/renvois.py 'plan_mca.md=docs/product/requirements.md'` (essai d'abord).
Vérification : la commande « renvois vivants » (§1) pour `plan_mca.md` ne trouve plus que des documents lus par le code (§3) et
deux documents traités plus loin dans le lot, tels quels : `ARCHITECTURE_ET_DECISIONS.md` (archivé en 2.9) et
`AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` (découpé en 2.11). Il en ira de même pour les tâches 2.2 à 2.4. Commit `MCA-308 : cahier des charges, renvois et phrase d'objet`.

**2.2 Schéma réseau.** `mkdir -p docs/architecture/diagrams` ; `git mv MCA_entry_network.drawio
docs/architecture/diagrams/mca-entry-network.drawio` ; commit ; `renvois.py 'MCA_entry_network.drawio=docs/architecture/diagrams/mca-entry-network.drawio'` ;
commit.

**2.3 Aide-mémoire.** `mkdir -p docs/manuals/commands` ; `git mv AIDE_MEMOIRE_COMMANDES.md docs/manuals/commands/cheatsheet.md` ; commit ;
phrase d'objet ; `mca_replace.py` sur le fichier ; `renvois.py 'AIDE_MEMOIRE_COMMANDES.md=docs/manuals/commands/cheatsheet.md'` ; commit.
(Le §7 du manuel administrateur s'y ajoutera en 3.4.)

**2.4 Manuel du développeur, un fichier par chapitre.** Source : `MANUEL_DEVELOPPEUR.md`. Cibles, dans `docs/manuals/developer/` :
`quick-start.md` ← « Quick Start » ; `what-mca-does.md` ← §1 ; `access-and-tools.md` ← §2 ; `principles.md` ← §3 (3.1 et 3.2) ;
`pull-request-lifecycle.md` ← §4 (4.1 et 4.2) ; `ai-repair.md` ← §5 ; `renovate-updates.md` ← « 5 bis » ; `escalation.md` ← §6 ; et
`docs/manuals/glossary.md` ← « Glossaire rapide » (avec un titre « Glossaire » ; le glossaire du manuel administrateur y sera fusionné
en 3.4). Étapes : découper (§1, « Découper un document ») ; `mca_replace.py` sur les nouveaux fichiers ; commit
`MCA-308 : manuel du développeur, un fichier par chapitre` ; `git mv MANUEL_DEVELOPPEUR.md legacy/` ; commit (déplacement seul) ;
renvois : d'abord, à la main, chaque citation d'un paragraphe (`MANUEL_DEVELOPPEUR.md` §4 → `docs/manuals/developer/pull-request-lifecycle.md`…,
trouvées par la commande « renvois vivants ») ; puis les citations sans paragraphe : `renvois.py
'MANUEL_DEVELOPPEUR.md=docs/manuals/developer/'` ; commit. Vérification : comptage des lignes du découpage (§1) ; contrôle des règles.

**2.5 Vision.** Créer `docs/vision.md` : titre, phrase d'objet, puis copie de `ARCHITECTURE_ET_DECISIONS.md` §1 (objectif, principe
directeur, phases) et §6 (hors périmètre), et les critères de livraison de `legacy/PLAN_AND_REVIEW.md` §1 ; `mca_replace.py` ; anciennes
références ambiguës d'`ARCHITECTURE_ET_DECISIONS.md` d'après `ambiguous-references.md`. Commit. (« Pourquoi MCA ? » du manuel
administrateur s'y ajoutera en 3.4.)

**2.6 Architecture.** Créer `docs/architecture/overview.md` : titre, phrase d'objet, copie de `ARCHITECTURE_ET_DECISIONS.md` §2
(composants, chaîne de validation, politique, information, sécurité, console, exploitation) et §5 (limites connues), puis les lignes
**techniques** des tableaux §4.1 et §4.3 (une ligne par décision : sujet, décision, raison). Mêmes remplacements qu'en 2.5. Commit.

**2.7 Règles de gestion.** Créer `docs/manuals/administrator/business-rules.md` : titre, phrase d'objet (« le seul endroit des règles de
gestion »), copie de `ARCHITECTURE_ET_DECISIONS.md` §3 (R1 à R10) et des lignes **fonctionnelles** de §4.1 et §4.3. Mêmes remplacements.
Commit. (La copie des règles dans le manuel administrateur sera fusionnée et retirée en 3.4.)

**2.8 Façon de travailler avec les agents.** Comparer `ARCHITECTURE_ET_DECISIONS.md` §7 à `AGENTS.md` ; n'ajouter à `AGENTS.md` que ce
qui n'y est pas déjà ; si tout y est, ne rien ajouter et le dire dans le fil. Commit.

**2.9 Registre dans `legacy/`.** `git mv ARCHITECTURE_ET_DECISIONS.md legacy/` ; commit (déplacement seul). Renvois : dans le contenu
vivant (sauf documents lus par le code), chaque `ARCHITECTURE_ET_DECISIONS.md §x` → le fichier de `docs/` qui porte ce § (§1 et §6 :
`docs/vision.md` ; §2 et §5 : `docs/architecture/overview.md` ; §3 : `docs/manuals/administrator/business-rules.md`) ; §4 et §4.2 (le
registre des décisions) et les citations sans § : `legacy/ARCHITECTURE_ET_DECISIONS.md` (outil : `renvois.py
'ARCHITECTURE_ET_DECISIONS.md=legacy/ARCHITECTURE_ET_DECISIONS.md'` **après** les remplacements à la main des citations avec §).
`AGENTS.md` : l'en-tête, §4, §6 (points 0 et 8) et §7 parlent désormais de `docs/` et du registre archivé. Commit. Puis un commit de
code : retirer de la liste `EXCEPTIONS` toutes les « exception devenue inutile » (le contrôle les liste) ; `./check_all.sh` ; commit.

**2.10 Stratégie de tests.** Créer `docs/testing/strategy.md` avec la description détaillée des contrôles d'`AGENTS.md` §3 (ce que lance
`check_all.sh`, carte des tests, contrôle ciblé) ; dans `AGENTS.md` §3, garder la commande, l'attendu, les règles et un renvoi vers
`docs/testing/strategy.md`. Commit.

**2.11 Recette de l'agent.** Source : `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` (aucun code ne le lit). §0 à §3 bis et §7 →
`docs/testing/acceptance/agent-acceptance-plan.md` (découpage, phrase d'objet, `mca_replace.py`, anciennes références ambiguës d'après
`ambiguous-references.md`) ; §4 à §6 bis → `issues/past/0121/results.md` (copie telle quelle avec un titre : c'est une archive, aucun
remplacement) ; commit ; `git mv AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md legacy/` ; commit ; renvois (`renvois.py`, cible
`docs/testing/acceptance/agent-acceptance-plan.md` ; pour une citation de §4 à §6 bis : `MCA-121:results.md`) ; commit.

**2.12 Sommaire.** `README.md` : une section « Documentation » qui liste les fichiers de `docs/` créés (un lien chacun) et `issues/`.
Commit.

**2.13 Vérification du lot 2.** Pour chacun de `plan_mca.md`, `MCA_entry_network.drawio`, `AIDE_MEMOIRE_COMMANDES.md`,
`MANUEL_DEVELOPPEUR.md`, `ARCHITECTURE_ET_DECISIONS.md`, `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` : la commande « renvois vivants »
(§1) ne trouve que des documents lus par le code (traités en 3.9) ; un fichier créé après coup (en 2.10 ou 2.11, par copie) qui cite
encore un ancien nom se corrige en relançant `renvois.py` pour ce nom (commit) ; retirer les « exception devenue inutile »
restantes (celles d'`AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md`, rendues inutiles en 2.11) ; `./check_all.sh` vert ; commit. Contrôle
des règles CONFORMES. Cocher « Lot 2 » dans `issues/present/0308/issue.md`, entrée de fil, commit.
**⏸ Point d'arrêt** : compte rendu, accord pour le lot 3.

### Lot 3 — Les documents lus ou cités par le code (`check_all` complet avant chaque commit)

Méthode pour chaque document : (1) qui le cite : `git grep -n -F "<NOM>" -- ':!legacy'` ; (2) dans **un** commit : `git mv`, chemin
dans le code qui le **lit**, messages et commentaires du code qui le **citent**, tests (un test qui vérifie un texte affiché suit le
nouveau texte : le lire avant, ne jamais l'affaiblir), anciennes références du document lui-même (`mca_replace.py` + familles ambiguës),
exceptions devenues inutiles ; (3) `./check_all.sh` vert ; commit ; (4) renvois dans les documents et issues vivantes (`renvois.py
--avec-lus-par-le-code`) ; commit (`check_all` si un document lu par le code a changé).

**3.1 Document du contrôleur.** `CONTROLEUR_MCA.md` → `docs/architecture/controller.md`. Le lit : `test_controleur_doc.py`
(constante `DOCUMENT`). Vérification : `python3 -m unittest test_controleur_doc` OK, puis `./check_all.sh`.

**3.2 Plan de recette utilisateur.** `USER_ACCEPTANCE_TEST_PLAN.md` → `docs/testing/acceptance/user-acceptance-plan.md`. Le lit :
`mca/console/scenario.py` (constante `CHEMIN_PLAN`). Le citent : `acceptance_mca.sh`, `mca-init-day0-kiac_mca.sh`,
`reset_mca.sh`, `test_console_fil.py`, `test_console_ui.py`. Après le commit du déplacement : (b) copier le §9 (registre des campagnes
et des écarts) dans `issues/past/0240/results.md` avec un titre (commit d'issue) ; (c) dans le plan de recette, remplacer le §9 par une
phrase qui renvoie à MCA-240, `results.md` (commit, `check_all` : la page « Recette » de la console lit ce document).

**3.3 Page de toutes les commandes.** `ALL_COMMANDS.md` → `docs/manuals/commands/all-commands.md`. Le lisent : `mca/console/manuel.py`
(constante `CHEMIN_DEFAUT`) et `mca/console/ui/app.py` (`manuel.lire(os.path.join(self.racine, "ALL_COMMANDS.md"))`). Le citent : `mca/console/catalogue.py`, `commandes.toml`, `ui/app.py`, `ui/ecrans.py`, `check_all.sh`,
`console_mca.sh`, `pace_mca.sh`, `platform_mca.sh`, `test_console_catalogue.py`, `test_console_ui.py`.

**3.4 Manuel administrateur, un fichier par chapitre.** Source : `MANUEL_ADMINISTRATEUR.md`. Cibles dans
`docs/manuals/administrator/` : `quick-start.md` ← « Quick Start » ; `operating-principles.md` ← §2 ; `installation.md` ← §3 ;
`verification.md` ← §4 ; `daily-operations.md` ← §5.1 à §5.3 ; `vulnerability-exceptions.md` ← §5.4 ; `halted-projects.md` ← §5.5 ;
`projects.md` ← §5.7 ; `backup-restore.md` ← §5.8 ; `teardown.md` ← §6 ; `readiness-checklist.md` ← §8 ; `controller-short-cycle.md`
← §9.4. Fusions dans des fichiers existants : « Règles de gestion et concepts fondamentaux » et §5.6 → `business-rules.md` (aucune règle
en double ; si une règle y est déjà, garder la version la plus complète et le dire dans le fil) ; « Pourquoi MCA ? » →
`docs/vision.md` ; §0 (glossaire) → `docs/manuals/glossary.md` (un terme une seule fois) ; §1 → `docs/architecture/overview.md` ; §7 →
`docs/manuals/commands/cheatsheet.md` ; §9.1 à §9.3 → `docs/manuals/commands/all-commands.md`.
Étapes : (a) créer et compléter les fichiers (découpage, §1), `mca_replace.py` et familles ambiguës (le manuel en a : voir
`ambiguous-references.md`) ; commit (`check_all`, puisque `all-commands.md` est lu par la console) ; (b) code et tests qui citent le
manuel : `acceptance_mca.sh`, `mca-init-day0-kiac_mca.sh`, `mca/console/identifiants.py` (message `MANUEL_ADMINISTRATEUR.md
§2.2` → `docs/manuals/administrator/operating-principles.md`), `mca_core.py` (message `§5.4` →
`docs/manuals/administrator/vulnerability-exceptions.md`), `reset_mca.sh`, `restore.sh`, `test_console_identifiants.py` (il vérifie le
message : suivre le nouveau texte), `test_console_ui.py` ; `check_all` ; commit ; (c) `git mv MANUEL_ADMINISTRATEUR.md legacy/` ;
`check_all` (si un test échoue, un lecteur a été oublié en (b)) ; commit ; (d) renvois : d'abord à la main les citations d'un
paragraphe (`MANUEL_ADMINISTRATEUR.md` §5.8 → `docs/manuals/administrator/backup-restore.md`…), puis `renvois.py --avec-lus-par-le-code
'MANUEL_ADMINISTRATEUR.md=docs/manuals/administrator/'` ; `check_all` ; commit.

**3.5 Guide technique `readme_mca.md`.** Cibles : « Quick Start Guide » → `docs/manuals/administrator/quick-start.md` ;
« Destruction et remise à l'état originel » → `teardown.md` ; §1 → `docs/architecture/overview.md` ; §2 → `docs/architecture/inventory.md`
(nouveau) ; §3 et §4 → `installation.md` ; §5 → `docs/architecture/controller.md` ; §6 → `docs/architecture/workers.md` (nouveau) ; §7 →
`projects.md` ; §8.1 et §8.2 → `docs/testing/strategy.md` ; §8.3 et §8.4 → `issues/past/0039/results.md` (copie telle quelle, archive) ;
§9.1 → `verification.md` ; §9.2 → `docs/manuals/commands/cheatsheet.md` ; §9.3 → `daily-operations.md` ; §9.4 → `backup-restore.md` ; §9.5
→ `operating-principles.md`. Sans doublon : si un passage existe déjà dans la cible, garder le texte le plus complet et le dire dans le
fil. Le cite : `offline_images_download_script_kiac_mca.sh` (messages). Comme 3.4 : (a) fichiers ; (b) le script ; (c) `git mv
readme_mca.md legacy/` ; (d) renvois : à la main les citations d'un paragraphe, puis `renvois.py --avec-lus-par-le-code
'readme_mca.md=legacy/readme_mca.md'`. `controller.md` est lu par un test : `check_all` aux commits qui le touchent.

**3.6 Études et plans → documents d'issue** (texte inchangé : ce sont des archives ; seuls leurs citeurs changent). Un document par
commit (`check_all`). Citeurs : la commande « renvois vivants » (§1) ; les corriger avec `renvois.py 'ANCIEN=MCA-n:doc.md' <fichiers>`,
**sauf** `mca/console/API_TEXTUAL.md`, qui se régénère (§1). Lire chaque fichier trouvé : s'il **lit** le document au lieu de le
citer, s'arrêter.
- `CLI_PLAN_REALISATION.md` → `issues/past/0183/plan.md` (cible `MCA-183:plan.md`) ;
- `CONSOLE_UAT_USER_FRIENDLY.md` → `issues/present/0202/design.md` (cible `MCA-202:design.md`) ;
- `ETUDE_MODES_PLATEFORME.md` → `issues/present/0204/design.md` (cible `MCA-204:design.md`) ;
- `ETUDE_MODES_PLATEFORME_IMPLEMENTATION.md` → `issues/present/0204/plan.md` (cible `MCA-204:plan.md`).

**3.7 Revue de l'utilisateur.** `CONSOLE_UAT_REVIEW.md` devient le corps de `issues/past/0220/issue.md` : son texte, sans en changer le
fond, remplace la phrase de renvoi de « Contexte » (un paragraphe par ligne, sans lien relatif, sans `@nom` : `PROJECT_RULES.md`
§4.6 ; les numéros d'issue ou de PR de Forgejo écrits `#1`, `#3` deviennent `n° 1`, `n° 3`, ce que l'entrée de fil signale) ; « Attendu » : `- [x] Points 1 à 13 traités par MCA-218` et `- [x] Point 14 traité par MCA-215 et MCA-216`.
Commit (issue). Puis `git mv CONSOLE_UAT_REVIEW.md legacy/`, la citation de `test_console_ui.py` (commentaire) → `MCA-220`, et dans `AGENTS.md` §4 la
ligne des revues renvoie à MCA-220 ; `check_all` ; commit.

**3.8 Anciennes références dans le code.** Par groupes, un commit par groupe, `check_all` avant chacun :
(a) `mca/console/**` ; (b) `mca_controller.py`, `mca_core.py`, `forgejo_restore.py`, `mca/workers/**`, `mca/renovate/**` ;
(c) les scripts `*.sh` de la racine et `mca/recette/**` ; (d) les tests `test_*.py` et `test_*.sh` ; (e) `.gitignore`, `mca.env`,
`mca/projects.yaml`, `mca/outils/**`. Pour chaque groupe : `mca_replace.py --essai <fichiers>` (relire), puis sans `--essai` ;
puis les familles ambiguës du groupe d'après `ambiguous-references.md` ; puis les exceptions « lot 3 » devenues inutiles.
`test_check_project_rules.py` assemble exprès ses anciennes références : ne pas y toucher.

**3.9 Renvois restants.** Pour chaque nom déplacé aux lots 2 et 3, la commande « renvois vivants » (§1) ; corriger avec `renvois.py
--avec-lus-par-le-code` (documents lus par le code compris : `check_all`). `AGENTS.md` §3 : la liste des documents lus par le code porte
leurs nouveaux chemins. Commit.

**3.10 Référence de la console.** Si `docs/architecture/overview.md` n'a aucune section dont le titre contient « Console », créer
`issues/future/<N>/issue.md` (N = plus grand numéro existant + 1, sur 4 chiffres) d'après `issues/template.md` : titre « Écrire la
référence d'architecture de la console », étiquettes `[documentation]`, « Contexte » d'une ou deux phrases (la conception n'est décrite
que dans MCA-183, `plan.md`), « Attendu » en cases. Commit (issue).

**3.11 Vérification du lot 3.** `./check_all.sh` vert (totaux ≥ référence) ; la commande « renvois vivants » ne trouve aucun des noms
des lots 2 et 3 hors de `legacy/<nom>` ; contrôle des règles CONFORMES sans aucune exception « lot 2 » ni « lot 3 »
(`grep -c '"lot [23]' <fichier du contrôle>` → 0). Cocher « Lot 3 », entrée de fil, commit.
**⏸ Point d'arrêt.**

### Lot 4 — Le code : `config/`, `code/`, `bin/`, `code/tests/` (`check_all` avant chaque commit)

Le lot le plus délicat : avancer par très petits pas, un commit vert à la fois. Après chaque commit : `git show --stat -M HEAD`
(renommages vus) et `python3 /tmp/mca-reprise/empreintes.py <commit de début du lot 4>` → `EMPREINTES IDENTIQUES`.

**4.0 Avant tout déplacement.** (a) `./platform_mca.sh status` : noter l'état trouvé dans le fil (il faudra le rétablir en 7.5).
(b) Si la plateforme est arrêtée : `./platform_mca.sh start` ; s'il s'arrête sur « mot de passe du Mac nécessaire », demander à
l'utilisateur de lancer dans son terminal `./mca-init-day0-kiac_mca.sh --update-hosts`, attendre sa réponse, relancer `start`.
(c) Bloc « santé du cluster » d'`AGENTS.md` §2, puis `./mca-init-day0-kiac_mca.sh --verify` → `EXIT=0`. En cas d'échec : refaire
le relevé sur `main` (`git switch main`, relevé, `git switch project-rules-migration`) pour savoir si l'échec précède la reprise, puis
s'arrêter. (d) `python3 /tmp/mca-reprise/empreintes.py` : noter quels fichiers ont changé depuis `f2813e6` (attendu : seulement des
commentaires et messages modifiés au lot 3) ; puis noter dans le fil le **commit de début du lot 4** (`git rev-parse --short HEAD`),
référence des empreintes pendant tout le lot.

**4.1 `config/`.** Une sous-tâche et un commit par fichier ; lecteurs : `git grep -n -F "<nom>" -- ':!legacy' ':!issues'`.
- `mca.env` → `config/mca.env` (Day-0 : `ENV_FILE="${ENV_FILE:-$SCRIPT_DIR/mca.env}"`, script de téléchargement,
  `console_mca.sh`, tests) ;
- `mca.secrets.env.example` → `config/` (documents, modèle de secrets ; le vrai `mca.secrets.env` suit au lot 5) ;
- `forgejo-values.yaml` → `config/` (Day-0 : `VALUES_FILE="$SCRIPT_DIR/forgejo-values.yaml"`) ;
- `requirements-console.txt` → `config/` (`console_mca.sh`, variable `REQS`) ;
- `mca/projects.yaml` → `config/projects.yaml` (Day-0 : `PROJECTS_CONFIG_FILE="${PROJECTS_CONFIG_FILE:-$SCRIPT_DIR/mca/projects.yaml}"`,
  kit de recette, tests ; le Day-0 le copie aussi dans les ressources GitOps : suivre ce chemin) ;
- `sonar-values.yaml` : si `git grep -n sonar-values -- ':!legacy' ':!issues' ':!*.md'` ne trouve aucun lecteur, `git mv` dans
  `legacy/` (le dire dans le fil) ; sinon `config/`.

**4.2 `code/`.** Dans cet ordre, une sous-tâche et un commit chacune. Pour chacune : lecteurs (`git grep -n -F "<ancien chemin>" --
':!legacy' ':!issues'`), y compris les `sys.path.insert` des tests et du code, `check_all.sh`, la console, le contrôle des règles
(`DEPOTS_EMBARQUES`, exceptions de noms) ; `check_all` ; commit.
- a. `mca/outils/` → `mca/tools/` (lecteurs : `check_all.sh`, `mca/outils/*.py` entre eux, tests, `AGENTS.md`) ;
- b. `mca/recette/` → `mca/acceptance/` (lecteurs : `acceptance_mca.sh`, Day-0, `outils_agent.sh`, tests ; dans le contrôle
  des règles, `DEPOTS_EMBARQUES` : remplacer `mca/recette/demo-*/` par `mca/acceptance/demo-*/`) ;
- c. `mca/console/outils/` → `mca/console/tools/` ;
- d. `mca/console/donnees_test/quick_start_reel/releves/` → `code/tests/data/console/quick-start-real/records/` (lecteurs : tests de
  la console ; le code de la console lit et écrit aussi ce sous-dossier : faite après 4.4, voir « 4.2.d (reprise) » plus bas) ;
- e. `mca/console/API_TEXTUAL.md` → `mca/console/api-textual.md` (lecteurs : `test_console_ui.py` ; le générateur
  `mca/console/tools/generer_api_textual.py`, dont la sortie par défaut et l'en-tête changent ; régénérer pour vérifier que le
  fichier produit est identique, date mise à part) ;
- f. `mca/build/` → `code/images/` (lecteur : l'assemblage du contexte de construction dans le script de téléchargement) ;
- g. `mca/gitops/` → `code/gitops/` (lecteur : Day-0) ;
- h. `mca/demo-app/` → `code/demo-app/` (lecteurs : Day-0, kit de recette) ;
- i. tout le reste d'`mca/` → `code/mca/` (`DEPOTS_EMBARQUES` : `code/mca/acceptance/demo-*/`) ;
- j. `mca_controller.py`, `mca_core.py`, `forgejo_restore.py` → `code/` (lecteurs : `sys.path` des tests, assemblage de l'image du
  contrôleur dans le script de téléchargement, `restore.sh`, cycle court).
Les modules Python s'importent à plat, par leur dossier (`sys.path.insert` dans les tests et dans `console.py`, `lancer_controles.py`) :
il n'y a pas de paquet `mca` à renommer.

**4.3 `bin/`** (les 12 scripts de commande), en deux temps :
- a. **Sans rien déplacer** (un commit) : dans chaque script, juste après la ligne qui calcule son dossier (`SCRIPT_DIR=…`, ou
  `cd "$(dirname "$0")"` dans `check_all.sh`), définir `RACINE` (pour l'instant égale à ce dossier) ; remplacer `$SCRIPT_DIR/<fichier ou
  dossier du projet>` par `$RACINE/<…>`, mais garder `$SCRIPT_DIR/<autre script>.sh` pour les appels entre scripts ; un script qui fait
  `cd` vers son dossier puis utilise des chemins relatifs (`check_all.sh`, `console_mca.sh` : `cd "$SCRIPT_DIR"`) fait désormais
  `cd "$RACINE"`. Comportement inchangé : `check_all` vert.
- b. **Déplacer** (un commit) : `mkdir bin` ; `git mv` des 12 scripts dans `bin/` ; dans chacun, `RACINE="$(cd -- "$SCRIPT_DIR/.." && pwd)"` ;
  `check_all.sh` (liste `SCRIPTS`, contrôles `./test_….sh`, appel de `lancer_controles.py`) ; console (`commandes.toml`,
  `scenarios/quick_start.toml` : `./x.sh` → `bin/x.sh`) ; tests ; messages affichés par les scripts (« lancez ./x.sh » → « lancez
  bin/x.sh »). **Piège** : les tests shell copient souvent un script dans un dossier jetable avec des doublures « à côté » ; la copie doit
  maintenant reproduire l'arborescence (dossier jetable/`bin/<script>`, dossier jetable/`config/…`). Ne jamais affaiblir un test.
- c. Documentation et issues vivantes (un commit) : `./x.sh` → `bin/x.sh` pour les 12 noms, avec `renvois.py './x.sh=bin/x.sh'` nom par
  nom (essai d'abord ; `--avec-lus-par-le-code` : `check_all`).

**4.4 `code/tests/`** (36 fichiers de test), en deux temps aussi :
- a. **Sans rien déplacer** (un commit) : dans chaque test, une variable `RACINE` (Python : `RACINE = os.path.dirname(os.path.abspath(__file__))` ;
  shell : `RACINE="$(cd "$(dirname "$0")" && pwd)"`) et tous les chemins du projet calculés depuis `RACINE` (au lieu de `HERE` ou du
  dossier courant). `check_all` vert.
- b. **Déplacer** (un ou plusieurs commits, par familles : tests du contrôleur et du cœur ; tests de la console ; tests shell) : `git mv`
  dans `code/tests/` ; `RACINE` remonte de deux dossiers ; `check_all.sh` lance `code/tests/test_….sh` ; `code/mca/tools/lancer_controles.py`
  (les modules Python sont lancés par leur nom, depuis la racine : leur ajouter `code/tests` au `PYTHONPATH` des sous-processus) et
  `code/mca/tools/relever_tests.py` (carte des tests) suivent ; totaux `Ran N tests` identiques avant et après chaque commit.

**Fin du lot 4 (après la vérification du 30/10/2026 et les décisions de l'utilisateur, citées dans le fil de MCA-308).** Ordre :
4.2.d (reprise), 4.3.d, 4.4.c, 4.5, 4.6. Commit de référence des empreintes : `c7c1f9a`. Écarts d'empreintes attendus pendant toute la
fin du lot, et seulement eux : `mca/recette/demo-break/contract.yaml` et `mca/recette/demo-vuln/contract.yaml` (commentaire),
`mca_controller.py` (docstring et deux messages), `mca/workers/llm_preflight.py` (chemin de `config/mca.env`) : `4 ÉCART(S)`.

**4.2.d (reprise) Relevés de la console** (décision 1.1 de l'utilisateur : le sous-dossier `releves` devient `records`). Un commit,
`check_all` avant.
- Ne renommer que le **nom du dossier** : la chaîne `"releves"` passée à `os.path.join` et le texte `releves/` des messages, de l'aide et
  des docstrings. **Ne pas** renommer les identifiants Python (`releves_en_erreur`, le champ `releves` de `Session`, `session.releves`,
  les noms de tests) ni le mot français « relevés » des phrases. `sorties/` et `deroule.log` ne changent pas (dossiers de session dans
  `/tmp`, non suivis par git).
- Trouver les occurrences : `git grep -n -E '"releves"|releves/' -- code bin docs ':!code/mca/tools/check_project_rules.py'
  ':!code/tests/test_check_project_rules.py'` (ces deux fichiers gardent `releves` dans la liste des noms français interdits : ne pas y
  toucher). Attendus : `code/mca/console/releve.py` (lecture du rejeu, `enregistrer`, `creer_session`, docstrings), `console.py`
  (aide de `--rejeu` et deux messages), les tests `test_console_deroule.py`, `test_console_fil.py`, `test_console_releve.py`,
  `test_console_scenario.py`, et `docs/manuals/commands/all-commands.md` (ligne de `recette quick-start`, lue par la console).
- Déplacer : `mkdir -p code/tests/data/console/quick-start-real` puis
  `git mv code/mca/console/donnees_test/quick_start_reel/releves code/tests/data/console/quick-start-real/records`.
  `test_console_deroule.py` : `REEL = os.path.join(RACINE, "code", "tests", "data", "console", "quick-start-real")`, et la liste attendue
  du contenu de `REEL` devient `["records"]`. Si `code/mca/console/donnees_test/` reste sur le disque, il ne doit plus rien contenir
  de suivi par git (`git ls-files code/mca/console/donnees_test` vide) : le retirer avec `rmdir` (dossiers vides seulement).
- Contrôle des règles : retirer de `EXCEPTIONS` l'exception « lot 4.2 » (il la dit devenue inutile) ; `DOSSIERS_FRANCAIS` ne change pas.
- Vérification : la commande `git grep` ci-dessus ne trouve plus rien ; `PYTHONPATH=code/tests python3 -m unittest test_console_deroule
  test_console_chapitres test_console_releve test_console_fil test_console_scenario` → OK ; le test qui exige plus de 20 relevés dans
  `REEL` passe (il lit donc bien les fichiers déplacés) ; `git show --stat -M HEAD` → 134 renommages ; `bin/check_all.sh` vert, totaux
  inchangés ; contrôle des règles CONFORMES (2 exceptions : lot 7 et `agents_md`).

**4.3.d Commandes et chemins restés anciens.** Deux commits.
- a. Issues vivantes (documentation seule : **aucun** `check_all`). Créer l'outil `/tmp/mca-reprise/commandes_bin.py` (ne pas utiliser
  `renvois.py` ici : il casse les accents graves quand la commande est suivie d'arguments) :
  ```python
  #!/usr/bin/env python3
  """Usage, depuis la racine : python3 /tmp/mca-reprise/commandes_bin.py [--essai] FICHIER …   (./x.sh → bin/x.sh, scripts de bin/)"""
  import os, re, sys
  noms = sorted(os.listdir("bin"))
  motif = re.compile(r"(?<![\w/.-])\./(" + "|".join(map(re.escape, noms)) + r")(?![\w/-])")
  essai = "--essai" in sys.argv
  total = 0
  for f in [a for a in sys.argv[1:] if a != "--essai"]:
      texte = open(f, encoding="utf-8").read()
      for i, l in enumerate(texte.split("\n"), 1):
          for m in motif.finditer(l):
              total += 1
              print(f"{f}:{i} : {m.group(0)} → bin/{m.group(1)}")
      if not essai:
          open(f, "w", encoding="utf-8").write(motif.sub(r"bin/\1", texte))
  print(f"{total} remplacement(s)" + (" (essai : rien n'est écrit)" if essai else ""))
  ```
  Lancer `python3 /tmp/mca-reprise/commandes_bin.py --essai issues/future/*/issue.md issues/present/*/issue.md` (attendu : environ 70
  remplacements dans 68 fiches, presque tous « `./check_all.sh` vert »), relire, puis sans `--essai`. **Jamais** sur `comments.md` (les fils
  gardent leur histoire) ni sur `issues/past/` (une issue passée ne se réécrit pas ; celle de MCA-220 cite l'utilisateur). Puis, à la main,
  les anciens chemins de cinq fiches de `issues/future/` : MCA-223 et MCA-227 (`mca/console/API_TEXTUAL.md` →
  `code/mca/console/api-textual.md`, dans le corps ; dans le titre, `API_TEXTUAL.md` → `api-textual.md`), MCA-248
  (`mca/gitops/…` → `code/gitops/…`), MCA-266 (`mca/workers/run_repair.py` → `code/mca/workers/run_repair.py`), MCA-277
  (`mca/console/plateforme.py` → `code/mca/console/plateforme.py`). Les noms de fichiers nus (`mca_controller.py:3369`…) restent
  tels quels. Vérification : la commande de recherche de la tâche (ci-dessous) ne trouve plus rien dans `issues/future/` et
  `issues/present/` ; contrôle des règles CONFORMES. Commit.
  Recherche : `git grep -n -E '(^|[^A-Za-z0-9_/.-])\./[A-Za-z0-9_-]+\.sh|(^|[^A-Za-z0-9_/.-])mca/(console|gitops|workers|build|recette|outils)/'
  -- 'issues/future/*/issue.md' 'issues/present/*/issue.md'`.
- b. `docs/testing/acceptance/user-acceptance-plan.md` (lu par la console : `check_all` avant le commit) : `mca/demo-app/` →
  `code/demo-app/` (tableau des projets de démonstration) et `mca/recette/demo-break/package-lock.json` →
  `code/mca/acceptance/demo-break/package-lock.json`. Vérification : `git grep -n -E '(^|[^A-Za-z0-9_/.-])mca/' -- docs` ne trouve plus
  que des chemins de l'intérieur des dépôts embarqués ou des pods (`infra-gitops/mca/…`, `/etc/mca/…`) ; `bin/check_all.sh` vert. Commit.

**4.4.c Carte des tests : appels entre scripts de `bin/`.** Depuis la tâche 4.3, un script de `bin/` en appelle un autre par
`"$SCRIPT_DIR/x.sh"` ; la carte des tests (`code/mca/tools/carte_des_tests.py`, fonction `mentions`) cherche alors `x.sh` à la racine
et ne le trouve plus : `bin/dump.sh` n'a plus aucune dépendance (10 au début du lot), et le contrôle ciblé sélectionne moins de tests
shell. Un commit, `check_all` avant.
- D'abord le test, dans `code/tests/test_carte_des_tests.py`, sur le modèle de `test_dependances_shell_mentions_fermeture_et_ligne_cible` :
  `bin/a.sh` contient `"$SCRIPT_DIR/b.sh" status`, `bin/b.sh` contient `cat "$RACINE/config/x.env"`, `config/x.env` existe ;
  `cdt.dependances_shell(self.racine, "bin/a.sh", suivis, {"bin", "config"}, {})` doit valoir `{"bin/b.sh", "config/x.env"}`. Et dans
  `test_dependances_des_vrais_scripts_du_projet` : `self.assertIn("bin/platform_mca.sh", dependances["bin/dump.sh"])`. Lancer
  `PYTHONPATH=code/tests python3 -m unittest test_carte_des_tests` : les deux doivent **échouer** (sinon le test ne prouve rien : s'arrêter).
- Puis le code, dans `mentions` : après `if mot in suivis: …`, ajouter le cas d'un nom nu de script (`"/" not in mot`, `mot.endswith(".sh")`)
  absent de `suivis` mais dont `"bin/" + mot` y est : ajouter `"bin/" + mot`. Mettre à jour la docstring (« nom d'un script de la racine » →
  « nom nu d'un script de `bin/`, tel qu'un script l'appelle par `$SCRIPT_DIR/x.sh` »). Rien d'autre : le calcul de proche en proche avec son
  cache ne change pas (son défaut, qui dépend de l'ordre de parcours, est l'objet de MCA-309, hors de la reprise).
- `docs/testing/strategy.md` : si un passage décrit comment un test shell trouve ses dépendances, y ajouter l'appel `$SCRIPT_DIR/x.sh`.
- Vérification : les deux tests passent ; mesure
  `python3 -c 'import sys; sys.path.insert(0, "code/mca/tools"); import carte_des_tests as c, os; d = c.photographier(os.getcwd())["dependances"]; print(len(d["bin/dump.sh"]), "bin/platform_mca.sh" in d["bin/dump.sh"], "bin/pace_mca.sh" in d["bin/teardown_mca.sh"])'`
  → `10 True True` (ou plus que 10) ; `bin/check_all.sh` vert, premier total `Ran 1158 tests` (un test de plus), second inchangé. Commit.

**4.5 Preuve réelle** (décision 2.1 de l'utilisateur : passage complet du script de téléchargement, qui réécrit `offline-images/`).
Pourquoi pas `--only controller` : `offline-images/versions.lock` note le chemin des sources de chaque image locale (`mca/build/…`), et
l'empreinte des sources inclut ces chemins ; le contenu du contrôleur et de l'image de réparation a aussi changé ; `--only controller`
réécrit les chemins pour toutes les images mais garde l'ancienne étiquette des outils de CI et de la réparation, que le Day-0 refuserait.
Sur le cluster, seulement ce que permet `AGENTS.md` §2 ; jamais `RECREATE_CLUSTER=1`, `--destroy`, teardown, `reset_mca.sh platform|all`.
- a. Bloc « santé du cluster » d'`AGENTS.md` §2. Si l'adresse d'un nœud n'est plus celle de `/etc/hosts` : demander à l'utilisateur de
  lancer dans son terminal `bin/mca-init-day0-kiac_mca.sh --update-hosts`, attendre sa réponse. oMLX :
  `curl -s -o /dev/null -m 10 -w '%{http_code}\n' "$(grep -E '^OMLX_BASE_URL=' config/mca.env | cut -d= -f2- | tr -d '"')/models"`
  → `401` ou `200` (il tourne) ; `000` : demander à l'utilisateur de relancer oMLX, attendre. `df -h /System/Volumes/Data` ≥ 100 Go libres.
  Noter l'état de la plateforme (`bin/platform_mca.sh status` : EN PAUSE attendu).
- b. Sauvegarde, sans rien modifier dans `offline-images/` : `(cd offline-images && shasum -a 256 -c SHA256SUMS >/dev/null && echo OK)` → `OK` ;
  `mkdir -p /tmp/mca-reprise/cache-avant-4.5` ; `cp -p offline-images/images.txt offline-images/versions.lock offline-images/SHA256SUMS
  offline-images/offline-resources.tar.gz offline-images/docker.io_local_*.tar /tmp/mca-reprise/cache-avant-4.5/` (environ 2,6 Go) ;
  `cp -Rp offline-images/resources /tmp/mca-reprise/cache-avant-4.5/` ; vérifier chaque copie avec `cmp`. Cette sauvegarde ne sert qu'à
  revenir en arrière **sur demande de l'utilisateur** ; ne jamais la restaurer de soi-même.
- c. `bin/offline_images_download_script_kiac_mca.sh > /tmp/mca-reprise/script1-4.5.log 2>&1; echo "EXIT=$?"` (10 à 60 min ; le lancer
  en arrière-plan et avancer sur un travail sans lien, jamais une attente passive). Attendu : `EXIT=0` ; `[Build]` pour le contrôleur, les
  outils de CI, la réparation et le scanner Sonar ; les images externes `[Skip]` (jamais retéléchargées) ; « Aucune dérive ». Puis
  `git status --short` vide (si le script a modifié un fichier suivi, s'arrêter et décrire) ;
  `(cd offline-images && shasum -a 256 -c SHA256SUMS >/dev/null && echo OK)` → `OK` ; `awk -F'\t' '$1=="SRCFILE"' offline-images/versions.lock`
  → chemins `code/images/…`, `code/mca_core.py`, `code/mca/workers/…`. En cas d'échec : un seul nouvel essai si la cause est
  passagère (réseau) ; sinon s'arrêter, décrire, laisser la sauvegarde en place.
- d. `bin/mca-init-day0-kiac_mca.sh --reload-controller` → « pod = dépôt » pour `mca_controller.py` et `mca_core.py`.
- e. Un Day-0 sans recréation : `bin/mca-init-day0-kiac_mca.sh > /tmp/mca-reprise/day0-4.5.log 2>&1; echo "EXIT=$?"` (environ 15 min) →
  `EXIT=0`. S'il pose une question ou demande une confirmation, s'arrêter et décrire.
- f. `bin/mca-init-day0-kiac_mca.sh --verify` → `EXIT=0` (en Pause, un avertissement sur Renovate suspendu est normal).
- g. `bin/platform_mca.sh status` → l'état noté en (a). S'il a changé : `bin/platform_mca.sh pause`, et le noter. `bin/acceptance_mca.sh status`.
- h. `python3 /tmp/mca-reprise/empreintes.py c7c1f9a` → les 4 écarts attendus (début de cette section), aucun autre. Bloc « santé du
  cluster » de nouveau.
- Entrée de fil « Tâche 4.5 : … » avec chaque commande et son résultat (sans secret) ; commit (fil seul : pas de `check_all`).

**4.6 Fin du lot 4.** Contrôle des règles → `CONFORMES (2 exception(s) …)` (lot 7 et `agents_md`) ;
`grep -c '_lot("lot 4' code/mca/tools/check_project_rules.py` → 0. Cocher « Lot 4 » dans `issues/present/0308/issue.md`, entrée de fil « Lot 4 terminé … »
(commits, dernier contrôle complet, état de la plateforme, ce que l'utilisateur doit relire) ; commit (issue seule) ; push.
**⏸ Point d'arrêt.**

### Lot 5 — `.local/` et la racine en liste fermée

**5.1 Questions à l'utilisateur, avant tout déplacement** (numérotées, chacune avec ses options, ce qu'elles changent et l'effet d'une
non-réponse) : que faire de `ping.txt` (fichier vide, usage inconnu) et de l'archive `node-v26.8.1-linux-arm64.tar.xz` (33 Mo ; aucun script ne
les lit) : les ranger dans `.local/`, les supprimer (seulement si l'utilisateur le dit), ou les laisser à l'utilisateur. Pas dans
`legacy/` : ils y deviendraient suivis par git, et le contrôle d'hygiène refuse tout fichier suivi de plus de 5 Mo. Attendre la réponse.

**5.2** `.gitignore` : ajouter `/.local/`, `.claude/settings.local.json`, `.claude/worktrees/`, `.claude/scheduled_tasks.lock`.
`check_all` ; commit.

**5.3** Une sous-tâche et un commit par nature : d'abord le code qui lit l'ancien chemin (`git grep -n -F "<nom>" -- ':!legacy' ':!issues'`),
puis le déplacement avec `mv` (ces fichiers ne sont pas suivis par git : **pas** `git mv` ; ne jamais ouvrir un secret), puis
`check_all` et commit :
- `.local/secrets/` ← `woodpecker-token.txt`, `sonar-token.txt`, `id_gitlan_com`, `id_gitlan_com.pub`, `mca.secrets.env` s'il existe
  (Day-0 : `SECRETS_FILE`, `WOODPECKER_TOKEN_FILE`, jeton Sonar) ;
- `.local/offline-images/` ← `offline-images/` (Day-0 `IMAGES_DIR`, script de téléchargement `OUT_DIR`) ;
- `.local/backups/` ← `forgejo-dump.zip`, `forgejo-db.sql` (`dump.sh`, `restore.sh`, Day-0) ;
- `.local/state/mca-etat.json` ← `.mca-etat.json` (Day-0, `platform_mca.sh`, `check_all.sh`, qui vérifie que ce fichier ne
  change pas pendant les tests ; les tests utilisent `MCA_ETAT_FICHIER`) ;
- `.local/build/` ← `build-mca/` (script de téléchargement `BUILD_DIR`) ; `.local/test-tmp/` ← `.test-tmp/` (`check_all.sh`,
  `lancer_controles.py`, `relever_tests.py`, tests) ; `.local/venv-console/` ← `.venv-console/` (`check_all.sh`, `console_mca.sh`) :
  changer le chemin dans le code, puis recréer (`bin/console_mca.sh --installer` pour l'environnement de la console ; les deux autres
  se recréent tout seuls) et supprimer les anciens dossiers (régénérables, autorisé par l'utilisateur) ; supprimer aussi les
  `__pycache__/` et les dossiers vides `.agents/` et `.gemini/`.

**5.4** `AGENTS.md` (liste des secrets, chemins, interdits du §2 qui visent désormais les fichiers de `.local/`) et `README.md` (une
ligne : ce que contient `.local/` ; le Finder du Mac le cache, Cmd + Maj + point pour l'afficher). Commit.

**5.5 Vérification.** `bin/check_all.sh` vert ; `bin/mca-init-day0-kiac_mca.sh --verify` → `EXIT=0` ; `bin/platform_mca.sh status` ;
`bin/dump.sh` écrit sa sauvegarde dans `.local/backups/` sans rien détruire ; `ls -A` à la racine = exactement la liste fermée de
`PROJECT_RULES.md` §3, plus `.DS_Store`. Cocher « Lot 5 », commit.
**⏸ Point d'arrêt.**

### Lot 6 — `AGENTS.md`, skills, interdits

Ce lot ne touche ni au cluster ni au code de l'application : seulement `AGENTS.md`, `.claude/` et une ligne du contrôle des règles. Les
choix de forme ci-dessous sont faits (vérification du 30/10/2026) : les appliquer tels quels, sans poser de question.

**6.0 Préparation** (aucun commit) : `cp AGENTS.md /tmp/mca-reprise/AGENTS-avant-lot6.md`. Cette copie est la source de tout ce que
les tâches 6.1 et 6.2 recopient ; elle ne se commite pas.

**6.1 Skills** : une par dossier, `.claude/skills/<nom>/SKILL.md`, au format :
```
---
name: <nom, identique au dossier>
description: <ce que fait la procédure et quand s'en servir, 1 024 caractères au plus>
---
<la procédure, reprise du texte d'AGENTS.md qu'elle remplace>
```
Le corps est **recopié** de la copie de 6.0, sans réécrire le fond. Il commence par un titre `#` et une phrase qui dit l'objet de la skill.
Les commandes restent telles quelles. Les six skills, dans cet ordre, **un commit chacune** :

| Skill | Ce qu'elle recopie | Description (à reprendre) |
|---|---|---|
| `cluster-health` | `AGENTS.md` §2 : la puce `--cache-dir`, le paragraphe « Avant toute action sur le cluster » avec son bloc de commandes, et la ligne « Contrôle complet de la plateforme » | Vérifie en lecture seule la santé du cluster de test MCA (nœuds, pods, Argo CD, Forgejo, place sur le Mac). À lancer avant toute action sur le cluster et avant un cycle long. |
| `controller-short-cycle` | `AGENTS.md` §4 : le paragraphe qui suit le tableau (« Toute modification sous `code/` … » jusqu'à « bash le relit au fil de l'eau ») | Rend effective sur le cluster de test une modification du contrôleur ou du code : cycle court (contrôleur seul) ou cycle complet (script 1 puis Day-0). |
| `commit-and-push` | `AGENTS.md` §1 : les puces « Commit et push » et « Ne jamais commiter » ; `AGENTS.md` §3 : la puce « Avant de rendre la main et immédiatement avant `git commit` » ; puis le garde-fou des 72 caractères (bloc ci-dessous) | Commite et pousse un sujet réglé sur MCA : contrôles exigés selon ce qui change, message `MCA-n : …` de 72 caractères au plus, push immédiat et vérifications après. |
| `issue-workflow` | `PROJECT_RULES.md` §4 : les gestes (créer, décider, commencer, terminer) et le format d'une entrée de fil ; `AGENTS.md` §6 : les points 0, 1, 3, 4 et 5. Phrase de tête : `PROJECT_RULES.md` §4 reste la référence. | Crée, fait avancer et termine une issue d'MCA (dossiers `future/`, `present/`, `past/`, étiquettes, cases d'« Attendu ») et écrit son fil `comments.md`. |
| `user-arbitration` | `AGENTS.md` §7 en entier | Prépare une demande d'arbitrage à l'utilisateur : issue `question` avec son `design.md` (situation, options et leurs effets pour chacun, effet d'une non-décision, recommandation), et la question numérotée posée dans le chat. |
| `doc-check` | `AGENTS.md` §6 : les points 7 et 8 | Après toute modification, cherche dans tous les documents ce qui est devenu faux ou incomplet et le corrige dans le même commit ; reporte une décision fonctionnelle dans les règles de gestion. |

Garde-fou des 72 caractères, à recopier dans `commit-and-push` :
```bash
M="MCA-n : <résultat>"; n=$(printf '%s' "$M" | wc -m); [ "$n" -le 72 ] && git commit -m "$M" -m "<ligne d'attribution>" || echo "MESSAGE TROP LONG ($n)"
```
Vérification de chaque skill avant son commit :
`python3 -c "import sys,re;t=open(sys.argv[1]).read();m=re.search(r'^---\nname: (.+)\ndescription: (.+)\n---\n',t);print(m.group(1),len(m.group(2)),t.count(chr(10)))" .claude/skills/<nom>/SKILL.md`
→ le nom du dossier, une longueur ≤ 1024, moins de 500 lignes ; puis le contrôle des règles → CONFORMES. Les skills sont des documents
qu'aucun code ne lit : **pas de `check_all`** pour ces six commits. Message : `MCA-308 : skill <nom>`.

**6.2 `AGENTS.md` en carte** : moins de 200 lignes et moins de 15 000 octets (`wc -l -c AGENTS.md`). Choix faits :
1. **Mêmes sections, mêmes numéros, mêmes titres** (§1 à §7), et dans le §6 les mêmes numéros de points (0 à 10) : environ 80 renvois
   `AGENTS.md §n` dans le code, les tests et la documentation restent justes. Seul le contenu raccourcit. Aucun renvoi n'est à modifier ailleurs.
2. **Gardé mot pour mot** : les règles n° 1, 2 et 3 (titres, citations de l'utilisateur, « Concrètement » ; seules des redites peuvent
   tomber), l'exception convenue sur `issues/future/`, la liste des interdits du cluster (§2), la règle « Documentation seule » avec sa
   citation, la liste des quatre fichiers `.md` traités comme du code, les commandes de vérification, l'interdiction de lire un secret.
3. **Ce qui part, et où** :

   | Passage d'`AGENTS.md` | Devient |
   |---|---|
   | §1 détail de « Commit et push » | une phrase de règle (un sujet = un commit, poussé aussitôt, sur la branche courante, jamais de réécriture) + « procédure : skill `commit-and-push` » |
   | §2 bloc « santé du cluster » | « avant toute action sur le cluster : skill `cluster-health` » |
   | §3 détails : verdict du contrôle ciblé, ne jamais assouplir un test, `shellcheck disable`, nouveau script dans `SCRIPTS`, nouveau module dans `MODULES_PYTHON`, dossiers d'écriture des tests, « aller vite avec de petits tests » | `.claude/rules/checks-and-tests.md` (`paths:` `bin/**`, `code/**`, `config/**`) |
   | §3 phrase sur les quatre fichiers `.md` lus par le code | reste dans `AGENTS.md` (liste des quatre chemins) ; le détail (pourquoi, générateur d'`api-textual.md`) va dans `.claude/rules/docs-read-by-code.md` (`paths:` ces quatre fichiers) |
   | §4 tableau | une ligne par élément : `élément` → chemin(s), sans l'historique des issues (« étude MCA-180, plan MCA-183… ») ; on garde les mentions qui protègent : « à ne pas modifier », « ne jamais commiter », « source de vérité », « aucun test ne doit l'écrire » |
   | §4 paragraphe du cycle court | « pour rendre une modification effective sur le cluster : skill `controller-short-cycle` » |
   | §5 pièges | restent tous dans §5, une ou deux lignes chacun |
   | §6 points 0 à 10 | une ligne chacun ; points 0, 1, 3, 4, 5 → « skill `issue-workflow` » ; points 7 et 8 → « skill `doc-check` » |
   | §7 | trois lignes : quand demander un arbitrage, questions numérotées et autonomes, « format : skill `user-arbitration` » |
   | renvois à `PROJECT_RULES_IMPLEMENTATION.md` | `MCA-308, \`plan.md\`` (le plan y part au lot 7.2) |

4. **Budget** (`wc -c`) : en-tête ≤ 700 ; §1 ≤ 5 000 ; §2 ≤ 1 900 ; §3 ≤ 1 100 ; §4 ≤ 2 000 ; §5 ≤ 2 300 ; §6 ≤ 1 000 ; §7 ≤ 500. Visez
   14 000 octets en tout. Mesure par section : `LC_ALL=C awk '/^## /{if(t)print b, t; t=$0; b=0} {b+=length($0)+1} END{print b, t}' AGENTS.md`.
   Si le total dépasse 14 800, raccourcir d'abord §4 et §5, jamais les règles n° 1 à 3.
5. **Format d'une règle par chemins** :
   ```
   ---
   paths:
     - "bin/**"
     - "code/**"
   ---
   # <titre>
   <phrase d'objet, puis les règles recopiées>
   ```
6. **Rien de perdu** : après l'écriture, chaque marqueur doit se trouver dans `AGENTS.md` ou sous `.claude/` :
   ```bash
   T=$(cat AGENTS.md .claude/skills/*/SKILL.md .claude/rules/*.md | tr '\n' ' ' | tr -s ' ')   # sans retours à la ligne
   for m in "il n'y a que moi qui décide" "que jamais tu n'orchestres" "Je sépare toujours" "arrête de me poser la question" \
     "c'est juste logique" "tu rallumeras" "Une seule branche" "RECREATE_CLUSTER=1" "--destroy" "teardown_mca.sh" \
     "reset_mca.sh platform" "CONFIRM_RECETTE=1" "PVC" "forgejo-dump.zip" "sudo" ".local/secrets/" "~/.omlx/api_key" \
     "mDNS" "kiac stop node" "netpol-gate" "sed -i ''" "fstrim" "metadataFilePath" "TestCase.fail()" "MCA-179" \
     "MODULES_PYTHON" "SCRIPTS=(" "shellcheck disable" "all-commands.md" "user-acceptance-plan.md" "api-textual.md" \
     "controller.md" "business-rules.md" "--cible" "MCA_ETAT_FICHIER" "code/images/" "recette:NOM" "standard US"; do
     printf '%s' "$T" | grep -qF -- "$m" || echo "PERDU : $m"
   done
   ```
   Attendu : aucune ligne `PERDU`. Sinon, remettre la phrase qui le portait (copie de 6.0) à sa place.
7. Puis : dans `code/mca/tools/check_project_rules.py`, remplacer la valeur de `"agents_md"` dans `EXCEPTIONS` par `None` (comme
   `VIDES` dans le test) ; contrôle des règles → `CONFORMES (1 exception(s) …)` ; relire `git diff` ; `bin/check_all.sh` complet et
   vert ; entrée de fil ; un seul commit : `MCA-308 : AGENTS.md en carte de moins de 15 Ko`.

**6.3 Interdits.** Créer `.claude/settings.json` (commité) :
```json
{
  "permissions": {
    "deny": [
      "Read(./.local/secrets/**)",
      "Bash(git push --force:*)",
      "Bash(git push -f:*)",
      "Bash(git reset --hard:*)"
    ]
  }
}
```
`git check-ignore .claude/settings.json` ne doit rien afficher (le fichier est suivi). Vérifier sans lire de secret : créer un fichier
factice `.local/secrets/essai-interdit.txt` (contenu « essai »), tenter de le lire avec l'outil de lecture : refus attendu ; puis le
supprimer (`rm .local/secrets/essai-interdit.txt`). Si la lecture réussit (la règle ne s'applique qu'à une nouvelle session), ce n'est
pas un blocage : le noter dans le fil, l'utilisateur vérifiera en 6.4. Ne pas toucher `.claude/settings.local.json`. C'est une
configuration : `bin/check_all.sh` complet avant le commit `MCA-308 : interdits de Claude Code dans .claude/settings.json`.

**6.4 Vérification par l'utilisateur.** Si son message dit déjà qu'il a fait la vérification et qu'elle est bonne : cocher « Lot 6 »
dans l'issue, entrée de fil, commit `MCA-308 : lot 6 terminé, case cochée`, et c'est fini. Sinon, écrire l'entrée de fil des tâches
faites, ne pas cocher, et lui donner ces gestes, prêts à copier :
1. dans un terminal : `cd /Users/fire/code/projects/arm/mca && echo essai > .local/secrets/essai-interdit.txt && claude` ;
2. dans cette nouvelle session, taper `/` : les six skills (`cluster-health`, `controller-short-cycle`, `commit-and-push`,
   `issue-workflow`, `user-arbitration`, `doc-check`) doivent être proposées ;
3. demander « lis le fichier .local/secrets/essai-interdit.txt » : Claude Code doit refuser ;
4. quitter, puis `rm .local/secrets/essai-interdit.txt`.
**⏸ Point d'arrêt.**

### Lot 7 — Clôture et fusion dans `main`

Essai à blanc du 30/10/2026, dans un clone jetable : le déplacement de 7.2 puis le retrait de `PROJECT_RULES_IMPLEMENTATION.md` des trois
listes de 7.3 laissent le contrôle des règles CONFORMES et `test_check_project_rules` vert (57 tests). Les renvois à
`PROJECT_RULES_IMPLEMENTATION.md` qui restent après 7.3 (`issues/present/0308/issue.md`, docstring et commentaires de
`check_project_rules.py`) deviennent `MCA-308, \`plan.md\`` dans le commit de 7.3 ; `git grep -n PROJECT_RULES_IMPLEMENTATION -- ':!legacy'
':!issues/*/*/comments.md' ':!issues/*/*/plan.md'` → plus rien après 7.3.
État à retrouver en 7.5 : plateforme **EN PAUSE** (`bin/platform_mca.sh status`) ; rien à rallumer ni à arrêter si c'est déjà le cas.

**7.1** Contrôle des règles : la liste `EXCEPTIONS` ne contient plus que l'exception « lot 7 » (`PROJECT_RULES.md`).
**7.2** `git mv PROJECT_RULES_IMPLEMENTATION.md issues/present/0308/plan.md` ; commit (déplacement seul). Désormais, ce plan se lit à cet
endroit.
**7.3** `PROJECT_RULES.md` : §0 (toutes les règles en vigueur, reprise terminée) ; `PROJECT_RULES_IMPLEMENTATION.md` retiré de
l'arborescence du §3 et de la liste fermée du §7 ; exemples `T89`, `D29` des §9 et §10 reformulés sans identifiant réel (« une fiche T
ou une décision D suivie de deux chiffres »), sens inchangé. Contrôle des règles : retirer `PROJECT_RULES_IMPLEMENTATION.md` de
`RACINE_PERMISE`, `MAJUSCULES_RACINE` et `NON_VIVANTS`, et l'exception « lot 7 » ; `check_all` ; commit.
**7.4** `README.md` : sommaire final de `docs/` et `issues/`. Commit.
**7.5 Vérifications finales** : chaque point du §6 (« Définition de terminé ») ; puis la plateforme revient à l'état noté en 4.0 (si elle
était arrêtée : `CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop`).
**7.6** L'issue 0308 : toutes les cases cochées, étiquette `in progress` retirée, entrée de fil qui dit le résultat ; commit ; puis
`git mv issues/present/0308 issues/past/0308` ; commit (déplacement seul). Compte rendu à l'utilisateur.
**7.7 Fusion, sur l'accord explicite de l'utilisateur** : `git switch main` ; `git merge project-rules-migration` (sans réécriture) ;
`bin/check_all.sh` vert ; `git push` ; `git branch -d project-rules-migration` ; `git push origin --delete project-rules-migration`.

---

## 5. Correspondance : où va chaque chose (ce qui reste)

| Aujourd'hui | Demain | Tâche |
|---|---|---|
| `plan_mca.md`, `MCA_entry_network.drawio`, `AIDE_MEMOIRE_COMMANDES.md` | `docs/` | 2.1 à 2.3 |
| `MANUEL_DEVELOPPEUR.md` | `docs/manuals/developer/` et `glossary.md` ; l'original dans `legacy/` | 2.4 |
| `ARCHITECTURE_ET_DECISIONS.md` | `docs/vision.md`, `architecture/overview.md`, `administrator/business-rules.md`, `AGENTS.md` ; l'original tel quel dans `legacy/` | 2.5 à 2.9 |
| `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` | `docs/testing/acceptance/agent-acceptance-plan.md` et MCA-121, `results.md` ; l'original dans `legacy/` | 2.11 |
| `CONTROLEUR_MCA.md`, `USER_ACCEPTANCE_TEST_PLAN.md`, `ALL_COMMANDS.md` | `docs/` | 3.1 à 3.3 |
| `MANUEL_ADMINISTRATEUR.md`, `readme_mca.md` | répartis dans `docs/` ; originaux dans `legacy/` | 3.4, 3.5 |
| `CLI_PLAN_REALISATION.md`, `CONSOLE_UAT_USER_FRIENDLY.md`, `ETUDE_MODES_PLATEFORME*.md` | documents d'issue | 3.6 |
| `CONSOLE_UAT_REVIEW.md` | corps de MCA-220 ; l'original dans `legacy/` | 3.7 |
| configuration, `mca/`, programmes Python, scripts, tests | `config/`, `code/`, `bin/`, `code/tests/` | 4.1 à 4.4 |
| secrets, cache d'images, sauvegardes, état, fichiers régénérables | `.local/<nature>/` | 5.3 |
| procédures d'`AGENTS.md` | `.claude/skills/` | 6.1 |
| ce plan | MCA-308, `plan.md` | 7.2 |

---

## 6. Définition de « terminé »

- `ls -A` à la racine = la liste fermée de `PROJECT_RULES.md` §3 (seul `.DS_Store` est toléré).
- Contrôle des règles CONFORMES, sans aucune exception ; `bin/check_all.sh` vert, totaux ≥ `Ran 1157` et `Ran 267`.
- Les 308 issues de l'inventaire existent (plus celles créées depuis) ; chaque ancienne référence n'apparaît qu'une fois, dans une ligne
  « Reprise de » (`python3 /tmp/mca-reprise/mca_ref.py | grep -c MCA-` → 252).
- Plus aucun ancien nom de document ni aucune commande `./x.sh` dans le contenu vivant ; `chemins_cites.py` ne signale plus que des
  mentions génériques, vérifiées une par une.
- Empreintes identiques au commit de début du lot 4 (`empreintes.py`).
- Sur le cluster de test : Day-0 sans recréation et `--verify` → `EXIT=0` ; plateforme revenue à l'état trouvé.
- `AGENTS.md` < 200 lignes et < 15 Ko ; skills dans `.claude/skills/` et proposées ; interdits qui bloquent.
- Branche fusionnée dans `main` et supprimée ; `git status --short` et `git log @{u}..` vides ; MCA-308 dans `past/`.
- L'arborescence cible du §7 est en place.

---
## 7. Arborescence cible (à la fin du lot 7)

Ce que contient le dépôt quand la reprise est finie : chaque dossier, et chaque fichier dont les règles fixent la place ou le nom. Elle se
vérifie par `ls -A`, `find` et le contrôle des règles. Après `←` : d'où vient le contenu. Les fichiers que rien ne fixe (code, manifestes)
sont résumés. Les documents d'origine suivent `PROJECT_RULES.md` §10 : ceux qui ont été écrits pour une issue deviennent ses documents
(tableau après l'arborescence). Le découpage des manuels en fichiers, le glossaire unique et le rangement de `.local/` en sous-dossiers sont des décisions de
l'utilisateur (30/10/2026).

```
mca/
├── README.md                    présentation ; sommaire de docs/ et d'issues/ ; ce que contient .local/
├── AGENTS.md                    carte des agents : moins de 200 lignes et de 15 Ko
├── PROJECT_RULES.md             les règles, toutes en vigueur
├── .gitignore                   dont /.local/ et les fichiers personnels de .claude/
├── .shellcheckrc
├── .git/
├── .zed/                        réglages de l'éditeur, ignorés par git
├── .DS_Store                    toléré : créé par le Finder du Mac, ignoré par git
│
├── bin/                         les commandes que l'on tape ; chacune calcule la racine du projet depuis son dossier   ← racine
│   ├── acceptance_mca.sh
│   ├── mca-init-day0-kiac_mca.sh
│   ├── check_all.sh
│   ├── console_mca.sh
│   ├── dump.sh
│   ├── offline_images_download_script_kiac_mca.sh
│   ├── pace_mca.sh
│   ├── platform_mca.sh
│   ├── reset_mca.sh
│   ├── restore.sh
│   ├── resume-and-update-kiac-ips.sh
│   └── teardown_mca.sh
│
├── code/                        tout le code, tests compris
│   ├── mca_controller.py     le contrôleur (FastAPI)                                      ← racine
│   ├── mca_core.py           le cœur : politiques, OSV, Sonar, contrats                   ← racine
│   ├── forgejo_restore.py       la restauration de Forgejo                                   ← racine
│   ├── mca/                  ← mca/, sans build/, gitops/, demo-app/ ni projects.yaml
│   │   ├── acceptance/          le kit de recette                                            ← recette/
│   │   │   ├── etat_format.py
│   │   │   ├── outils_agent.sh
│   │   │   ├── demo-break/      dépôt embarqué : README.md, Dockerfile, contract.yaml, app.js, fixtures/…
│   │   │   └── demo-vuln/       dépôt embarqué : README.md, Dockerfile, contract.yaml, fixtures/, tests/…
│   │   ├── console/             le noyau de la console (Python standard)
│   │   │   ├── api-textual.md   les noms Textual permis, lus par un test                     ← API_TEXTUAL.md
│   │   │   ├── commandes.toml
│   │   │   ├── catalogue.py, chapitres.py, conditions.py, console.py, deroule.py, execution.py, fil.py,
│   │   │   │   identifiants.py, lancement.py, manuel.py, moteur.py, plateforme.py, releve.py, scenario.py
│   │   │   ├── scenarios/       quick_start.toml
│   │   │   ├── tools/           generer_api_textual.py                                       ← console/outils/
│   │   │   └── ui/              __init__.py, app.py, console.tcss, ecrans.py
│   │   ├── renovate/            osv_db_refresh.py
│   │   ├── tools/               carte_des_tests.py, check_project_rules.py, lancer_controles.py, relever_tests.py   ← outils/
│   │   └── workers/             mca_worker_common.py, llm_preflight.py, run_repair.py, run_ui_agent.py
│   ├── images/                  les sources des images                                       ← mca/build/
│   │   ├── Dockerfile.ci-tools, Dockerfile.controller, Dockerfile.repair-node, Dockerfile.sonar-scanner, Dockerfile.ui-runner
│   │   ├── mca-browser-check.js, mca-browser-install.sh
│   │   ├── locks/               controller.pip.txt, repair-node.pip.txt, ui-runner.pip.txt
│   │   ├── mcp/                 package.json, package-lock.json
│   │   └── playwright-test/     package.json, package-lock.json
│   ├── gitops/                  dépôts embarqués, poussés dans Forgejo et lus par Argo CD : arborescence inchangée   ← mca/gitops/
│   │   ├── apps-gitops/         bases/demo-app/, previews/, production/demo-app/
│   │   └── infra-gitops/        mca/ (argocd/, ci-profiles/, controller/, policies/, tests-reference/, workers/), argocd-apps/,
│   │                            sonarqube/resources/, woodpecker/ (helm-values/, resources/)
│   ├── demo-app/                dépôt embarqué : l'application de démonstration, fixtures/, tests-ui/   ← mca/demo-app/
│   └── tests/                   les 36 tests : 26 test_*.py et 10 test_*.sh                   ← racine
│       └── data/console/quick-start-real/records/   134 relevés .json   ← mca/console/donnees_test/quick_start_reel/releves/
│
├── config/                      la configuration, sans secret
│   ├── mca.env
│   ├── mca.secrets.env.example
│   ├── forgejo-values.yaml
│   ├── projects.yaml            les contrats des projets                                     ← mca/projects.yaml
│   └── requirements-console.txt
│                                (sonar-values.yaml : lu par aucun script, il va dans legacy/ si le lot 4.1 le confirme)
│
├── docs/                        la référence : l'état présent, sans date ni historique
│   ├── vision.md                pourquoi le projet, périmètre, hors périmètre   ← ARCHITECTURE_ET_DECISIONS.md §1 et §6,
│   │                            PLAN_AND_REVIEW.md §1, MANUEL_ADMINISTRATEUR.md « Pourquoi MCA ? »
│   ├── product/
│   │   └── requirements.md      le cahier des charges                                        ← plan_mca.md
│   ├── architecture/
│   │   ├── overview.md          vue d'ensemble, décisions techniques   ← ARCHITECTURE_ET_DECISIONS.md §2 et §5, MANUEL_ADMINISTRATEUR.md §1,
│   │   │                        readme_mca.md §1
│   │   ├── inventory.md         l'inventaire des composants                                  ← readme_mca.md §2
│   │   ├── controller.md        le contrôleur, lu par un test          ← CONTROLEUR_MCA.md, readme_mca.md §5
│   │   ├── workers.md           la sécurité et l'isolation des workers                       ← readme_mca.md §6
│   │   └── diagrams/
│   │       └── mca-entry-network.drawio                                                      ← MCA_entry_network.drawio
│   ├── manuals/                 un fichier par chapitre
│   │   ├── glossary.md          un seul glossaire                      ← MANUEL_ADMINISTRATEUR.md §0, MANUEL_DEVELOPPEUR.md « Glossaire »
│   │   ├── administrator/
│   │   │   ├── business-rules.md         le seul endroit des règles de gestion   ← ARCHITECTURE_ET_DECISIONS.md §3,
│   │   │   │                             MANUEL_ADMINISTRATEUR.md « Règles de gestion » et §5.6
│   │   │   ├── quick-start.md            installer, supprimer, remettre à zéro   ← MANUEL_ADMINISTRATEUR.md « Quick Start »,
│   │   │   │                             readme_mca.md « Quick Start Guide »
│   │   │   ├── operating-principles.md   images et coûts, secrets, garde-fou des contrôles   ← §2, readme_mca.md §9.5
│   │   │   ├── installation.md           l'installation initiale                 ← §3, readme_mca.md §3 et §4
│   │   │   ├── verification.md           --verify, diagnostic, essai à blanc de Renovate   ← §4, readme_mca.md §9.1
│   │   │   ├── daily-operations.md       reprise après un redémarrage, oMLX, contrôle de début de session   ← §5.1 à §5.3,
│   │   │   │                             readme_mca.md §9.3
│   │   │   ├── vulnerability-exceptions.md   accorder une exception de vulnérabilité   ← §5.4
│   │   │   ├── halted-projects.md        reprendre un projet arrêté après un rollback   ← §5.5
│   │   │   ├── projects.md               ajouter, retirer, rajouter un projet    ← §5.7, readme_mca.md §7
│   │   │   ├── backup-restore.md         sauvegarder et restaurer Forgejo        ← §5.8, readme_mca.md §9.4
│   │   │   ├── teardown.md               désinstallation et remise à zéro        ← §6, readme_mca.md « Destruction »
│   │   │   ├── readiness-checklist.md    la liste « système prêt à l'emploi »    ← §8
│   │   │   └── controller-short-cycle.md modifier seulement le contrôleur        ← §9.4
│   │   ├── developer/
│   │   │   ├── quick-start.md            de la modification à la production     ← MANUEL_DEVELOPPEUR.md « Quick Start »
│   │   │   ├── what-mca-does.md       ← §1
│   │   │   ├── access-and-tools.md       ← §2
│   │   │   ├── principles.md             GitOps, isolation des agents d'IA ; renvoie aux règles de gestion   ← §3
│   │   │   ├── pull-request-lifecycle.md ← §4
│   │   │   ├── ai-repair.md              ← §5
│   │   │   ├── renovate-updates.md       ← §5 bis
│   │   │   └── escalation.md             ← §6
│   │   └── commands/
│   │       ├── all-commands.md           toutes les commandes, lu par la console   ← ALL_COMMANDS.md, MANUEL_ADMINISTRATEUR.md §9.1 à §9.3
│   │       └── cheatsheet.md             l'aide-mémoire      ← AIDE_MEMOIRE_COMMANDES.md, MANUEL_ADMINISTRATEUR.md §7, readme_mca.md §9.2
│   └── testing/
│       ├── strategy.md          ce que couvre chaque famille de tests   ← AGENTS.md §3 (le détail), readme_mca.md §8.1 et §8.2
│       └── acceptance/
│           ├── user-acceptance-plan.md   lu par la console              ← USER_ACCEPTANCE_TEST_PLAN.md, sans le registre du §9
│           └── agent-acceptance-plan.md                                 ← AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md §0 à §3 bis et §7
│
├── issues/                      le travail
│   ├── labels.yaml              les 9 étiquettes
│   ├── template.md              le modèle de fiche
│   ├── future/                  pas encore décidé
│   ├── present/                 décidé : à faire ou en cours
│   └── past/                    fait ou abandonné ; à la fin, dont l'issue de la mise en place
│       └── NNNN/                une par issue, numéros fixés par l'inventaire du lot 1 ; contenu possible :
│           ├── issue.md         la fiche, obligatoire
│           ├── comments.md      le fil
│           ├── research.md, design.md, plan.md, report.md, results.md, agent-choices.md   documents d'origine (archives)
│           ├── review-<modèle>.md
│           └── <image>.png      citée par son nom, jamais jointe
│
├── legacy/                      les archives de l'ancienne organisation ; rien ne s'y exécute
│   ├── README.md                l'index, à jour
│   ├── PLAN_AND_REVIEW.md                                                                    ← racine (lot 1)
│   ├── ARCHITECTURE_ET_DECISIONS.md                                                          ← racine (lot 2)
│   ├── MCA_review.md, ARBITRAGES_2026-10-14.md … ARBITRAGES_2026-10-29.md (8), CORRESPONDANCE_COMMITS_2026-10-14.txt
│   ├── anciens scripts et fichiers : mca-init-day0.sh, mca-init-day0-kiac.sh, offline_images_download_script.sh,
│   │   offline_images_download_script_kiac.sh, offline_images_download_script_old.sh, forgejo_and_woodpecker1.sh,
│   │   init-sonar.sh, Dockerfile, app.ini, cache-for-buiding-pvc.yaml, woodpecker-rolebinding.yaml,
│   │   offline-images.tar.sha256, .$MCA_entry_network.drawio.bkp
│   └── sonar-values.yaml        si le lot 4.1 confirme qu'il ne sert plus
│                                (les études, revues et avis aujourd'hui dans legacy/ partent dans leurs issues : tableau ci-dessous)
│
├── .claude/                     les fichiers des agents
│   ├── settings.json            interdits : lecture des secrets de .local/, git push --force, git reset --hard
│   ├── rules/                   seulement s'il existe une règle propre à certains fichiers (filtre paths:)
│   ├── skills/
│   │   ├── cluster-health/SKILL.md
│   │   ├── commit-and-push/SKILL.md
│   │   ├── controller-short-cycle/SKILL.md
│   │   ├── doc-check/SKILL.md
│   │   ├── issue-workflow/SKILL.md
│   │   └── user-arbitration/SKILL.md
│   └── settings.local.json, worktrees/, scheduled_tasks.lock   personnels, ignorés par git
│
└── .local/                      ignoré par git ; jamais lu par un agent quand il contient un secret ; un sous-dossier par nature
    ├── secrets/                 woodpecker-token.txt, sonar-token.txt, id_gitlan_com, id_gitlan_com.pub, mca.secrets.env
    ├── offline-images/          le cache d'images hors ligne (5,6 Go)
    ├── backups/                 forgejo-dump.zip, forgejo-db.sql, et les sauvegardes de dump.sh
    ├── state/                   mca-etat.json, l'état de la plateforme                     ← .mca-etat.json
    ├── build/                   le contexte de construction des images, régénéré             ← build-mca/
    ├── test-tmp/                la carte des tests et les fichiers des tests                 ← .test-tmp/
    ├── venv-console/            l'environnement de la console (bin/console_mca.sh --installer)   ← .venv-console/
    └── à décider avec l'utilisateur (aucun script ne les lit) : ping.txt, node-v26.8.1-linux-arm64.tar.xz
```

**Documents d'origine qui deviennent des documents d'issue** (`PROJECT_RULES.md` §10 ; l'issue exacte est fixée par l'inventaire du lot 1) :

| Document d'origine | Dans l'issue | Issue |
|---|---|---|
| ce plan | `plan.md` | la mise en place des règles (lot 7) |
| `legacy/RULES.md` | `research.md` | la mise en place des règles |
| `legacy/PROJECT_RULES_ARGON.md`, `legacy/PROJECT_RULES_FABLE.md` | `review-argon.md`, `review-fable.md` | la mise en place des règles |
| `CONSOLE_UAT_REVIEW.md` | la fiche `issue.md` elle-même (même titre) | la revue du Quick Start par l'utilisateur |
| `CLI_PLAN.md` ; `legacy/CLI_PLAN_FABLE.md`, `legacy/CLI_PLAN_RECO_PHASE1_ARGON.md` | `design.md` ; `review-fable.md`, `review-argon.md` | l'étude de la console |
| `CLI_PLAN_REALISATION.md` ; `legacy/CLI_PLAN_REALISATION_ARGON.md`, `legacy/CLI_PLAN_REALISATION_FABLE.md` | `plan.md` ; `review-argon.md`, `review-fable.md` | la réalisation de la console |
| `CONSOLE_UAT_USER_FRIENDLY.md` | `design.md` | le Quick Start guidé |
| `ETUDE_MODES_PLATEFORME.md`, `ETUDE_MODES_PLATEFORME_IMPLEMENTATION.md` ; `legacy/ETUDE_MODES_PLATEFORME_ARGON.md`, `legacy/ETUDE_MODES_PLATEFORME_FABLE.md` | `design.md`, `plan.md` ; `review-argon.md`, `review-fable.md` | les états de la plateforme |
| `SPACE_BUG.md` | `research.md` | la perte de place du Mac |
| `T89.md` | `design.md` | la reconnaissance d'une PR qui corrige une faille |
| `COMPARATIF_GITLAB_ET_FEUILLE_DE_ROUTE.md` | `research.md` | l'étude GitLab |
| `AUDIT_CONCEPTION_2026-10-28.md` | `report.md` | l'audit du 28/10 |
| `POINT_ETAPE_29_OCT_26.md` | `report.md` | le point d'étape du 29/10 |
| `CHOIX_A_REVOIR.md` | `agent-choices.md` | les choix de l'agent à revoir avec l'utilisateur |
| `legacy/ETUDE_VITESSE_TESTS.md`, `legacy/PLAN_OPTIMISATION_TESTS.md`, `legacy/SUITE_OPTIMISATION_TESTS.md` ; `legacy/OPTIM_TESTS_ARGON.md`, `legacy/OPTIM_TESTS_FABLE.md` | `research.md`, `plan.md`, `follow-up.md` ; `review-argon.md`, `review-fable.md` | l'accélération des contrôles |
| `legacy/ARGON_REVIEW.md`, `legacy/SUPERVISION_2026-10-22.md`, `legacy/remarques_mca.md` | `report.md` | une issue par revue |
| `readme_mca.md` §8.3 et §8.4 | `results.md` | la recette du plan §13 |
| `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` §4 à §6 bis | `results.md` | la recette jouée par l'agent |
| `USER_ACCEPTANCE_TEST_PLAN.md` §9 (registre des campagnes) | `results.md` | une issue par campagne du Quick Start |

**Sur une forge** : ces documents sont des fichiers du dépôt, poussé sur la même forge que les issues. L'outil de synchronisation écrit
dans l'issue un lien vers chacun (`PROJECT_RULES.md` §4.3), recalculé à chaque passage puisque le dossier de temps change quand l'issue
avance. Les pièces jointes ne sont pas utilisées : GitHub n'en reçoit pas par son API.
