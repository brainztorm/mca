Ce document confie les lots du `plan.md` et précise comment le superviseur accepte ou fait corriger chaque résultat. Les lots E et F (§6) terminent le ticket après l'échec du premier passage du lot D.

## 1. Lancement et dossiers

Le fil du ticket contient les accords de réalisation et d’orchestration. Le superviseur gère le suivi depuis son propre clone de `main` sous `/tmp`. Chaque exécuteur prend son propre clone temporaire sur `mca-62-phase2-ui`. Un seul exécuteur écrit sur cette branche à la fois. Après chaque publication, le superviseur récupère le SHA dans un clone indépendant. L’atelier et ses plateformes en service restent disponibles pendant la campagne.

Message de lancement du superviseur :

```text
Supervise MCA-62 selon le plan approuvé. Confie les lots dans l’ordre, vérifie les résultats dans ton propre clone et fais corriger les écarts. Transmets les accords du fil à chaque agent. Porte à l’utilisateur seulement les décisions qui dépassent leur portée.
```

| Lot | Livrable et prérequis | Exécution | Intervention de l’utilisateur |
|---|---|---|---|
| A | Quick Start et publication dans Forgejo. Ticket dans present. | Agent de développement, puis supervision | Aucune |
| B | Image, contrat, worker, contrôleur, GitOps. Mesure préalable et A vérifié. | Agent de développement, puis supervision | Aucune |
| C | Projet dédié et preuves sur un banc isolé. A et B acceptés, préflight et première connexion décidée. | Exécuteur sous supervision, échanges et décisions sur la session principale | Aucune (décision 2.1) |
| D | Validation automatique finale de l'arbre fusionné, sur une fusion d'essai. Preuves A à C complètes. | Superviseur | Aucune |
| E | Correction du test de couleur de la page Tests, par `color-test.patch`. Diagnostic du lot D consigné au fil. | Exécuteur | Aucune |
| F | Fusion dans `main` et clôture. Lot D vert et empreinte de l'arbre identique. | Exécuteur | Aucune : accord donné le 19 novembre à 14 h |

La durée des lots B et C dépend du téléchargement des dépendances et des temps de réponse réels du modèle. À chaque fin de lot, publier dans le fil la date, le rôle et le modèle, les commits et contrôles constatés, les écarts et les fichiers modifiés. Toute preuve de plateforme donne la machine, le cluster et le SHA. Vérifier le diff, `git status --short` et `git log @{u}..`. Pour un lot partiel, publier le WIP sur la branche d’issue et garder ses cases ouvertes.

## 2. Lot A — Quick Start visible et preuves publiées

```text
Dans ton clone neuf sous /tmp, lis AGENTS.md, PROJECT_RULES.md, le plan MCA-62 §1 et la revue consignée au fil le 18 novembre à 21:57. Travaille sur mca-62-phase2-ui. Le superviseur tient le ticket sur main. Écris puis exécute les tests avant le code. Réalise les deux parcours de démonstration avec un seul clic dans une vraie fenêtre pilotée par l’IA. Installe les dépendances des copies jetables selon le lockfile. Vérifie à la fois les POST et les lignes persistées après GET. Isole l’origine loopback, le profil Chromium et le contexte réel de la plateforme. Publie la capture dans l’issue Forgejo et prouve la complétude par relecture. Branche le parcours sur la page Tests, la CLI et leurs catalogues. Mets à jour les documents et les tests. Lance les contrôles ciblés du §1.4. Pousse le résultat et signale précisément les preuves restant au banc. Aucun accès au cluster pour ce lot, aucun secret affiché, aucune fusion, aucun contrôle global.
```

Vérification du superviseur au SHA reçu :

