# Recherche — ce qui dépend d'oMLX et ce qui se passe quand il manque

Ce document recense chaque endroit où la plateforme MCA dépend du serveur d'IA locale oMLX, et ce qui arrive aujourd'hui quand il est arrêté, injoignable ou quand sa clé est refusée. Les faits viennent du code de `main` au commit `b8e5ba5` et de mesures faites sur le Mac `FastBookPro` le 10/11/2026. Rien n'est décidé ici : la conception est dans `design.md`.

## 1. Le constat de départ, rejoué

- Le constat de l'issue (`--verify` en `EXIT=1`, 18 contrôles sur 19, « accès refusé (HTTP 401) ») date du 09/11/2026 avant le remplacement de la clé : le fil d'MCA-352 note, à 14:45, la nouvelle clé rangée dans `~/.omlx/api_key` et le Secret `omlx-credentials` réappliqué. Il n'est donc plus reproductible tel quel.
- **Mesure du 10/11/2026 14:49** : l'application oMLX n'est pas lancée sur ce Mac. `curl http://127.0.0.1:8000/v1/models` et `curl http://192.168.64.1:8000/v1/models` rendent `000` (aucune connexion). Le cas « serveur arrêté » existe donc naturellement, sans rien arrêter.
- **`--verify` ne se joue pas depuis un clone** : `MCA_ETAT_FICHIER=/tmp/mca371-work/etat.json bin/mca-init-day0-kiac_mca.sh --verify` lancé depuis `/tmp/mca-371` (clone de `main`) → `Refus : plateforme mca-cluster, dossier courant /private/tmp/mca-371 ; installée depuis /Users/fire/code/projects/arm/mca.`, `EXIT=2`, avant tout contrôle. Cause : `platform_owner_check mutate || exit 2` (script Day-0, ligne 4051) s'applique à tous les modes, `--verify` compris, alors que la garde d'entrée de `code/mca/tools/platform_folder.sh` le classe en lecture. Conséquence pour cette mission : l'essai réel d'MCA-371 ne peut pas être un `--verify` complet sur `mca-cluster` sans contourner la garde (interdit) ni écrire dans le dossier du projet (interdit) ; il se joue en chargeant les fonctions du script (`MCA_SOURCE_ONLY=1`) et en lançant le vrai Job de préflight sur `mca-cluster`, et le `--verify` complet se jouera sur une plateforme de clone (MCA-370), qui est la propriétaire de son dossier.

## 2. Les endroits qui dépendent d'oMLX

