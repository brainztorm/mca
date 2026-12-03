# CLI_PLAN_REALISATION_FABLE — relecture du plan de réalisation de la console par Fable

> **Relecteur** : Claude (Fable 5.1). **Document relu** : [`CLI_PLAN_REALISATION.md`](CLI_PLAN_REALISATION.md) (commit `5bd7d8f`),
> avec [`CLI_PLAN.md`](CLI_PLAN.md), le registre `ARCHITECTURE_ET_DECISIONS.md` §4.2 (D16, D17, T61), le plan de recette,
> le kit de recette et le contrôleur. **Vérifié dans le code le 21/10/2026** ; chaque constat porte sa preuve (fichier:ligne).
> **Objectif** (§12 du plan) : trouver ce qui empêcherait un agent de coder sans deviner. Trois parties : (1) erreurs factuelles,
> (2) manques et ambiguïtés, (3) propositions classées par gain ; puis les réponses aux six questions précises du §12.
> **Destiné à être croisé** avec les relectures d'autres modèles : chaque point a un identifiant stable (`E1…`, `A1…`, `P1…`).
> **Rien n'est implémenté** ; ce document ne modifie ni code ni plan (règle n° 1 d'`AGENTS.md`).

**Verdict global** : le plan est **codable**. Son architecture (noyau standard, effets injectés, moteur pur, TOML en données, deux rendus)
est juste et les lots sont bien découpés. Un agent butera sur **trois trous fonctionnels** (E3, A1, A2 : l'escalade et son motif, l'action
conditionnelle `renovate lancer`, la grammaire de l'index), **deux erreurs de syntaxe ou de modèle** (E1, E2) et une douzaine
d'ambiguïtés qui se règlent chacune en une phrase. Rien ne remet en cause D16, D17 ni l'ordre des lots.

---

## 1. Erreurs factuelles

| # | Où (plan) | Constat | Preuve | Correction proposée |
|---|---|---|---|---|
| **E1** | §4.1, l. 104 | `nom = "NOM"; type = "projet"; obligatoire = true` n'est **pas du TOML** : `;` n'est pas un séparateur. `tomllib` lèvera `TOMLDecodeError` au premier chargement | spécification TOML 1.0 ; `python3 -c 'import tomllib; tomllib.loads("a = 1; b = 2")'` → erreur `[Vérifié]` | Trois lignes, ou une table en ligne : `parametres = [{ nom = "NOM", type = "projet", obligatoire = true }]` |
| **E2** | §4.2, l. 124 (exemple JSON) | Un pipeline `pull_request` avec `"branche": "renovate/npm-marked-vulnerability"`. Chez Woodpecker, pour un évènement `pull_request`, `branch` est la branche **cible** (`main`) ; la source est dans `ref` (`refs/pull/N/head`) `[Documenté, à vérifier L4.2]`. Le plan de recette identifie d'ailleurs les pipelines de PR par `ref` et les `push` par branche | `USER_ACCEPTANCE_TEST_PLAN.md:247-258` ; `mca_core.py:395` (`^refs/pull/(\d+)/(head\|merge)$`) | Corriger l'exemple (`"branche": "main"`), et écrire la règle : **un pipeline de PR se sélectionne par `ref`, jamais par `branche`** ; `pipeline_pr` (§4.5) le fait déjà |
| **E3** | §4.6.1 et §4.6.2 | « PR escaladée … **grave** … verdict **échec** » et « raison reprise du relevé (tâche du contrôleur) ». Deux problèmes. (a) Le relevé **n'expose pas la raison** : `taches` ne reprend que `pr, etat, tentatives, digest, promotion, degrade`, et §4.2 interdit le corps des commentaires. (b) Le plan de recette ne classe **pas** cette escalade « échec » : « plafond de 3 tentatives » = **NON CONCLUANT** (aléa du modèle, rejouer ; deux fois = KO) ; « vulnérabilité … nouvelle » = KO sur le kit (SEC-6) | `mca/recette/etat_format.py:34-36` ; `USER_ACCEPTANCE_TEST_PLAN.md:533-534` (tableau « Si ça ne se passe pas comme prévu »), `:565-567` (§0.2, verdicts) | Ajouter au relevé un champ `raison` (première ligne après « Raison : », 120 caractères, **sans le reste du corps**) pour `intervention_humaine` et `rollback` ; verdicts du moteur alignés sur §0.2 : `réussi`, `ko`, `non conclu` ; règle : escalade de `pr_securite` avec « plafond » → `non conclu`, avec « vulnérabilité » → `ko` |
| **E4** | §1 (D17 précisée), §4.7, §4.8 étape 6 | Trois formulations qui ne disent pas la même chose : §1 « `CONFIRM_RECETTE=1` **seulement** aux commandes lancées comme **prérequis** » ; §4.7 « prérequis **ou de fin** » ; §4.8 étape 6 : le retrait de `demo-break` (🔴) en fin de test est confirmé par une question **o/n**. Le registre dit « seul cas où la console transmet la confirmation » = la remise à zéro préalable | `ARCHITECTURE_ET_DECISIONS.md:175` | Décision d'une ligne à faire prendre : « la remise en état de fin fait partie du test (P9, symétrique) : la question o/n de fin vaut confirmation, `CONFIRM_RECETTE=1` est transmis ». À écrire au registre **et** dans les trois paragraphes |
| **E5** | §4.1 (règle d'analyse de l'index) et §4.1 (« risques égaux ») | L'index ne suit pas la grammaire « `a\|b\|c` appariés aux risques `🟢 / 🟠 / 🔴` » : `./tempo_test_mca.sh [on\|off\|etat]` a **3 risques pour 4 variantes** (sans argument = présentation) ; `./recette_mca.sh panne NOM on\|off · panne etat · panne off --tout` sépare par `·` avec **un seul** risque 🟠 alors que le §6.1 donne 🟢 à `panne etat` ; trois lignes ne sont pas des commandes lançables (`./test_*.sh, python3 -m unittest test_…`, `source mca/recette/outils_agent.sh`, `python3 forgejo_restore.py …`) | `ALL_COMMANDS.md:46, :43, :47, :50, :52` ; `:349` (`panne etat` 🟢) | Voir A2 : définir la grammaire, ajouter `lancable = false`, et ouvrir une petite fiche pour mettre l'index d'`ALL_COMMANDS.md` en forme régulière (`panne etat` 🟢 à part, `tempo` sans argument 🟢) |
| **E6** | §8 et §3.1 (« un test sauté n'est jamais compté comme réussi ») | Contradiction avec `check_all.sh` : la ligne finale « TOUS LES CONTRÔLES SONT VERTS » ne dépend que de `FAIL` ; un saut qui rend 0 fait **tout** passer au vert, un saut qui rend 1 met `check_all.sh` au rouge sur toute machine sans environnement | `check_all.sh:37-38` | Décider : la ligne finale devient `TOUS LES CONTRÔLES SONT VERTS (tests d'écran SAUTÉS : ./console_mca.sh --installer)` quand l'environnement manque ; `AGENTS.md` §3 (ligne attendue) mis à jour dans le même lot |
| **E7** | §4.7 (`[À vérifier L4.5]` : `--verify` et `projet ajouter` ne demandent rien) | Je peux répondre maintenant. `projet ajouter` appelle `$DAY0 --add-project` (mode `reconcile`). Les deux saisies possibles du Day-0 sont gardées par `[ -t 0 ]` : `/etc/hosts` (`:783`) et le jeton (`acquire_wp_token`, `:2059`). Avec `stdin=DEVNULL`, **aucune invite** : le jeton rend 1, et `/etc/hosts` **imprime la commande `sudo` et attend jusqu'à 10 min** avant de mourir (`:786-792`). Donc pas de blocage sur une question, mais une attente possible de 10 min si `/etc/hosts` est faux (cas « le Mac a redémarré ») | `mca-init-day0-kiac_mca.sh:783-792`, `:2059` ; `recette_mca.sh:390` | Garder `stdin=DEVNULL` (c'est ce qui rend le comportement déterministe) ; ajouter à l'état de départ (§4.8 étape 3) « les trois noms `*.local` se résolvent » (déjà testé par `--verify` : le dire) ; `--verify` rend 0 avec des ⚠ et 1 seulement s'il y a des échecs (`:2456`) : `reussite = code_sortie_0` est donc correct |
| **E8** | §2, ligne `remise_a_zero_mca.sh:41` | Exact. (Ma propre revue `CLI_PLAN_FABLE.md` citait `:46-48` : **corrigé** dans ce même passage) | `remise_a_zero_mca.sh:40-42` | — |

Points du §2 que j'ai revérifiés et trouvés exacts : `recette_mca.sh:579-602` et `:343` (`state_json`), `etat_format.py:19-54`,
`mca_controller.py:1546-1560` (`woodpecker_pipeline_info`, routes `/repos/lookup/`, `/repos/<id>/pipelines/<n>`, `workflows[].children[]`),
les neuf titres de commentaires (`mca_core.py:1130`, `:1157` ; `mca_controller.py:432`, `:464`, `:1279`, `:1700`, `:1963`, `:2344`,
`:2481`), `DEBT_ISSUE_TITLE` (`:81`), les hôtes (`mca-init-day0-kiac_mca.sh:99-104`), `wp` (`:216`), `check_all.sh:35`,
`test_recette_etat.py:9-12`, `test_confirmations_destruction.sh:13-40`. Python 3.15.0, pas de `.venv*`, `.gitignore` sans `venv`.

---

## 2. Manques et ambiguïtés (ce qu'un agent devrait deviner)

| # | Où | Ce qui manque | Pourquoi ça bloque | Ce qu'il faut écrire |
|---|---|---|---|---|
| **A1** | §4.4 (`[[action]]`, `quand = prerequis \| mise-en-place \| fin`) et §6 (« Passage de Renovate immédiat, **seulement si aucune PR après 3 min** ») | Aucun type d'action **conditionnelle** : le plan de recette prévoit `renovate lancer` quand 5.2 tarde (`USER_ACCEPTANCE_TEST_PLAN.md:531`), le §6 en écrit l'explication, mais le format §4.4 ne sait pas l'exprimer | Sans elle, le Quick Start reste bloqué sur 5.2 jusqu'à `limite_min` dans le cas le plus fréquent de la table « si ça ne se passe pas comme prévu » | `quand = "si_retard"`, `etape = "5.2"`, `question = "Renovate n'a pas ouvert la PR : le faire passer maintenant ?"` (o/n) ; au plus une fois ; évènement `action_proposee` |
| **A2** | §4.1 (`manuel.py`) | La **grammaire de l'index** n'est pas définie (voir E5) : séparateurs `\|` et `·`, crochets `[…]`, risques multiples, lignes non lançables | `lire_index` ne peut pas être écrit sans décider ; le test « chaque variante a une entrée » dépend de ce découpage | Grammaire : une ligne = une commande racine + des variantes séparées par `\|` **ou** `·` ; `[x\|y]` = variantes optionnelles **plus** la variante « sans argument » ; risques : un seul → tous ; sinon **autant que de variantes, dans l'ordre**, et le test échoue si les nombres diffèrent (ce qui force à régulariser l'index). Champ `lancable = false` au catalogue pour `test_*`, `source …`, `forgejo_restore.py` |
| **A3** | §3.1 (`console_mca.sh … lance la console avec .venv-console/bin/python`) | `--fil` et `--json` n'ont besoin que du noyau. Si le lanceur exige l'environnement, le fil perd son rôle de **filet** (P3bis) et l'agent de recette ne peut pas s'en servir sans installer Textual | Le fil doit marcher sur une machine sans `.venv-console/` | « `--fil` / `--json` : `python3` du système ; écran : `.venv-console/bin/python` ; `console.py` n'importe `ui` que dans la branche écran » |
| **A4** | §2 (« `sys.path.insert`, aucun `__init__.py` ») et §3.1 (`mca/console/`, `ui/`, `outils/`) | La **convention d'import** entre modules du noyau et depuis `ui/` n'est pas dite ; le test de dépendance (§3.2) lit les `import` et doit la connaître | Deux agents feront deux choix (`import moteur` à plat / `from mca.console import moteur`) et les tests de l'un casseront l'autre | « Imports à plat (`import moteur`) ; `mca/console` en tête de `sys.path`, posé par `console.py` et par chaque test ; `ui/` est un sous-dossier avec `__init__.py` ; le test de dépendance accepte `import <module du noyau>` et la bibliothèque standard, rien d'autre » |
| **A5** | §4.4 (`plan = "USER_ACCEPTANCE_TEST_PLAN.md#quick-start-uat"`) et §4.4 validation (« pointe un titre existant ») | La **règle d'ancre** n'est pas définie (le titre réel est `## ⚡ Quick Start UAT — le test qui prouve la raison d'être du projet`, `:48` ; les étapes sont `**5.4 — …**`, `:313`) | Le validateur ne sait pas quoi comparer | Deux formes : `titre = "Quick Start UAT"` (le texte avant ` — `, insensible aux emojis) et `etape = "5.4"` (ligne commençant par `**5.4 — `) ; pas de slug |
| **A6** | §4.5 (sélecteur `issue_dette = { type = "issue", titre = … }`) | Le relevé **n'a pas de liste d'issues** : `etat_format.py:52-53` ne sort que `issue_dette` (numéro, état, url), déjà filtrée par le titre | Un sélecteur `type = "issue"` générique n'a rien à parcourir | Soit « `type = "issue"` ne connaît que la rubrique `issue_dette` » (suffisant pour le Quick Start), soit ajouter à la liste blanche une rubrique `issues` (numéro, titre, état, auteur) pour la phase 6 |
| **A7** | §4.5 (`aucun_pipeline_actif(depuis_s)`) et §4.6 (`avancement`) | Il faut se souvenir **depuis quand** aucun pipeline n'est actif ; `avancement` ne prévoit que `etapes, objets, imprevus_vus, retards_signales` | Le moteur est pur : sans champ, la condition ne peut pas se calculer | Ajouter `calme_depuis` à `avancement` (remis à `None` dès qu'un pipeline `pending` / `running` apparaît) |
| **A8** | §4.4.1 (5.6 : « la durée repart à chaque `tentative_echouee` ») | Aucun attribut d'étape ne porte cette règle | Codé en dur dans le moteur, elle contredit « aucun code spécifique au scénario » | Attribut `relance_sur = { commentaire = "tentative_echouee" }` : remet `depuis` de l'étape à l'heure de l'évènement |
| **A9** | §4.6.1 (« grave si l'objet est **obligatoire** ») | `obligatoire` est un attribut d'**étape**, pas d'objet | L'agent devra inventer la règle | « Un objet est obligatoire s'il est cité par au moins une étape `obligatoire = true` » : `pr_securite` l'est (5.4–5.7), `pr_lockfile` et `pr_mineure` ne le sont pas (5.3, 5.8, 5.9) — ce qui donne exactement le comportement voulu |
| **A10** | §4.5 (« une fois résolu, un objet garde son numéro pour tout le test ») | Cas réel non couvert : Renovate **ferme et recrée** une PR en conflit (`mca_controller.py:432` : « Renovate va la recréer au prochain passage ») ; l'objet figé pointe alors une PR fermée et 5.7 ne devient jamais vrai | Suivi bloqué jusqu'à `limite_min` sur un cas documenté | « Un objet figé est **re-résolu** si sa PR est `fermée` sans fusion ; l'ancien numéro est conservé dans `objets_precedents` et un évènement `objet_remplace` l'explique » |
| **A11** | §4.2 (`commentaires_mca` : PR ouvertes ou modifiées depuis moins de 2 h, au plus 10 ; `etape_en_echec` : au plus 5 détails) | Jusqu'à **16 appels HTTP de plus** par relevé (10 commentaires + 1 liste + 5 détails) en plus des ≈ 6 actuels ; l'objectif « < 3 s » est serré | À 5 s de cadence, un relevé de 3,5 s saute un tour sur deux | Commentaires : PR **ouvertes** + fusionnées depuis < 30 min (Quick Start : ≤ 3) ; détails : les **3** pipelines en échec les plus récents ; mesurer en L3.1 **et** L4.2 comme prévu |
| **A12** | §4.8 étape 2 (ordre : remise à zéro, tempo, contrôle) | La contrainte n'est pas dite : la remise à zéro **remet les délais normaux** (`USER_ACCEPTANCE_TEST_PLAN.md:71` ; `recette_mca.sh`, `remise_a_zero`) ; un agent qui « optimise » l'ordre casse le test | Tempo avant remise à zéro = tempo perdu | « Ordre imposé : remise à zéro → tempo → contrôle ; le tempo **doit** suivre la remise à zéro » |
| **A13** | §5.1 (« la liste des tests du plan de recette ») | La **source** de cette liste n'est pas dite | Deviner entre `scenarios/*.toml` (un seul fichier) et le plan de recette | « Les 35 titres `### <ID> — <titre>` du plan de recette (`grep -c` = 35) ; un test est lançable si `scenarios/<id>.toml` existe, sinon « bientôt » » |
| **A14** | L4.1 (« `remise_a_zero_mca.sh recette` pose sa propre question **puis** passe `CONFIRM_RECETTE=1` ») | Lancé par la console (`stdin=DEVNULL`, `CONFIRM_RECETTE=1` déjà dans l'environnement), il doit **ne pas** poser de question et transmettre, sinon il refuse | Le Quick Start ne pourrait jamais démarrer depuis la console | « Si `CONFIRM_RECETTE=1` est déjà présent : aucune question, transmission telle quelle ; sinon : question (terminal) ou refus (sans terminal) » ; deux cas de test |
| **A15** | §7 (fichiers par lot) | **Dépendances non listées** : L3.5 ajoute `./console_mca.sh` à l'index d'`ALL_COMMANDS.md` → `test_console_catalogue.py` échoue tant que `commandes.toml` n'a pas l'entrée ; L4.1 passe `remise_a_zero_mca.sh recette` à 🔴 → même chose ; L4.2 change l'en-tête texte « Pull Requests (10 dernières …) » cité par le plan de recette (`:430`) | Un sous-agent « ne touche que les fichiers du lot » et ne peut pas finir au vert | Ajouter `commandes.toml` à L3.5 et L4.1 ; `USER_ACCEPTANCE_TEST_PLAN.md` à L4.2 |
| **A16** | §4.7 (lecture du pseudo-terminal) | Deux pièges classiques non mentionnés : à la fin du fils, la lecture du maître lève `OSError` (EIO) sur macOS ; les scripts émettent des `\r` (lignes de progression) et des octets invalides | Un agent sans ce savoir perd la dernière ligne ou plante | « Lecture jusqu'à `OSError`/`EOF` **puis** `wait()` ; découpage sur `\n` **et** `\r` ; `decode("utf-8", errors="replace")` » |
| **A17** | §5.2 (« Ctrl+C dans la console interrompt le script ») | Textual intercepte les touches ; `ctrl+c` a une liaison par défaut qui a changé selon les versions (quitter, puis copier) `[Documenté, incertain]` | Sans liaison explicite, Ctrl+C fait autre chose | « Liaison explicite `ctrl+c` → action `interrompre` avec `priority=True` pendant une commande ; sinon rien » ; à constater en L3.1 (f) |
| **A18** | L4.8 (« relevés versionnés sans secret ») | Dire **ce qui** est versionné : `releves/*.json` passent par la liste blanche ; `deroule.log` et les sorties des commandes (Day-0, `projet ajouter`) non | Une sortie du Day-0 versionnée par mégarde (chemins, URL, noms de fichiers de jetons) | « Seuls `releves/*.json` sont copiés dans `donnees_test/` ; jamais `deroule.log` ni une sortie de commande » |
| **A19** | §4.4.1 (t0 : durée attendue 2 min) | `--add-project` attend le pipeline de référence « jusqu'à 15 min » (`recette_mca.sh:389`) ; observé 33 s (`USER_ACCEPTANCE_TEST_PLAN.md:190`) | ⚠ à 4 min sur un pipeline lent mais normal | 5 min, ou ⚠ désactivé pour les actions (leur durée est celle du script) |
| **A20** | §4.6.2 (verdict) | Sort des étapes **non obligatoires** jamais faites (5.3 si la PR de maintenance arrive après la correction ; 5.10 si `limite_min` tombe avant) | Elles restent « … » à l'écran après le verdict | Au verdict : les étapes non obligatoires encore en attente ou en cours passent à `sans objet` (symbole `–`) |
| **A21** | §4.9 (`--json`) | Les évènements n'ont pas de **gravité** ni de **verdict** dans le schéma (`heure, type, etape, texte, liens`) | L'agent de recette ne distingue pas information et imprévu grave | Ajouter `gravite` (`info` / `avertissement` / `grave`) et un évènement `verdict` avec `resultat` et `etapes_manquantes` |
| **A22** | §4.4 (`[objets]`) et §4.5 (« plusieurs candidats → le plus ancien ») | Pour `pr_mineure`, le plus ancien `renovate-bot` sans `security` et sans « lock file » est correct **aujourd'hui** parce qu'il n'y a qu'une PR mineure ; rien ne le garantit en phase 6 | Fragile, mais sans conséquence pour le Quick Start | Permettre `apres_objet = "pr_securite"` (candidats créés après la résolution d'un autre objet) ; phase 6 |

---

## 3. Propositions, classées par gain

| Rang | Proposition | Gain | Coût | Lot |
|---|---|---|---|---|
| **P1** | Action conditionnelle `si_retard` (A1) et `relance_sur` (A8) dans le format de scénario | Le Quick Start suit son propre tableau « si ça ne se passe pas comme prévu » au lieu de rester bloqué sur 5.2 ou de signaler à tort un retard en 5.6 | ½ h de spécification, inclus dans L4.3/L4.4 | §4.4, L4.3, L4.4 |
| **P2** | `raison` dans le relevé et verdicts alignés sur §0.2 du plan de recette (E3) | Un verdict **juste** (non conclu / ko) et une explication lisible quand l'IA échoue : c'est le cas que le testeur rencontrera | ½ h ; un champ, une table de correspondance | §4.2, §4.6, L4.2, L4.3 |
| **P3** | Grammaire de l'index + `lancable` + fiche de régularisation d'`ALL_COMMANDS.md` (E5, A2) | `manuel.py` devient écrivable sans deviner ; l'index cesse de contredire ses propres sections (`panne etat`) | 1 h ; la fiche sur `ALL_COMMANDS.md` est documentaire | L3.2 + fiche `Txx` |
| **P4** | Décision d'une ligne sur la remise en état de fin (E4) et comportement de `remise_a_zero_mca.sh recette` sous `CONFIRM_RECETTE=1` (A14) | D17 reste cohérente et le test peut démarrer et finir depuis la console | 10 min de décision | §1, registre, L4.1 |
| **P5** | Fil et JSON **sans** environnement (A3) ; convention d'import (A4) | Le filet de P3bis existe vraiment ; deux agents produisent du code compatible | 15 min d'écriture | §3.1, §3.2, L3.3, L4.6 |
| **P6** | Ligne finale de `check_all.sh` avec « SAUTÉS » (E6) | Fin de la contradiction « jamais compté comme réussi » ; visible dans chaque compte rendu | 15 min | L3.3, `AGENTS.md` §3 |
| **P7** | Réduire le périmètre des commentaires et des détails de pipelines (A11) | Relevé sous 3 s plus probable ; moins de charge sur Forgejo et Woodpecker toutes les 5 s | 0 (c'est une borne) | §4.2, L4.2 |
| **P8** | Re-résolution d'un objet dont la PR est fermée sans fusion (A10) ; objets obligatoires dérivés des étapes (A9) ; `calme_depuis` (A7) | Le moteur ne se bloque plus sur le cas « PR recréée par Renovate » ; deux règles de moins à inventer | 1 h dans L4.3, tests inclus | §4.5, §4.6, L4.3 |
| **P9** | Pièges du pseudo-terminal écrits (A16), liaison Ctrl+C (A17) | Évite deux bogues classiques qu'un agent redécouvre en une heure chacun | 5 min d'écriture | §4.7, §5.2, L3.1, L4.5 |
| **P10** | Dépendances de lots complétées (A15), ordre imposé des prérequis (A12), source de la liste des tests (A13), règle d'ancre (A5), `issues` ou restriction (A6) | Chaque sous-agent finit son lot au vert sans sortir de son périmètre | 15 min | §7, §4.4, §4.8, §5.1 |
| **P11** | `gravite` et `verdict` dans le JSON (A21) ; `sans objet` au verdict (A20) ; durée de t0 (A19) ; versionnement limité aux relevés (A18) | Confort et propreté ; aucun bloquant | 20 min | §4.9, §4.6.2, L4.8 |
| **P12** | Ajouter à L4.3 un test « moteur : 50 relevés réels rejoués en moins de 0,5 s » | Garantit que la cadence 5 s ne sera jamais menacée par le moteur lui-même | 10 min | L4.3 |

Ce que je **ne** propose **pas** de changer : D16, D17 (hors la ligne E4), l'ordre des lots, les modèles par lot, les deux rendus, la liste
blanche comme unique chemin d'observation, l'absence de `kubectl` dans la console, les tests sans capture d'écran, le choix « le plus ancien
puis figé » (complété par A10), les durées (phase 4 : je compterais +2 h sur L4.3 pour P1, P2 et P8).

---

## 4. Réponses aux six questions du §12

**Q1 — Les conditions du §4.5 suffisent-elles pour 5.1 à 5.10 sans code spécifique ?** Oui, à quatre compléments près, tous **génériques** :
`raison` sur les commentaires (E3), `calme_depuis` (A7), `relance_sur` (A8), et la restriction ou l'extension `issues` (A6). Vérifié étape
par étape : 5.1 est déjà vrai à t0 (le pipeline de référence est attendu par `projet ajouter`, `recette_mca.sh:389-390`, et
`security_debt.vulnerabilities` vaut `len(vuln_baseline)` dès la validation de référence, `mca_controller.py:2760`) : elle s'affichera ✔ au
premier relevé après t0, ce qui est correct ; 5.2 à 5.9 se décrivent avec `objet_existe`, `pr_etiquette`, `pipeline_pr`, `commentaire`,
`pr_etat`, `production_prete`, `dette`, `issue_etat` ; 5.10 avec `aucun_pipeline_actif`. Aucune condition n'exige de code propre au Quick Start.

**Q2 — Le moteur du §4.6 se bloque-t-il dans un cas réaliste ?** Trois cas, deux à corriger :
(a) **Renovate n'ouvre pas la PR** (cas n° 1 du tableau « si ça ne se passe pas comme prévu ») : retard ⚠ sur 5.2 puis `limite_min` ;
le plan de recette dit « `renovate lancer` » et le plan de réalisation n'a pas d'action conditionnelle → **bloqué**, corrigé par P1.
(b) **PR fermée et recréée** (conflit avec `main`, `mca_controller.py:432`) : l'objet figé pointe une PR fermée → **bloqué**, corrigé par P8.
(c) **Relevé en erreur** : le suivi continue, l'avertissement s'affiche après trois erreurs ; pas de blocage. Le cas « 5.3 et 5.4 inversés »
et « réparation à la 2ᵉ tentative » sont bien couverts par l'ensemble d'étapes et la table des commentaires.

**Q3 — Les critères d'acceptation du §7 sont-ils tous vérifiables par une commande ?** Presque. Non vérifiables tels quels :
L3.1 (e) et (i) (dépendent de l'utilisateur : assumé) ; L4.4 « relecture des textes par l'agent principal » (remplacer par : chaque
`explication` fait ≥ 200 caractères, cite la commande et un effet sur la plateforme — validé par `scenario.py`) ; L4.8 « sans retard
injustifié » (définir : aucun ⚠ `retard` sur une étape obligatoire pendant le passage final) ; L3.3 « `--installer` explique ce qu'il
installe » (test : la sortie contient `requirements-console.txt`, `.venv-console/`, le numéro de version). Tout le reste a une commande.

**Q4 — Un lot dépend-il d'un autre non listé ?** Oui : L3.5 et L4.1 modifient l'index d'`ALL_COMMANDS.md` et doivent donc toucher
`commandes.toml` (A15) ; L4.2 change une ligne citée par le plan de recette ; L4.6 suppose la sémantique `CONFIRM_RECETTE` de L4.1 (ordre
respecté, mais à dire) ; L4.7 suppose la maquette de L3.1 (dit). L4.3 suppose P1/P2/P8 décidés **avant** d'être lancé.

**Q5 — Le §4.7 respecte-t-il D17 précisée ?** Oui pour les prérequis (une seule confirmation, par la question « Lancer le test ? » ;
`CONFIRM_RECETTE=1` seul ajout ; test d'interdiction de `--oui`, `CONFIRM_DESTROY`, `CONFIRM_RESET`). **Non tranché** pour la remise en
état de fin (E4) : la décision ne couvre que la remise à zéro préalable. Une ligne au registre suffit.

**Q6 — Le §5.2 répond-il à « zone défilante + zones fixes + question oui/non + retour en arrière » ?** Oui sur le papier : les trois
zones, la question dans la zone du bas pendant que le déroulé continue, Échap avec confirmation. Trois points sont à constater en L3.1 et
le plan les y met déjà : le défilement « suit le bas sauf si l'on remonte » (comportement d'`auto_scroll` selon la version), les liens
cliquables à l'intérieur de la zone défilante (sinon la touche `[n]` suffit), et la liaison Ctrl+C (A17).

---

## 5. Pour le croisement avec les autres relecteurs
Les constats E1 à E8 se vérifient par :
```bash
python3 -c 'import tomllib; tomllib.loads("a = 1; b = 2")'            # E1 : TOMLDecodeError
sed -n 248,258p USER_ACCEPTANCE_TEST_PLAN.md; sed -n 395p mca_core.py   # E2 : pipelines de PR reconnus par ref
sed -n 34,36p mca/recette/etat_format.py; sed -n 533,534p USER_ACCEPTANCE_TEST_PLAN.md; sed -n 565,567p USER_ACCEPTANCE_TEST_PLAN.md   # E3
sed -n 175p ARCHITECTURE_ET_DECISIONS.md | cut -c1-600                # E4 : périmètre de CONFIRM_RECETTE
sed -n 46p ALL_COMMANDS.md; sed -n 43p ALL_COMMANDS.md; sed -n 349p ALL_COMMANDS.md   # E5 : variantes et risque de « panne etat »
sed -n 37,38p check_all.sh                                            # E6 : la ligne finale ne dépend que de FAIL
sed -n 783,792p mca-init-day0-kiac_mca.sh; sed -n 2059p mca-init-day0-kiac_mca.sh; sed -n 2456p mca-init-day0-kiac_mca.sh   # E7
sed -n 40,42p remise_a_zero_mca.sh                                 # E8
```
Ce que je n'ai **pas** pu vérifier depuis cette machine : la sémantique exacte de `branch` pour un pipeline `pull_request` chez Woodpecker 3.x
(E2, à confirmer par un `GET /repos/<id>/pipelines` en L4.2), le comportement d'`auto_scroll` et la liaison `ctrl+c` de la version de Textual
qui sera épinglée (A17, L3.1).

**Rien n'est décidé ici.** Les points qui demandent un mot de l'utilisateur : E4 (remise en état de fin) et la fiche de régularisation
d'`ALL_COMMANDS.md` (P3). Tout le reste est du ressort de l'agent principal qui amendera `CLI_PLAN_REALISATION.md`, sur votre accord.