1. `git show --stat <sha>` puis lecture des points d’entrée, de l’isolation du navigateur et du contrôle des issues. Vérifier l’inscription des tests dans `bin/check_all.sh`.
2. Exécuter les commandes du §1.4. Si le contrôle a besoin de loopback, autoriser le test dans le clone de supervision. Contrôler chaque script séparément avec `bash -n`.
3. Dans une copie jetable, neutraliser la vérification des assets. Le cas qui simule un PNG absent doit échouer. Confirmer qu’un test du double POST échoue si la variante défectueuse ne produit qu’un POST.
4. Réserver au lot C la constatation d’une fenêtre visible, l’usage du véritable oMLX et la relecture du PNG sur le Forgejo du clone.

## 3. Lot B — Image et réparation

```text
Pars du SHA validé du lot A dans ton propre clone. Suis le plan §2 et la revue au fil. Vérifie les mesures de référence avant de modifier image et worker. Écris les tests rouges des trajets publics puis réalise le contrat, l’image, le lanceur, l’invite réellement chargée, le traitement des rapports et de la dérogation. Teste les cas sans interface, Playwright seul, inspection facultative et obligatoire. Un refus de politique, une disparition de Job ou une panne ne se transforment pas en trois retours sans correctif. Publie les images épinglées par empreinte et vérifie le YAML décodé. Mesure l’image finale, mets à jour vision et manuels et joue les contrôles ciblés du §2.4 dans ton clone. Pousse la branche et livre les SHA, tailles et preuves. Aucun cluster, aucun secret lu ou affiché, aucune fusion.
```

1. Résoudre les deux images depuis les clés `LOCALIMAGE` du verrou et les références dans `images.txt`. Recouper les valeurs d’inspection et de taille avec les archives du cache temporaire.
2. Exécuter les suites du §2.4. Vérifier le lancement local après tests applicatifs et le refus de patch quand Playwright échoue. Rétablir le contrôleur et le worker de référence dans une copie jetable et constater les échecs des nouveaux tests concernés.
3. Examiner la relance unique après reprise, la PR et le SHA vérifiés, le digest et les portes du pipeline relancé. Vérifier séparément les refus énumérés au §2.2 et l’extraction du vrai format d’événement de rapport.

## 4. Lot C — Démonstration et livraison sur clone-mca62

```text
Pars de la branche validée. Crée et pousse le projet demo-ui et ses fixtures selon le §3.1 avant de cloner le banc. Vérifie le SHA, le préflight de santé et l’identité du banc. Seules les procédures dont le périmètre a été approuvé peuvent l’activer. Confirme finalisation, webhook et pipeline réel. Suis §3.3 pour les preuves. Conserve les résultats de la démonstration dans les issues Forgejo avec leurs PNG. Donne au superviseur machine, cluster, SHA, numéros des PR, pipelines et Jobs. Rends la main au superviseur avant toute action destructive dont la confirmation manque. Referme la fenêtre dédiée et rétablis la pause à tout arrêt.
```

1. Vérifier l’ouverture et la fermeture de la fenêtre de ce profil, les appels réels d’oMLX, les deux liens utilisables et le contenu des deux PNG. Faire ces lectures avant tout reset. Garder dans le fil les références et verdicts. Les copies de travail des PNG sont temporaires.
2. Vérifier UI-1 (trois parcours, preuve conservée, promotion) et UI-2 (régression détectée, Job et tentative identifiés, exécution locale puis SHA corrigé promu).
3. Pour UI-3, suivre une PR de Renovate qui retire effectivement une vulnérabilité, trois retours sans correctif et le nouveau pipeline de la même PR. Pour UI-4, exiger Playwright vert et un rapport effectivement incomplet qui bloque la PR humaine. Pour le défaut de rapport perdu, corréler cinq inspections réelles aux événements et aux verdicts.
4. Identifier les deux rôles lors de la preuve GitOps avant et après une PR d’activation puis de désactivation. Consigner dans le fil toute observation encore manquante. Vérifier les preuves et l’identité des deux installations. Retirer le pair de test géré puis le banc selon les accords du fil et les contrôles du §3.4.

## 5. Lot D — Validation de l'arbre fusionné