| # | Endroit | Dépendance | Si oMLX manque, aujourd'hui |
|---|---|---|---|
| 1 | Day-0, `validate_inputs` (`bin/mca-init-day0-kiac_mca.sh` ~536-560) | modes `install`, `verify`, `reconcile` : `OMLX_BASE_URL`, `OMLX_CODE_MODEL`, `OMLX_UI_MODEL` obligatoires et **fichier de clé non vide** | fichier de clé absent ou vide : `die`, `EXIT=1`, avant tout contrôle, y compris en `--verify` où ce fichier n'est ensuite pas lu (le Secret du cluster sert) |
| 2 | Day-0, création du Secret `omlx-credentials` (~1400) | le fichier de clé alimente le Secret dans `mca-system` et `mca-workers` (à l'installation et en `--reconcile-projects`) | sans fichier : `die` en amont (ligne 1) |
| 3 | Day-0, `omlx_relancer_si_besoin` (~3125) | si oMLX répond sur `127.0.0.1` mais pas sur l'adresse des VM, `omlx-cli restart` | oMLX arrêté : « rien à relancer », retour 0, jamais fatal |
| 4 | Day-0, `preflight_llm` (~3149) | Job `mca-llm-preflight` (namespace `mca-workers`, image de réparation, Secret `omlx-credentials`) qui lance `llm_preflight.py` depuis un pod | tout échec du Job rend 1 ; le journal du pod est affiché |
| 5 | Day-0, installation (`install_services_body`, ~3697) | appelle `preflight_llm` | échec → `add_status failed "préflight oMLX en échec"` → rubrique « ÉCHECS / NON CONCLUANT » → `exit 1` à la fin d'une installation par ailleurs réussie |
| 6 | Day-0, `--verify` (~4174) | appelle `preflight_llm` | échec → `add_status failed` → verdict MCA-352 « LA PLATEFORME NE FONCTIONNE PAS ENTIÈREMENT », `EXIT=1` |
| 7 | `SKIP_LLM_PREFLIGHT=1` (ligne 120, 3697, 3836, 4174) | variable posée à la main ou par `.local/fast.env` des plateformes d'essai et par `gitops_prepare.py` (lignes 340 et 444, avec une clé factice) | à l'installation : état « en attente » (« préflight oMLX ignoré ») ; en `--verify` : **aucune ligne du tout**, donc `TOUT FONCTIONNE` sans dire que l'IA n'a pas été testée (constat déjà fait par MCA-313, point I8) |
| 8 | `llm_preflight.py` (`code/mca/workers/`) | 4 vérifications : `GET /models`, modèles déclarés présents, appel minimal, appel d'outil | **un seul code de sortie d'échec, 1**, pour tout. Messages : `1. GET /models -> 0` + `oMLX injoignable (URLError)` (arrêté, adresse fausse, délai) ; `accès refusé (HTTP 401) : clé oMLX refusée ou absente` (clé) ; `ABSENT` / `ÉCHEC (…)` (modèle) |
| 9 | `bin/platform_mca.sh` (`start`, ~453 et ~493) | sonde `OMLX_BASE_URL/models` ; `omlx_relancer_si_besoin` | déjà tolérant : `warn "IA locale arrêtée : lancez oMLX ; les réparations attendront"`, le démarrage réussit |
| 10 | `bin/setup_mca.sh` (277 lignes citent oMLX) | installe oMLX, son modèle, sa clé ; `omlx_preflight_local` ; étape 12 `"$DAY0" --verify \|\| die "contrôle final en échec"` | l'installation exige oMLX (c'est son rôle) ; l'étape 12 s'arrête sur tout `EXIT≠0` |
| 11 | `bin/reset_mca.sh platform` (~77) | `"$DAY0" --verify \|\| RC=$?` | affiche « contrôle final : code $RC » |
| 12 | Console, recettes (`scenarios/quick_start.toml`) | l'action `verifier` (prérequis) et `verifier-fin` lancent `day0-verify` ; le Quick Start fait réparer par l'IA (chapitre « L'IA locale est appelée ») ; geste affiché d'avance `GESTE_IA_LOCALE` (`plateforme.py:432`) | prérequis en échec = `arret_motive` (code 4, jamais un verdict KO) ; `diagnostic()` (`deroule.py:296`) reconnaît « omlx / ia locale / llm » et dit « l'IA locale ne répond pas — lancez l'application oMLX » |
| 13 | `bin/acceptance_mca.sh fault omlx on\|off` | panne simulée : la règle d'egress des workers est remplacée (le serveur n'est pas touché) | n'est pas un test qui dépend d'oMLX : c'est un outil de panne |
| 14 | Contrôleur et workers en service (`mca_controller.py`, `run_repair.py`, `mca_worker_common.py:140`) | `llm_preflight()` du worker avant chaque réparation | **déjà tolérant** : oMLX injoignable → rapport `status: infra` ; le contrôleur ne consomme aucune tentative (`task["attempts"] -= 1`), relance après `INFRA_RETRY_DELAY_SECONDS × n`, escalade seulement au-delà de `INFRA_RETRY_LIMIT` |
| 15 | `bin/check_all.sh` et ses tests | aucune occurrence d'oMLX dans `check_all.sh` ; `test_llm_preflight.py` et les autres tests utilisent des faux serveurs et des faux outils | le contrôle complet ne dépend pas d'oMLX |
| 16 | Documents | `docs/manuals/administrator/verification.md` (point 6), `docs/manuals/commands/all-commands.md` (§2.3 ligne 153, §2.10 ligne 267, §8), `docs/testing/acceptance/*.md` | décrivent l'échec comme un échec |

