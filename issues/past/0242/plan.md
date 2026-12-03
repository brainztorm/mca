# MCA-242 — Plan d'exécution : robustesse du contrôleur

Ce plan dit exactement quoi changer pour corriger les sept défauts d'MCA-242 selon les décisions 1.1, 2.1 et 3.2 du 12/11/2026
(`design.md` §4), lot par lot, avec les tests qui prouvent chaque correction et les documents à mettre à jour. Qui fait quoi et comment on
vérifie : `supervision.md`.

**Clôture validée le 13/11/2026.** Les huit critères sont prouvés. L'utilisateur a choisi
« 9.1 », puis demandé de vérifier la cohérence documentaire. Les corrections validées et
les huit compléments documentaires sont intégrés dans `main` par `7ac0e01`, poussé sur
`banc-local`. La seule branche d'implémentation a été retirée après vérification de son
intégration. Le §7 et `design.md` §16 donnent le résultat ; les lots et prompts ci-dessous
restent l'historique du travail exécuté, sans nouvelle recette à lancer.

## 0. Cadre commun

### 0.1 Décisions et contraintes
- **1.1** : après une fusion acceptée, une erreur ne fait jamais escalader. La mise en production est rejouée sans limite, après 1, 2, 3…
  min, puis toutes les 10 min ; le décalage est signalé dès le premier échec ; le projet n'est pas arrêté pour cette cause.
- **2.1** : un nouveau commit sur une PR escaladée est jugé comme une PR neuve : tous les compteurs repartent à zéro, IA comprise.
- **3.2** : tests rapides, déploiement sur la plateforme de test, une PR de test jusqu'à la production, reproduction réelle du défaut
  principal (lot F).
- **MCA-332** (décision du 01/11/2026) : une PR escaladée garde l'état affiché `escalated` pendant qu'un nouveau pipeline la revérifie.
- **R3** : un retour arrière qui ne peut pas être écrit arrête d'abord le projet, puis il est retenté.
- **Aucun nouvel état de tâche** : le test `code/tests/test_controleur_doc.py` compare les états du code au diagramme ; ce plan n'en ajoute
  aucun. Les transitions ajoutées au diagramme sont documentaires.

### 0.2 Branche et dossiers
- Branche : `mca-242-robustesse-controleur`, créée au lot A depuis `main` de `banc-local` (`http://forgejo.local/ci-admin/mca.git`).
- Lots A à E : clone de travail `/tmp/mca-242` sur cette branche. Le fil de l'issue se commite sur `main` (MCA-341) depuis un second clone,
  `/tmp/mca-242-fil`.