Le premier passage du lot D, à la tête de branche `a31010e`, a rendu 1 sur trois contrôles. Leur diagnostic est au fil, entrée de supervision du 19 novembre à 14 h 53. Cette section remplace l'ancienne et corrige trois écarts.

- **L'arbre validé est celui de la fusion.** `main` porte six fichiers de règles que la branche n'a pas. Un vert à la tête de branche ne vaut donc pas pour l'arbre fusionné. Le contrôle complet se joue sur une fusion d'essai locale `--no-ff` de la branche dans `main`, jamais poussée. L'empreinte de cet arbre hors `issues/` est la porte du lot F.
- **Le moteur de conteneurs tourne.** `test_gitops_yaml` exige le moteur et l'image du contrôleur construite pour les sources. Il rejoue aussi, dans cette image, le test de signature sauté sur l'hôte.
- **Le verdict attendu compte un saut.** Tests unitaires : `OK (skipped=1)`, le saut étant `test_mca_core.SignatureTests.test_roundtrip_and_tamper`. Tests d'écran : `OK`.

Préparation, dans un dossier du superviseur sous `/tmp`, après `git fetch origin` dans l'atelier :

```bash
git clone --no-hardlinks /Users/fire/code/projects/arm/mca validation
cd validation
git fetch origin 'refs/remotes/origin/mca-62-phase2-ui:refs/remotes/origin/mca-62-phase2-ui'
git merge --no-ff --no-edit origin/mca-62-phase2-ui
mkdir -p .local
cp -cR /tmp/mca-62-banc/.local/offline-images .local/offline-images
(cd .local/offline-images && shasum -a 256 -c SHA256SUMS)
container system status || container system start --disable-kernel-install --timeout 60
PYTHONPATH=code/tests python3 -c "import test_gitops_yaml as t; print(t.expected_source_reference(t.CODE))"
container image list --quiet | grep mca-controller
git status --short
```