## 3. Les trois cas d'indisponibilité, vus du pod

La seule mesure fiable de « la plateforme joint oMLX » est celle du pod worker : même chemin réseau (NetworkPolicy, passerelle des VM) et même clé (le Secret du cluster) que les réparations. Le Mac ne peut pas lire cette clé sans la montrer (règle : jamais de secret dans les arguments).

Mesures de `llm_preflight.py` en l'état, 10/11/2026, hors cluster (oMLX arrêté sur ce Mac) :

| Situation simulée | Sortie | Code |
|---|---|---|
| port fermé (`http://127.0.0.1:1/v1`) | `1. GET /models -> 0` puis `oMLX injoignable (URLError)` | 1 |
| oMLX arrêté, clé quelconque | idem (aucune connexion) | 1 |
| clé vide (fichier vide, variable vide) | idem (le serveur n'est pas là) | 1 |
| adresse non routable (`192.0.2.1`) | idem, après le délai de la requête | 1 |
| clé refusée (HTTP 401) | non mesurée ici faute de serveur ; le code renvoie `accès refusé (HTTP 401) : clé oMLX refusée ou absente` pour tout statut ≠ 200 | 1 |

Constats :

1. **Les trois cas existent déjà dans le message, mais pas dans le code de sortie** : un statut `0` (aucune réponse) est « arrêté ou injoignable », un statut 401 ou 403 est « clé refusée ou absente ». Tout le reste (modèle absent, appel minimal ou appel d'outil en échec) est une panne de l'IA elle-même ou de la configuration, pas une indisponibilité.
2. Le statut `0` mêle deux causes : oMLX arrêté, **et** un chemin réseau cassé de la plateforme (NetworkPolicy, `OMLX_ALLOW_CIDR` faux) alors qu'oMLX tourne. Seule la seconde est un défaut de la plateforme. Une sonde depuis le Mac vers la même adresse les sépare : le Mac qui obtient une réponse HTTP (`200`, `401`…) prouve qu'oMLX est là, donc que le défaut est du côté de la plateforme.
3. Le Job échoué laisse son pod : le code de sortie du conteneur se lit (`.status.containerStatuses[0].state.terminated.exitCode`), sans analyser le journal.

## 4. Ce que « les tests » couvre

- **`--verify`** (19 contrôles dans le constat) : le seul contrôle qui dépend d'oMLX est le préflight (ligne 6 du tableau). Les 18 autres ne le touchent pas.
- **Recette de l'agent et Quick Start** (console, `docs/testing/acceptance/*.md`) : le chapitre « L'IA locale est appelée » exige l'IA. Sans elle, le prérequis `verifier` s'arrête déjà en `arret_motive` (code 4), jamais en verdict KO. Rien d'autre dans le déroulé ne dépend d'oMLX avant ce chapitre.
- **Contrôle complet `bin/check_all.sh`** : indépendant d'oMLX (ligne 15).
- **Day-0 d'installation** : valide le fichier de clé (ligne 1) puis passe par `preflight_llm` (ligne 5).

## 5. Contraintes relevées pour la conception

- La rubrique « ÉCHECS / NON CONCLUANT » est lue par la console dans les 20 dernières lignes (`deroule.py`, `_RUBRIQUE_ECHECS`) ; le verdict d'MCA-352 doit y rester la dernière chose affichée.
- `SKIP_LLM_PREFLIGHT=1` sert aux plateformes d'essai d'MCA-354 (`gitops_prepare.py`, clé factice) : son comportement actuel ne doit pas changer pour elles.
- `bin/setup_mca.sh` étape 12 et `bin/reset_mca.sh` appellent `--verify` et réagissent à son code de sortie : tout nouveau code doit y être traité.
- La garde de propriété (`platform_owner_check`) empêche de rejouer `--verify` depuis un clone ; hors périmètre ici, à noter pour MCA-370.