- Lot F : dossier `/Users/fire/code/projects/arm/mca`, celui de la plateforme `mca-cluster` (cache d'images, état), passé sur la branche
  le temps du lot puis remis sur `main`.

### 0.3 Tests
- Tests Python : depuis `code/tests`, `python3 -m unittest test_mca_controller` (ou une classe : `test_mca_controller.NomDeClasse`).
- Day-0 : `bash code/tests/test_day0_generation.sh` → dernière ligne contenant `RÉUSSISSENT`.
- **Chaque nouveau test échoue sans la correction** (`AGENTS.md`, `.claude/rules/checks-and-tests.md`). La preuve se fait sur une copie
  de `main` dans un dossier jetable neuf, avec le fichier de test de la branche. Pour la reprise D + E, la référence avant correction
  est figée à `c78528cb3738478f0faeba3859b95acfa7ea5ee2` (code de `main` avant les lots) ; ne pas dépendre d'un `origin/main` mouvant :
  ```bash
  MCA242_BEFORE=$(mktemp -d /tmp/mca242-before.XXXXXX)
  git -C /tmp/mca-242 archive --output="$MCA242_BEFORE/source.tar" c78528cb3738478f0faeba3859b95acfa7ea5ee2
  tar -xf "$MCA242_BEFORE/source.tar" -C "$MCA242_BEFORE"
  cp /tmp/mca-242/code/tests/test_mca_controller.py "$MCA242_BEFORE/code/tests/"
  # Remplacer la cible par la classe ou la méthode indiquée pour le sujet.
  (cd "$MCA242_BEFORE/code/tests" && python3 -m unittest -v test_mca_controller.FailureHandlingRetryTests) > "$MCA242_BEFORE/tests.log" 2>&1
  MCA242_RC=$?
  cat "$MCA242_BEFORE/tests.log"
  printf 'EXIT=%s\n' "$MCA242_RC"
  ```
  Exécuter les commandes séquentiellement : tout échec de préparation arrête la recette ; seul l'échec du test est attendu. Conserver
  le journal complet, son code de sortie et le nom de chaque test en échec. Une erreur de chargement, de fixture ou de dépendance ne
  prouve pas le défaut. Un `AttributeError` sur la fonction précisément ajoutée est recevable pour un test de cette nouvelle API ;
  les défauts de la version arrêtée se prouvent par leur comportement, pas par l'absence d'un nouvel attribut (§4.3). Un test nouveau
  qui passe déjà avant correction ne vaut pas preuve du défaut : revoir son scénario avant de poursuivre, sans assertion artificielle.
  Pour le Day-0 : copier `code/tests/test_day0_generation.sh` de la
  branche dans la copie, puis `bash code/tests/test_day0_generation.sh` → au moins un `ÉCHEC` sur les nouveaux cas.
- Contrôle complet `bin/check_all.sh` : jamais par l'exécuteur ; le superviseur le joue à la fin des lots A et C (lots compliqués) et
  à la validation, après le lot E (`AGENTS.md` §3). **Changement du 12/11/2026 (décision de l'utilisateur)** : celui de la fin du lot C
  n'est pas joué ; l'exécuteur de la session D + E joue un seul contrôle complet après le dernier commit du lot E, qui vaut validation
  des lots B à E (`supervision.md`, « Session regroupée D + E »).
- **Préparation de toute reprise de validation (supervision du 12/11/2026)** : le collecteur exige `sys.monitoring`. Sur FastBookPro,
  sélectionner pour cette commande le Python déjà installé : `export PATH="/opt/homebrew/bin:$PATH"`, puis
  `python3 -c 'import sys; assert hasattr(sys, "monitoring"); print(sys.executable, sys.version.split()[0])'`.
  Aucun changement global ni installation. Utiliser un clone neuf à soi : le cache d'images du dossier de plateforme correspond au
  contrôleur déployé, pas nécessairement aux sources de la branche en cours. Depuis le premier passage F, il porte MCA-242.
  Ne pas le déplacer ni le reconstruire pour faire passer les tests. Conserver les tests d'écran avec l'environnement existant du dossier ouvert, sans lien sortant : dans
  le clone neuf, un lanceur local ignoré `.local/venv-console/bin/python` peut exécuter
  `/Users/fire/code/projects/arm/mca/.local/venv-console/bin/python "$@"`. Aucun test ni contrôle n'est désactivé.
  Ne pas imposer un `MCA_ETAT_FICHIER` commun au contrôle : les suites ont leurs dossiers jetables, et la fixture de destruction
  vérifie son propre fichier. Le contrôle surveille aussi l'intégrité du fichier d'état du dossier lancé.
  Si le test de signature `test_mca_core.SignatureTests.test_roundtrip_and_tamper` est sauté faute de `cryptography` sur l'hôte,
  le signaler et le jouer séparément dans l'image locale du contrôleur, réseau désactivé, sources du même commit montées en lecture
  seule sous `/mca/code`, dossier courant `/mca/code/tests` ; exiger `Ran 1 test`, `OK`, zéro saut. Aucun autre saut n'est accepté.
  Les commandes, limites et journaux de la validation effective vont au fil ; une suite non jouée n'est jamais annoncée verte.

### 0.4 Noms fixés (aucun autre)
- Constante : `PROMOTION_RETRY_MAX_SECONDS = 600` (constante du module, pas de variable d'environnement), près de
  `INFRA_RETRY_DELAY_SECONDS`.
- Champs de tâche : `merge_accepted` `{sha, previous_main, t}` ; `promotion_retry` `{n, since, at, reason, stage}` ;
  `revalidating_sha` ; `failure_retry` `{n, at, ctx, state, head_sha, pipeline}`. Les trois derniers champs sont une photographie de
  la tâche, distincte du SHA et du pipeline du résultat dans `ctx` ; une politique non reçue peut laisser ces valeurs différentes.
- Mémoire du processus, jamais dans l'état durable : `FAILURE_REPLAYING` (dictionnaire clé de tâche → objet de reprise possédé par
  le fil, lot D, §4.1), `PREVIEW_RESERVED` (ensemble de clés de tâches, lot E, §5.1).
- Sous-états de `promotion.state` ajoutés : `rolling-back`, `covered`.
- Évènements : `promotion-retry`, `promotion-covered`, `rolling-back`, `escalation-revalidated`, `failure-retry`,
  `failure-retry-dropped`, `restart-failed`.
- Causes de décalage (`undeployed_cause`) : `rollback`, `rollback-pending`, `retry`.

### 0.5 Liens avec les autres tickets
- **MCA-350** (en cours) : même dossier `mca`, même plateforme `mca-cluster`, même cache d'images. Le lot F ne démarre pas pendant un
  lot d'MCA-350. Après le lot F, et jusqu'à la fusion d'MCA-242, la plateforme et le cache portent le contrôleur d'MCA-242 : le lot 9
  d'MCA-350, qui recrée la plateforme de test depuis ce cache, attend la fusion d'MCA-242 (ou le rétablissement du contrôleur de `main`,
  §7). **Condition d'intégration satisfaite le 13/11 par `7ac0e01`** : `main` contient maintenant ce contrôleur. Aucun lot d'MCA-350
  n'a été exécuté dans cette clôture.
- **MCA-10** (recette de l'utilisateur) : le lot C simplifie l'étape 3 du scénario CI-3 (pousser suffit). À jouer après la fusion.
- **MCA-99** (notifications, `future/`) : le nouveau signal « fusionné, pas encore en production » sera un évènement de plus à notifier ;
  rien à faire ici.
- **MCA-214** : les lots A, C et D modifient `docs/architecture/controller.md` (§2.6, §2.7.5, §2.8, §2.11) ; sa dernière case
  comparera le document à jour.
- **MCA-357** : le lot E retire une clé des deux contrats de recette ; sans conflit avec son sujet.
- Aucun autre ticket n'est résolu par ce travail.

## 1. Lot A — défaut principal (décision 1.1)

Fichier : `code/mca_controller.py`.

### 1.1 Délai et reprise programmée
- Ajouter `PROMOTION_RETRY_MAX_SECONDS = 600` (§0.4).
- Ajouter après `infra_retry_delay` :
  ```python
  def promotion_retry_delay(n):
      """Délai avant le nouvel essai n° n d'une mise en production qui n'a pas pu partir (MCA-242, décision 1.1) : 1, 2, 3… min, 10 min au plus."""
      return min(PROMOTION_RETRY_MAX_SECONDS, infra_retry_delay(n))
  ```
- Ajouter, près de `record_merge`, `schedule_promotion_retry(task, exc)` :
  - sous `S.lock` : `n` = ancien `promotion_retry.n` + 1 (0 s'il n'existe pas) ; `stage` = `"vérification"` si
    `promotion.state` vaut `waiting`, `"retour arrière"` s'il vaut `rolling-back`, sinon `"écriture"` ;
    `task["promotion_retry"] = {"n": n, "since": ancien since ou maintenant, "at": maintenant + promotion_retry_delay(n),
    "reason": f"{type(exc).__name__}: {str(exc)[:160]}", "stage": stage}` ; évènement `promotion-retry` (`attempt=n`,
    `next_in=promotion_retry_delay(n)`, `stage`) ; `S.save()`. L'état de la tâche ne change pas.
  - si `n == 1`, hors verrou, dans un `try` qui journalise toute erreur sans la relever : commentaire sur la PR, texte exact :
    `**MCA : PR fusionnée, mise en production en attente.**\n\nLa nouvelle version n'a pas encore pu partir en production (étape : {stage}). Nouvel essai automatique dans {promotion_retry_delay(1) // 60} min, puis à intervalles croissants (10 min au plus), jusqu'à réussir. Rien à faire ; le décalage est signalé dans l'issue « MCA — dette de sécurité ».`
    Aucun texte d'exception dans ce commentaire.

### 1.2 Marque de fusion acceptée et `merge_and_promote`
- Juste après `accepted = True` : sous `S.lock`, `task["merge_accepted"] = {"sha": sha, "previous_main": before_main, "t": int(time.time())}`
  puis `S.save()`.
- Cas « `main` différent du commit validé » (`after != sha`) : inchangé (retrait du SHA annoncé, escalade), mais retirer d'abord
  `merge_accepted` de la tâche et appeler `escalate(task, …, merged=True)` (§1.7).
- Le `except` final devient : si `accepted`, `schedule_promotion_retry(task, exc)` puis `return` ; sinon, comportement actuel (retrait du
  SHA annoncé, escalade).
- `record_merge` retire `merge_accepted` de la tâche (sous le verrou qu'il tient déjà).

### 1.3 Une correction plus ancienne ne remplace jamais une plus récente
- Ajouter `newer_promoted(task)` : sous `S.lock`, la première tâche du même `repo`, autre que `task`, à l'état `promoted`, dont
  `merge.t` est strictement supérieur à celui de `task` ; sinon `None`.
- Ajouter `promote_unless_covered(task, proj)` : si `newer_promoted(task)` rend une tâche `newer`, sous `S.lock` :
  `task["state"] = "promoted"`, `task["promotion"] = {**(task.get("promotion") or {}), "state": "covered", "by": newer["pr"]}`,
  retirer `promotion_retry`, évènement `promotion-covered` (`by=newer["pr"]`), `S.save()`, puis `return` ; sinon `promote(task, proj)`.
- `merge_and_promote` garde `promote(task, proj)` (premier essai) ; les reprises utilisent `promote_unless_covered`.

### 1.4 `reconcile_merges`
- Après le contrôle de l'arrêt du projet : `if (task.get("promotion_retry") or {}).get("at", 0) > time.time(): return`.
- Le contrôle de l'arrêt du projet ne s'applique pas à une tâche dont `promotion.state` vaut `rolling-back` (R3 : le retour arrière doit
  être retenté même projet arrêté).
- Pour l'état `validated` : les conditions `auto_merge` et `demo_held(…, "fusion")` ne s'appliquent pas si `task.get("merge_accepted")`
  (la fusion a déjà eu lieu).
- Pour l'état `merged` : accepter aussi `promotion.state == "rolling-back"` (en plus de `None`, `committing`, `waiting`) ; la Pause ne
  retient que `None` et `committing` (comme aujourd'hui).

### 1.5 `resume_stuck`
- État `validated` : si `(task.get("merge_accepted") or {}).get("sha") == sha` ou `branch_head(…) == sha` (dans cet ordre : la marque
  évite l'appel à Forgejo), enregistrer la fusion avec `previous_main` pris dans `merge_accepted` s'il existe (sinon comme aujourd'hui),
  `sync_debt_issue(proj)`, puis `promote_unless_covered(task, proj)`. Sinon, comportement actuel.
- Nouveau cas, avant celui de `None`/`committing` : `promotion.state == "rolling-back"` →
  `rollback(task, proj, task["promotion"].get("previous_digest"), task["promotion"].get("reason") or "retour arrière repris")`.
- Cas `None`/`committing` : `promote_unless_covered(task, proj)` au lieu de `promote`.
- Le `except` : si `task.get("merge_accepted")` ou `task["state"] == "merged"`, `schedule_promotion_retry(task, exc)` ; sinon
  comportement actuel (escalade).

### 1.6 Fin d'une reprise
- `finish_promotion`, branche réussie : retirer `promotion_retry` sous le verrou qu'elle tient.
- `repromote` : son `except` appelle `schedule_promotion_retry(task, exc)` au lieu d'escalader.
- `resume_project` : ne relance `repromote` que si `lost["state"] == "rolled-back"` (une tâche en `retry` est reprise par la boucle).

### 1.7 Retour arrière (cas 3) et message d'escalade
- `rollback` : au début, sous `S.lock` : `S.data["halted"][proj["name"]]` posé avec le texte actuel, `task["promotion"].update(state="rolling-back", reason=reason)`,
  évènement `rolling-back` (`reason=reason[:200]`), `S.save()`. Puis lecture, commit et fin comme aujourd'hui ; la fin retire aussi
  `promotion_retry`. L'arrêt du projet n'est plus posé à la fin (il l'est déjà).
- `escalate(task, reason, detail="", merged=False)` : avec `merged=True`, la dernière phrase du commentaire devient
  `La fusion a été acceptée par Forgejo : vérifiez \`main\`. Aucune mise en production ne sera effectuée.` (sans la ligne des tentatives) ;
  sans, rien ne change. `escalate` retire aussi `revalidating_sha` (lot C s'en sert ; le retirer ici est sans effet avant le lot C).

### 1.8 Signalement du décalage
- `undeployed_task(proj)` : même recherche de la dernière tâche fusionnée ; la rendre si son état est `rolled-back`, ou s'il vaut
  `merged` avec `promotion_retry` présent ou `promotion.state == "rolling-back"` ; sinon `None`. Docstring mise à jour (MCA-106, MCA-242).
- Ajouter `undeployed_cause(task)` : `"rollback"` si `rolled-back` ; `"rollback-pending"` si `promotion.state == "rolling-back"` ;
  sinon `"retry"`.
- `security_debt_of` : l'entrée `undeployed` reçoit en plus `cause`, `stage` (`promotion_retry.stage` ou `None`) et `next`
  (`promotion_retry.at` ou `None`).
- `/api/state`, `security_debt` de chaque projet : ajouter `"undeployed_cause"` (la cause, ou `None`).
- `render_debt_body` : la cause `rollback` garde le texte actuel. Ajouter :
  - `retry`, étape `écriture` : titre `## Correctif fusionné mais pas encore en production`, puis
    `**La PR #{pr} est fusionnée dans \`main\` depuis {X} min, mais sa mise en production n'a pas encore pu partir.** La production tourne sur l'ancienne version : les informations ci-dessus décrivent \`main\`, pas la production. Nouvel essai automatique dans {Y} min (10 min au plus entre deux essais), jusqu'à réussir. Si cela dure, vérifiez Forgejo et le dépôt \`apps-gitops\`.`
  - `retry`, étape `vérification` : même titre, puis
    `**La nouvelle version de la PR #{pr} a été écrite pour la production, mais la vérification de son démarrage a été interrompue.** Elle reprend automatiquement dans {Y} min ; en cas d'échec, retour arrière automatique.`
  - `rollback-pending` : titre `## Correctif fusionné, retour arrière en cours`, puis
    `**La nouvelle version de la PR #{pr} ne démarre pas en production et son retour arrière n'a pas encore pu être écrit.** Le projet est arrêté ; le retour arrière est retenté automatiquement dans {Y} min. Si cela dure, vérifiez Forgejo et le dépôt \`apps-gitops\`.`
  - `{X}` = minutes depuis la fusion (comme aujourd'hui) ; `{Y}` = `max(0, int((next - now) // 60))`.

### 1.9 Tests (nouvelle classe `PromotionRetryTests(MergeResumeTests)` dans `code/tests/test_mca_controller.py`)
Chacun échoue sur `main` (§0.3). Doublures : celles de `MergeResumeTests` ; une écriture GitOps en échec se simule en remplaçant
`C.gitops_commit` par une fonction qui lève `C.UpstreamError("push apps-gitops impossible après 3 essais")` (avec `addCleanup`).
1. `test_a_failed_gitops_write_after_the_merge_never_escalates_and_is_retried` : écriture refusée une fois → état `merged`, évènement
   `promotion-retry`, aucune étiquette `mca-escalated`, un commentaire « mise en production en attente » ; écriture rétablie,
   `promotion_retry.at` mis dans le passé, `C.reconcile_once()` → `promoted`, un commit `promote(`, `promotion_retry` absent.
2. `test_retry_delays_grow_then_stay_at_ten_minutes` : `promotion_retry_delay(n)` pour n = 1 à 12 vaut
   `min(600, C.INFRA_RETRY_DELAY_SECONDS * n)`.
3. `test_a_retry_is_not_replayed_before_its_time` : `promotion_retry.at` dans le futur → `reconcile_once` ne fait aucun commit.
4. `test_the_debt_shows_a_merged_fix_waiting_for_its_promotion` : après un échec d'écriture : `undeployed_task` rend la tâche ;
   `security_debt_of(...)["undeployed"]["cause"] == "retry"` ; le corps rendu contient « pas encore en production » et « Nouvel essai
   automatique » ; `/api/state` → `undeployed_pr` = la PR, `undeployed_cause` = `"retry"`.
5. `test_an_error_right_after_an_accepted_merge_resumes_from_the_merge_mark` : la lecture de `main` qui suit la fusion lève
   `UpstreamError` → état `validated`, `merge_accepted` présent, aucune escalade ; reprise due → aucun second appel de fusion, état
   `promoted`.
6. `test_an_interrupted_start_check_is_resumed_not_escalated` : `C.wait_production` lève une erreur une fois → état `merged`,
   `promotion.state == "waiting"`, `promotion-retry` (étape `vérification`) ; reprise due → `promoted`, un seul commit `promote(`.
7. `test_a_rollback_that_cannot_be_written_halts_first_and_is_retried` : `wait_production` rend `(False, "crash")`, le commit de
   retour arrière lève une fois → projet dans `halted`, `promotion.state == "rolling-back"`, cause `rollback-pending` ; reprise due
   (même projet arrêté) → `rolled-back`, un commit `rollback(`.
8. `test_an_older_fix_never_replaces_a_newer_promoted_one` : tâche A `merged` (`merge.t` = 100, `promotion` `None`, reprise due), tâche
   B du même dépôt `promoted` (`merge.t` = 200) → `reconcile_once` : A `promoted` avec `promotion.state == "covered"`, évènement
   `promotion-covered`, aucun commit `promote(`.
9. `test_a_failed_repromotion_is_retried_not_escalated` : `repromote` avec une écriture refusée → état `merged`, `promotion-retry`.
10. `test_the_escalation_after_an_accepted_merge_does_not_say_no_merge` : `main` différent du commit validé après la fusion → commentaire
    qui contient « La fusion a été acceptée par Forgejo » et pas « Aucune fusion ni promotion ».
- Test existant à adapter (ligne d'environ 1372, dictionnaire `security_debt`) : ajouter `"undeployed_cause": None`. Aucun autre
  test existant ne doit changer ; s'il en casse un autre, arrêt et question.

### 1.10 Documents
- `docs/architecture/controller.md` :
  - §2.6 : ajouter au diagramme `merged --> merged: écriture impossible, nouvel essai (MCA-242)` ; dans « Précisions », un point :
    après une fusion acceptée, aucune escalade ; reprise de la mise en production après 1, 2, 3… min puis toutes les 10 min
    (`promotion_retry`) ; marque `merge_accepted` ; retour arrière impossible à écrire → projet arrêté d'abord (`rolling-back`) puis
    retenté ; correction couverte par une PR plus récente déjà en production (`promotion-covered`).
  - §2.7.5 : dans le schéma, après « commit production/projet avec le nouveau digest », un bloc
    `alt écriture impossible` / `C->>C: promotion-retry, nouvel essai dans 1, 2, 3… min (10 min au plus), décalage signalé` / `end` ;
    dans la branche du retour arrière, la ligne de l'arrêt du projet passe avant le commit de retour arrière.
  - §2.8 : la boucle reprend aussi les mises en production en attente (`promotion_retry`).
  - §2.11, tableau des diagnostics : une ligne « Issue de dette : « fusionné mais pas encore en production » » | « écriture dans
    `apps-gitops` impossible (Forgejo indisponible) ou vérification du démarrage interrompue » | « rien : nouvel essai automatique ;
    si cela dure, vérifier Forgejo ».
- `docs/manuals/administrator/daily-operations.md` (paragraphe « Si seul le contrôleur MCA redémarre ») : une phrase : si la mise en
  production ne peut pas partir (Forgejo indisponible), elle est retentée seule, sans limite, et le décalage est signalé dans l'issue de
  dette et `--verify` (MCA-242).
- `docs/architecture/overview.md` (point « La référence de la porte OSV et le scan de production lisent `main` ») : ajouter « ou pendant
  qu'une mise en production attend un nouvel essai ».
- Puis la skill `doc-check` : `grep -rn "Aucune fusion ni promotion\|NON déployé\|fusionnée mais" docs/` et corriger ce qui serait devenu
  faux.

## 2. Lot B — `--verify` distingue les trois causes

Fichier : `bin/mca-init-day0-kiac_mca.sh`, dans la boucle de la dette de sécurité (lecture `undeployed_pr`, vers la ligne 3338).
- Lire `UC="$(printf '%s' "$ST" | jq -r --arg p "$P" '.[$p].undeployed_cause // empty')"`.
- Si `U` est non vide :
  - `UC` vaut `retry` → `warn "la correction de la PR #$U de $P est fusionnée dans main mais pas encore en production : nouvel essai automatique (10 min au plus entre deux essais) ; si cela dure, vérifiez Forgejo et le dépôt apps-gitops"` ;
  - `UC` vaut `rollback-pending` → `warn "la nouvelle version de la PR #$U de $P ne démarre pas en production et son retour arrière n'a pas encore pu être écrit : projet arrêté, retour arrière retenté automatiquement ; si cela dure, vérifiez Forgejo et le dépôt apps-gitops"` ;
  - sinon (`rollback` ou vide, contrôleur plus ancien) → le texte actuel, inchangé.
- `code/tests/test_day0_generation.sh` : à côté du cas existant (`undeployed_pr`: 7, vers la ligne 593), deux cas : `undeployed_cause`
  `retry` (texte « pas encore en production » attendu, pas « --resume-project ») et `rollback-pending` (texte « retour arrière retenté
  automatiquement » attendu). Le cas existant reste inchangé.
- `shellcheck bin/mca-init-day0-kiac_mca.sh` : aucun nouvel avertissement.
- Documents : `grep -rn "NON déployée" docs/` ; si un manuel cite le message de `--verify`, y ajouter les deux nouveaux.

### 2.1 Corrections du lot A relevées à la supervision (12/11/2026), dans `code/mca_controller.py`
Un commit à part : « MCA-242 : corrections du lot A (délai, historique, test de rollback) ».
1. **Délai affiché** : `render_debt_body` calcule `minutes = max(1, int(-(-((u.get("next") or now) - now) // 60)))` (arrondi à la
   minute supérieure, jamais « dans 0 min »). Le reste du texte ne change pas.
2. **Historique borné** (l'historique d'une tâche garde 200 évènements : une panne d'un jour, à un essai toutes les 10 min, en
   chasserait les premiers, dont la validation et la fusion) :
   - `schedule_promotion_retry` : si `n > 1` et que le dernier évènement de `task["history"]` est `promotion-retry`, le mettre à jour
     sur place (`t` = maintenant, `attempt`, `next_in`, `stage`) au lieu d'en ajouter un ; sinon `S.event(...)` comme aujourd'hui.
   - `rollback` : l'évènement `rolling-back` n'est ajouté que si `promotion.state` ne valait pas déjà `rolling-back`.
3. Tests, dans `PromotionRetryTests`, chacun en échec sur la tête du lot A (`6bc0ab7`) :
   - `test_the_debt_never_says_in_zero_minutes` : nouvel essai dû dans 30 s → le corps rendu contient « dans 1 min », pas « dans 0 min ».
   - `test_a_long_outage_keeps_one_retry_event_in_the_history` : 50 appels de `schedule_promotion_retry` de suite → un seul évènement
     `promotion-retry`, d'`attempt` 50 ; l'évènement `merged` est toujours dans l'historique.
   - `test_a_retried_rollback_logs_rolling_back_once` : deux retours arrière dont l'écriture échoue → un seul évènement `rolling-back`.
   - La preuve d'échec se fait sur la tête du lot A, pas sur `main` : `git -C /tmp/mca-242 archive 6bc0ab7` au lieu de `origin/main`
     dans la recette du §0.3.
4. `PromotionRetryTests` hérite de `MergeResumeTests` (§1.9) : la classe rejoue aussi ses neuf tests hérités. C'est voulu ; le
   compte attendu est 19 après le lot A, 22 après ce lot.
5. **Test existant contredit par la règle R3** (relevé par le contrôle complet du lot A) : `code/tests/gitops_yaml_suite.py`,
   `test_malformed_rollback_has_no_write`, exige qu'un retour arrière sur un fichier de production illisible ne laisse aucune trace. Or
   le §1.7 (R3) arrête d'abord le projet. Le test devient `test_malformed_rollback_writes_nothing_but_halts_the_project` : avec le
   document illisible, `rollback` lève `yaml.YAMLError` ; aucun commit GitOps, aucun commentaire, `finish` jamais appelé ; le projet
   est dans `halted` (texte « échec de promotion PR #… : failure ») et `task["promotion"]["state"] == "rolling-back"`. Le test de la
   promotion (`test_malformed_promotion_has_no_write`) ne change pas. Ce test tourne dans l'image locale du contrôleur :
   `cd code/tests && MCA_TEST_CONTROLLER_IMAGE=docker.io/local/mca-controller:src-8f2b3a28121d1633 python3 -m unittest test_gitops_yaml`
   → `OK` (avant la correction du test : `FAILED`, comme au contrôle complet du lot A). Même commit que les points 1 à 3.

## 3. Lot C — PR corrigée à la main après escalade (MCA-245, décision 2.1)

Fichier : `code/mca_controller.py`.

### 3.1 `candidate_policy`
Sous le verrou où la tâche est mise à jour, **avant** `t.update(...)`, garder `old_head = t.get("head_sha")`, puis :
- `new_commit = old_head is not None and old_head != sha` ; si `new_commit`, retirer `failure_retry` (utilisé au lot D ; sans effet
  avant).
- Si `t["state"] == "escalated"` et (`new_commit` ou l'étiquette `mca-escalated` absente des étiquettes de `prj`), ou si
  `t["state"] == "obsolete"` (la PR est forcément ouverte à cet endroit) : c'est une revérification.
  - Remettre `infra_retries` à 0, retirer `last_preview_failure`, `pr_closed` et `failure_retry` ; si `new_commit`, remettre aussi
    `attempts` à 0 (décision 2.1 ; une simple relance du même commit ne rend pas ses tentatives à l'IA).
  - `escalated` : l'état reste `escalated` (MCA-332) et `t["revalidating_sha"] = sha`. `obsolete` : l'état passe à `validating`.
  - Évènement `escalation-revalidated` (`sha=sha[:12]`, `why` = `"nouveau commit"` ou `"étiquette retirée"`, `attempts_reset=new_commit`).

### 3.2 Autres points
- `preview_status` : l'état `escalated` ne renvoie plus 409 « sans objet » si `task.get("revalidating_sha") == task["preview"]["sha"]`.
  Les autres cas restent à 409 (MCA-152 : un pipeline encore en cours au moment de l'escalade s'arrête toujours).
- `validate_candidate` : sous le verrou où l'état passe à `validated`, retirer `revalidating_sha` et remettre `stop_reason` à `None`.
  (`announce_validation` retire déjà l'étiquette `mca-escalated`.)
- `escalate` retire `revalidating_sha` (fait au lot A, §1.7).

### 3.3 Tests (nouvelle classe `HumanFixAfterEscalationTests(ControllerTestCase)`)
Chacun échoue sur `main`, sauf le n° 3 (non-régression).
1. `test_a_new_commit_on_an_escalated_pr_goes_past_preview_ready` : tâche `escalated` (`attempts` = 3, `infra_retries` = 3,
   `last_preview_failure` = `"app_crash"`, étiquette présente), nouveau commit en tête de la PR → `/api/candidate/policy` : état toujours
   `escalated`, `revalidating_sha` = nouveau SHA, compteurs à 0, `last_preview_failure` absent ; demande de préproduction puis
   `/api/preview/{pid}/status` → pas de 409 `obsolete`.
2. `test_a_restart_after_removing_the_label_is_revalidated_without_new_ai_attempts` : même commit, étiquette retirée → revérification,
   `infra_retries` = 0, `attempts` toujours 3.
3. `test_a_pipeline_still_running_at_the_escalation_still_stops_at_preview_ready` : même commit, étiquette présente → 409 `obsolete`.
4. `test_after_a_human_fix_a_broken_test_is_repaired_by_the_ai_again` : après le cas 1, échec de pipeline classé « code » → une
   réparation est lancée (Job), pas d'escalade.
5. `test_an_obsolete_pr_with_a_new_commit_is_validated_again` : tâche `obsolete`, nouveau commit → état `validating`, pas de 409.
6. `test_validation_after_a_human_fix_clears_the_revalidation` : validation → `revalidating_sha` absent, `stop_reason` vide.
7. `test_a_new_escalation_forgets_the_revalidation` : `escalate` → `revalidating_sha` absent.

### 3.4 Documents
- `docs/architecture/controller.md` : §2.6, ajouter au diagramme `obsolete --> validating: PR ouverte, nouveau pipeline (MCA-245)` ;
  « Précisions » : une PR escaladée est revérifiée sur un nouveau commit, ou sur une relance après le retrait de l'étiquette ; elle
  reste affichée `escalated` (MCA-332) ; compteurs remis à zéro, tentatives de l'IA comprises sur un nouveau commit (décision 2.1).
  §2.11, ligne « PR escaladée « plafond de 3 tentatives » » : ajouter « ; si les tests cassent encore, l'IA a de nouveau 3 tentatives ».
- `docs/manuals/developer/escalation.md`, « Procédure pour débloquer la PR après correction » : remplacer les trois étapes par :
  1. poussez votre correction sur la branche de la PR : son pipeline repart seul et la PR est jugée comme une PR neuve (si ses tests
     cassent encore, l'IA a de nouveau ses 3 tentatives) ; 2. l'étiquette `mca-escalated` est retirée automatiquement quand la PR est
     validée ; 3. sans nouveau commit (panne technique réglée, par exemple) : retirez l'étiquette `mca-escalated`, puis relancez le
     pipeline dans Woodpecker (*Restart*) ; 4. retirez `stop-updating` si vous voulez que Renovate puisse de nouveau modifier la branche.
- `docs/testing/acceptance/user-acceptance-plan.md` (lu par le code : ancres de la console, à ne pas renommer), scénario CI-3 :
  étape 3 : « …ajoutez la ligne `coverage` à `.dockerignore`, puis poussez : la PR repart seule. » ; dans « C'est réussi quand »,
  `docs/manuals/administrator/teardown.md` → `docs/manuals/developer/escalation.md` (référence fausse relevée en préparant ce plan).
- Puis `grep -rn "Restart" docs/manuals/developer/` et la skill `doc-check`.

## 4. Lot D — erreur pendant le traitement d'un échec, relance ratée (MCA-243, MCA-244)

Fichier : `code/mca_controller.py`.

### 4.1 MCA-243
- Ajouter `replay_failure(task, ctx, retry=None)` et `handle_failure_safely(task, ctx, replay=False, retry=None)` ; le paramètre
  `retry` transmet l'objet de reprise réservé, sans le relire après le lancement du fil. L'appel direct de test avec `replay=True`
  et sans ce paramètre capture la reprise courante sous `S.lock`.
- Ajouter, au niveau du module, juste avant `replay_failure`, `FAILURE_REPLAYING = {}` : clé `core.task_key(repo, pr)` → objet
  `failure_retry` réservé par ce fil. Ce dictionnaire n'est jamais sauvegardé. Après un redémarrage il est vide ; la reprise durable
  garde son échéance numérique et son compteur, et repart. Toutes ses lectures et écritures sont sous `S.lock`.
- `replay_failure` vérifie sous `S.lock` que la tâche est encore celle de `S.data["tasks"]`, que `task.get("failure_retry") is retry`
  et que `(state, head_sha, pipeline)` correspond à la photographie de `retry`. Aucune liste d'états. Si la photographie a changé,
  retirer **cette seule reprise**, noter `failure-retry-dropped` (`reason="la PR a avancé depuis l'échec"`) et sauvegarder. Si la
  reprise a été remplacée ou retirée, ne pas toucher à la nouvelle tâche/reprise.
- Puis `get_pr`, hors verrou : PR fermée ou tête différente de `ctx["sha"]` → abandon conditionnel de cette reprise, évènement
  `failure-retry-dropped` (`reason="PR fermée ou nouveau commit depuis l'échec"`). Après cet appel réseau, refaire le contrôle de
  propriété et de photographie avant `handle_failure(task, ctx)` : un nouveau pipeline peut conserver l'état `validating`.
- `handle_failure_safely` capture sous verrou les valeurs `state`, `head_sha` et `pipeline` de la tâche au début du traitement, et la reprise
  dont il est responsable. Il appelle `replay_failure` ou `handle_failure` dans un `try` :
  - Réussite : retirer seulement la reprise dont ce traitement est encore propriétaire, jamais un `pop` inconditionnel qui pourrait
    effacer la reprise d'un autre pipeline. Un traitement initial ne retire une reprise existante que si son contexte lui correspond.
  - Exception : journaliser avec `log.exception(...)`. Sous `S.lock`, ne rien reprogrammer ni escalader si la tâche a été remplacée,
    si sa tête ou son pipeline a changé pendant l'appel, ou si la reprise possédée a été retirée/remplacée. Ne jamais recréer après
    coup une reprise que `candidate_policy` a annulée pour un nouveau candidat. Si un traitement initial arrive après un résultat
    plus récent déjà en attente, ne pas remplacer celui-ci (comparer les numéros de pipeline de `ctx`).
  - Si `state == "fixing"` et `active_job` est renseigné, ne pas rejouer `start_repair` : celui-ci a déjà enregistré le Job avant
    l'appel Kubernetes, dont une erreur peut cacher une création réussie. Retirer la reprise possédée ; laisser le Job à la
    réconciliation existante (Job actif, terminé ou disparu). Aucun deuxième Job ni tentative supplémentaire pour cette erreur.
  - Pour les autres changements d'état pendant l'appel, abandonner la reprise possédée au lieu d'appliquer l'erreur à l'état nouveau :
    son traitement suit désormais la réconciliation de cet état. Vérifier ce cas avec une tâche devenue `validated` pendant l'erreur
    Woodpecker, sans nouveau SHA ni pipeline ; elle ne doit pas être réescaladée par l'ancienne erreur.
  - Sinon : `n` = compteur de la reprise du **même contexte** + 1, ou 1 ; si `n > INFRA_RETRY_LIMIT`, retirer cette reprise ; sinon
    écrire `failure_retry` avec `n`, `at = maintenant + infra_retry_delay(n)`, une copie de `ctx`, et la photographie actuelle
    `{state, head_sha, pipeline}`. Évènement `failure-retry` (`attempt=n`, `error=type(exc).__name__`, `abandoned=…`) ; `S.save()`.
    Au-delà du plafond, hors verrou, escalader avec le message
    `le traitement de l'échec du pipeline {pipeline} a échoué {n} fois (erreur technique : {classe}) ; aucune modification de code tentée`.
    Aucun texte brut d'exception dans ce message ni dans `failure_retry`/l'évènement.
  - `finally` : **seul le fil de reprise propriétaire** retire son entrée de `FAILURE_REPLAYING`, sous verrou, si sa valeur est
    encore l'objet qu'il a réservé. Un traitement initial (`replay=False`) n'en retire aucune.
- `_candidate_result` : le fil lance `handle_failure_safely` au lieu de `handle_failure`.
- `reconcile_once`, avant `reconcile_merges(task)` : dans **un même bloc** sous `S.lock`, lire la reprise, vérifier son échéance et
  l'absence de propriétaire pour cette clé, contrôler sa photographie, puis réserver l'objet dans `FAILURE_REPLAYING`. Abandonner
  une photographie périmée comme ci-dessus. Hors verrou, lancer le fil avec `kwargs={"replay": True, "retry": retry}`. Entourer la
  construction du `Thread` **et** son `.start()` d'un `try` : si le lancement lève, libérer uniquement cette réservation en mémoire,
  journaliser et conserver la reprise durable échue pour le tour suivant. Ne pas consommer de tentative de classement pour un fil
  qui n'a pas démarré. `at` n'est jamais mis à `None`.
- `candidate_policy` retire `failure_retry` sur un nouveau commit (lot C, §3.1).
- **Ajout de la supervision du lot C (12/11/2026)** : `handle_failure` rattrape aujourd'hui l'`UpstreamError` de
  `woodpecker_pipeline_info` et escalade aussitôt avec `f"classification impossible ({exc}) ; …"`, soit une panne technique escaladée au
  premier essai et le texte de l'exception (adresses internes) dans le commentaire, contraire à `design.md` §2 (nouvel essai, puis
  escalade au plafond, sans détail technique sensible). Retirer ce `try`/`except` : l'erreur remonte à `handle_failure_safely`, qui la
  rejoue comme les autres. Aucun autre appelant de `handle_failure` ; aucun test ni document ne cite ce texte (vérifié le 12/11/2026).
  Cette vérification ne portait que sur le texte : elle a manqué un test qui exige l'escalade immédiate (question 4 ci-dessous).
- **Corrections de la supervision du lot D (12/11/2026, après l'arrêt de l'exécuteur)** :
  - *Liste d'états retirée.* La version arrêtée le 12/11 ne rejouait que dans les états `validating`, `rebased` et `escalated`. Or le
    contrôleur traite aussi les échecs reçus en `new` (PR neuve dont l'étape `candidate-policy`, la première du pipeline, n'a pas joint
    le contrôleur ; `candidate-result` tourne toujours) et en `awaiting-ci` (pipeline relancé, même cas ; `RepairLoopTests` le teste
    déjà). Dans ces états, la reprise était abandonnée en silence (« la PR a avancé ») et la tâche restait figée sans escalade : le défaut
    même d'MCA-243. Règle retenue : la reprise a lieu si l'état n'a pas changé depuis l'erreur (`failure_retry.state`).
  - *Reprise coupée par un redémarrage.* La version arrêtée mettait `at` à `None` pendant la reprise ; un redémarrage du contrôleur à ce
    moment laissait `None` dans l'état durable et le traitement n'était plus jamais rejoué (remarque de l'exécuteur). Le verrou de
    reprise est désormais `FAILURE_REPLAYING`, en mémoire.
  - *Question 4 (`design.md` §5), réponse 4.1* : `RepairLoopTests.test_missing_woodpecker_token_means_no_blind_repair` est adapté
    (§4.3, « Test existant adapté »). Avec 4.2 ou 4.3, ce paragraphe et le §4.3 seraient à reprendre avant de confier le lot.

**Seconde supervision (12/11/2026).** Les corrections ci-dessus complètent celles du premier superviseur : un état inchangé ne prouve
pas que le pipeline est inchangé ; une réservation sans traitement d'un échec de lancement peut figer la tâche ; un `finally` ou un
`pop` inconditionnel peut effacer le travail d'un autre traitement. La réparation dont le Job est déjà enregistré reste suivie par le
chemin existant, pour éviter de relancer un effet qui a peut-être réussi. Ces garanties appartiennent à MCA-243, sans nouvel état de
tâche, sans refonte du mécanisme des Jobs et sans modification de `validated_conditions`.

### 4.2 MCA-244
- Ajouter `restart_failed(task, pipeline, exc, expected)` : `expected` est la photographie `(head_sha, pipeline)` de la tâche prise
  sous `S.lock` quand elle passe en `awaiting-ci`, avant l'appel réseau. Sous `S.lock` : si la tâche a été remplacée, si l'état n'est
  plus `awaiting-ci` ou si cette photographie diffère, `return` (une autre activité a pris la suite) ; `infra_retries += 1` ; si
  `infra_retries <= INFRA_RETRY_LIMIT` : état `retrying`, `retry_at` = maintenant +
  `infra_retry_delay(infra_retries)`, `retry_pipeline = pipeline` ; évènement `restart-failed` (`pipeline`, `error=type(exc).__name__`,
  `attempt`) ; `S.save()`. Au-delà, hors verrou : `escalate(task, f"relance du pipeline {pipeline} impossible à plusieurs reprises (erreur technique : {type(exc).__name__})")`.
- `reconcile_once`, branche `retrying` : copier le pipeline à relancer et `expected` avant l'appel. L'appel `restart_pipeline(...)`
  passe dans un `try` ; toute exception → `restart_failed(task, pipeline, exc, expected)` ; ne pas relire un pipeline qui a pu changer.
- `resume_security_wait`, fin : même chose avec `pipeline = w.get("pipeline") or task.get("pipeline")`, capturé avant l'appel.
- `repair_failed` ne change pas (il escalade déjà).

### 4.3 Tests (nouvelle classe `FailureHandlingRetryTests(ControllerTestCase)`)
Les tests de reproduction échouent avant la correction (§0.3). Dans cette classe, rétablir `INFRA_RETRY_DELAY_SECONDS = 60` avec
`addCleanup` : `ControllerTestCase` le met à zéro,
ce qui rendrait fausse l'attente « échéance dans le futur ». Utiliser une heure simulée pour vérifier 60 puis 120 secondes, sans
attendre en temps réel. Isoler et restaurer `FAILURE_REPLAYING` à chaque test, si l'attribut existe ; ne pas faire échouer toute la
fixture de l'ancienne version sur son absence. Chaque reprise fabriquée dans un test contient les champs du §0.4.
1. `test_a_forgejo_error_while_handling_a_failure_is_retried_then_handled` : `get_pr` lève `UpstreamError` au premier appel de
   `handle_failure_safely` → `failure_retry.n` = 1, état inchangé, aucune escalade ; `at` mis dans le passé, reprise (appel direct de
   `handle_failure_safely(task, ctx, replay=True)` ou `reconcile_once` avec un fil rendu synchrone) → le classement a lieu (par exemple une
   escalade « vulnérabilité » pour un échec de sécurité), `failure_retry` absent.
2. `test_a_persistent_error_while_handling_a_failure_escalates_without_technical_detail` : l'erreur, dont le texte contient
   `http://interne/secret`, se répète au-delà du plafond → `escalated`, commentaire contenant « erreur technique : UpstreamError » et pas
   `http://interne/secret`.
3. `test_a_replay_is_dropped_when_the_pr_has_a_new_commit` : deux sous-cas, tête différente de `ctx["sha"]` et PR fermée →
   `failure-retry-dropped`, aucun classement ni réparation ; la tâche porte la photographie de la reprise et celle-ci lui appartient.
4. `test_a_failed_pipeline_restart_is_retried_later` : tâche `retrying` échue, `restart_pipeline` lève → état `retrying`, `retry_at`
   dans le futur, `infra_retries` + 1, évènement `restart-failed`. Sous-cas de protection : pendant l'appel qui lève, un nouveau
   pipeline arrive ; état `awaiting-ci` conservé mais pipeline changé, ou état devenu `validating` → aucun écrasement ni incrément
   de ses compteurs, aucune escalade de l'ancienne relance.
5. `test_repeated_failed_restarts_escalate` : `infra_retries` déjà au plafond → `escalated`.
6. `test_a_failed_restart_after_a_security_wait_is_retried_later` : chemin de fin de `resume_security_wait` → `retrying` ; mêmes
   sous-cas de protection d'un nouveau pipeline que le n° 4, cette fois par cet appelant.
7. `test_a_woodpecker_error_while_classifying_is_retried_without_escalation` (ajout de la supervision du lot C, commit MCA-243) :
   `woodpecker_pipeline_info` lève `UpstreamError("http://interne/secret")` au premier appel de `handle_failure_safely` →
   `failure_retry.n` = 1, état inchangé, aucune escalade, aucun commentaire contenant `http://interne/secret`. Sur `main` : escalade
   « classification impossible (…) ».
8. `test_a_replay_runs_in_any_state_left_unchanged_since_the_error` (MCA-243) : comme le n° 1, dans deux sous-cas indépendants `new`
   et `awaiting-ci` ; `at` dans le passé, `C.reconcile_once()` → le classement a lieu (escalade « vulnérabilité »), `failure_retry`
   absent. Vérifier le classement **avant** de contrôler les nouveaux champs du record : sur la version arrêtée, l'échec doit être
   l'abandon de la reprise, pas un `KeyError` sur `state`.
9. `test_a_replay_is_dropped_when_the_task_state_has_changed` (idem) : `failure_retry` échu avec `state` = `validating`, tâche passée en
   `fixing` sans `active_job` → `C.reconcile_once()` → `failure_retry` absent, dernier évènement `failure-retry-dropped` avec
   « la PR a avancé depuis l'échec », aucun classement, aucun commentaire sur la PR.
10. `test_a_replay_cut_by_a_controller_restart_runs_again_after_it` (idem) : `failure_retry` échu ; `C.threading` remplacé (avec
    `addCleanup`) par `types.SimpleNamespace(Thread=…, Lock=threading.Lock, RLock=threading.RLock)` dont le `Thread(...).start()` ne
    fait que compter (le processus s'arrête pendant la reprise) ; `C.reconcile_once()` deux fois → un seul fil lancé, et
    `failure_retry["at"]` toujours numérique ; sauvegarder l'état, puis le recharger dans un nouveau `core.Store` depuis son fichier
    jetable et vider `C.FAILURE_REPLAYING` (nouveau processus). Réacquérir la tâche depuis ce Store ; rétablir le faux fil synchrone,
    `C.reconcile_once()` → classement, `failure_retry` absent. Vérifier aussi que le compteur n'est pas réinitialisé. Sur la version
    arrêtée : l'assertion sur `at` échoue avant tout accès au nouveau dictionnaire ; la preuve porte sur la perte au redémarrage.
11. `test_a_replay_thread_start_failure_does_not_block_the_next_attempt` (MCA-243) : reprise échue ; construction du `Thread` puis
    `.start()` en erreur, deux sous-cas → réservation libérée, `n` et `at` conservés, aucune escalade ; le tour suivant avec un fil
    fonctionnel traite l'échec. Aucun appel réseau réel, aucun `sleep`.
12. `test_an_old_handler_cannot_remove_or_replace_a_new_failure_retry` (MCA-243) : suspendre l'ancien traitement dans une doublure,
    faire arriver la politique et l'échec d'un nouveau pipeline de la même PR, puis terminer l'ancien par réussite et par exception,
    deux sous-cas. Le nouveau `failure_retry`, son compteur et sa réservation restent intacts ; l'ancien n'escalade pas et ne recrée
    pas sa reprise. Un traitement initial qui termine ne libère jamais la réservation d'une reprise en cours. Construire le
    scénario avec appels imbriqués déterministes ou `threading.Event`, sans attente arbitraire. Ajouter un sous-cas d'exception
    arrivant après passage en `validated` avec le même SHA et le même pipeline : aucune reprise ni escalade de l'ancien traitement.
13. `test_a_replay_is_dropped_when_the_pipeline_changes_without_a_state_change` (MCA-243) : même SHA, état `validating` conservé,
    pipeline de la tâche changé → ancien classement abandonné. Refaire avec le changement pendant le `get_pr` de reprise pour
    couvrir la deuxième vérification après réseau. Pas de commentaire d'escalade ni de Job issus de l'ancien pipeline.
14. `test_a_job_creation_error_does_not_start_a_second_repair` (MCA-243) : suivre la vraie `start_repair` avec les faux Git/Kubernetes
    de `RepairLoopTests` ; la création Kubernetes enregistre la demande puis lève. `active_job` reste suivi, une seule tentative
    consommée, aucune `failure_retry` relançant la réparation ; réconciliation avec Job actif → aucun deuxième Job. Aucun cluster.

**Test existant adapté (question 4 → 4.1, commit MCA-243)** : `RepairLoopTests.test_missing_woodpecker_token_means_no_blind_repair`.
Après `self.ci_failed(11)` : `self.jobs == []`, `self.task["state"] == "new"`, `self.task["failure_retry"]["n"] == 1`, aucune escalade.
Dans ce test aussi, délai réel simulé de 60 secondes, remis en état par `addCleanup`. Puis, `C.INFRA_RETRY_LIMIT` fois :
`self.task["failure_retry"]["at"]` mis dans le passé, `C.reconcile_once()`. Vérifier `self.jobs == []` à chaque essai. À la fin : état
`escalated`, `self.jobs == []`, `failure_retry` absent ; le dernier commentaire posé sur la PR
(`[c[2]["body"] for c in self.forge.calls if c[0] == "POST" and c[1].endswith("/issues/5/comments")][-1]`) contient
« erreur technique : UpstreamError » et ne contient pas « token Woodpecker non configuré ». Le test ne modifie jamais l'état de la tâche
(aucun passage forcé en `validating` : il cacherait le défaut que corrige le n° 8). Sa docstring cite la question 4, réponse 4.1.

Les tests 1 à 3 et 7 à 14, et le test existant adapté, vont dans le commit MCA-243 ; les tests 4 à 6 dans le commit MCA-244 ;
chaque commit garde sa classe verte (11 tests, puis 14). Les sous-cas ne changent pas ce nombre.

Preuve que les n° 8 et 10 attrapent les défauts de la version arrêtée le 12/11 (en plus de la recette du §0.3) :
```bash
MCA242_STOPPED=$(mktemp -d /tmp/mca242-stopped.XXXXXX)
git -C /tmp/mca-242 archive --output="$MCA242_STOPPED/source.tar" 2765efda6a2ea9f437fd2cfc36a7aaa64719c383
tar -xf "$MCA242_STOPPED/source.tar" -C "$MCA242_STOPPED"
(cd "$MCA242_STOPPED" && patch -p1 -s < /tmp/mca242-D-wip.patch)
cp /tmp/mca-242/code/tests/test_mca_controller.py "$MCA242_STOPPED/code/tests/"
(cd "$MCA242_STOPPED/code/tests" && python3 -m unittest -v test_mca_controller.FailureHandlingRetryTests.test_a_replay_runs_in_any_state_left_unchanged_since_the_error test_mca_controller.FailureHandlingRetryTests.test_a_replay_cut_by_a_controller_restart_runs_again_after_it) > "$MCA242_STOPPED/tests.log" 2>&1
MCA242_RC=$?
cat "$MCA242_STOPPED/tests.log"
printf 'EXIT=%s\n' "$MCA242_RC"
```
Attendu : code non nul, `Ran 2 tests`, les n° 8 et 10 échouent sur le comportement décrit. Même discipline de préparation que §0.3.
Le patch ne sert qu'à reconstituer la version arrêtée ; ne jamais le modifier ni le réappliquer sur le dossier de travail.

### 4.4 Documents
- `docs/architecture/controller.md` : §2.6, ajouter au diagramme `awaiting_ci --> retrying: relance refusée, nouveau délai (MCA-244)` ;
  « Précisions » : un traitement d'échec interrompu par une erreur technique est rejoué (`failure_retry`) tant que la PR et son
  candidat sont encore ceux de l'échec, puis escalade au plafond, sans texte d'erreur (MCA-243). Un Job déjà enregistré reste suivi par
  sa réconciliation. §2.8 : reprise aussi après redémarrage ; réservation d'un fil en mémoire seulement. Faire `doc-check` **avant**
  chaque commit de code : ses lignes de documentation vont dans ce commit, sans commit documentaire de rattrapage prévu d'avance.
- Après accord 4.1 seulement : `docs/manuals/administrator/business-rules.md`, R2, préciser qu'une erreur technique empêchant de
  classer l'échec, jeton Woodpecker absent compris, provoque deux reprises différées puis escalade, sans réparation à l'aveugle ni
  détail technique dans le commentaire. Cette ligne fonctionnelle va dans le commit MCA-243 avec la référence d'architecture.

## 5. Lot E — plafond de préproductions, retrait d'un projet, clés du contrat (MCA-254, MCA-255, MCA-274)

### 5.1 MCA-254 (`code/mca_controller.py`)
- Ajouter `PREVIEW_RESERVED = set()` (clés des tâches dont la préproduction est en cours de création dans ce processus ; jamais dans
  l'état durable), près d'`active_previews`.
- `active_previews` construit, sous `S.lock`, l'ensemble des clés dont la préproduction est active ; rend la taille de son **union**
  avec `PREVIEW_RESERVED`, sans `exclude_key`. Ne pas additionner les deux tailles : une préproduction remplacée peut être à la fois
  active et réservée ; elle occupe une seule place dans le modèle actuel du contrôleur.
- `preview_request` : dans le bloc sous `S.lock`, conserver la réponse idempotente pour une préproduction déjà active du même `pid` ;
  sinon, si `key` est déjà réservé, renvoyer 202 avec `queued=True` et « création de préproduction déjà en cours pour cette PR ».
  Puis contrôler le plafond et réserver la clé dans le même bloc. Deux créations pour la même PR ne peuvent ainsi pas libérer la
  réservation l'une de l'autre. Tout ce qui suit jusqu'au `return` final passe dans un `try` dont le `finally` fait, sous `S.lock`,
  `PREVIEW_RESERVED.discard(key)`, aussi quand l'écriture GitOps lève.
- Test `test_two_simultaneous_preview_requests_cannot_exceed_the_cap`, dans `FullHappyPathTests` (la classe de
  `test_preview_capacity_is_enforced`) : `MAX_CONCURRENT_PREVIEWS` = 1 ; l'écriture GitOps de la première demande attend un
  `threading.Event` dans un fil ; la seconde demande, pour une autre PR, reçoit 202 « plafond » ; une fois l'évènement levé, la première
  préproduction est active et une seule l'est. Il échoue sur `main`. Utiliser le vrai `threading.Thread` du module de test, pas
  `C.threading.Thread` (synchrone). Les `Event.wait` et `join` ont un délai maximal ; dans un `finally`, toujours libérer l'évènement
  et joindre le fil, même si l'assertion échoue. Remonter les exceptions du fil au test. Restaurer limite, doublures et réservations
  avec `addCleanup` ; ne pas installer de dépendance. La doublure GitOps bloque seulement l'appel ciblé de la première demande,
  pas tous les appels : sur l'ancien code, la seconde doit révéler le dépassement par son résultat, pas par un timeout de fixture.
- Ajouter `test_preview_reservation_is_released_after_a_gitops_error` : plafond 1, première écriture suspendue avant de lever ;
  pendant cette attente, demande d'une autre PR → 202. Puis libérer l'écriture qui lève : nouvelle demande acceptée, aucune réservation
  restante. Sur l'ancien code, la demande concurrente est acceptée au lieu d'attendre : le test prouve le défaut et sa bonne libération.
- Ajouter `test_preview_replacement_is_counted_once_and_serialized` : plafond 2, PR A déjà active dont le remplacement reste en
  attente d'écriture ; une autre création pour A attend (202), une PR B est acceptée, une PR C attend (202). Après libération et
  fin des fils, deux préproductions actives, aucune réservation. Cette preuve couvre le double comptage et la réservation par PR.
- Documenter la réponse d'attente pour une création déjà en cours dans `docs/architecture/controller.md` §2.4, ligne `POST /api/preview`,
  et la réservation non persistée dans §2.5 « Modèle de données » ; `doc-check` avant le commit du sujet.

### 5.2 MCA-255
- `forget_project` : ajouter `"vuln_excepted"` à la liste des clés effacées.
- `test_forget_project_purges_every_trace_of_the_project` : ajouter `"vuln_excepted"` aux deux listes de clés du test (préparation et
  vérification). Il échoue sur `main`.

### 5.3 MCA-274
- Retirer la ligne `require_ai_ui: true` de `config/projects.yaml`, `code/mca/acceptance/demo-break/contract.yaml` et
  `code/mca/acceptance/demo-vuln/contract.yaml`. Rien d'autre dans ces fichiers.
- Test `test_every_key_of_the_shipped_contracts_is_read_by_the_code` dans `ShippedContractTests` : pour chaque clé (chemin complet) de
  `config/projects.yaml` et de `code/mca/acceptance/*/contract.yaml`, le dernier nom de la clé apparaît, en position de clé, dans
  au moins un de ces fichiers : `code/mca_controller.py`, `code/mca_core.py`, `code/mca/workers/*.py`,
  `code/mca/renovate/*.py`, `code/mca/acceptance/*.py`, `bin/mca-init-day0-kiac_mca.sh`, `bin/acceptance_mca.sh`.
  Motif : `(["'.]NOM["'\]\s]|\[["']NOM["']\]|get\(["']NOM["']|\.NOM\b)` (`NOM` échappé). Le message d'échec liste les clés non lues.
  Il échoue sur `main` (`promotion.require_ai_ui`).
- Charger les contrats YAML réels avec la recette Ruby déjà utilisée dans ce module (`ruby -ryaml -rjson`) ; le faux `yaml` de ces
  tests ne sait pas les lire. Parcourir dictionnaires **et listes** ; ne pas analyser les blocs commentés comme du YAML actif. Chercher
  seulement dans les fichiers de production énumérés ci-dessus, jamais dans les tests, qui pourraient satisfaire leur propre règle.
  Cette vérification repère les noms de clés sans lecteur apparent ; elle ne prouve pas à elle seule l'effet fonctionnel de toutes
  les clés ni qu'une occurrence est du code exécuté. Garder cette limite dans le compte rendu.
- Documents : aucun manuel ne cite `require_ai_ui` (vérifié le 12/11/2026 : seulement `legacy/`, à ne pas toucher) ;
  `grep -rn "require_ai_ui" --include=*.md docs` → rien.

## 6. Lot F — preuve réelle sur la plateforme de test (décision 3.2)

**État courant — preuve réelle du lot F réussie le 13/11/2026.**
La reprise autorisée du §6.5 a réouvert seulement PR 8 au même SHA ; pipeline 31 réussi,
dix tests, OSV sans faille. Après préproduction courante prête, la panne GitOps a produit
les relevés `retry.n=1` puis `2`, sans réparation, escalade ni arrêt du projet. Production
restée prête au digest initial ; commentaire, dette de sécurité et `--verify` ont signalé
le décalage. Après restauration des protections : reprise automatique, `promoted`,
`promotion=done`, retry retiré, digest exact du candidat prêt en production. Les signaux
actifs de dette et de `--verify` ont disparu ; le commentaire reste dans l'historique.
`--verify` initial et final : 0, 29 contrôles ; pendant le refus : 0, 28 contrôles ; oMLX joué.
Nettoyage et pilote : 0 ; Pause et protections restaurées, trois branches de recette
absentes, aucune PR ouverte ni préproduction restante. Preuves et contre-vérification :
`.local/state/mca242-pr8.PKm2xY/` ; identités et chronologie détaillées au fil et dans
`design.md` §14. F0b et amorçage acquis conservés, aucune PR supplémentaire ni nouveau
commit applicatif. Code `5f9160c` inchangé ; contrôle complet antérieur conservé.
La case de preuve réelle est cochée. **Clôture validée après l'accord « 9.1 » : fusion
`7ac0e01` poussée, documentation revue et branche intégrée retirée.** MCA est sur `main` ;
fichier tiers intact. Aucun changement de plateforme lors de cette clôture.
Le prompt « Reprendre après la transmission du 13/11 » et le §6.5 sont désormais historiques :
PR 8 est fusionnée et promue, ne pas rejouer cette recette.

**Historique : pause demandée par l'utilisateur le 12/11/2026 à 23 h : travail enregistré, aucune reprise à lancer.**
F0b a réussi : PR 5 remise à jour par Renovate, Express 5.3.0 avec Lodash 4.18.1,
pipeline 15, dix tests réussis, OSV complet sans faille, fusion et promotion automatiques.
L'amorçage PR 6 a également réussi (pipeline 17, dix tests, OSV sans faille, production prête).
Les trois `--verify` (initial, F0b, amorçage) rendent 0. Le contrôle complet du SHA `5f9160c`
rend 0 : 1502 tests (une signature sautée sur l'hôte), 316 autres tests ; signature rejouée
avec succès dans le conteneur existant. Aucun code MCA modifié, aucune fusion de MCA.

**La preuve de panne reste ouverte.** La PR 7 a atteint la préproduction prête. Le PATCH
`enable_push=false` a aussi fait passer `enable_push_whitelist` à false dans Forgejo ;
l'assertion locale exigeait à tort que ce dernier champ reste true. Le pilote s'est arrêté
et a immédiatement restauré les quatre champs. Aucun retry 1 puis 2 ni reprise de promotion
n'a été prouvé. Ce résultat ne démontre pas un défaut du contrôleur. PR 7 fermée sans fusion,
préproduction retirée automatiquement ; branches `mca242-bootstrap`, `mca242-preuve` et
`mca242-preuve-2` absentes (GET 404), aucune PR ouverte, aucun pilote encore actif.
Pause confirmée, protection identique à l'initiale, huit applications Synced/Healthy.
Production prête : `sha256:22395b06492b72e2ba45c5512d9bf598693d56d60841c5be94b4606d67cf8f62`.

Reprise : relire le fil et `design.md` §12, vérifier les identités actuelles et adapter la
recette locale avant son prochain lancement autorisé. Ne pas rejouer les anciennes
identités de F0b ni les scripts actuels tels quels. Preuves durables de cette session :
`.local/state/mca242-final.K38n74/`. L'issue reste ouverte ; aucune clôture anticipée.

**Historique : reprise autorisée arrêtée avant F0b le 12/11/2026 à 22:33.** Le lancement
« reprise automatique après Lodash » de `123de39` a reçu l'accord explicite de l'utilisateur.
Banc, identités initiales, code servi et contrat conformes ; `--verify` initial code 0,
29 contrôles réussis, préflight oMLX compris. Le contrôle automatique d'approbation refuse
cependant la lecture des tâches par l'API interne (emploi du jeton du pod), puis sa variante
sans jeton (lecture du fichier d'état, absence de secret non démontrée). Ces deux commandes
n'ont pas été exécutées. Aucun passage en Production : Renovate n'a pas été relancé, aucune
nouvelle tête ni nouveau pipeline n'ont été jugés. L'escalade historique du pipeline 11
n'a pas causé cet arrêt. F0b et F restent non validés ; aucun amorçage ni blocage GitOps.
Pause, quatre champs de protection et digest Lodash conservés et relus ; MCA revenu sur
`main`. Nouveau blocage d'accès détaillé dans `design.md` §11 et le fil ; aucun refus contourné.
Preuves durables : `.local/state/mca242-proof.BXdYee/`. Le §6.4 décrit toujours le parcours
autorisé, mais sa reprise attend la résolution de ce refus d'accès ; ne pas prétendre que
l'attente Renovate de 30 min a été lancée ou épuisée.

**Préparation historique de la reprise autorisée : §6.4, remise à jour automatique de la PR 5 puis preuve F.**
La supervision demandée après `9b50257` a identifié une branche en retard, sans intervention
humaine ni `stop-updating` ; le passage Renovate s'était terminé avant la fusion de Lodash.
Le nouveau lancement remplace F0 du §6.3, déjà exécuté. Il ne modifie pas les dépendances
à la main et conserve tous les critères de preuve du §6.2. Diagnostic : `design.md` §10.
Prompt à transmettre : `supervision.md`, « Lot F — reprise automatique après Lodash ».
La préparation n'a lancé ni la PR majeure ni la recette ; leur réussite reste à prouver.

**Dernière exécution : sécurité corrigée, nouvelle escalade bloquante le 12/11/2026 à 22 h.**
Le prompt préparé en `5ff061c` a reçu l'accord explicite de l'utilisateur et a été exécuté
seul. PR Express 2 corrigée par `806ce97`, puis PR Lodash 3 actualisée automatiquement à
`a74f72d` : pipelines 7 et 10 réussis, fusions et promotions automatiques `done`, aucun essai
de réparation, production prête au digest complet consigné au fil. Le rapport OSV du
candidat Lodash promu ne contient aucune faille. F0 reste toutefois **non validé** : la
nouvelle PR Renovate 5 (Express 5.3.0, branche conservant Lodash 4.17.15) a été escaladée
par la porte de sécurité, sans faille retirée. Arrêt prévu au §6.3 point 7, Pause rétablie,
protection inchangée. Aucun amorçage ni essai de panne MCA-242 ; aucune fusion de MCA.
Les détails et le nouveau choix de périmètre sont dans le fil et `design.md` §9.
Le déroulé ci-dessous garde les consignes exécutées ; **ne pas le relancer tel quel** avec
cette PR escaladée. La question 6 est tranchée par l'accord de cette exécution, pas reposée.

**Plan de reprise préparé le 12/11/2026, après la demande « ok reprends le travail ».** Ce déroulé
prépare la voie recommandée 5.3 (`design.md` §6) : une PR normale pour amorcer la production,
puis une PR avec panne de promotion, sans exiger oMLX quand lui seul manque (R13). Il remplace
la recette arrêtée du prompt `dcf6873`, conservée dans git. Sa préparation n'autorise pas son
exécution : le nouveau prompt de `supervision.md` doit recevoir l'accord propre à ce lot.

Dossier : `/Users/fire/code/projects/arm/mca`. Plateforme : `mca-cluster`
(`kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`). Relevés dans un dossier neuf
`.local/state/mca242-proof.XXXXXX` créé avec `mktemp -d`, jamais seulement dans `/tmp` (MCA-361). Dans la suite, son chemin absolu
est `$MCA242_PROOF` ; le noter pour le réutiliser dans chaque nouveau shell.

**Exécution du 12/11/2026, 21 h : arrêt au point 5 avant la PR d'amorçage.** L'utilisateur a
autorisé ce prompt par « Utilise le prompt et termine ce ticket ». Identité et santé initiale
conformes à la porte 0/3 ; le passage en Production a fait apparaître deux PR de sécurité Renovate,
ce qui impose l'arrêt prévu. Pause rétablie, aucune branche de preuve créée, aucune protection
modifiée. Les détails et le nouveau choix de périmètre sont au fil et dans `design.md` §7.
La recette ci-dessous reste une référence ; elle ne doit pas être rejouée avec ces PR ouvertes
sans une préparation approuvée qui règle ce prérequis.

**Préparation suivante, à transmettre par l'utilisateur : F avec préparation de sécurité (§6.3).**
La demande « Termine ce ticket ou donne le prompt que je transmetterai à un executeur » conduit
à fournir un nouveau prompt. Il ajoute un correctif ciblé sur la PR Express avant la preuve ;
il ne constitue pas un accord déjà reçu pour modifier cette PR. Le §6.3 précise les seules
adaptations des prérequis et du déroulé ci-dessous. Aucun changement du contrôleur n'est prévu.

### 6.1 Prérequis
- Lots A à E vérifiés ; contrôle complet de validation vert (superviseur, résultat et limite du test de signature au fil).
  Référence déjà déployée : `5f9160ce8b22179d189e464078f21a5fe4c80e42`. Si la tête de code ou les empreintes servies ont changé,
  arrêter et faire revoir la nouvelle situation. La reprise ne reconstruit ni ne redéploie le contrôleur, ne réinstalle pas l'infra
  et ne modifie pas le cache. Ne pas relancer le contrôle complet pour la seule lecture du suivi.
- Aucun lot d'MCA-350 en cours ; dans `mca` : `git status --short` vide, branche `main`.
- Au moins 100 Go libres (`df -h /`).
- Lire ce plan et le prompt depuis `banc-local/main`, puis en conserver une copie dans le dossier de preuve avant de changer de
  branche : les documents d'issue de la branche de code sont anciens. Le fil s'écrit seulement sur `main`.
- Consulter en lecture seule `bin/acceptance_mca.sh gitops status --json` après la santé initiale : si une plateforme de test gérée
  existe ou si une autre intervention est en cours, arrêter avant toute mutation. Le lot F ne retire ni ne recrée
  une autre plateforme. Ne charger aucun environnement d'un autre banc ; aucun `MCA_ETAT_FICHIER` redirigé pour la recette réelle.
- Pas de PR ouverte de `demo-app` avant le passage en Production ; aucune branche existante parmi `mca242-bootstrap`,
  `mca242-preuve`, `mca242-preuve-2` (GET de chacune : HTTP 404 attendu). Ne pas réutiliser une branche d'une autre session.
- La recette ne démarre ni ne configure oMLX. Avant un `start` ou un `--verify`, relever sans clé les codes HTTP de
  `curl --noproxy '*' --max-time 15 -s -o /dev/null -w '%{http_code}\n' http://192.168.64.1:8000/v1/models`
  et du même appel sur `http://127.0.0.1:8000/v1/models` (adresses du `config/mca.env` attendu).
  Si la seconde répond 200/401 et la première ni 200 ni 401, arrêter avant la commande : sa fonction
  `omlx_relancer_si_besoin` pourrait relancer le service partagé du Mac. Si oMLX est arrêté des deux côtés, poursuivre normalement.
  Ces sondes ne remplacent pas le préflight depuis le worker ; un défaut réseau détecté par celui-ci reste bloquant.

**Porte de santé de cette reprise, avant la première PR et après chaque promotion** : lancer
`env -u SKIP_LLM_PREFLIGHT bin/mca-init-day0-kiac_mca.sh --verify`, conserver journal complet et code réel.
Accepter 0, ou 3 seulement avec « LES TESTS PASSENT SAUF oMLX », zéro autre échec et aucun autre contrôle non joué.
Le cas 3 doit rester annoncé comme tel, avec l'IA non testée. Tout autre code ou verdict bloque ; aucune variable ne saute
un contrôle. La comparaison du digest, les répliques prêtes et l'état de promotion restent obligatoires même avec un code 0.

### 6.2 Déroulé
1. `MCA242_PROOF=$(mktemp -d "$PWD/.local/state/mca242-proof.XXXXXX")` ; skill `cluster-health` (lecture seule) ;
   `scutil --get LocalHostName` et `bin/platform_mca.sh status --json` → conserver la machine, l'identité du banc et l'état de départ
   (attendu : EN PAUSE). Si le cluster est arrêté : `bin/platform_mca.sh start` (le mot de passe du Mac, s'il est demandé, revient à
   l'utilisateur : commande exacte, puis reprise). Un état EN TEST ou inconnu arrête la recette avant toute modification.
   Refaire la santé après le démarrage si nécessaire. Enregistrer les sorties et codes de retour dans `$MCA242_PROOF`.
   Conserver aussi les documents de suivi de `main`, son SHA et les résultats des prérequis du §6.1 avant toute bascule.
2. `git fetch banc-local && git switch mca-242-robustesse-controleur && git pull --ff-only` ; `git log -1 --format=%h` = la tête notée.
   Vérifier aussi `git rev-parse HEAD` égal au SHA complet du §6.1 ; le suivi conservé depuis `main` reste la consigne.
3. Prouver la version effectivement servie : noter le SHA git complet, l'image du Deployment et comparer
   `shasum -a 256 code/mca_controller.py code/mca_core.py` aux deux SHA-256 calculés dans le conteneur sur
   `/app/mca_controller.py` et `/app/mca_core.py`. Les deux doivent être identiques ; la seule présence d'une fonction ne
   prouve pas les cinq derniers commits. Image attendue : `docker.io/local/mca-controller:src-7742c732f6b72f1b`.
   Lire la seule ConfigMap `mca-projects`, clé `projects.yaml`, et comparer son SHA-256 à `config/projects.yaml` : même contrat,
   aucun bloc `ui` actif. Toute différence arrête la reprise avant les PR ; aucune correction ou réinstallation improvisée.
4. Jouer la porte de santé du §6.1, journal `verify-initial.log`, code `verify-initial.exit`. Relever le Deployment
   `demo-app` dans `demo-app-prod`, référence complète et nombres de répliques : l'état `:unpromoted` à zéro réplique est admis
   à ce seul point. Si une production existe déjà, en garder le relevé ; la première PR du point 6 reste nécessaire pour prouver
   le passage normal avec ce contrôleur.
5. `bin/platform_mca.sh production`. Attendre 3 min par intervalles de 15 s. `source code/mca/acceptance/outils_agent.sh`, puis
   **redéfinir aussitôt** `k() { kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache --request-timeout=15s "$@"; }`
   (le fichier sourcé définit une version sans cache explicite). Rediriger aussi `log` vers `$MCA242_PROOF/journal.log`, puis
   `curl --max-time 20 -fsS -u "$A" "$API/repos/ci-admin/demo-app/pulls?state=open" | python3 -c 'import json,sys;print(len(json.load(sys.stdin)))'` →
   `0`. Sinon (une PR de Renovate est arrivée) : arrêt et nettoyage, sans toucher cette PR. La commande `production` lance un
   passage de Renovate immédiatement ; le délai de 3 min ne garantit pas sa fin. Revérifier les PR ouvertes avant chaque création,
   avant chaque blocage et pendant les attentes : toute PR étrangère à cette preuve arrête l'essai. Ne pas suspendre Renovate
   séparément, modifier son calendrier, fermer sa PR ni contourner la priorité des correctifs de sécurité.
   Définir ici `task_snapshot` avec le bloc du point 9 : elle sert dès la première PR. Les recettes temporaires de pilotage de cet
   essai, si nécessaires, se rangent seulement dans `$MCA242_PROOF` ; aucun script du dépôt n'est modifié.
6. **Passage normal et amorçage** :
   `MCA242_BOOTSTRAP_PR=$(pr_create demo-app mca242-bootstrap "MCA-242 : amorçage de la preuve réelle" "printf '\n// MCA-242 : bootstrap for promotion proof\n' >> app.js")`.
   Exiger un numéro de PR numérique et le noter aussitôt ; GET de sa branche et de sa PR pour conserver leur identité et leur SHA.
   Suivre la fonction `task_snapshot` du point 9 toutes les 5 s (30 min au plus avant fusion, puis 20 min au plus pour la production),
   sans blocage d'écriture : exiger PR fusionnée normalement, `state=promoted`, `promotion=done`, `retry_present=false`,
   `attempts=0`, aucun arrêt du projet, aucune étiquette `mca-escalated`. Une réparation, une escalade, un échec de pipeline ou un
   délai dépassé arrête la preuve ; ne corriger aucun code, test, contrat ou réglage. Aucun merge manuel.
   `wait_prod demo-app <digest complet de cette tâche> 1200` doit réussir, puis le Deployment doit porter exactement ce digest,
   au moins une réplique prête et toutes les répliques demandées prêtes. Jouer la porte de santé du §6.1 dans `verify-bootstrap.log`
   et `verify-bootstrap.exit`. Cette PR prouve le passage normal décidé en 3.2 et fournit une vraie production de départ.
7. Relevés de départ : `k -n demo-app-prod get deploy demo-app -o jsonpath='{.spec.template.spec.containers[0].image}'`
   vers `$MCA242_PROOF/prod-before.txt` (référence complète avec `sha256:`, pas le préfixe de 12 caractères de `prod_image`) ;
   GET de `"$API/repos/ci-admin/apps-gitops/branch_protections/main"` vers `$MCA242_PROOF/protection-before.json`, code HTTP 200.
   Exiger `enable_push=true`, `enable_push_whitelist=true`, `push_whitelist_usernames=["mca-controller"]` et
   `apply_to_admins=true` ; sinon arrêt avant la panne. Avant toute modification, préparer le JSON de retour avec ces quatre champs
   (tous obligatoires), sans valeur inventée, et armer le rétablissement sur sortie/erreur/interruption dans **le même processus Bash**
   que le blocage et les attentes des points 8 à 12. La fonction de restauration est idempotente ; elle ne fait aucun PATCH si aucun
   blocage n'a été tenté. Marquer le rétablissement nécessaire **avant** l'appel de blocage (une coupure peut masquer un PATCH réussi).
   Les erreurs de commande provoquent la sortie contrôlée, et les interruptions INT/TERM passent par le même rétablissement.
   Une restauration annoncée mais non relue ne vaut pas preuve ; tout échec de restauration reste bloquant et signalé.
   ```bash
   python3 -c 'import json,sys;p=json.load(open(sys.argv[1]));print(json.dumps({k:p[k] for k in ("enable_push","enable_push_whitelist","push_whitelist_usernames","apply_to_admins")}))' "$MCA242_PROOF/protection-before.json" > "$MCA242_PROOF/protection-return.json"
   ```
8. PR de test :
   `N=$(pr_create demo-app mca242-preuve "MCA-242 : PR de test de la preuve réelle" "printf '\n// MCA-242 : PR de test de la preuve réelle\n' >> app.js")` ; noter `N`.
9. Fonction de relevé :
   ```bash
   task_snapshot() { k -n mca-system exec deploy/mca-controller -c controller -- python3 -c "import urllib.request,json,os,sys,time;r=urllib.request.Request('http://127.0.0.1:8000/api/state',headers={'Authorization':'Bearer '+os.environ['MCA_API_TOKEN']});s=json.load(urllib.request.urlopen(r,timeout=10));t=s['tasks'].get('ci-admin/demo-app#'+sys.argv[1],{});retry=t.get('promotion_retry') or {};print(json.dumps({'time':int(time.time()),'state':t.get('state'),'sha':t.get('head_sha'),'pipeline':t.get('pipeline'),'attempts':t.get('attempts',0),'halted':bool(s.get('halted',{}).get('demo-app')),'preview':((t.get('results') or {}).get('preview') or {}).get('verdict'),'promotion':(t.get('promotion') or {}).get('state'),'retry_present':bool(t.get('promotion_retry')),'retry':{k:retry.get(k) for k in ('n','since','at','stage')},'digest':t.get('digest'),'events':[h.get('event') for h in t.get('history',[])][-6:]}))" "$1"; }
   ```
   Toutes les 5 s (au plus 30 min), `task_snapshot "$N"` jusqu'à : état `validating` et préproduction `ready`. Alors, aussitôt :
   `curl --max-time 20 -sS -o /dev/null -w '%{http_code}\n' -u "$A" -X PATCH -H 'Content-Type: application/json' -d '{"enable_push":false}' "$API/repos/ci-admin/apps-gitops/branch_protections/main"` → `200`.
   Relire aussitôt : `enable_push=false`, les trois autres champs inchangés. Ne pas bloquer avant que la préproduction soit prête :
   sa création écrit aussi dans `apps-gitops`. La fusion de la PR reste effectuée exclusivement par le contrôleur.
   Si la PR est déjà `promoted` avant le blocage (fenêtre manquée) : une seconde PR de test (`mca242-preuve-2`), une seule fois ; sinon
   arrêt et question. Avant cette seconde création, vérifier la protection rétablie et relever de nouveau la référence complète de
   production dans `prod-before-attempt2.txt`, en gardant le premier relevé : cette nouvelle référence devient celle à comparer au
   point 10, car la première PR a pu changer la production. Ne jamais comparer le second essai à la production précédant le premier.
   Au total : une PR d'amorçage et une PR de panne ; troisième PR seulement pour cette fenêtre manquée. Toute autre PR supplémentaire
   ou tout autre motif de rejeu est hors du lot. Un compteur de réparation non nul, une escalade ou un arrêt du projet bloque la preuve.
10. Constat du défaut corrigé (au plus 15 min) : `task_snapshot "$N"` → `merged`, `retry.n` ≥ 2 (deux essais vus) ;
    `pr_comments demo-app $N` → « mise en production en attente », aucune étiquette `mca-escalated` (`pr_state demo-app $N`) ;
    conserver des relevés horodatés avec `retry.n=1` puis `retry.n` ≥ 2 ; `attempts=0` et `halted=false` à chaque relevé.
    Référence complète de production = `prod-before.txt` (ou la référence du second essai), répliques toujours prêtes ;
    `env -u SKIP_LLM_PREFLIGHT bin/mca-init-day0-kiac_mca.sh --verify` → la ligne « pas encore en production » et
    « nouvel essai automatique », avec le numéro de cette PR (conserver son code de sortie réel et tout écart au §6.1) ;
    issue « MCA — dette de sécurité » de `demo-app` → bloc « Correctif fusionné mais pas encore en production », même PR.
    Le signal pendant la panne n'est pas un verdict final de santé. À tout autre échec ou absence de preuve au terme du délai,
    rétablir la protection puis arrêter sans déclarer le lot réussi.
11. Rétablissement :
    ```bash
    curl --max-time 20 -sS -o /dev/null -w '%{http_code}\n' -u "$A" -X PATCH -H 'Content-Type: application/json' --data-binary @"$MCA242_PROOF/protection-return.json" "$API/repos/ci-admin/apps-gitops/branch_protections/main"
    ```
    → `200` ; relire la protection : chaque champ de `protection-return.json` a la même valeur qu'avant. Conserver le GET après
    restauration et la comparaison dans le dossier de preuve ; ne désarmer le rétablissement qu'après cette vérification.
12. Mise en production (au plus 20 min) : `task_snapshot "$N"` → `promoted`, `promotion=done`, reprise retirée ;
    `wait_prod demo-app <digest complet du relevé> 1200` → réussite. Référence complète du Deployment au digest attendu, répliques
    prêtes (toutes les répliques demandées, au moins une) ; porte du §6.1 dans `verify-final.log` et `verify-final.exit`, plus de ligne
    de décalage pour cette PR ; bloc de dette correspondant disparu. `attempts=0`, `halted=false`, aucune escalade. Une tâche
    seulement `covered` ne prouve pas cette mise en production. Ne pas appeler `--resume-project`, forcer une promotion, réécrire
    l'état du contrôleur ou relancer un pipeline pour obtenir ce résultat : la reprise doit être automatique.
13. **Nettoyage, à la réussite comme à tout arrêt** : rétablir d'abord la protection selon le point 11 si un blocage a été tenté.
    Fermer seulement une PR de cette session encore ouverte par PATCH `{"state":"closed"}` sur
    `"$API/repos/ci-admin/demo-app/pulls/$N"` (HTTP 200), en utilisant son numéro enregistré ; ne jamais fermer une PR étrangère.
    Attendre la réconciliation de la fermeture et relever toute préproduction restante (5 min au plus, sans suppression forcée).
    Pour chaque branche parmi `mca242-bootstrap`, `mca242-preuve`, `mca242-preuve-2` effectivement créée par cette session, après
    fusion ou fermeture de sa PR :
    `curl --max-time 20 -sS -o /dev/null -w '%{http_code}\n' -u "$A" -X DELETE "$API/repos/ci-admin/demo-app/branches/mca242-preuve"`
    → `204` (remplacer le dernier composant par le seul nom enregistré), puis GET → `404`. Si elle était déjà absente, garder le
    GET 404 comme preuve, sans inventer une suppression. Les commits fusionnés et la production de démonstration restent ;
    aucun retour de `demo-app` à `:unpromoted`, aucun retour du contrôleur à l'ancien code.
    Rétablir l'état opérationnel initial : `bin/platform_mca.sh pause` si Pause, `production` si Production ; si la plateforme
    avait dû être rallumée, `CONFIRM_PLATEFORME=1 bin/platform_mca.sh stop`. Aucun arrêt forcé. Relire `status --json` et noter
    toute différence ; un état initial EN TEST ou inconnu avait arrêté la recette au point 1. Ne pas réécrire les horodatages pour
    masquer le passage par Production. Une erreur de nettoyage est un blocage à signaler, jamais un nettoyage supposé réussi.
14. `git switch main && git pull --ff-only` dans `mca`.
15. Fil : machine, cluster, SHA exact, étapes et codes de retour, PR et digest complets ; modification temporaire (protection) posée
    puis annulée, avec les deux relevés ; chemin durable des journaux ; état de chaque PR et branche créée ; codes 0 ou 3 distingués,
    préflight IA explicitement non joué si indisponible. Le contrôleur d'MCA-242 et le cache restent ceux du premier passage (§0.5,
    §7), même après le retour du dossier sur `main`. Pas de nouvelle issue, de fusion du dépôt `mca` ni de clôture dans le lot F.

### 6.3 Préparation de sécurité avant la preuve (F0, dans la même session F)

**Résultat de l'exécution autorisée : arrêt sur une nouvelle escalade, pas sur les correctifs
Express 4 et Lodash.** Les deux correctifs ont été fusionnés et promus par le contrôleur.
Le code 0 du `--verify` initial et celui d'après Express sont conservés ; la porte finale
F0 et les portes d'amorçage/reprise n'ont pas été jouées après le blocage. La PR 5 reste
ouverte et intacte ; son traitement et tout nouveau lancement demandent une préparation
distincte (`design.md` §9). Aucun critère de preuve F n'est acquis par cette seule préparation.

**Objet et limites.** Traiter le blocage constaté en `e99981d`, puis poursuivre la preuve déjà
définie au §6.2. Le nouveau prompt autorise explicitement, à son lancement par l'utilisateur,
un commit supplémentaire sur la seule PR Express 2 du dépôt Forgejo `ci-admin/demo-app`.
La PR Lodash 3 et les éventuelles PR Renovate suivantes restent traitées par la chaîne normale.
Aucune fermeture de PR de sécurité, aucun retrait d'étiquette, aucune exception OSV, aucun
changement de contrat, de Renovate ou de contrôle. Les fichiers embarqués de `code/demo-app/`
restent le jeu initial volontairement vulnérable ; on ne les synchronise pas avec la recette.

**Recherche de la cible.** `design.md` §8 donne les sources et les limites : Express 4.20.0
impose body-parser 1.20.3, qui impose qs 6.13.0. Une simple régénération ne peut pas corriger
cette copie. Express **4.22.3**, sans changement de version majeure, permet body-parser
`~1.20.5` et qs `~6.16.0` ; versions actuellement résolubles : body-parser 1.20.9 et qs 6.16.2.
Lodash reste **4.17.15 dans la PR Express** ; sa PR dédiée propose **4.18.1**. Ne pas ajouter
d'`overrides`, de dépendance directe qs, ni modifier les scripts npm. Le scan de quatre versions
pendant la recherche ne remplace pas celui du verrouillage complet ni les pipelines réels.

**Ordre de la session.** §6.2 points 1 à 4, puis F0 ci-dessous, puis §6.2 points 5 à 15.
Deux adaptations seulement avant F0 :
- `git status --short --untracked-files=all` peut contenir uniquement le fichier tiers déjà
  signalé `skills/system/run-workflow/SKILL.md` ; aucune modification suivie, aucun commit non
  poussé. Ce fichier n'est ni lu, ni déplacé, ni supprimé, ni ignoré, ni commité. Tout autre
  changement inattendu impose l'arrêt. Le suivi sur `main` se valide dans un clone documentaire
  neuf si ce fichier provoque encore les deux écarts connus du contrôle des règles.
- La liste initiale des PR ouvertes doit contenir exactement les PR 2 et 3 suivantes : auteur
  `renovate-bot`, étiquette `security`, base `main`, même dépôt pour tête et base ; branches
  `renovate/npm-express-vulnerability` et `renovate/npm-lodash-vulnerability`, respectivement
  aux SHA `ba1c85402b8d4c81edbde64deb6d7fe5a95ae1e2` et
  `9dfac1f8bb5d85e731bbbe191f6126a3b1a5e117`. Base observée :
  `668b9ce8c2da9deb792dc770497473af7e12fb1d`. Vérifier ces identités par GET ; si elles ont changé,
  arrêter avant mutation avec le nouvel état. Les trois branches de preuve restent absentes.

**F0 — un correctif borné, puis l'attente de la chaîne.**
1. Conserver les GET des deux PR, leur liste de fichiers et leurs manifestes/verrouillages,
   la protection GitOps et l'état de départ. Rester en Pause pendant la préparation locale.
   Préparer dès maintenant le retour à l'état initial sur erreur et interruption, dans le
   même processus Bash que la suite. Le blocage GitOps reste désarmé jusqu'au §6.2 point 7.
2. Cloner `http://forgejo.local/ci-admin/demo-app.git` dans un dossier neuf de `$MCA242_PROOF`,
   avec les identifiants de laboratoire du kit, sans les écrire dans l'URL ni dans la configuration
   git. Travailler sur `renovate/npm-express-vulnerability`, jamais sur `main`. Employer Bash,
   le chemin absolu pour sourcer le kit et les redéfinitions de `k` et de `log` du §6.2 point 5.
   Ne pas figer la résolution de Forgejo sur l'adresse du nœud de contrôle : seule l'adresse
   réellement servie par l'ingress, vérifiée HTTP 200, peut servir à `--resolve` si nécessaire.
3. Vérifier `node --version` et `npm --version` ; utiliser les outils déjà présents (Node ≥ 20).
   Aucun paquet global ni outil à installer. Le prompt autorise les dépendances **locales de
   ce seul clone** et son cache npm sous `$MCA242_PROOF`, pas une installation globale.
   Depuis ce clone, avec `npm_config_cache` pointant vers ce dossier, lancer :
   ```bash
   npm install --package-lock-only --save-exact --ignore-scripts --no-audit --no-fund express@4.22.3
   npm ci --ignore-scripts --no-audit --no-fund
   npm test
   ```
   Chaque commande doit réussir ; conserver ses sorties et son code. Relever tous les `qs`
   du verrouillage, y compris les chemins imbriqués ; aucune version affectée par
   `GHSA-q8mj-m7cp-5q26`. Relever aussi Express et body-parser. Ne pas éditer le verrouillage
   à la main. Un échec de test ne donne pas l'autorisation de modifier le code ou les tests.
4. Contrôler le diff : **seulement `package.json` et `package-lock.json`** ; seul Express change
   dans les dépendances directes, à 4.22.3 ; aucun script npm modifié, aucune rétrogradation,
   aucun contrôle affaibli. Relire le SHA distant juste avant le push : il doit toujours être
   celui du départ. Un commit `MCA-242 : préparer la preuve avec Express 4.22.3`, attribué au
   vrai auteur, puis push normal sur **la même branche**, sans force ni réécriture. En cas de
   rejet concurrent, conserver le travail et arrêter ; ne pas écraser la branche. Ne pas ouvrir
   de PR supplémentaire. Le push et la suite automatique sont les seuls moyens de reprise.
5. Passer en Production et laisser la PR 2 refaire toute sa CI, être fusionnée puis promue
   automatiquement. L'ancienne étiquette d'escalade peut rester pendant la revalidation
   (MCA-332) : ce n'est pas un nouvel échec. Arrêter sur un échec ou une nouvelle escalade du
   **nouveau SHA**, une réparation nécessaire, un projet arrêté ou une promotion non aboutie.
   Ne pas retirer l'étiquette à la main, relancer un pipeline ni appeler `--resume-project`.
   Exiger contrôle d'intégrité accepté, tests réussis, porte OSV sans vulnérabilité ajoutée,
   aucun autre contrôle en échec, `attempts=0`, `halted=false`, `promoted`, `promotion=done`
   et digest réel prêt. La porte progressive existante peut encore compter les failles de
   Lodash comme restantes à cette étape ; ce n'est pas une exception nouvelle.
6. Laisser ensuite passer la PR Lodash 3 : remise à jour normale par le contrôleur/Renovate,
   CI complète, fusion puis promotion automatiques. Une PR de remplacement automatique de la
   même branche est suivie en conservant sa filiation ; aucune fermeture ou recréation manuelle.
   Vérifier **sur la nouvelle tête basée sur le main corrigé**, pas sur la CI d'avant Express :
   Express 4.22.3 conservé, Lodash 4.18.1, aucune régression de qs. Exiger les mêmes preuves que
   pour Express, puis **aucune vulnérabilité restante dans le rapport OSV complet** du candidat
   finalement promu. Un rapport absent, périmé ou incomplet ne passe pas cette porte.
7. Pendant F0, toute autre PR Renovate est attendue dans l'ordre normal, sans la modifier ;
   la seule apparition d'une PR de robot n'impose plus l'arrêt. Une nouvelle PR humaine ou
   une nouvelle escalade bloque. Relever les états toutes les 15 s, compte rendu au moins
   chaque minute : au plus 30 min de CI/revalidation puis 20 min de promotion pour chaque
   correctif, et 30 min supplémentaires pour vider une file Renovate résiduelle. Les délais
   ne repartent pas à zéro à chaque poll. Si la file ne se vide pas, conserver le constat,
   revenir à l'état initial et arrêter, sans arrêter Renovate séparément.
8. Porte de sortie F0 : aucune PR ouverte de `demo-app`, les deux correctifs présents sur
   `main`, dernier candidat promu entièrement contrôlé et son digest prêt, OSV complet sans
   faille restante, protection GitOps inchangée, santé §6.1 à 0 ou au 3 strictement admis.
   Consigner le commit de `main` et le digest de production ; **ce n'est pas la preuve de panne**.

**Poursuite dans la même session.** Continuer au §6.2 point 5 sans nouvelle demande pour ce qui
est déjà dans le prompt transmis. Si la plateforme est déjà en Production, ne pas rappeler
inutilement `production` (cela lancerait un nouveau passage Renovate) ; attendre et observer la
file. Avant toute PR MCA-242, une nouvelle PR Renovate peut finir normalement dans les limites
ci-dessus. Une fois une PR MCA-242 créée, toute PR étrangère pendant sa preuve entraîne le
rétablissement de la protection, le nettoyage et l'arrêt prévus : ne jamais bloquer son GitOps
pour poursuivre notre preuve. L'amorçage `mca242-bootstrap` reste obligatoire, même si F0 a mis
la démo en production. Conserver le scénario et ses critères des points 6 à 15 à l'identique.

**Nettoyage et suivi.** Aucun retour aux dépendances vulnérables : les commits fusionnés de
la démo restent. Si F0 s'arrête, laisser les PR de sécurité ouvertes, leur commit correctif
poussé et ne pas toucher à leurs branches. La suppression normale d'une branche Renovate par
le contrôleur après fusion se constate sans intervention manuelle. Seules les branches/PR MCA-242 créées par cette session
relèvent du nettoyage du point 13. Retour à la Pause initiale, protections relues, dépôt MCA
sur `main`, preuves durables. Le fil indique séparément F0 et la preuve F ; aucune case cochée
sur la seule réussite de F0. Ni fusion du dépôt MCA ni clôture dans ce prompt.

### 6.4 Reprise automatique après Lodash (remplace F0 du §6.3)

**Objet.** Laisser le prochain passage normal de Renovate reconstruire la PR 5 sur le `main`
qui contient déjà Lodash 4.18.1 ; laisser le contrôleur revalider cette nouvelle tête, puis
reprendre l'amorçage et la panne du §6.2. Le lancement proposé autorise explicitement ce
parcours de la montée vers Express 5.3.0 dans la seule démonstration, y compris sa fusion
et sa promotion par le contrôleur après validation complète. Ce n'est pas une fusion du
dépôt MCA. Aucun correctif supplémentaire du contrôleur n'est justifié par ce diagnostic.

**Prérequis remplacés, tous les autres conservés.**

- Le SHA de code reste `5f9160ce8b22179d189e464078f21a5fe4c80e42`, image et empreintes du
  §6.2 point 3. Conserver les consignes de `main` avant la bascule ; aucune reconstruction,
  installation, modification d'oMLX, du contrat ou du cache. Le contrôle complet et le test
  de signature complémentaire de 18:16 restent les preuves locales de cette tête inchangée.
- Reprendre la tolérance du §6.3 pour le seul fichier tiers non suivi et la validation
  documentaire dans un clone neuf. Santé, absence d'intervention MCA-350, peer absent,
  aucun blocker, sondes oMLX et porte `--verify` 0/3 du §6.1 restent obligatoires.
- À l'entrée attendue : Pause ; PR 2 et 3 fusionnées ; `main` de `ci-admin/demo-app` à
  `a74f72dc19483701b19c1496d8642acf087091e0`, Express 4.22.3 et Lodash 4.18.1 ; production
  prête au digest `sha256:e01d340c358f722057c4cf245a91fce4f678abf8e6a0c32a8d3effc5d8d5f9cb`.
  Une seule PR ouverte : 5, auteur `renovate-bot`, branche `renovate/express-5.x`, tête
  `09b94dad5b3b8c62adb553d1c1f1ad1b060b4d20`, base de comparaison `806ce97a3d98995661e22f6b779aa2a4396dadf1`,
  Express 5.3.0 et Lodash 4.17.15. Étiquettes `renovate` et `mca-escalated`, sans
  `stop-updating`, un seul commit de Renovate, aucune réparation. Les trois branches
  `mca242-bootstrap`, `mca242-preuve`, `mca242-preuve-2` restent absentes.
- Relire les réglages non secrets : `rebaseWhen=behind-base-branch`,
  `stopUpdatingLabel=stop-updating`, `automerge=false`, `platformAutomerge=false`,
  dépôt `ci-admin/demo-app` inclus ; CronJob `renovate` suspendu, calendrier `*/15 * * * *`.
  Tout écart inexpliqué aux identités, à la production ou au périmètre arrête avant mutation.

**F0b, dans une seule session avec F.**

1. Jouer §6.2 points 1 à 4 avec les prérequis ci-dessus. Enregistrer les lectures de PR,
   branches, manifestes, tâches, protection et production dans un dossier de preuve neuf.
   Les relevés du prédécesseur documentent l'histoire ; ne pas exécuter son `driver.sh`,
   qui attend les anciennes PR 2 et 3 et s'arrête sur la PR 5.
2. Armer le retour à l'état opérationnel initial sur EXIT, erreur, INT et TERM avant
   `bin/platform_mca.sh production`. Cette commande réveille Renovate et lance un passage
   immédiatement, sauf si un passage est déjà actif. Aucun Job ajouté à la main, aucune
   modification de calendrier, aucun clic rebase/retry, aucun POST de mise à jour de PR,
   aucun retrait d'étiquette, aucun commit manuel dans la démo.
3. Attendre la remise à jour de **la même PR 5** par Renovate : relevés toutes les 15 s,
   nouvelle tête au plus 30 min après le passage en Production, sans remise à zéro du délai.
   Pendant cette attente, le SHA `09b94dad…`, son pipeline 11 en échec, son état `escalated`
   et son ancien commentaire sont le blocage connu, pas un nouveau motif d'arrêt. Ne pas
   rejouer ce pipeline. Une nouvelle erreur de Renovate, une PR humaine imprévue ou un
   nouveau blocage distinct arrête. Si aucune nouvelle tête n'arrive en 30 min, conserver
   les métadonnées des passages et leurs erreurs pertinentes sans secret, rétablir la Pause
   et constater l'échec de cette hypothèse ; aucune réparation improvisée.
4. À la nouvelle tête, vérifier sa filiation : même PR, même auteur et même branche ;
   `merge_base` égal au `main` corrigé, Express 5.3.0 et Lodash 4.18.1, diff contre `main`
   limité à `package.json` et `package-lock.json`, aucune modification de scripts npm,
   d'application ou de tests. Lire les manifestes par **SHA**, pas par nom mouvant de branche.
   Le nouveau pipeline doit porter ce nouveau SHA et la base corrigée. `candidate_policy`
   doit le reconnaître (`escalation-revalidated`), sans retrait manuel de l'ancienne étiquette.
   L'état affiché peut encore être `escalated` pendant la revalidation (MCA-332).
5. Juger les résultats **du nouveau SHA et de son pipeline**, jamais l'étiquette seule ni
   l'historique du pipeline 11. Exiger intégrité acceptée, dix tests de la démo réussis,
   Sonar conforme, rapport OSV complet avec code 0 et aucune faille restante, `attempts=0`,
   `halted=false`, fusion automatique puis `promoted`, `promotion.state=done`, aucune reprise
   conservée, étiquette d'escalade retirée par le contrôleur et digest effectivement prêt.
   Conserver l'archive de preuves du candidat sous le propriétaire `mca-controller` et
   vérifier son empreinte avant d'en lire les rapports. Délais : 30 min de CI depuis le
   nouveau SHA, puis 20 min depuis la fusion pour la promotion, sans repartir à chaque poll.
   Toute nouvelle escalade du candidat remis à jour, tout échec ou besoin de réparation
   arrête. La compatibilité Express 5 n'est pas présumée par le diagnostic.
6. Avant les PR MCA-242, laisser une éventuelle PR Renovate supplémentaire suivre sa chaîne
   normale dans la limite de 30 min pour vider la file, sans la modifier. Nouvelle escalade,
   échec, réparation ou PR humaine étrangère : arrêt et nettoyage. Sortie F0b : aucune PR
   ouverte, dernier candidat réellement promu sans faille, digest complet prêt, protection
   inchangée, porte de santé du §6.1 réussie (0 ou seul 3 autorisé). Aucune réussite de F0b
   ne remplace la preuve de panne.
7. Continuer **sans nouvelle demande** au §6.2 point 6 : amorçage `mca242-bootstrap`, puis
   panne `mca242-preuve`, avec les relevés, deux essais automatiques et restauration prévus.
   Ne pas repasser inutilement en Production. La preuve reste inchangée : bloquer seulement
   après préproduction prête ; conserver le digest de production pendant le refus ; observer
   `retry.n=1` puis au moins 2, commentaire/dette/`--verify` ; restaurer les quatre champs et
   vérifier leur égalité ; attendre la promotion automatique au digest attendu et la fin
   des alertes. `covered` ne suffit pas. Troisième PR seulement pour la fenêtre manquée.
   Une PR étrangère apparue après le début de cette preuve impose restauration et arrêt.
8. Nettoyer selon §6.2 points 13 à 15 : seulement les PR et branches MCA-242 créées dans la
   session ; conserver tous les commits de démo fusionnés, y compris Express 5 si sa chaîne
   a réussi. Pause initiale rétablie et relue, protection vérifiée, aucun changement d'état
   forcé, MCA remis sur `main`. Une restauration en échec reste un blocage explicite.

**Suivi et fin.** Une seule entrée finale dans le fil, sur `main`, avec l'accord effectivement
reçu, les preuves F0b et F distinguées, les SHA, pipelines, rapports, codes `--verify`, digests,
restaurations et limites. Actualiser les états de `design.md`, `plan.md`, `supervision.md` ;
ne pas cocher la preuve de panne si elle n'a pas été jouée. Contrôle documentaire, commit
et push immédiat. Ce lot ne fusionne pas MCA et ne clôt pas l'issue : §7 reste applicable.

### 6.5 Reprise limitée à la PR 8 après transmission du 13/11

Plan autorisé et exécuté le 13/11, preuve obtenue ; voir l'état courant du §6 et le fil.
Les étapes ci-dessous conservent le protocole joué, sans autoriser son rejeu : PR 8 est
maintenant fusionnée et promue. Cette reprise a remplacé les anciennes identités de départ
et les créations de PR du §6.2, en conservant ses exigences de preuve, restauration et santé.

1. Lire le fil et `design.md` §13 sur main. Travailler seul dans le dossier ouvert ; créer
   son propre dossier de preuves durable. Les dossiers de preuves cités sont les pièces de
   transmission autorisées en lecture ; ne pas les réécrire ni utiliser un autre checkout.
   Préflight `cluster-health`, absence de lot MCA-350 concurrent et peer géré absent.
   Le fichier tiers `skills/system/run-workflow/SKILL.md` reste intact et hors lot ; suivre
   la validation documentaire dans un clone local neuf. Le Job historique de PR 8 est terminé
   en erreur et peut rester jusqu'à sa rétention automatique ; aucun Job de réparation actif
   n'est admis. Ne pas le supprimer pour masquer le diagnostic.
2. Conserver les consignes depuis main, puis retrouver et utiliser la branche de code
   `mca-242-robustesse-controleur`, SHA `5f9160ce8b22179d189e464078f21a5fe4c80e42`.
   Comparer image, empreintes et contrat selon §6.2. Le contrôle complet et son complément
   de signature du 12/11 sont verts sur ce code inchangé : ne pas les répéter pour du suivi.
   Aucun déploiement, installation, changement d'oMLX, de contrat ou de contrôle.
3. Attendre Pause, PR 5/6/7 fusionnées, PR 8 fermée sans fusion au SHA indiqué ci-dessus ;
   main de démo à `661dc691711a27493fa8f7cd38e7044e3ce9a9f0`, production au digest courant
   avec toutes ses répliques prêtes. Aucun autre candidat ouvert, trois branches de recette
   absentes. Tâche 8 `obsolete`, `attempts=0`, `halted=false`, aucune réparation publiée.
   Le compteur nul doit être constaté, jamais réécrit. Le pipeline 27 historique reste en
   échec ; ne pas le confondre avec les résultats de la prochaine exécution.
4. Préparer puis vérifier une recette limitée à **la seule PR 8**. Le pilote réduit dans
   `attempt3/` est une base à relire, pas une preuve achevée ni une commande à relancer
   aveuglément. Aucun chemin de création de PR supplémentaire, aucun commit applicatif
   nouveau, aucun appel de relance de pipeline. Authentification de lecture interne par le
   jeton déjà chargé dans le pod, sans le restituer ni le consigner ; champs opérationnels
   sélectionnés uniquement, pas de lecture du fichier d'état ou de fichiers de secrets.
5. Jouer la porte `--verify` avec les sondes oMLX, puis armer les restaurations avant
   Production et observer 3 min sans PR étrangère. Restaurer `mca242-preuve-2` depuis
   `refs/pull/8/head` par Git, vérifier le SHA avant push puis par GET. **Ne pas utiliser
   le POST de branche avec `old_ref`** : ce champ a été ignoré et a créé une branche sur
   main. Rouvrir la PR 8 (PATCH state=open, HTTP 200 ou 201, puis GET de confirmation).
   Exiger même SHA, bonne branche et nouveau pipeline normal. Aucune étiquette retirée,
   aucun état du contrôleur forcé, aucun nouveau jeton. Tout nouveau refus d'approbation
   doit être respecté ; une variante plus limitée doit être soumise à nouveau.
6. L'ancien état `obsolete` et son échec du pipeline 27 sont attendus jusqu'à la nouvelle
   prise en charge ; après celle-ci, juger le pipeline courant. Exiger attempts=0, aucune
   réparation ou escalade, contrôles complets réussis. Suivre la préproduction courante :
   SHA et pipeline identiques à la tâche, révision et digest identiques au résultat ready.
   Une ancienne valeur ready ne suffit pas. Mesure resserrée permise : lecture toutes les
   0,2 s, attente interne bornée à 10 s ; aucune cadence du contrôleur ou de la CI modifiée.
7. Après préproduction prête, avant promotion, armer puis poser seulement le blocage prévu.
   Forgejo normalise `enable_push=false` **et** `enable_push_whitelist=false` ; les noms
   autorisés et `apply_to_admins` restent identiques. Observer les essais 1 puis au moins 2,
   production saine au digest de départ, commentaire, dette et --verify signalant le décalage.
   Rétablir exactement les quatre valeurs initiales, relire et comparer, puis attendre la
   promotion automatique au digest de cette tâche, disparition des signaux et --verify final.
   `covered` ne suffit pas. Conserver archives et empreintes. Délais du §6.2 inchangés.
8. Si la fenêtre est encore manquée, si le nouveau pipeline échoue, si une réparation ou
   une PR étrangère apparaît : rétablir, nettoyer et rendre le constat ; **aucune autre PR
   ni boucle de rejeu n'est autorisée par ce prompt**. Sur succès ou arrêt : seule la PR 8
   de recette encore ouverte est fermée (200/201, GET), sa branche restaurée est retirée
   (204 puis GET 404), préproduction disparue, Pause initiale confirmée. Le pilote doit
   assurer ces restaurations sur EXIT, erreur, INT et TERM.
9. Revenir sur main ; consigner preuves et limites dans les quatre documents de suivi,
   cocher la case réelle uniquement si elle est complètement prouvée. Contrôle documentaire,
   commit et push immédiat. La fusion de MCA et la clôture restent soumises au §7 : ce prompt
   n'autorise aucune fusion, suppression de la branche d'implémentation ni clôture anticipée.

## 7. Clôture autorisée et vérifiée le 13/11/2026

- Accord explicite « 9.1 » à l'arbitrage 9, puis demande « Et vérifie bien la documentation que tout soit bien cohérent ».
- Huit critères cochés, contrôle complet et complément de signature acquis, preuve réelle du §6.5 réussie ; aucun élément manquant.
- Revue des références : huit documents ordinaires corrigés dans `d3760e4`, poussé ; code, configuration, tests et documents lus par
  le code identiques à `5f9160c`. Aucun test de code relancé pour cette documentation.
- Fusion sans réécriture dans `main` : `7ac0e01`, poussée ; les cinq documents de suivi de `main` ont été conservés intégralement
  avant leur actualisation de clôture. Contrôle d'ascendance réussi, puis suppression de la seule branche d'implémentation locale
  et sur `banc-local`, absence vérifiée. Retrait fait avant l'archivage pour en consigner ici le résultat réel.
- `in progress` retiré ; suivi de clôture commité et poussé avant l'archivage dans `past/`, par un commit de déplacement seul.
  Aucun changement du cluster : Pause et protections laissées dans l'état vérifié après la preuve ; PR 8 ne doit pas être rejouée.
- Pièces de clôture : `.local/state/mca242-closure.tXrzJk/`. Détail documentaire et vérifications dans le fil et `design.md` §16.