Attendu : fusion sans conflit ; chaque ligne de `SHA256SUMS` suivie de `OK` ; la référence affichée par Python (aujourd'hui `docker.io/local/mca-controller:src-3689012850bc649f`) figure dans la liste du moteur, sans le préfixe `docker.io/` ; `git status --short` vide. Le clone part de l'atelier pour que les tests d'écran retrouvent son environnement de console. Sans banc sous `/tmp`, on ne copie aucun cache : le contrôle dit « non vérifiable » et reste valable. Si l'image manque, arrêt : aucune construction dans ce lot.

Contrôle, une seule fois, sans autre travail lourd sur le Mac :

```bash
mkdir -p .local/state/validation-mca62
state_dir=$(mktemp -d /tmp/mca62-check.XXXXXXXX)
tree=$(git ls-tree -r HEAD | awk -F'\t' '$2 !~ /^issues\//' | shasum -a 256 | cut -c1-64)
log=".local/state/validation-mca62/check-all-tree-$tree.log"
MCA_ETAT_FICHIER="$state_dir/state.json" bin/check_all.sh > "$log" 2>&1
rc=$?
grep -E 'ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran |^OK|^FAILED|sauté' "$log"
echo "EXIT=$rc tree=$tree"
```

Attendu : `EXIT=0`, `Ran N tests` puis `OK (skipped=1)`, la ligne `sauté` du seul test de signature, `Ran N tests` puis `OK`, et `TOUS LES CONTRÔLES SONT VERTS`. Ensuite : `git status --short` vide ; moteur remis dans l'état trouvé si `container list -q` ne rend rien ; journal copié dans `.local/state/validation-mca62/` de l'atelier ; verdict, nombres de tests et empreinte consignés au fil.

Un échec connu ne vient pas du ticket : sous la charge du contrôle complet, un test de `test_gitops_lan.WorkerIntegration` peut rendre « Contrôle distant en échec : lease ». La cause est une course dans le code d'MCA-350, décrite au fil et laissée hors du périmètre. Si c'est le seul échec du passage, le superviseur le consigne et rejoue le contrôle complet une fois sur le même arbre. Tout autre échec arrête le lot.

Résultat du 19 novembre, sur MacStudio1 : contrôle complet joué une fois, de 14 h 40 à 14 h 53, sur la fusion d'essai dans `main` `e725f2f3` de la tête `a31010e` corrigée par `color-test.patch` (commit local, jamais poussé). `EXIT=0`, `Ran 1750 tests` puis `OK (skipped=1)`, `Ran 358 tests` puis `OK`, `TOUS LES CONTRÔLES SONT VERTS`. Empreinte de l'arbre validé hors `issues/` : `7d2673e0ab8e8d7e936bb323ff89c4c599f294e686af907f37cc2498a6cc6647`. Journal conservé dans l'atelier de MacStudio1 : `.local/state/validation-mca62/check-all-tree-7d2673e0.log`, SHA-256 `0b442d5458cb5f27f2b34cce1a2e5dc84052037060a1628a5ea60606f389c4c0`.

## 6. Lots E et F — Correction du test, fusion et clôture

Le lot E applique `color-test.patch` sur la branche : un seul fichier de test, 7 lignes ajoutées, 1 retirée. Le lot F fusionne la branche dans `main` et clôt le ticket. L'exécuteur ne lance aucun contrôle complet : il prouve par l'empreinte que son arbre fusionné est celui que le lot D a validé. Les deux lots tiennent dans un seul prompt, donné tel quel dans une session ouverte par l'utilisateur. L'accord de fusion et de clôture est au fil, à la date du 19 novembre à 14 h.

Prérequis vérifiés par le superviseur : lot D vert sur l'empreinte ci-dessous ; `color-test.patch` et ce document publiés sur `main` ; tête de `mca-62-phase2-ui` à `a31010ec23d4c2c4006e9bba983be09f04123ed6` ; aucun blocage ouvert au fil.

```text
Tu es l'IA d'exécution d'MCA-62 (phase 2 : tests d'interface). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle : chaque message de commit finit par ta ligne « Co-Authored-By », comme les commits précédents de la branche.

MISSION. Deux lots, dans l'ordre. Lot E : corriger un seul test sur la branche mca-62-phase2-ui. Lot F : fusionner cette branche dans main, puis clôturer le ticket. Chaque commande ci-dessous a un résultat attendu, écrit après « → ». Si un résultat diffère ou si une commande échoue : ARRÊT, selon le paragraphe « EN CAS D'ARRÊT ». Seule exception : un push refusé sur main, traité par le paragraphe « PUSH REFUSÉ SUR MAIN ». Tu ne répares rien toi-même et tu ne remplaces aucune commande par une autre.

ACCORD DE L'UTILISATEUR. En te donnant ce prompt, l'utilisateur autorise le lot E : appliquer color-test.patch, et rien d'autre. La fusion et la clôture du lot F sont autorisées par son accord consigné au fil le 19/11/2026 à 14:00 : « Oui, fusionner et clôturer après validation ». La validation est faite : le superviseur a obtenu le contrôle complet vert sur l'arbre fusionné. Tu prouves à l'étape F3 que ton arbre est le même.

DOSSIERS. /tmp/mca-62-final/ticket : clone de main, pour le ticket et la fusion. /tmp/mca-62-final/code : clone de la branche, pour le test. Tu ne lis et n'écris que dans /tmp/mca-62-final. Deux exceptions dans l'atelier /Users/fire/code/projects/arm/mca : son interpréteur de console, appelé tel quel à l'étape E3, et les commandes de l'étape F8.

INTERDITS. bin/check_all.sh. Tout cluster : kubectl, kiac, container, bin/platform_mca.sh. Tout secret. Toute installation. git push --force, git rebase, git reset, git stash, git commit --amend. Supprimer une branche, un fichier ou un dossier. Modifier un autre fichier que ceux nommés ici.

LOT E — CORRIGER LE TEST DE COULEUR

E0. Contrôles de départ.
  test ! -e /tmp/mca-62-final && echo dossier-libre
  → dossier-libre
  test -x /Users/fire/code/projects/arm/mca/.local/venv-console/bin/python && echo venv-present
  → venv-present

E1. Cloner, puis lire.
  mkdir /tmp/mca-62-final
  git clone https://github.com/brainztorm/mca.git /tmp/mca-62-final/ticket
  git clone --branch mca-62-phase2-ui https://github.com/brainztorm/mca.git /tmp/mca-62-final/code
  git -C /tmp/mca-62-final/code rev-parse HEAD
  → a31010ec23d4c2c4006e9bba983be09f04123ed6
  test -f /tmp/mca-62-final/ticket/issues/present/0062/color-test.patch && echo patch-present
  → patch-present
  Lis en entier, dans /tmp/mca-62-final/ticket : AGENTS.md ; PROJECT_RULES.md §4 ; issues/present/0062/supervision.md §5 à §7 ; la dernière entrée de supervision de issues/present/0062/comments.md.

E2. Appliquer la correction. Depuis /tmp/mca-62-final/code :
  git apply --check /tmp/mca-62-final/ticket/issues/present/0062/color-test.patch
  → aucune sortie, code 0
  git apply /tmp/mca-62-final/ticket/issues/present/0062/color-test.patch
  git diff --numstat
  → une seule ligne : 7, 1, code/tests/test_console_ui.py
  git hash-object code/tests/test_console_ui.py
  → b8f0cd391d1e90ca6e13d578531b81608cb77137

E3. Jouer les tests touchés, environ 15 secondes. Depuis /tmp/mca-62-final/code :
  mkdir -p /tmp/mca-62-final/etat
  MCA_ETAT_FICHIER=/tmp/mca-62-final/etat/state.json PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests /Users/fire/code/projects/arm/mca/.local/venv-console/bin/python -m unittest test_console_ui.TestCouleurs test_console_ui.TestRecette
  → « Ran 22 tests », puis « OK »

E4. Commiter et pousser. Depuis /tmp/mca-62-final/code :
  git add code/tests/test_console_ui.py
  git commit -m "MCA-62 : aligner le test de couleur sur la recette d'interface" -m "La quatrième entrée de la page Tests est la recette rapide d'interface, lançable. Le test vérifie son identité et sa couleur, puis exige « bientôt » pour toute entrée qui n'est pas une recette rapide." -m "<ta ligne Co-Authored-By>"
  git push origin mca-62-phase2-ui
  git status --short
  → vide
  git log origin/mca-62-phase2-ui..HEAD --oneline
  → vide
  git rev-parse HEAD
  → note ce SHA : c'est NOUVEAU_SHA

LOT F — FUSIONNER ET CLÔTURER

F1. Mettre le clone du ticket à jour. Depuis /tmp/mca-62-final/ticket :
  git pull --ff-only origin main
  git fetch origin
  git rev-parse origin/mca-62-phase2-ui
  → NOUVEAU_SHA, le même qu'à l'étape E4
  git status --short
  → vide

F2. Fusionner, sans pousser. Depuis /tmp/mca-62-final/ticket :
  git merge --no-ff -m "MCA-62 : fusionner mca-62-phase2-ui dans main" -m "<ta ligne Co-Authored-By>" origin/mca-62-phase2-ui
  → fusion faite, aucun conflit

F3. Prouver que l'arbre est celui qui a été validé. Depuis /tmp/mca-62-final/ticket :
  git ls-tree -r HEAD | awk -F'\t' '$2 !~ /^issues\//' | shasum -a 256
  → 7d2673e0ab8e8d7e936bb323ff89c4c599f294e686af907f37cc2498a6cc6647  -
  python3 code/mca/tools/check_project_rules.py
  → dernière ligne : « RÈGLES DU PROJET : CONFORMES », suivie d'une parenthèse
  Si l'empreinte diffère : ARRÊT sans pousser.

F4. Pousser la fusion. Depuis /tmp/mca-62-final/ticket :
  git push origin main
  git log origin/main..HEAD --oneline
  → vide
  git rev-parse HEAD
  → note ce SHA : c'est SHA_FUSION

F5. Écrire le fil et retirer l'étiquette. Dans /tmp/mca-62-final/ticket :
  a. Écris l'entrée ci-dessous dans le fichier /tmp/mca-62-final/entree-fil.md, terminé par un retour à la ligne. Remplace seulement les valeurs entre chevrons. Chaque ligne commence en première colonne, sans les espaces de marge de ce prompt. Un paragraphe par ligne, une ligne vide entre deux paragraphes. N'écris ni le caractère dièse suivi d'un chiffre, ni arobase, ni chemin de dossier d'issue.

     ## <sortie de : date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution)

     Lots E et F sur <sortie de : scutil --get LocalHostName>, hors cluster. Aucun contrôle complet lancé par l'exécuteur : la validation est celle du superviseur, consignée dans l'entrée précédente.

     Lot E. La branche mca-62-phase2-ui passe de `a31010ec23d4c2c4006e9bba983be09f04123ed6` à `<NOUVEAU_SHA>` par le seul commit « MCA-62 : aligner le test de couleur sur la recette d'interface ». Fichier modifié : `code/tests/test_console_ui.py`, 7 lignes ajoutées et 1 retirée, empreinte Git `b8f0cd391d1e90ca6e13d578531b81608cb77137`. Tests touchés : TestCouleurs et TestRecette de test_console_ui, 22 tests, OK.

     Lot F. Fusion sans avance rapide de `<NOUVEAU_SHA>` dans main, commit `<SHA_FUSION>`, poussée. Empreinte de l'arbre hors du dossier des issues : `7d2673e0ab8e8d7e936bb323ff89c4c599f294e686af907f37cc2498a6cc6647`, identique à celle de l'arbre validé. Contrôle des règles : CONFORMES. Étiquette in progress retirée. Les six cases sont cochées. Le dossier passe dans past par le commit suivant, qui ne fait que le déplacer.

  b. Ajoute cette entrée à la fin du fil, après une ligne vide :
  printf '\n' >> issues/present/0062/comments.md
  cat /tmp/mca-62-final/entree-fil.md >> issues/present/0062/comments.md
  c. Dans issues/present/0062/issue.md, remplace la ligne « labels: [enhancement, in progress] » par « labels: [enhancement] ». Rien d'autre.
  d. Vérifie, commite, pousse :
  git diff --stat
  → deux fichiers : issues/present/0062/comments.md et issues/present/0062/issue.md
  python3 code/mca/tools/check_project_rules.py
  → « RÈGLES DU PROJET : CONFORMES »
  git add issues/present/0062/comments.md issues/present/0062/issue.md
  git commit -m "MCA-62 : consigner la fusion et retirer in progress" -m "<ta ligne Co-Authored-By>"
  git push origin main

F6. Déplacer le dossier, seul dans son commit. Depuis /tmp/mca-62-final/ticket :
  git mv issues/present/0062 issues/past/0062
  git status --short
  → neuf lignes, toutes des renommages commençant par « R »
  python3 code/mca/tools/check_project_rules.py
  → « RÈGLES DU PROJET : CONFORMES »
  git commit -m "MCA-62 : passer le ticket dans past" -m "<ta ligne Co-Authored-By>"
  git push origin main

F7. Vérifier l'état final. Depuis /tmp/mca-62-final/ticket :
  git status --short
  → vide
  git log origin/main..HEAD --oneline
  → vide
  test -f issues/past/0062/issue.md && test ! -e issues/present/0062 && echo dossier-en-past
  → dossier-en-past
  grep -c '^labels: \[enhancement\]$' issues/past/0062/issue.md
  → 1

F8. Mettre l'atelier à jour, seulement s'il est propre et sur main :
  git -C /Users/fire/code/projects/arm/mca status --short
  → vide
  git -C /Users/fire/code/projects/arm/mca rev-parse --abbrev-ref HEAD
  → main
  git -C /Users/fire/code/projects/arm/mca pull --ff-only origin main
  Si l'une des deux premières réponses diffère : ne touche pas à l'atelier et dis-le dans le compte rendu. Ce n'est pas un arrêt.

PUSH REFUSÉ SUR MAIN. D'autres agents écrivent aussi sur main : un refus de « git push origin main » parce que main a avancé est normal. Ne force pas. Ne fais ni rebase, ni merge de rattrapage, ni reset. Laisse ce clone tel quel et n'y touche plus. Fais un clone neuf : git clone https://github.com/brainztorm/mca.git /tmp/mca-62-final/ticket-2, puis ticket-3 s'il le faut. Dans ce clone neuf, refais depuis sa première commande l'étape dont le push a été refusé, puis continue dedans. Pour F4, cela veut dire refaire F1, F2 et F3 avant F4. Pour F5, réutilise le fichier /tmp/mca-62-final/entree-fil.md. Trois clones au plus : au troisième refus, ARRÊT.

EN CAS D'ARRÊT. N'essaie aucun correctif.
  1. Si /tmp/mca-62-final/code porte une modification non commitée : commite-la sous le titre « MCA-62 : WIP, non validé : test de couleur » et pousse-la sur mca-62-phase2-ui.
  2. Ne pousse jamais sur main une fusion dont l'empreinte diffère. Laisse-la dans /tmp/mca-62-final/ticket et dis-le.
  3. Écris le constat dans une nouvelle entrée à la fin du fil : l'étape, la commande, le résultat attendu, le résultat obtenu. Si /tmp/mca-62-final/ticket porte une fusion non poussée, écris-le depuis un clone neuf de main dans /tmp/mca-62-final/ticket-arret. Contrôle des règles CONFORMES, commit « MCA-62 : consigner l'arrêt de l'exécution », push sur main. Si ce push est refusé lui aussi, dis-le.
  4. Rends la main avec le compte rendu. Ne recommence rien.

COMPTE RENDU, en français : NOUVEAU_SHA et SHA_FUSION ; chaque étape avec son résultat ; chaque fichier modifié et pourquoi ; « contrôle complet non lancé par l'exécuteur » ; l'état de l'atelier après F8 ; git status --short et git log origin/main..HEAD vides dans les deux clones. Puis arrête-toi.
```

## 7. Vérification du superviseur et fin

Dans le clone du superviseur, après `git fetch origin` :

1. `git diff --numstat a31010ec23d4c2c4006e9bba983be09f04123ed6 origin/mca-62-phase2-ui` → une ligne : 7, 1, `code/tests/test_console_ui.py`.
2. `git rev-parse origin/mca-62-phase2-ui:code/tests/test_console_ui.py` → `b8f0cd391d1e90ca6e13d578531b81608cb77137`.
3. Empreinte de `main` hors `issues/`, par la commande de l'étape F3 appliquée à `origin/main` → `7d2673e0ab8e8d7e936bb323ff89c4c599f294e686af907f37cc2498a6cc6647`.
4. `git log --oneline --first-parent -8 origin/main` → on y trouve le déplacement, l'entrée du fil et la fusion.
5. Sur `main` à jour : `issues/past/0062/issue.md` porte `labels: [enhancement]` et six cases cochées ; `python3 code/mca/tools/check_project_rules.py` → `CONFORMES`.

Restent hors de ces lots, chacun sur demande explicite de l'utilisateur : la suppression de la branche `mca-62-phase2-ui`, le retrait du banc `clone-mca62` prévu par `plan.md` §3.4, et la mise à jour du cache d'images de l'atelier, que le contrôle complet y réclamera après la fusion. Le défaut de bail de MCA GitOps, décrit au fil, attend sa décision.
