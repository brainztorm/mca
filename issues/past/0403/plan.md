# Plan : arrêt d'un groupe de processus terminés

Ce plan dit quoi modifier pour appliquer la règle de `design.md` §3, fichier par fichier. Il n'est pas un feu vert.

## 1. Cadre

- Branche `mca-403-eperm-groupe`, créée depuis `origin/main`, poussée à chaque commit. Le ticket reste sur `main`.
- Aucun fichier modifié hors de ceux nommés ici. Aucune refonte.
- Les numéros de ligne sont ceux de `14622432`.

## 2. La fonction locale

Même corps partout. Dans les deux workers : nom `leader_ended`, constante `LEADER_END_DELAY = 1.0`. Ailleurs : nom `chef_fini`, constante `DELAI_FIN_DU_CHEF_S` (1.0 dans `gitops_prepare.py`, `ui_quickstart.py`, `gitops_lan.py` ; 0.2 dans `diagnostic_helper.py`, `lancer_controles.py`, `execution.py`, `releve.py`).

```python
def chef_fini(processus, delai=None):
    """EPERM de killpg : sous macOS, groupe réduit à des processus terminés ; le chef devient récoltable quelques ms après.

    Vrai s'il finit dans le délai (groupe fini) ; faux s'il vit encore (vrai refus)."""
    limite = time.monotonic() + (DELAI_FIN_DU_CHEF_S if delai is None else delai)
    while processus.poll() is None:
        if time.monotonic() >= limite:
            return False
        time.sleep(0.005)
    return True
```

Ajouter `import time` là où il manque (`run_repair.py`).

## 3. Lot 1 — workers

### 3.1 `code/mca/workers/mca_ui_test.py`

`stop_group` : après `except ProcessLookupError: pass`, ajouter `except PermissionError: if not leader_ended(process): raise`. Le reste est inchangé ; `process.wait()` suit toujours le cas normal.

### 3.2 `code/mca/workers/run_repair.py`

Ajouter `signal_group(proc, signum)` au-dessus d'`execute_shell` et l'appeler aux deux endroits (lignes 107 et 115) : `ProcessLookupError` ignorée ; `PermissionError` ignorée si `leader_ended(proc)` ; sinon `log(f"Arrêt refusé par le système ({signal.Signals(signum).name}, processus {proc.pid}) : la commande continue.")` puis `raise`. Le commentaire actuel des lignes 105-106 va dans la fonction.

### 3.3 Tests, `code/tests/test_run_repair.py`

Charger `mca_ui_test.py` par `spec_from_file_location('ui_test_under_test', …)`. Les doublures remplacent `os.killpg` du module. « Tue » = `os.kill(pid, SIGKILL)` réel, puis EPERM.

