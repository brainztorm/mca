# CLI_PLAN_REALISATION_ARGON — Relecture technique et validation du plan de réalisation (Phase 2)

> **Auteur** : Agent Argon (relecture croisée indépendante de [`CLI_PLAN_REALISATION.md`](CLI_PLAN_REALISATION.md), conformément au §12)
> **Date** : 21/10/2026
> **Destinataires** : Utilisateur décideur, agent orchestrateur principal et autres intelligences artificielles relectrices.
> **Objectif** : Identifier **avant tout codage** chaque erreur factuelle, ambiguïté d'implémentation ou cas de blocage qui ferait hésiter ou échouer un sous-agent lors des lots `L3.1` à `L4.8`.
> **Verdict global** : Le plan [`CLI_PLAN_REALISATION.md`](CLI_PLAN_REALISATION.md) est **excellent, très bien découpé et prêt à 90 %**. Il reste **5 écarts factuels avec le code actuel** (§1) et **7 ambiguïtés techniques** (§2) qu'il suffit de trancher en quelques lignes dans le plan pour garantir un codage « zéro accroc » par les sous-agents.

---

## Partie 1 — Erreurs factuelles constatées (avec `fichier:ligne`)

Toutes les vérifications demandées au §12 de [`CLI_PLAN_REALISATION.md`](CLI_PLAN_REALISATION.md) ont été exécutées sur le dépôt réel. Voici les 5 écarts entre le texte du plan et les fichiers actuels :

### EF-1 — `ALL_COMMANDS.md` (§5.2) et `remise_a_zero_mca.sh` divergent sur le risque de `recette` vs l'index
- **Où dans le plan** : `CLI_PLAN_REALISATION.md` §4.1 (cohérence `commandes.toml` ↔ `ALL_COMMANDS.md`) et `L4.1` (confirmation de `remise_a_zero_mca.sh recette`).
- **Preuve dans le dépôt** :
  - Dans [`ALL_COMMANDS.md:39`](ALL_COMMANDS.md#L39) (tableau d'index), la ligne `./remise_a_zero_mca.sh recette\|plateforme\|tout` indique les risques **`🟠 / 🔴 / 🔴`** (`recette` = `🟠`).
  - Or, dans le corps du même fichier [`ALL_COMMANDS.md:226`](ALL_COMMANDS.md#L226) (§5.2), le tableau détaille `recette` avec le risque **`🔴 données de test`** !
  - De plus, au lot `L4.1`, le plan demande que `./remise_a_zero_mca.sh recette` *« pose sa propre question puis passe `CONFIRM_RECETTE=1` »*, ce qui en fait de facto une commande à confirmation de niveau 🔴 (alors que l'index `ALL_COMMANDS.md:39` la classe `🟠`).
- **Impact sur les sous-agents** : Le sous-agent du lot `L3.2` doit coder un test qui vérifie que le risque dans `commandes.toml` est égal à celui de l'index d'`ALL_COMMANDS.md`, puis le sous-agent `L4.1` modifie `remise_a_zero_mca.sh recette` et `ALL_COMMANDS.md`. Si le statut `🟠` vs `🔴` de `./remise_a_zero_mca.sh recette` n'est pas fixé explicitement, `L3.2` et `L4.1` se contrediront.
- **Correction à porter au plan** : Préciser si `./remise_a_zero_mca.sh recette` passe à `🔴` dans l'index [`ALL_COMMANDS.md:39`](ALL_COMMANDS.md#L39) au lot `L4.1` (puisqu'elle efface les résidus et demande de taper `recette`), ou si `remise_a_zero_mca.sh` délègue simplement la question à `recette_mca.sh remise-a-zero` (sans poser deux fois la question !). *(Voir aussi Ambiguïté A-5 ci-dessous).*

### EF-2 — L'algorithme d'extraction de `manuel.py` (§4.1) échouera sur 6 lignes de l'index d'`ALL_COMMANDS.md`
- **Où dans le plan** : `CLI_PLAN_REALISATION.md` §4.1 :
  > *« `manuel.py` : `lire_index(texte)` : une ligne groupée `a\|b\|c` donne plusieurs variantes, appariées par position aux risques `🟢 / 🟠 / 🔴` ; un risque unique vaut pour toutes ; `paragraphe(texte, ancre) -> str` (du titre `### <ancre>` au titre suivant de même niveau ou supérieur). »*
- **Preuve dans [`ALL_COMMANDS.md:22-52`](ALL_COMMANDS.md#L22-L52)** :
  1. **Ancres de niveau 2 (`##`) et non `###`** : 7 lignes de l'index renvoient aux sections `1`, `2`, `3`, `7`, `8` (`| 1 |`, `| 2 |`, `| 3 |`, `| 7 |`, `| 8 |`). Dans `ALL_COMMANDS.md`, ces sections sont titrées avec **deux dièses** (`## 1. Cache d'images...` ligne 56, `## 2. Installation...` ligne 79, `## 3. Reprise...` ligne 175, `## 7. Contrôles...` ligne 298, `## 8. IA locale...` ligne 315), et non `### <ancre>` ! Notamment, `./mca-init-day0-kiac_mca.sh` a pour ancre `2` dans l'index (ligne 25), alors que son paragraphe détaillé est `### 2.1 Sans option` (ligne 84).
  2. **Lignes multi-commandes non séparées par `\|` ou avec `\|` optionnel entre crochets** :
     - Ligne 34 : `` `./mca-init-day0-kiac_mca.sh --destroy` (`--teardown`) `` (alias entre parenthèses).
     - Ligne 38 : `` `./teardown_mca.sh [--purge-images\|--purge-all] [--stop-omlx]` `` (`\|` à l'intérieur de crochets d'options `[...]`).
     - Ligne 43 : `` `./recette_mca.sh panne NOM on\|off` · `panne etat` · `panne off --tout` `` (3 commandes séparées par ` · ` ET un `\|` dans la première, pour un seul `🟠` dans la colonne Risque, alors que `panne etat` est `🟢` à la ligne 259 !).
     - Ligne 46 : `` `./tempo_test_mca.sh [on\|off\|etat]` `` avec 3 risques `🟠 / 🟠 / 🟢` mais **4 variantes** (sans argument `🟢`, `on` `🟠`, `off` `🟠`, `etat` `🟢`, cf. ligne 272).
     - Ligne 50 : `` `./test_*.sh`, `python3 -m unittest test_…` `` (deux backticks séparés par une virgule).
- **Impact sur les sous-agents** : Un sous-agent codant `L3.2` avec une règle naïve de découpage sur `\|` et de recherche de `### <ancre>` obtiendra des erreurs d'appariement sur les lignes 25, 34, 38, 43, 46 et 50.
- **Correction à porter au plan** :
  - Pour `paragraphe(texte, ancre)` : chercher `^#{2,3} <ancre>(\b|\.)` (accepte `## 1.` comme `### 2.3`), et pour l'ancre `"2"` de `./mca-init-day0-kiac_mca.sh`, inclure l'introduction de `## 2.` + `### 2.1`.
  - Pour l'appariement `commandes.toml` ↔ `ALL_COMMANDS.md` : plutôt que de demander à `manuel.py` de deviner par regex le nombre de variantes d'une syntaxe libre comme `` `panne NOM on\|off` · `panne etat` ``, vérifier que **chaque ligne de l'index (`index = "..."`) est couverte par au moins une entrée de `commandes.toml`**, que l'ensemble des risques des entrées d'une même ligne d'index contient exactement les pastilles (`🟢`/`🟠`/`🔴`) déclarées dans la ligne d'index, et que les commandes hors liste (`source mca/recette/outils_agent.sh`, `python3 mca/recette/etat_format.py`, `python3 forgejo_restore.py`, `./test_*.sh`) sont marquées `interne_ou_non_lancable = true` au catalogue.

### EF-3 — `test_recette_helpers.sh` cassera au lot `L4.1` si on ne met pas à jour sa ligne 195
- **Où dans le plan** : Lot `L4.1` (ajout de la confirmation à `projet retirer` et `remise-a-zero`).
- **Preuve dans [`test_recette_helpers.sh:171-196`](test_recette_helpers.sh#L171-L196)** :
  - Ligne 171 : `remise_a_zero > "$OUT/rz.txt" 2>&1 && ok "remise-a-zero : EXIT=0"` est appelée en mode sourcé pendant `./check_all.sh` (où `stdin` n'a pas de saisie utilisateur, ou vaut `/dev/null`).
  - Ligne 195 : `rz recette > "$OUT/r1.txt" 2>&1; [ "$(cat "$CALLS")" = "recette remise-a-zero" ] && ok "niveau recette : délègue à recette_mca.sh remise-a-zero (sans confirmation)"` appelle `./remise_a_zero_mca.sh recette < /dev/null` **sans** `CONFIRM_RECETTE=1` et attend qu'elle réussisse *« (sans confirmation) »* !
- **Impact sur les sous-agents** : Dès que le sous-agent `L4.1` ajoutera la confirmation exigée par T61 dans `remise_a_zero_mca.sh recette` et `recette_mca.sh remise-a-zero`, ces deux tests existants de `test_recette_helpers.sh` échoueront avec `stdin < /dev/null`.
- **Correction à porter au plan** : Mentionner explicitement au lot `L4.1` que dans `test_recette_helpers.sh` :
  - le test de la ligne 195 doit être adapté pour vérifier (1) le refus sans terminal ni `CONFIRM_RECETTE=1`, et (2) la réussite avec `CONFIRM_RECETTE=1` ;
  - le test unitaire de `remise_a_zero` (lignes 171 et 175) doit passer `CONFIRM_RECETTE=1` (ou tester séparément la fonction de confirmation).

### EF-4 — L'étape `5.1` de `quick_start.toml` (§4.4.1) ne peut pas se vérifier par `dette(failles >= 1)` dès les premières secondes après `t0`
- **Où dans le plan** : `CLI_PLAN_REALISATION.md` §4.4.1, étape **5.1** :
  > *« Condition : `toutes(pipeline_objet(pipeline_reference, success), dette(failles >= 1))` — Durée attendue : 1 min »*
- **Preuve dans le code (`recette_mca.sh:382-395`, `mca_controller.py`, `USER_ACCEPTANCE_TEST_PLAN.md:135-145`)** :
  - En réalité, `projet ajouter demo-break` (qui se termine à **t0**) **attend déjà** la fin du pipeline de référence `#1` et le premier calcul de dette avant de rendre la main ! Regardez la sortie réelle documentée dans [`USER_ACCEPTANCE_TEST_PLAN.md:133-143`](USER_ACCEPTANCE_TEST_PLAN.md#L133-L143) :
    ```
    pipeline de référence #1 lancé pour demo-break (jusqu'à 15 min)...
    ✔ résultat négatif de référence enregistré pour demo-break
    ✔ surveillance Renovate activée pour demo-break (CronJob renovate actif)
    ✔ projet demo-break activé en 33 s
    ```
  - Donc, au premier relevé effectué **immédiatement à t0**, `pipeline_reference` est **déjà** `success` et `dette.failles` vaut **déjà** `2` (et `issue_dette` #1 est déjà ouverte) !
- **Impact (positif mais à clarifier)** : Au premier relevé suivant `t0`, la condition de `5.1` sera immédiatement vraie (`✔`). En revanche, si l'on veut aussi que l'étape `5.1` affiche le lien `[3] issue #1` comme sur la maquette du §4.3 de `CLI_PLAN.md`, la condition de `5.1` dans `quick_start.toml` doit aussi référencer `objet_existe(issue_dette)` :
  `toutes(pipeline_objet(pipeline_reference, success), dette(failles >= 1), objet_existe(issue_dette))` afin que `{issue_dette.numero}` soit résolu et que son lien soit généré !

### EF-5 — L'API Woodpecker `GET /repos/<id>/pipelines/<n>` ne met pas les étapes dans `workflows[].children[]` si le format change ou si `workflows` est absent de la liste
- **Où dans le plan** : `CLI_PLAN_REALISATION.md` §2 (ligne 31) et §4.2.
- **Preuve dans [`mca_controller.py:1548-1555`](mca_controller.py#L1548-L1555)** :
  - `GET /repos/{rid}/pipelines` (liste) renvoie les pipelines **sans** le détail de `workflows` (ou avec `workflows` vide selon la version de Woodpecker 3.x), tandis que `GET /repos/{rid}/pipelines/{number}` (détail d'un pipeline) renvoie bien `p.get("workflows", [])` contenant `wf.get("children", [])` avec `st["name"]` et `st["state"]`.
  - Le §4.2 du plan l'a bien anticipé (*« `etape_en_echec` seulement pour les pipelines en `failure` / `error` / `killed` (un appel de détail chacun, au plus 5 par relevé) »*), mais attention à un détail crucial : dans Woodpecker, quand un pipeline est `killed` ou `error` avant le démarrage d'une étape, tous les `children` peuvent être `killed` ou la liste `workflows` vide. Il faut préciser que `etape_en_echec` prend **le premier `child` dont `state in ("failure", "error", "killed")`**, ou `null` si aucun `child` ne correspond.

---

## Partie 2 — Manques et ambiguïtés qui obligeraient un agent à deviner (Réponses aux questions du §12)

Voici les réponses directes aux **6 questions du §12**, accompagnées des ambiguïtés précises trouvées dans les spécifications.

### Q1 (§12) : *« Les conditions du §4.5 suffisent-elles à décrire les étapes 5.1 à 5.10 sans code spécifique ? »*
**Réponse : Presque, mais il manque 3 précisions indispensables dans le §4.5 :**

1. **Ambiguïté A-1 — `pipeline_pr` et la correspondance PR ↔ Pipeline dans Woodpecker (§4.2 et §4.5)** :
   - Le §4.5 dit : *« `pipeline_pr` : le pipeline le plus récent de la PR (`ref = refs/pull/<n>/head`) a ce statut »*.
   - **Problème subtil** : À l'étape **5.4**, Renovate ouvre la PR `#2` (pipeline `#2` sur `refs/pull/2/head`, qui échoue sur `regression` à `t0 + 20 s`), puis à `t0 + 40 s` l'IA est lancée (`5.5`), et à `t0 + 1 min 40` l'IA pousse son commit de réparation (`5.6`), ce qui déclenche le pipeline `#7` (`pull_request` sur `refs/pull/2/head`, d'abord `running` puis `success`).
   - Que se passe-t-il si, à cause de la cadence de 5 s ou d'un modèle IA très rapide, le nouveau pipeline `#7` démarre (`statut = "running"`) **avant** que `5.4` n'ait été évaluée, ou si l'on rejoue ? Si `pipeline_pr` ne regarde **que** « le pipeline le plus récent de la PR », alors dès que le pipeline `#7` (`running`) apparaît, « le pipeline le plus récent de la PR » n'est plus en `failure` !
   - **Correction à porter au §4.5** : Définir `pipeline_pr(objet, statut, etape=None, evenement="pull_request")` comme : **« il existe au moins un pipeline de cette PR (`ref == f"refs/pull/{pr.numero}/head"` et `evenement == evenement`) qui a `statut == statut` (et `etape_en_echec == etape` si fourni), en prenant le plus récent parmi ceux qui satisfont la condition »**. Ainsi, l'existence passée du pipeline `#2` en échec sur `regression` reste vraie même quand le pipeline `#7` démarre !
2. **Ambiguïté A-2 — Comment `aucun_pipeline_actif(depuis_s = 60)` peut-il fonctionner dans un moteur sans état temporel interne ?**
   - Le §4.6 stipule que `avancer(scenario, avancement, releve_precedent, releve_courant, maintenant, faits_deroule)` ne reçoit **que** `releve_precedent` et `releve_courant`.
   - Or, un seul `releve_courant` ne contient que la liste des 20 derniers pipelines (`debut`, `fin`, `statut`). Comment savoir qu'aucun pipeline n'est actif *depuis 60 secondes* ?
   - **Solution simple à expliciter dans le §4.5** : Un pipeline est actif si `statut in ("pending", "running", "blocked")`. S'il n'y a aucun pipeline actif dans `releve_courant["pipelines"]`, le temps écoulé depuis la fin du dernier pipeline est tout simplement `maintenant - max(p["fin"] for p in releve_courant["pipelines"] if p.get("fin"))` ! C'est 100 % pur, sans état à mémoriser entre relevés, et exact à la seconde près.
3. **Ambiguïté A-3 — Résolution du lien `{objet = "pipeline"}` dans l'étape 5.4 (§4.4)** :
   - Dans l'exemple TOML du §4.4, on lit :
     `liens = [ { objet = "pipeline", libelle = "pipeline #{pipeline.numero}" }, { objet = "pr_securite", ... } ]`
   - Or `"pipeline"` n'est **pas** déclaré dans `[objets]` (qui ne déclare que `pipeline_reference`) : il est produit dynamiquement dans le dictionnaire `Resultat.valeurs` de la condition `pipeline_pr` !
   - **Précision à ajouter au §4.5** : Indiquer que lors de la construction des liens et des textes d'une étape, le moteur cherche d'abord un nom dans `Resultat.valeurs` (ex. `pipeline` exposé par `pipeline_pr` ou `pipeline_objet`), puis dans `avancement.objets` (les objets globaux de `[objets]`). Préciser aussi le gabarit d'URL pour chaque type d'objet :
     - `pr` → `http://{hotes.forgejo}/{hotes.depot}/pulls/{numero}`
     - `issue` → `http://{hotes.forgejo}/{hotes.depot}/issues/{numero}`
     - `pipeline` → `http://{hotes.woodpecker}/repos/{woodpecker_depot}/pipeline/{numero}`
     - `pipelines_depot` → `http://{hotes.woodpecker}/repos/{woodpecker_depot}`

---

### Q2 (§12) : *« Le moteur du §4.6 se bloque-t-il dans un cas réaliste ? »*
**Réponse : Oui, j'ai identifié 3 cas réalistes où le moteur ou le déroulé (§4.4 / §4.6 / §4.8) se bloquerait sans les ajustements suivants :**

1. **Blocage B-1 — Quand déclencher l'action de secours `./recette_mca.sh renovate lancer` (§6 vs §4.4 / §4.8) ?**
   - Au §6, le plan prévoit une explication pour `./recette_mca.sh renovate lancer` (*« seulement si aucune PR après 3 min »*).
   - Mais ni le §4.4 (`[[action]]` avec `quand = "prerequis" | "mise-en-place" | "fin"`), ni le §4.6 (`moteur.py`), ni le §4.8 (`deroule.py`) ne disent **comment** une action conditionnelle de rattrapage est déclenchée pendant le suivi !
   - **Solution simple** : Ajouter `quand = "secours"` dans `[[action]]` avec `si_etape_en_retard = "5.2"` (ou déclencher l'action de secours dans `deroule.py` lorsque le moteur émet l'évènement `retard` sur l'étape `5.2`). Ainsi, si `5.2` dépasse `duree_attendue_s` (ex. 120 s ou 180 s sans PR Renovate), `deroule.py` lance `./recette_mca.sh renovate lancer` une seule fois avec son explication P10, sans bloquer le test !
2. **Blocage B-2 — Fin du suivi : quand s'arrête la boucle de l'étape 5 du §4.8 ?**
   - Le §4.4.1 dit : *« Verdict "réussi" = t0, 5.1, 5.2, 5.4, 5.5, 5.6, 5.7, 5.7b faites. Le suivi continue jusqu'à 5.10 (ou `limite_min`) pour montrer la fin de la cinématique, puis propose la remise en état. »*
   - Mais le §4.8 (point 5) dit : *« Suivi : relevé toutes les 5 s → `moteur.avancer` → évènements affichés ; **jusqu'au verdict** ou à `limite_min`. »*
   - **Contradiction directe** : Si `moteur.avancer` émet l'évènement `verdict = "réussi"` dès que `5.7b` est faite (à `t0 + 7 min`), et que `deroule.py` s'arrête « jusqu'au verdict », alors les étapes `5.8`, `5.9` et `5.10` ne seront **jamais** observées ! À l'inverse, si `deroule.py` attend `5.10` pour sortir, que se passe-t-il si `5.8` (mise à jour mineure `marked 4.3.0`) n'a pas lieu parce que `marked` était déjà à la dernière version mineure ?
   - **Solution claire à inscrire au §4.6.2** :
     - Dès que toutes les étapes `obligatoire = true` (`t0`..`5.7b`) sont `faite`, le moteur émet un évènement `objectif_principal_atteint` (affiché dans le fil : *« ✔ Cœur du Quick Start validé (production en ligne, 0 faille) — poursuite du suivi jusqu'au retour au calme (5.10)… »*).
     - L'évènement final `verdict = "réussi"` (qui termine la boucle de suivi et propose la remise en état) est émis lorsque **`toutes les étapes obligatoires sont faites` ET (`5.10` est faite OU toutes les étapes du scénario sont faites)**. Et si `limite_min` est atteinte alors que toutes les étapes obligatoires sont déjà faites, le verdict reste **`réussi`** (avec mention que les PR secondaires optionnelles 5.8/5.9 ne sont pas terminées).
3. **Blocage B-3 — État de départ (§4.8 point 3) : que contient `etat demo-break --json` quand `demo-break` n'existe pas encore ?**
   - Le §4.8 (point 3) dit : *« État de départ : un relevé ; conditions de départ du scénario (aucune panne, tempo actif, `demo-break` absent, aucune PR) »*.
   - Vérifions [`recette_mca.sh:585-601`](recette_mca.sh#L585-L601) quand on appelle `./recette_mca.sh etat demo-break --json` alors que `demo-break` **n'existe pas** :
     - `fj GET "/repos/ci-admin/demo-break/pulls..."` renvoie `FJ_CODE=404`, donc `PRS="[]"` (code de sortie 0 grâce au `[ "$FJ_CODE" = "200" ] && PRS=...` !).
     - `dette` vaut `null` (`projet inconnu du contrôleur`), `production` vaut `{}`, `pull_requests` vaut `[]`.
   - **Mais attention** : avec `set -Eeuo pipefail` dans `recette_mca.sh`, si à la ligne 585 `[ "$FJ_CODE" = "200" ] && PRS="$FJ_BODY"` a `FJ_CODE=404`, l'expression `[ "$FJ_CODE" = "200" ] && ...` retourne **un code de sortie 1**, qui (n'étant ni dans un `if` ni suivi de `|| true`) **peut déclencher ou non `trap on_error ERR` selon la version de Bash** (en Bash 3.2 de macOS, un `&&` dont le côté gauche est faux retourne 1 sans déclencher `ERR` sauf si c'est la dernière commande d'une fonction, mais c'est fragile). Ajouter `|| true` dans `projet_etat` au lot `L4.2` garantit que `etat demo-break --json` sur un projet absent sort toujours en `0`.

---

### Q3 (§12) : *« Les critères d'acceptation du §7 sont-ils tous vérifiables par une commande ? Un lot dépend-il d'un autre non listé ? »*
**Réponse : J'ai relevé 2 problèmes d'ordonnancement/Périmètre de fichiers dans le tableau des lots (§7) :**

1. **Ambiguïté A-4 — Dépendance cachée entre `L3.4` (Phase 3) et `L4.4` (Phase 4) pour l'écran « Recette »** :
   - Au lot **`L3.4`** (Phase 3), le sous-agent doit construire l'écran « Recette » qui *« affiche sa présentation (but, durée, ce que la remise à zéro effacera) puis, sur "Lancer le test", le message "Ce test sera effectivement lancé lorsque la phase 4 sera implémentée" »*.
   - Or `scenario.py` et `scenarios/quick_start.toml` (qui contiennent `titre`, `but`, `duree_min`, `efface`) ne sont créés qu'au lot **`L4.4`** (Phase 4) !
   - **Correction** : Soit créer l'en-tête `[test]` de `scenarios/quick_start.toml` (et la lecture minimale dans `scenario.py`) dès `L3.2`/`L3.4`, soit autoriser `L3.4` à lire un catalogue minimal ou créer `scenarios/quick_start.toml` en `L3.4`. Créer `scenario.py` + `scenarios/quick_start.toml` plus tôt (ou mettre les métadonnées `[test]` dès `L3.4`) évite de coder des chaînes en dur dans `ui/ecrans.py` en `L3.4` qu'il faudrait supprimer en `L4.7`.
2. **Oubli dans la liste des fichiers du lot `L4.2`** :
   - Au lot `L4.2`, le sous-agent crée `test_recette_etat.py` (déjà dans `check_all.sh`), mais pour les lots **`L4.3` à `L4.7`**, de nouveaux fichiers `test_console_*.py` sont créés (`test_console_conditions.py`, `test_console_moteur.py`, `test_console_scenario.py`, `test_console_execution.py`, `test_console_deroule.py`, `test_console_fil.py`).
   - Or, la règle de `./check_all.sh` (`AGENTS.md` §3) impose d'ajouter chaque nouveau module `test_*.py` à la ligne `python3 -m unittest ...` de **`check_all.sh`**, alors que `check_all.sh` n'est listé dans la colonne « Fichiers » que pour `L3.2` et `L3.3`, **et pas pour `L4.3`, `L4.4`, `L4.5`, `L4.6`** !
   - Comme la règle du §7 dit *« un sous-agent ne touche **que** les fichiers listés »*, les sous-agents `L4.3` à `L4.6` auraient l'interdiction de modifier `check_all.sh` pour y déclarer leurs tests !
   - **Correction indispensable** : Ajouter `check_all.sh` dans la colonne « Fichiers » des lots **`L4.3`, `L4.4`, `L4.5` et `L4.6`**.

---

### Q4 (§12) : *« Le §4.7 respecte-t-il la décision D17 précisée ? »*
**Réponse : Oui sur le fond (aucun contournement de `CONFIRM_DESTROY` / `CONFIRM_RESET` / `--oui`, et seul `CONFIRM_RECETTE=1` autorisé pour les actions de prérequis/fin d'un test), mais il y a un piège dans le lot `L4.1` :**

- **Ambiguïté A-5 — Double question ou écrasement dans `remise_a_zero_mca.sh recette` (`L4.1`)** :
  - Regardons [`remise_a_zero_mca.sh:40-42`](remise_a_zero_mca.sh#L40-L42) :
    ```bash
    niveau_recette() {
        exec "$RECETTE" remise-a-zero
    }
    ```
  - Le lot `L4.1` dit : *« Avec terminal : il faut taper le nom (ou `recette`) ; sans terminal : refus, sauf `CONFIRM_RECETTE=1` ; `remise_a_zero_mca.sh recette` pose sa propre question puis passe `CONFIRM_RECETTE=1` »*.
  - Si `recette_mca.sh remise-a-zero` pose **déjà** la question *« Pour confirmer, tapez `recette` : »* (sauf si `CONFIRM_RECETTE=1`), et que `remise_a_zero_mca.sh recette` ne fait qu'exécuter `exec "$RECETTE" remise-a-zero`, pourquoi coder la question aux deux endroits ? Si `remise_a_zero_mca.sh recette` laisse simplement `recette_mca.sh remise-a-zero` poser la question (ou si `remise_a_zero_mca.sh recette` pose la question puis passe `CONFIRM_RECETTE=1` à `"$RECETTE" remise-a-zero`), le comportement est identique, **sauf** pour le test existant `test_recette_helpers.sh:195` (voir **EF-3**) où `$RECETTE` est remplacé par un faux script !
  - Pour que `test_confirmations_destruction.sh` puisse tester `remise_a_zero_mca.sh recette` avec un faux `recette_mca.sh`, la spécification de `L4.1` (*« `remise_a_zero_mca.sh recette` pose sa propre question [sauf si `CONFIRM_RECETTE=1`] puis passe `CONFIRM_RECETTE=1` »*) est **très judicieuse**, à condition de préciser qu'elle accepte elle aussi `CONFIRM_RECETTE=1` en entrée (car dans `quick_start.toml` §4.4, l'action `remise-a-zero` appelle `remise-a-zero-recette`, c'est-à-dire `./remise_a_zero_mca.sh recette`, avec `CONFIRM_RECETTE=1` et `stdin=DEVNULL` !).
  - **Vérification cruciale** : Dans `remise_a_zero_mca.sh`, `confirmer_recette()` doit donc vérifier : si `[ "${CONFIRM_RECETTE:-}" = "1" ]`, ne rien demander au clavier et passer `CONFIRM_RECETTE=1` à `"$RECETTE" remise-a-zero`. Sans cela, le Quick Start lancé depuis la console (qui a `stdin=DEVNULL` selon §4.7 et passe `CONFIRM_RECETTE=1`) échouerait dès la 1ʳᵉ action !

---

### Q5 (§12) : *« Le §5.2 répond-il à "zone défilante + zones fixes + question oui / non + retour en arrière" ? »*
**Réponse : Oui, la disposition en 3 zones (haut docké, centre `VerticalScroll` ou `RichLog`, bas docké avec question/boutons et barre d'aide) répond exactement au besoin, sous réserve de préciser 2 détails techniques pour le sous-agent `L4.7` :**

1. **Ambiguïté A-6 — Conflit entre le suivi temps réel et les sorties verbeuses des commandes préalables (§5.2)** :
   - Avant `t0`, le Quick Start lance 4 commandes (`remise_a_zero_mca.sh recette`, `tempo_test_mca.sh on`, `--verify`, `projet ajouter demo-break`). Chacune produit entre 15 et 80 lignes de sortie bash.
   - Si ces ~180 lignes brutes sont insérées au même niveau que les 12 étapes du Quick Start dans la zone centrale, elles noieront les explications P10.
   - **Proposition ergonomique simple** : Pour chaque `[[action]]`, afficher dans le fil l'en-tête `HH:MM:SS ▶ <Titre> — <commande>` + le bloc d'explication P10 (toujours visible), puis afficher les lignes de sortie du script en retrait (ou dans un bloc repliable qui affiche la dernière ligne en direct pendant l'exécution et se replie automatiquement en `✔ <Titre> terminé en Xs (appuyez sur d pour voir les N lignes de sortie)` dès que le code de sortie est `0`, tout en restant déplié en cas d'erreur `✖`). Dans le fichier `deroule.log`, toutes les lignes restent intégralement écrites.
2. **Ambiguïté A-7 — Réimpression du fil à la sortie de Textual (`P7bis` de `CLI_PLAN.md` vs `CLI_PLAN_REALISATION.md` §5)** :
   - `CLI_PLAN.md` (§4.1 `P7bis`) stipule : *« Quand on quitte, la console réimprime le déroulé complet (étapes, heures, liens) dans le terminal normal : il reste consultable en remontant l'historique »*.
   - Or, cette exigence `P7bis` a été **oubliée** dans le §5 et le lot `L4.7` de `CLI_PLAN_REALISATION.md` !
   - **Correction** : Ajouter dans `L4.7` (et §5.2) qu'au retour de `app.run()` dans `console.py`, si un déroulé de recette a eu lieu pendant la session, son fil texte (`fil.py`) et le chemin `/tmp/mca-console/.../deroule.log` sont imprimés sur `stdout`.

---

### Q6 (§12) : Avis sur les points ouverts du §11 (points 3, 4 et 5 soumis aux relecteurs)

| # (§11) | Question soumise aux relecteurs | Recommandation motivée d'Argon |
|---|---|---|
| **Point 3** | *`--verify` dure 1 à 2 min et exige l'IA locale démarrée : le garder en prérequis ?* | **OUI, le garder impérativement en prérequis.** Tout l'objet du Quick Start est de prouver la réparation par l'IA locale (`5.5`–`5.6`). Si oMLX est arrêté ou si le réseau des VM est coupé au sortir d'une veille du Mac, lancer `demo-break` fera attendre 10 minutes pour échouer en `5.5`. Le `--verify` préalable attrape la panne en 60 s avant `t0`. Si `--verify` échoue, afficher l'extrait d'échec et la commande corrective (`omlx start` ou `./resume-and-update-kiac-ips.sh`). |
| **Point 4** | *Choix de l'objet quand plusieurs PR correspondent : le plus ancien, puis figé ?* | **OUI : le plus ancien (numéro le plus petit) parmi les objets créés pendant le test, puis figé.** Comme la remise à zéro préalable recrée ou nettoie les dépôts et que `demo-break` vient d'être créé à `t0`, il n'y a aucune PR résiduelle. Figer le premier numéro résolu dans `avancement.objets` garantit la stabilité des liens `[n]` tout au long du test. |
| **Point 5** | *Remettre les délais normaux à la fin du test, ou les garder pour enchaîner ?* | **Poser la question en fin de test (comme prévu au §4.8 point 6) : `[ Oui, remettre en état (recommandé) ]` / `[ Non, garder l'état actuel pour inspecter ]`.** Si l'utilisateur choisit *Non*, afficher un rappel visible que `demo-break` et le tempo rapide sont encore actifs (et que le prochain test fera de toute façon une remise à zéro). |

---

## Partie 3 — Propositions d'amélioration classées par gain

### Gain Élevé (Évite un échec certain de sous-agent ou un blocage du Quick Start)

1. **[P-1] Corriger la liste des fichiers autorisés par lot (§7) en ajoutant `check_all.sh` aux lots `L4.3`, `L4.4`, `L4.5`, `L4.6`** :
   - Sans cela, les sous-agents qui créent `test_console_*.py` ne peuvent pas les enregistrer dans `check_all.sh` sans violer la consigne *« ne toucher que les fichiers listés »*.
2. **[P-2] Spécifier la condition exacte de fin de suivi dans `moteur.py` / `deroule.py` (§4.6.2 et §4.8)** :
   - Distinguer `objectif_principal_atteint` (toutes les étapes `obligatoire = true` faites, vers `t0 + 7 min`) et `verdict = "réussi"` (émis quand `5.10` est faite, ou quand toutes les étapes sont faites, ou à `limite_min` si toutes les obligatoires sont faites). Sans cette distinction, le suivi s'arrête à `5.7b` et ne montre jamais `5.8`, `5.9` et `5.10`.
3. **[P-3] Assouplir la règle de `manuel.py` (§4.1) pour coller à la syntaxe réelle d'`ALL_COMMANDS.md`** :
   - Chercher les sections `^#{2,3} <ancre>(\b|\.)` (et pas seulement `### <ancre>`), et valider la correspondance `commandes.toml` ↔ `ALL_COMMANDS.md` par couverture exacte de chaque `ligne_index` et de ses pastilles de risque (`🟢`/`🟠`/`🔴`) plutôt que par un `split(r"\|")` fragile qui cassera sur `[--purge-images\|--purge-all]`, `panne NOM on\|off · panne etat` et `[on\|off\|etat]`.
4. **[P-4] Préciser `CONFIRM_RECETTE=1` de bout en bout au lot `L4.1` et mettre à jour `test_recette_helpers.sh:171,195`** :
   - `remise_a_zero_mca.sh recette` et `recette_mca.sh remise-a-zero` (ainsi que `projet retirer NOM`) doivent tous trois accepter `CONFIRM_RECETTE=1` sans terminal (pour le Quick Start de la console et pour `test_recette_helpers.sh:171`), et refuser sans terminal si `CONFIRM_RECETTE` est absent ou différent de `1`. Harmoniser aussi `ALL_COMMANDS.md:39` (`🔴` pour `recette`, comme à la ligne 226).

### Gain Moyen (Fiabilise le moteur face aux aléas de chronologie du cluster)

5. **[P-5] Rendre `pipeline_pr` monotone sur l'historique des pipelines de la PR (§4.5)** :
   - Chercher dans `releve["pipelines"]` s'il existe **un** pipeline de la PR ayant le `statut` et l'`etape_en_echec` demandés (en prenant le plus récent qui correspond), et non uniquement le tout dernier pipeline de la PR (qui peut déjà être passé au pipeline suivant `running`).
6. **[P-6] Formaliser le déclenchement de `./recette_mca.sh renovate lancer` (§4.4 et §4.8)** :
   - Ajouter dans `quick_start.toml` sur l'étape `5.2` un champ `action_si_retard = "renovate-lancer"` (ou `quand = "secours"` sur l'action) déclenché une fois par `deroule.py` si l'étape `5.2` émet l'évènement `retard`.
7. **[P-7] Réinscrire `P7bis` (réimpression du fil sur `stdout` à la sortie de Textual) dans `console.py` / `L4.7`** :
   - Garantit que l'historique du terminal conserve tout le déroulé une fois la console fermée.

### Gain Faible (Confort de codage et lisibilité)

8. **[P-8] Avancer la création du squelette de `scenarios/quick_start.toml` (section `[test]` uniquement) au lot `L3.4` (ou `L3.2`)** :
   - Permet à l'écran « Recette » de la Phase 3 (`L3.4`) de lire le titre, le but, la durée et l'avertissement de remise à zéro directement depuis `quick_start.toml` sans aucune chaîne codée en dur dans `ui/ecrans.py`.
9. **[P-9] Replier automatiquement la sortie brute des commandes préalables dans l'écran « Test » une fois réussies (`✔`)** :
   - Garde les explications P10 et les étapes `5.1`–`5.10` parfaitement lisibles d'un seul coup d'œil, tout en permettant de déplier (`d`) la sortie brute de `--verify` ou de `remise-a-zero` à tout moment.