| Test | Situation | Ancien code |
|---|---|---|
| `StopGroupTests.test_groupe_fini_des_le_premier_signal` | vrai `sleep 47` en session propre ; `killpg` tue le chef puis lève EPERM au SIGTERM ; `stop_group` rend la main, `returncode` connu | échoue |
| `StopGroupTests.test_groupe_fini_pendant_la_sonde` | SIGTERM réussit et tue le chef ; signal 0 lève EPERM ; retour en moins de 1,5 s | échoue |
| `StopGroupTests.test_chef_recoltable_quelques_instants_apres` | `Mock`, `poll` rend `None`, `None`, `None`, puis 0 ; EPERM au SIGTERM | échoue |
| `StopGroupTests.test_refus_sur_un_processus_vivant_reste_visible` | `Mock`, `poll` rend toujours `None` ; délai 0,05 ; `PermissionError` attendue, `wait` jamais appelé | réussit (garde) |
| `ExecuteShellTests.test_refus_sur_une_commande_vivante_reste_visible` | `sleep 3`, `timeout=0.5`, EPERM sans tuer, délai 0,05 ; `PermissionError` attendue et un appel de `log` contenant « Arrêt refusé par le système (SIGTERM » | échoue |

`test_timeout_groupe_de_processus_termines_sous_macos` (MCA-401) reste tel quel et vert.

## 4. Lot 2 — outils et recette

### 4.1 `code/mca/tools/diagnostic_helper.py`

- `Budget.kill()` perd le paramètre `post_exit` ; `PermissionError` est ignorée si `chef_fini(self.active)`, sinon relevée. Les trois appels de `run` deviennent `self.kill()` ; celui du gestionnaire (ligne 1239) ne change pas.
- Les deux `process.communicate()` qui suivent `kill()` passent par `self.derniere_lecture(process)` : `communicate(timeout=min(.3, max(.05, self.deadline - time.monotonic())))` ; si `TimeoutExpired`, fermer les trois tubes du processus et rendre `('', 'sortie encore tenue par un processus sorti du groupe')`.

### 4.2 `code/mca/tools/lancer_controles.py`

`signaler_tout` : `ProcessLookupError` ignorée ; `PermissionError` avec `chef_fini(p)` ignorée ; sinon `os.write(2, …)` d'une ligne « Arrêt refusé par le système (SIGTERM, processus N) : ce contrôle continue. » et passage au suivant. Jamais de `raise`.

### 4.3 `gitops_prepare.py`, `ui_quickstart.py`, `gitops_lan.py` (`code/mca/acceptance/`)

Dans chacun, `signaler_groupe(process, signum)` : ESRCH ignorée, EPERM ignorée si `chef_fini(process)`, sinon relevée. Elle remplace **tous** les `os.killpg` du fichier (trois, deux, deux) et le `try` du dernier appel de `gitops_prepare.py`. Rien d'autre ne change autour.

### 4.4 Tests

| Fichier et test | Situation | Ancien code |
|---|---|---|
| `test_diagnostic_helper.BudgetTests.test_delai_sur_un_chef_deja_fini` | `Mock`, `poll` 0, premier `communicate` en délai dépassé, EPERM ; code 124 | échoue |
| `….test_chef_recoltable_quelques_instants_apres` | comme ci-dessus, `poll` rend `None` deux fois puis 0 | échoue |
| `….test_tube_tenu_hors_du_groupe_respecte_le_budget` | vrai parent qui lance `sleep 3` en session propre puis sort ; `Budget(8).run(…, 1)` : code 124, moins de 2,5 s | échoue |
| `test_lancer_controles.SignalerToutTests.test_refus_dit_et_les_autres_arretes` | deux `Mock` dans `EN_COURS`, `poll` toujours `None`, EPERM sur le premier ; `os.write` sur le descripteur 2 nomme son PID, le second reçoit le signal | échoue |
| `….test_groupe_fini_silencieux` | `poll` 0, EPERM ; aucune écriture | réussit (garde) |
| `test_gitops_prepare_parts.ArretDeGroupeTests.test_groupe_fini_laisse_remonter_l_interruption` | `object.__new__(module['Preparation'])`, `communicate` lève `KeyboardInterrupt`, `killpg` tue puis EPERM ; variante ESRCH ; `KeyboardInterrupt` attendue. Commande lancée : `['sleep', '1']` | échoue |
| `….test_refus_reste_visible` | EPERM sans tuer, délai 0,05 (`patch.dict` sur `child.__globals__`) ; `PermissionError` ; le test récolte ensuite le processus | réussit (garde) |
| `test_ui_quickstart.ProcessusTests.test_chef_fini_au_moment_du_signal` | `with ui.processus(['sleep', '48'])`, `killpg` tue puis EPERM ; aucune erreur | échoue |
| `….test_refus_reste_visible` | EPERM sans tuer ; `PermissionError` ; nettoyage par le test | réussit (garde) |
| `test_gitops_lan.ArretDeGroupeTests.test_annulation_d_un_chef_qui_finit` | `lan.worker` avec `command`, `environment`, `owned_process` et `action_directory` remplacés, commande `sleep 49`, `cancel.json` déjà présent, `killpg` tue puis EPERM ; code 137, `result.json` avec `annule` vrai | échoue |

`test_active_permission_error_is_never_hidden` et `test_post_exit_zombie_group_errors_are_tolerated` restent tels quels et verts.

## 5. Lot 3 — console

### 5.1 `code/mca/console/releve.py`, `GroupeReleves._signaler`

1. Si `processus.returncode is not None` : retour immédiat (chef déjà récolté, plus aucun signal).
2. EPERM : `chef_fini(processus, delai)`, où `delai` est 0,2 s, réduit au temps restant avant `self._fin` quand il est fixé (jamais négatif). Fini : retour ; sinon relever.

La docstring de la classe ajoute : « Un chef récolté pour lever le doute sur EPERM ne reçoit plus aucun signal. »

### 5.2 `code/mca/console/execution.py`

1. `_signaler` : ESRCH → `False` ; EPERM avec `chef_fini` → `False` ; sinon relever.
2. `interrompre(processus, delai_term, sur_refus=None)` : `PermissionError` au SIGINT ou dans `terminer` → `sur_refus(signum, processus)` s'il est donné, sinon relever ; après un refus du SIGINT, rendre `None`.
3. `Execution` : file `collections.deque` `refus`, méthode `_refuser(signum, processus)` qui y met « Interruption refusée par le système (SIGINT, processus N) : la commande continue. » ; `_signaler` et `interrompre` de la classe passent `sur_refus=self._refuser`.
4. `executer` : à chaque tour de boucle (donc au plus toutes les 0,2 s) et une fois après la boucle, vider `arret.refus` par `emettre`.
5. `arreter_proprement` : un refus remonte ; l'erreur d'origine reste dans son contexte.

### 5.3 Tests

| Fichier et test | Situation | Ancien code |
|---|---|---|
| `test_console_releve.TestCoursesGroupesMca325.test_fermeture_d_un_chef_fini` | vrai `true` fini et non récolté mis dans `_processus`, `killpg` EPERM ; `fermer()` deux fois sans erreur, un seul `killpg` | échoue |
| `….test_delai_chef_fini_tube_tenu_hors_du_groupe` | parent qui lance `sleep 2` en session propre puis sort, délai 0,3 ; l'erreur est « Budget de nettoyage des relevés épuisé », jamais EPERM (doublure qui lève EPERM si le chef est fini) | échoue |
| `test_console_execution.InterruptionTests.test_refus_dit_dans_la_sortie` | script `echo pret; sleep 1.5; echo fini`, EPERM sans tuer ; la ligne de refus est dans les lignes reçues **et** le journal, code 0, `interrompu` faux | échoue |
| `….test_refus_du_sigterm_dit_dans_la_sortie` | SIGINT réussi mais ignoré par le script, `delai_term=0.2`, SIGTERM refusé ; ligne avec SIGTERM | échoue |
| `….test_groupe_fini_sans_ligne_de_refus` | `killpg` tue puis EPERM ; aucune ligne de refus | réussit (garde) |
| `test_console_execution.ArretBrutalTests.test_refus_remonte_sans_attendre` | `sleep 3`, EPERM sans tuer ; `PermissionError` en moins de 1,5 s | échoue |

Seul test existant adapté : `test_budget_commun_et_erreur_de_signal_visible`. Son premier `Mock` doit dire que le processus vit (`returncode=None`, `poll.return_value=None`), les trois suivants `returncode=None`. Ses assertions ne changent pas.

### 5.4 Documentation

`docs/manuals/commands/all-commands.md` (lu par le code) :
- ligne `bin/check_all.sh` : si le système refuse l'arrêt d'un contrôle à l'interruption, une ligne le dit et les autres contrôles sont arrêtés ;
- ligne `recette quick-start --fil` : si le système refuse l'interruption d'une commande, une ligne de la sortie le dit et la commande continue.

Aucun autre document ne décrit ces arrêts (`grep -rnE 'killpg|groupe de processus' docs`).

## 6. Lot 4 — MacStudio3 dans MCA

1. `config/mca.env` : ajouter `mca-studio3=MacStudio3` à la fin d'`MCA_LAN_COMPUTERS` et `mca-studio3=/Users/fire/code/projects/arm/mca-studio3` à la fin d'`MCA_LAN_DIRS`. Commentaires des lignes 45, 46 et 51 : quatre Mac, MacStudio3 ajouté à la liste fermée. Aucune autre valeur ne change.
2. `code/mca/console/plateforme.py:100` : ajouter `"mca-studio3"` à la liste, pour que « Choisir le master » soit offert sur ce Mac.
3. `bin/mca-init-day0-kiac_mca.sh:1853` : le message cite `FastBookPro, MacStudio1, MacStudio2 ou MacStudio3`.
4. `code/mca/tools/diagnostic_helper.py:929` : « des trois Mac » devient « des Mac du projet ».
5. Documents : `README.md` (tableau des Mac), `docs/manuals/administrator/governance-sync.md` (lignes 115 et 200), `docs/manuals/administrator/installation.md:285`, `docs/manuals/commands/all-commands.md` (lignes 293 et 295, lu par le code), `docs/architecture/inventory.md:87`. Les valeurs recopient celles du point 1. Dans R17 de `docs/manuals/administrator/business-rules.md` : titre, « Trois machines du projet » et « Les trois Mac du projet » passent à quatre avec MacStudio3 ; les citations de l'utilisateur ne changent pas ; la mention « pas encore déclaré » du point ajouté le 25/11 est retirée.
6. Tests. `code/tests/test_lan.sh` : la valeur attendue de la vraie table suit le point 1. `code/tests/test_console_plateforme.py` : « Choisir le master » est offert pour `mca-studio3` et refusé pour un nom hors table (échoue sur l'ancien code). Les tables factices des autres tests ne changent pas.

Inchangés : `bin/switch_mca.sh` (MCA-402, propre à MacStudio1), la démonstration rapide à deux Mac (MacStudio1 et MacStudio2), `mca-studio`.

## 7. Contrôle complet et fusion

`bin/check_all.sh` sur la tête de branche, par le superviseur. La fusion attend l'accord explicite de l'utilisateur.

## 8. Lot 5 — plateforme de MacStudio3, après la fusion

**Changement du 25/11/2026** (« tu fais ça ici sur MacStdui2 », puis « 3. 1 », `design.md` §9) : le lot se fait sur MacStudio2, plateforme `mca-studio2`, depuis `/Users/fire/code/projects/arm/mca-studio2` passé sur `main`, puis remis sur `mca-395-banc-studios`. Les points 1 à 3 ci-dessous, propres à MacStudio3, ne s'appliquent plus ; les points 4 et 5 et les contrôles de `supervision.md` §6 se lisent avec ce nom et ce dossier.

La réponse 1.1 est acquise (`design.md` §8) : plateforme neuve `mca-studio3`. La question 2 reste ouverte et ne bloque pas le lot : sans réponse 2.1, la copie d'`mca-studio` reste à l'arrêt.

1. Gestes de l'utilisateur : nom du Mac (`sudo scutil --set ComputerName MacStudio3 && sudo scutil --set LocalHostName MacStudio3`) et Internet dans les VM. Le nom se vérifie par `scutil --get LocalHostName` → `MacStudio3`.
2. Seulement si la réponse est 2.1 : sur MacStudio3 et nulle part ailleurs, retrait de la copie. Commandes dans `supervision.md` §6, précédées du contrôle du nom du Mac.
3. Clone neuf de `main` dans `/Users/fire/code/projects/arm/mca-studio3`, puis `bin/mca-init-day0-kiac_mca.sh --init-clone mca-studio3 --cache-from /Users/fire/code/projects/arm/mca`.
4. `bin/setup_mca.sh --check`, puis `bin/setup_mca.sh` avec l'utilisateur (jeton Woodpecker, mot de passe du Mac). Le cache est complété pour le code fusionné : `ui-runner` et `repair-node` y sont reconstruites.
5. `bin/mca-init-day0-kiac_mca.sh --verify` → EXIT=0. Le code 3 (oMLX indisponible) ne suffit pas.

## 9. Clôture

Fil d'MCA-389 sur `main` : commit du correctif sur `main`, et mention que la console, le diagnostic et les outils de recette ont aussi changé. Faire avancer la référence et retirer l'excuse restent à MCA-389. Fils d'MCA-395 et d'MCA-402 : une entrée dit que MacStudio3 est un Mac distinct et que la table a une quatrième entrée. Cases cochées, `in progress` retirée, déplacement dans `past/` dans un commit seul.
