# Supervision d’MCA-389

**🛑 Règle absolue du ticket (utilisateur, 2026-11-25, question 24 de `design.md`) : ce qui ne sert qu'à la partie « Tests » de la console ne se convertit pas en Go.** Aucun lot, aucun prompt ni aucun cas ne la traduit ou ne la teste. La liste de ce qui sort et de ce qui reste est `tests-perimeter.md` ; les sections ci-dessous en sont tirées, et elle prévaut en cas d'écart. Les seize contrats et les 53 commandes sortis reviennent à MCA-404 ; leur code Go et leurs cas déjà écrits restent dans la branche, sans être modifiés, joués ni reçus (décision 25). Tout test sous Linux se fait avec Apple `container` seul, sauf dérogation de l'utilisateur (`AGENTS.md` §3).

## Réception de la passe du 30 novembre 2026

Le superviseur prend en charge les six lots du plan et la revue ligne à ligne. L’accord du 30 novembre couvre la passe jusqu’au point d’arrêt en `present/`. Les consignes ci-dessous s’appliquent aux 23 lignes de `table-parite.md`.

Pour chaque ligne mono-plateforme, reporter dans le fil son identifiant, le nom du test, la commande, le SHA de base, l’assertion en échec sur cette base et le résultat sur la correction. Utiliser une copie jetable de `60b4edb4` où seul le test est ajouté. Un échec de compilation, une doublure indisponible ou une assertion sur le nom d’une fonction ne prouvent pas l’écart. Sur le candidat, examiner les requêtes réellement envoyées, les objets obtenus et les codes rendus.

| Lot du plan | Instructions d’exécution et preuves à relire |
|---|---|
| 1 | Exercer toutes les variantes de bascule, avec confirmation et sortie JSON lorsque admises. Contrôler le journal des actions avant le refus, y compris démarrage, contexte, SSH et écritures. En C-115, garder la bascule Bash et vérifier le refus Go. En cache local, vérifier une archive valide, une somme fausse et un fichier hors manifeste. |
| 2 | Comparer le JSON complet via `jq -S` pour deux modes avec projet validé, non validé et `demo-mcs-public`. Vérifier une installation initiale et une relance. Opposer deux contrats distincts, puis un contrat en service illisible. Tester un fichier Python égaré avec image Go et la coexistence avec image Python, jusque dans le dépôt d’infra. |
| 3 | Comparer le Job soumis au `jobTemplate` actif, environnement, ressources et volumes compris. Éprouver l’échec de pipeline, le projet déjà validé, la relance forcée et la publication interrompue. Vérifier l’action `poser` sur la route réelle, son échec non bloquant, la suspension du CronJob et la fin du Day-0. |
| 4 | Inspecter la protection de `main`, la whitelist, les collaborateurs, le FF-only, les deux étiquettes et les dossiers de production requis. Pour la reprise, fournir deux PR en états différents et un cas sans objet de repromotion. Pour le rechargement, comparer l’image et la génération du Deployment, le marqueur présent puis absent et l’ordre injection, Pause, nettoyage. |
| 5 | Couvrir chaque verdict de V01 à V09 sur doublures. Vérifier notamment le webhook et l’identité Forgejo, le Secret Kubernetes réellement utilisé par Sonar, la dette en avertissement, les mesures disque, le statut différent du hosts privé et système, le contrôle des plateformes, les huit couches d’images et les trois résultats LAN. Pour le pod Internet, observer son retrait dans les deux issues. En réel, consigner les verdicts famille par famille sur deux passages successifs, Go puis Bash. |
| 6 | Vérifier les huit sondes en mode diagnostic, le chemin SSH et les transitions arrêté, démarré, restauré du parc. Faire exécuter les commandes du lot en C-146 dans le clone sans scripts MCA avec contrôle du compte de scripts et interdiction d’exécution par `sandbox-exec`. Observer les effets métier de chaque appel. |

À chaque réception, vérifier que la branche de code est `mca-389-tube-migration` et que le diff à trois points de `origin/main` vers le candidat est vide sur les chemins protégés énumérés au ticket. Les contrôles finaux comprennent `go vet ./...`, `go test -race -count=1` avec la sélection des paquets actifs de `internal/check/checkall.go`, `golangci-lint run ./...` et C-112, C-113, C-114, C-115, C-145 et C-146 sur les deux cibles. Associer chaque résultat à son empreinte de binaire. Documenter le résultat de chaque cas applicable et tout saut.

Avant les vérifications sur la plateforme, lire les inventaires et la santé de `mca-cluster-context` sur MacStudio1. Après les parcours ciblés, consigner les objets comparés, les heures, la machine, le cluster et le SHA. Dans chaque journal de réception finale, commencer par `git rev-parse HEAD` et `pwd`. Consigner les codes de `mca-check --all` et de `bin/check_all.sh`, vérifier `CONFORMES` et contrôler `git status --short` et `git log @{u}..` avant la remise.

## Clôture d’MCA-389 — lots F0 à F5

`plan.md`, section « Clôture », dit quoi faire et pourquoi ; cette section dit qui le fait, dans quel ordre, et comment on le vérifie. Les lots partent de `0d6d5c5095229fdf04a8c73799b6eb98975d76a6`. `<SHA_FINAL>` désigne la tête de `mca-389-tube-migration` reçue à la fin de F1. Décisions de l’utilisateur du 2026-11-30 : 41.1, 42.1, 43.1 et la règle de complétude (`table-parite.md` §1.7). La question 44 décide si F0 a lieu.

### Reprise du 30 novembre 2026 au soir — couple Gemini 4 Neon (F1-5 à F4)

Décisions de l’utilisateur du 2026-11-30, citées mot pour mot :
- question 45 : « 45. 3 » ; la version Go fait comme la version Bash quand oMLX refuse la clé de MCA (`design.md`, question 45) ;
- organisation : « le prochain couple superviseur/executeur qui sera un model Gemini 4 NEON uniquement ( pas de sous-agent autre que Gemini 4 NEON ) ».

État au départ : branche `mca-389-tube-migration` à `fd35efbe68fb5aece019a5b8653ec161b1f43045` ; F1-1 à F1-4 reçus ; F1-5 ouvert (H127 pour la clé refusée, sélection complète des contrats) ; F1-6, F2, F3 et F4 à faire. `mca-cluster` relevé EN PAUSE, deux nœuds `Ready`, 221 Go libres sur le Mac (2026-11-30 21:51).

Pour cette reprise, superviseur et exécuteur sont Gemini 4 Neon ; ces choix remplacent ceux de « Modèles » ci-dessous (Codex pour F1 à F4, Opus pour la réception). Le superviseur confie un lot à la fois à un exécuteur unique en sous-agent Gemini 4 Neon, seulement si son message de lancement porte la ligne « Orchestration OK » ; sans elle, l’utilisateur ouvre lui-même la session de l’exécuteur avec le même prompt, lot par lot. Aucun autre modèle, aucun workflow, aucun arbre de travail ni aucune branche supplémentaire. Un lot, puis arrêt et réception : cette règle prévaut sur « En exécution enchaînée » des blocs F1 à F4.

**Message de lancement du superviseur** (session Gemini 4 Neon ouverte par l’utilisateur) :

```text
Tu es le superviseur d’MCA-389 (tube migration) pour la fin de la clôture : F1-5, F1-6, F2, F3 et F4, arrêt avant toute fusion. Modèle : Gemini 4 Neon. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Accords de l’utilisateur, à citer mot pour mot au fil et à transmettre à l’exécuteur :
- « J’autorise l’exécution de la clôture d’MCA-389, lots F1 à F4 de plan.md et supervision.md (section « Clôture »), avec mes décisions 41.1, 42.1, 43.1 et 44.1 et la règle de complétude (table-parite.md §1.7). Tu es l’unique exécuteur : tu écris le code et les tests toi-même, au premier plan, sans sous-agent, sans workflow, sans orchestration. Reprends au premier sous-lot qui n’a pas sa réception dans comments.md. Enchaîne les lots, vérifie chacun avec les contrôles de sa section avant le suivant, et arrête-toi à la fin de F4, avant toute fusion. »
- Question 45 : « 45. 3 ».
- « le prochain couple superviseur/executeur qui sera un model Gemini 4 NEON uniquement ( pas de sous-agent autre que Gemini 4 NEON ) ».
- Orchestration OK : tu confies chaque lot à un seul sous-agent exécuteur Gemini 4 Neon (même modèle que toi), un seul à la fois, dans le dossier principal ; aucun autre modèle, aucun autre agent, aucun workflow, aucun arbre de travail, aucune nouvelle branche.

Dossier principal (code, kit, journaux) : /Users/fire/code/projects/arm/mca, branche mca-389-tube-migration. Tu n’y écris rien ; tu y lis seulement les journaux .local/state/mca389-reception-<SHA>/. Tes clones : /tmp/mca-389-neon-sup-main (main, suivi) et /tmp/mca-389-neon-sup-code (mca-389-tube-migration, relecture et rejeu), clonés depuis https://github.com/brainztorm/mca.git et remis à jour par git pull --ff-only avant chaque vérification.

À lire d’abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; skills .claude/skills/ user-arbitration, supervision-plan, orchestration-ok, cluster-health et commit-and-push ; sur main, issues/present/0389/supervision.md, section « Clôture d’MCA-389 » avec sa sous-section « Reprise du 30 novembre 2026 au soir » (prompt de l’exécuteur), les interdits, les blocs F1 à F4 et leurs « Vérification du superviseur » ; plan.md, section « Clôture » ; table-parite.md §1.7 ; design.md, questions 41 à 45 et leurs décisions ; parite-hors-lot.md ; comments.md depuis l’entrée « 2026-11-30 16:49 ».

État au départ, à revérifier avant le premier lot : branche à fd35efbe68fb5aece019a5b8653ec161b1f43045 ; F1-1 à F1-4 reçus ; F1-5 ouvert ; F1-6, F2, F3, F4 à faire ; mca-cluster EN PAUSE, deux nœuds Ready (relevé du 30/11 à 21:51).

Déroulé, un lot à la fois : F1-5, F1-6, F2, F3, F4.
1. Confie le lot : un seul sous-agent (type self, modèle hérité, espace de travail hérité) avec le prompt de l’exécuteur de supervision.md, champs <LOT> et <TÊTE ATTENDUE> remplis. Attends son compte rendu sans lui écrire tant qu’il travaille.
2. Vérifie depuis tes clones avec la « Vérification du superviseur » du lot (F1 : points 1 à 7 sur le périmètre du sous-lot), relis le diff face aux lignes Bash citées et rejoue toi-même les tests Go des paquets touchés (go -C <clone>/code test -race -count=1, hors ligne, GOPROXY=off). Ne crois aucun compte rendu sans preuve.
3. Écris au fil, sur main, « Réception de <LOT> » ou les écarts trouvés (commande → résultat), commit « MCA-389 : … » poussé. Un effet de la version Bash absent du Go se corrige sans question : renvoie le lot à un nouvel exécuteur avec l’écart nommé, comme H253.
4. Si l’exécuteur s’arrête avant la fin (contexte plein, WIP poussé), relance un nouveau sous-agent avec le même prompt et la tête notée au fil. F1-6 demandera sans doute plusieurs passages.
5. Avant F3 : écris au fil la liste des passages réels Go puis Bash des commandes touchées par F1.d et F1.e et non couvertes par les points 1 à 4 de F3 (dernier paragraphe du bloc F3), dans le respect d’AGENTS.md §2. Sans cette liste, F3 ne part pas.
6. Après la réception de F4 : arrête-toi et présente à l’utilisateur, en français, <SHA_FINAL>, le bilan des lots et la commande de fusion proposée, sans la lancer.

Arbitrages : ne demande que ce qui n’est pas déjà décidé (règle de complétude ; décisions 1.2, 38.2, 40.1, 41.1 à 45.3 ; option A de H162), selon user-arbitration : écrit dans design.md, puis question numérotée dans le chat. Le lot concerné attend ; ce qui est indépendant avance. Geste de l’utilisateur (mot de passe du Mac, jeton) : demande-le avec la commande exacte, puis reprends.

Interdits : tu ne codes pas, ne fusionnes pas, ne crées ni issue, ni branche, ni arbre de travail ; aucun secret lu ; aucun sous-agent autre que l’exécuteur Gemini 4 Neon, jamais deux à la fois ; tu ne lances ni bin/check_all.sh ni mca-check --all (F2 et F4 les font, jamais en même temps) ; sur le cluster, seulement les lectures de cluster-health ; interdits d’AGENTS.md §2 et « Interdits de tous les lots ».

À tout arrêt : ce que tu as écrit est commité et poussé sur main ; git status --short et git log @{u}.. vides dans ton clone de suivi, dits au compte rendu.
```

**Prompt de l’exécuteur** (donné par le superviseur au sous-agent, ou collé par l’utilisateur ; champs `<LOT>` et `<TÊTE ATTENDUE>` remplis) :

```text
Tu es l’IA d’exécution d’MCA-389 (tube migration), modèle Gemini 4 Neon, exécuteur unique confié par le superviseur Gemini 4 Neon. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Lot confié : <LOT>, et lui seul. Tête attendue de mca-389-tube-migration : <TÊTE ATTENDUE>.

Accords de l’utilisateur, à citer mot pour mot au fil : « J’autorise l’exécution de la clôture d’MCA-389, lots F1 à F4 de plan.md et supervision.md (section « Clôture »), avec mes décisions 41.1, 42.1, 43.1 et 44.1 et la règle de complétude (table-parite.md §1.7). Tu es l’unique exécuteur : tu écris le code et les tests toi-même, au premier plan, sans sous-agent, sans workflow, sans orchestration. Reprends au premier sous-lot qui n’a pas sa réception dans comments.md. Enchaîne les lots, vérifie chacun avec les contrôles de sa section avant le suivant, et arrête-toi à la fin de F4, avant toute fusion. » Question 45 : « 45. 3 ». Organisation : « le prochain couple superviseur/executeur qui sera un model Gemini 4 NEON uniquement ( pas de sous-agent autre que Gemini 4 NEON ) ».

Dossier : /Users/fire/code/projects/arm/mca, branche mca-389-tube-migration, arbre propre (après git pull --ff-only : git status --short vide, git rev-parse HEAD = tête attendue). Suivi : ton propre clone de main, /tmp/mca-389-neon-exec-main, cloné depuis https://github.com/brainztorm/mca.git et remis à jour par git pull --ff-only avant chaque écriture du fil. Tu ne lis et n’écris que dans ces dossiers et dans /tmp.

À lire d’abord : AGENTS.md ; PROJECT_RULES.md §4 ; sur main, issues/present/0389/supervision.md, section « Clôture d’MCA-389 » : « Interdits de tous les lots », sous-section « Reprise du 30 novembre 2026 au soir » et bloc de prompt de ton lot, qui est ta consigne détaillée (F1-5 et F1-6 : bloc F1 et tableau « Sous-lots de F1 ») ; plan.md, section « Clôture » ; table-parite.md §1.7 ; design.md, questions 41 à 45 et leurs décisions ; parite-hors-lot.md ; comments.md depuis l’entrée « 2026-11-30 16:49 ». Cette reprise prévaut sur « En exécution enchaînée » : un lot, puis arrêt.

Précisions pour cette reprise :
- F1-5. (a) H127, clé de MCA refusée, décision 45.3 : porte à l’identique omlx_assurer_cle (bin/setup_mca.sh:748-760 de main) et l’annonce de l’essai à blanc (:338). Ordre : oMLX sans clé → arrêt avec la marche à suivre (déjà porté) ; clé de MCA acceptée → ligne « acceptée » ; sinon lecture du seul champ auth.api_key des réglages d’oMLX ; vide → arrêt avec le message de :753 ; sinon l’ancien fichier de clé est renommé <fichier>.avant-mca.<AAAAMMJJ-HHMMSS>, la clé est écrite en 600 sans saut de ligne, puis revérifiée ; refus → arrêt avec le message de :757 ; succès → ligne de :758. La clé n’est jamais affichée ni journalisée. Test Go rouge sur assertion sur 0d6d5c50, vert sur le correctif, et cas ajouté au contrat C-110 sur les deux cibles, la référence Bash d’abord. (b) Passe Go complète des contrats C-110 sur la tête finale, puis sélection complète de F1-5 (41 fonctions) sur les deux cibles avec des binaires fabriqués hors du kit (procédure du bloc F1) ; go vet ./..., go test -p=1 -race -count=1 sur les 49 paquets actifs, golangci-lint run ./..., tous à EXIT=0 ; contre-épreuves dans contre-epreuves-f1.log. (c) Entrée « Réception de F1-5 » au fil, chaque Hnn de H122 à H141 « corrigé » avec test et commit.
- F1-6. H145 à H252 sauf H162 (option A : le refus « lancez-la sur le master » reste sur le slave), dans l’ordre de parite-hors-lot.md, méthode du bloc F1. Contrôle au passage les recoupements notés en F1-4 (H174, H175, H250, H251). À l’approche de ta limite de contexte : commit et push, entrée au fil listant les Hnn corrigés (test, commit) et ceux qui restent, puis arrêt. Le dernier passage fait les contrôles complets du sous-lot et écrit « Réception de F1-6 ».
- F2, F3, F4 : blocs de supervision.md tels quels, <SHA_FINAL> = tête reçue à la fin de F1-6. F3 : skill cluster-health d’abord (health-avant.log) ; si la plateforme est arrêtée, bin/platform_mca.sh start, et l’état trouvé est rétabli à la fin ; fais aussi les passages réels que le superviseur a listés au fil avant F3 ; si cette liste manque, arrête-toi.
- Essais : clés, réglages oMLX, HOME, kubeconfig et fichiers d’état factices dans /tmp ; jamais le vrai ~/.omlx, ni omlx-cli du poste, ni le port 8000 ; tests de F1 sous le confinement sandbox-exec décrit au fil de F1-4 ; tout test exporte MCA_ETAT_FICHIER vers un dossier jetable.

Règles :
- Un sujet = un commit « MCA-389 : … » de 72 caractères au plus, poussé aussitôt sur mca-389-tube-migration ; le fil sur main depuis ton clone de suivi. À tout arrêt : commit et push, le non vérifié en « WIP, non validé » sur la branche, jamais sur main ; git status --short et git log @{u}.. vides dans les deux dossiers.
- Interdit, car tu ne peux pas répondre aux fenêtres de confirmation : pip install, git restore, git checkout -- <fichier>, git stash, git clean, git branch -D, git commit --amend ; et toujours : git merge, push --force, reset --hard, sudo, lecture d’un secret, nouvelle branche, arbre de travail, nouvelle issue.
- bin/check_all.sh seulement en F4 ; le cluster seulement en F3 (plus les deux relevés d’inventaire de F2) ; interdits d’AGENTS.md §2 et « Interdits de tous les lots ».
- Si la réalité contredit la consigne, ou si un geste de l’utilisateur est nécessaire (mot de passe du Mac, jeton) : suspends ce geste, consigne au fil le comportement observé, sa preuve et l’instruction en cause, et dis-le dans ton compte rendu.

Puis arrête-toi à la fin de ton lot et rends au superviseur un compte rendu en français : lot, SHA de tête, commits, ce qui est vérifié ou non (commande → résultat, journal), chaque fichier modifié et pourquoi, git status et git log @{u}.. vides. Ne commence pas le lot suivant.
```

### Avant de commencer

- **Accord.** Rien ne démarre sans l’accord explicite de l’utilisateur. F0 (si 44.1) et F1 à F4 peuvent partir sur un même message ; F5 demande un accord de fusion à part. Un sous-agent ou un workflow demande en plus l’accord d’orchestration pour cette tâche (`AGENTS.md`, règle n° 2). Sans lui, un relecteur fait F0, puis un seul exécuteur enchaîne F1 à F4 au premier plan.
- **Modèles** (`plan.md`, « Choix des modèles ») : F0 et F0-bis Claude Fable 5.2, sinon Claude Opus 5.5, effort élevé ; F1 à F4 Codex avec GPT-6.2 Astra, effort High, comme exécuteur unique et non comme orchestrateur ; réception Claude Opus 5.5.
- **Message de lancement de F0**, seulement si 44.1, à donner au relecteur :

```text
J’autorise le lot F0 de la clôture d’MCA-389 (plan.md et supervision.md, section « Clôture ») : relecture en lecture seule des 45 commandes déjà reçues, référence Bash/Python face au code Go, et publication de parite-hors-lot.md sur main. Travaille seul, au premier plan, sans sous-agent. Ne modifie aucun code. Arrête-toi à la fin de F0.
```

- **Message de lancement de F0-bis** (le reste de la relecture), à donner au relecteur :

```text
J’autorise le lot F0-bis de la clôture d’MCA-389 : terminer la relecture en lecture seule (supervision.md, « F0-bis »), et compléter parite-hors-lot.md sur main. Travaille seul, au premier plan, sans sous-agent. Ne modifie aucun code. Arrête-toi à la fin de F0-bis.
```

- **Message de lancement de F1 à F4**, à donner à Codex (GPT-6.2 Astra, effort High). Le même message sert à reprendre dans une session neuve :

```text
J’autorise l’exécution de la clôture d’MCA-389, lots F1 à F4 de plan.md et supervision.md (section « Clôture »), avec mes décisions 41.1, 42.1, 43.1 et 44.1 et la règle de complétude (table-parite.md §1.7). Tu es l’unique exécuteur : tu écris le code et les tests toi-même, au premier plan, sans sous-agent, sans workflow, sans orchestration. Reprends au premier sous-lot qui n’a pas sa réception dans comments.md. Enchaîne les lots, vérifie chacun avec les contrôles de sa section avant le suivant, et arrête-toi à la fin de F4, avant toute fusion.
```

- **Superviseur.** Il vérifie chaque lot depuis son propre clone `/tmp`, jamais depuis le dossier d’un autre agent, écrit son constat au fil sur `main` et arbitre selon `user-arbitration` ce qui n’est pas déjà décidé. Il ne code pas, ne fusionne pas sans accord, ne lit aucun secret et ne croit aucun compte rendu sans le vérifier.
- **Dossiers.** Code, kit et preuves : `/Users/fire/code/projects/arm/mca`, branche `mca-389-tube-migration`, kit `.local/bin/mca-go/`, journaux `.local/state/mca389-reception-<SHA complet>/`. Suivi : clone personnel de `main` dans `/tmp`. Chaque journal commence par le SHA complet, `pwd`, la date UTC et `MacStudio1 / mca-cluster-context`. Un journal qui lance un programme Go ajoute son chemin absolu et `go version -m` (`vcs.revision`, `vcs.modified`).
- **Interdits de tous les lots.** Ne pas modifier `bin/`, `code/mca/`, `code/mca_controller.py`, `code/mca_core.py`, `code/forgejo_restore.py`, `config/`, `code/gitops/`, `docs/` ni `legacy/` sur la branche. Ne pas importer de paquet gelé ; aucun `map[string]any` ni `map[string]interface{}` dans le domaine ; aucun `//nolint`. Ne lancer ni `container system stop` ni `container system restart`, ni `kiac delete`, ni `bin/reset_mca.sh platform|all`. Ne supprimer aucun PVC, ne fusionner rien, ne lire aucun secret. Toute modification temporaire du cluster est annulée et notée au fil.

| Lot | Objet (`plan.md`, « Clôture ») | Gestes de l’utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| F0, F0-bis | Relecture des 45 commandes déjà reçues ; F0 fait, F0-bis la termine | aucun | une à plusieurs sessions | relecteur d’une autre famille que les auteurs du Go |
| F1 | Correctifs Go et leurs tests, en six sous-lots | aucun | plusieurs sessions ; durée non estimable à ce jour | exécuteur unique |
| F2 | Fabrication finale, contrats et contrôles automatiques Go | aucun | 45 min | même exécuteur |
| F3 | Preuves réelles ciblées sur `mca-cluster` | aucun | 45 min | même exécuteur |
| F4 | Contrôle complet, suivi et arrêt avant fusion | aucun | 30 min | même exécuteur |
| F3-M02 | Preuve réelle de M02 après F4, PR nº 2 et nº 3 de demo-app fermées puis rouvertes (décision 46.1) | aucun, sauf `/etc/hosts` périmé | 30 à 45 min | session ouverte par l’utilisateur |
| F5 | Fusion et clôture | accord de fusion | 20 min | superviseur ou exécuteur, sur accord |

### F0 — Relecture des 45 commandes déjà reçues (seulement si 44.1)

**Prérequis.** Réponse 44.1 citée dans le fil ; `git rev-parse origin/mca-389-tube-migration` → `0d6d5c50…`.

```text
Tu es le relecteur d’MCA-389 (tube migration), lot F0 de la clôture : vérifier que la version Go fait tout ce que fait la version Bash/Python pour les 45 commandes du périmètre qui n’étaient pas dans le dernier lot. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Lecture seule : tu ne modifies aucun code, aucune branche, aucun cluster, aucun cache ; tu n’écris que parite-hors-lot.md et le fil sur main. Tu signes de ton vrai nom et de ton vrai modèle.

Code : origin/main (référence Bash/Python) et origin/mca-389-tube-migration à 0d6d5c5095229fdf04a8c73799b6eb98975d76a6 (Go), lus par git show et git grep depuis ton propre clone dans /tmp. Jamais le dossier d’un autre agent.

À lire d’abord : AGENTS.md ; sur main, issues/present/0389/issue.md, table-parite.md (§1, dont la règle de complétude §1.7, et §3), commands.md (liste des 62 commandes et de leur commande de référence), tests-perimeter.md (partie « Tests » exclue), design.md décisions 24, 38, 40, 41 à 44, et la fin de comments.md.

Accord de l’utilisateur : « <citation exacte> ».

Pour chacune des 45 commandes marquées « Preuve acquise sur 60b4edb4 » dans commands.md, ainsi que pour les 9 familles de --verify portées avant le dernier lot (liste dans plan.md, « Clôture ») :
1. Lis tout le code de référence qu’elle exécute : script Bash, fonctions appelées et outils Python appelés, en excluant ce qui ne sert qu’à la partie « Tests ».
2. Trouve le code Go qui la remplace (point d’entrée dans code/cmd/, paquets de code/internal/).
3. Relève chaque effet observable de la référence : contrôle fait, condition, statut, code de sortie, ligne affichée (réussite, réserve, avertissement, information, échec) avec ses éléments d’information (objet nommé, valeur, seuil, date, cause, geste conseillé), fichier écrit, objet Kubernetes, Forgejo ou Woodpecker créé ou modifié, appel HTTP, confirmation demandée.
4. Note chaque effet absent ou différent en Go, avec la ligne de référence et la ligne Go (ou « absent »). La rédaction peut différer si l’information est la même. Le geste conseillé qui nomme un ancien script n’est pas un écart (décision 40.1). La bascule entre deux plateformes est refusée en Go (décision 38.2).
Ne juge pas de l’importance d’un écart : la règle de complétude veut qu’ils soient tous corrigés. Classe seulement ce qui ne peut pas être porté sans un nouvel arbitrage, en donnant la raison.

Livrable : issues/present/0389/parite-hors-lot.md sur main. Une section par commande : référence lue (fichier:lignes), code Go lu (fichier:lignes), verdict « conforme » ou liste numérotée des écarts (identifiant H01, H02…, référence, Go, effet observable, cas qui le déclenche). Une dernière section donne le décompte et les écarts qui demandent un arbitrage. Commit « MCA-389 : … » de 72 caractères au plus, poussé sur main ; contrôle des règles du projet (python3 code/mca/tools/check_project_rules.py → CONFORMES), documentation seule, aucun test de code. Une entrée au fil : `## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, relecture)`.

Puis arrête-toi et rends un compte rendu en français : nombre de commandes relues, nombre d’écarts, écarts qui demandent un arbitrage, ce que tu n’as pas pu lire et pourquoi.
```

Vérification du superviseur :
1. `parite-hors-lot.md` → 45 sections de commandes et 9 sections de familles de `--verify`, chacune avec ses références `fichier:lignes` des deux côtés.
2. Par sondage, au moins cinq commandes relues de nouveau, dont `restore`, `plateforme-demarrer` et `day0-lan-check` : le pare-feu doit y figurer comme écart.
3. Les écarts « à arbitrer » sont soumis à l’utilisateur selon `user-arbitration` avant F1 ; les autres entrent dans F1.e.

### F0-bis — Terminer la relecture

**Prérequis.** `parite-hors-lot.md` publié (`7b5267d8`). F0-bis lit `origin/mca-389-tube-migration` à `0d6d5c50`, même si F1 a commencé à ajouter des commits : les deux lots peuvent donc tourner en même temps. Chacun se remet à jour de `origin/main` avant de pousser son suivi.

```text
Tu es le relecteur d’MCA-389, lot F0-bis de la clôture : terminer la relecture de F0. Mêmes règles, même méthode et même format que le bloc de prompt « F0 » ci-dessus (lecture seule, seul, aucun sous-agent), référence origin/main et Go à 0d6d5c5095229fdf04a8c73799b6eb98975d76a6.

Accord de l’utilisateur : « <citation exacte> ».

Lis d’abord parite-hors-lot.md, dont sa dernière section « Ce qui n’a pas été relu ». Relis tout ce qu’elle liste, points 1 à 4 : les sept commandes de gouvernance, recette-etat et etat-format, la console hors partie « Tests » (écrans, catalogue, manuel, exécution des commandes, relevés), et les parties des 16 commandes relues en partie. Le pilote Linux n’a pas de référence et n’est pas à relire. Complète les sections existantes et ajoute les écarts à la suite, à partir de H145. Si une session ne suffit pas, publie ce qui est fait, tiens à jour la liste de ce qui reste et arrête-toi : le même message relance la suite. Ne déclare la relecture terminée que lorsque cette liste est vide.
```

Vérification du superviseur : la liste « non relu » est vide ou justifie chaque reste ; l’index ne porte plus ni « non relue » ni « en partie » ; sondage d’au moins cinq nouveaux écarts dans le code.

### F1 — Correctifs Go avant la fabrication finale

**Prérequis.** F0 publié (`7b5267d8`) ; au premier sous-lot, `git rev-parse origin/mca-389-tube-migration` → `0d6d5c50…` ; ensuite, la tête notée au fil par le sous-lot précédent.

```text
Tu es l’IA d’exécution d’MCA-389 (tube migration), lot F1 de la clôture, un sous-lot à la fois (tableau « Sous-lots de F1 » de supervision.md) : correctifs Go avant la fabrication finale. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossier : /Users/fire/code/projects/arm/mca, branche mca-389-tube-migration, arbre propre. Tête attendue : 0d6d5c5095229fdf04a8c73799b6eb98975d76a6 au premier sous-lot, puis la tête notée au fil par le sous-lot précédent. Suivi : ton propre clone de main dans /tmp. Tu ne lis et n’écris que dans ces dossiers et dans /tmp. Ne reconstruis pas le kit .local/bin/mca-go/ : c’est le lot F2.

À lire d’abord : AGENTS.md ; PROJECT_RULES.md §4 ; sur main, issues/present/0389/plan.md section « Clôture », supervision.md section « Clôture » (interdits), table-parite.md §1 (dont la règle de complétude §1.7) et ligne V08, design.md questions 41 à 44 et leurs décisions, parite-hors-lot.md s’il existe.

Accord de l’utilisateur : le message de lancement de F1 à F4, à citer mot pour mot au fil. Décisions : 41.1, 42.1, 43.1, 44.1, règle de complétude.

Référence : bin/mca-init-day0-kiac_mca.sh de main et les outils qu’il appelle (intacts, à ne pas modifier). Reproduis chaque effet observable, en Go typé.
F1.a : pare-feu macOS. Porte lan_firewall (:2870-2886) dans CollectLan (code/internal/platform/day0/hosts_lan.go), au même rang que l’appel dans lan_collect. Utilise le même programme socketfilterfw (MCA_SOCKETFILTERFW, défaut /usr/libexec/ApplicationFirewall/socketfilterfw) et le même port. Lis lsof, ps et codesign dans le PATH, comme le Bash. Reprends les mêmes statuts info/ok et les mêmes textes. Dans verifyLan, l’élément « pare-feu » signé « ad hoc » s’affiche par la ligne courte de lan_verify (:3042-3046), et les autres « info » gardent leur rendu. --lan-check affiche le détail complet, comme le Bash.
F1.b : rubrique Renovate de --verify (verify.go:429-436) alignée sur renovate_base_failles (:4606-4627) et sur son appel (:4713-4721). Base inconnue (renovate présent, osv_db absent) : réserve en attente. current/updated : réussi, avec version, âge en heures floor((now − (published, sinon installed))/3600) ou « ? », et seuil alert_hours (12 par défaut). kept : avertissement ⚠ puis réussi « utilisable … gardée : raison ». Autre statut : en attente, avec raison et conséquence. Témoin en alerte avec last_status = stale-db : la base n’est pas évaluée. Mêmes textes que le Bash.
F1.c : rappel des mots de passe par défaut. Même condition (FORGEJO_ADMIN_PASSWORD = ChangeMe123! ou SONAR_ADMIN_PASSWORD = SonarChangeMe123!) et mêmes trois lignes que print_summary (:5452-5458). Ajoute-le à chaque résumé Go qui correspond à un appel de print_summary : fin d’installation, finalisation (y compris son échec, :5983), vérification.
F1.d : relis les neuf familles de --verify portées avant le dernier lot (liste dans plan.md, « Clôture ») contre leurs fonctions Bash. Corrige toute condition non vérifiée, tout statut différent et tout élément d’information absent, selon le critère de comparaison de plan.md. Ce critère demande le même statut et les mêmes éléments d’information : objet nommé, valeur, seuil, date, cause, geste conseillé. La rédaction peut différer. Seul le geste conseillé qui nomme un ancien script n’est pas exigé. Traite au minimum les écarts déjà visibles dans verify-bash.log face à verify-go.log de la réception 0d6d5c50, listés dans plan.md. Pour chaque protection de branche, dis dans le fil si le Go vérifiait moins de conditions ou l’affichait seulement moins, et corrige dans les deux cas. Ajoute au fil la table famille → fonction Bash → fonction Go → écarts corrigés.
F1.e : corrige chaque écart Hnn de parite-hors-lot.md, H54 compris, avec la même méthode. Un test peut couvrir plusieurs écarts d’une même commande s’il échoue pour chacun.
Sous-lots : fais-les dans l’ordre du tableau « Sous-lots de F1 ». Pour chacun : commits, contrôles, contre-épreuves, puis une entrée au fil qui nomme le sous-lot et liste chaque Hnn avec « corrigé », son test et son commit, ou « non corrigé » avec sa cause. Aucun Hnn ne disparaît sans l’un de ces deux états. Un sous-lot n’est pas fini tant que son entrée n’est pas au fil.
Un effet de la référence absent du Go est un défaut à corriger (table-parite.md §1.7), pas une question. Seul ce qui ne peut pas être porté sans contredire une décision du ticket se suspend et se consigne pour la supervision.

Tests, pour chaque point. Écris un test Go dans le paquet concerné. Pour le pare-feu, ses doublures suivent code/tests/test_lan.sh:424-447 : inactif, actif avec « ad hoc », actif avec certificat, signature illisible. Ajoute un cas de contrat joué sur les deux cibles, la référence Python d’abord : test_c120_lan_check_and_verify_report_the_macos_firewall (faux socketfilterfw par MCA_SOCKETFILTERFW, faux lsof, ps et codesign dans le bin/ du cas) ; test_c114_verify_reports_the_osv_database_state (inconnu, kept, absent, stale-db) ; test_c113_c114_summaries_remind_default_admin_passwords. Contre-épreuve : dans une copie jetable de 0d6d5c50 où seuls les tests sont ajoutés, chaque test échoue sur son assertion, ni compilation ni doublure absente, puis passe sur ton commit. Journal : .local/state/mca389-reception-<SHA_FINAL>/contre-epreuves-f1.log.

Contrôles, depuis code/ : go vet ./... ; go test -race -count=1 sur les paquets actifs de internal/check/checkall.go ; golangci-lint run ./... ; tous à EXIT=0. Contrats sur les deux cibles avec des binaires fabriqués hors du kit : clone jetable dans /tmp au SHA candidat, cp -cR de .local/go-cache du dossier principal, (cd code && GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0 GOMODCACHE=$PWD/../.local/go-cache GOPATH=$PWD/../.local/go-path go run ./cmd/mca-build), copie des six fichiers *-image.ref du kit dans son .local/bin/mca-go/, puis MCA_CONTRACT_GO_DIR=<ce dossier>. Sélection : les 25 tests de contracts-go.log de la réception 0d6d5c50, test_c120_day0_update_hosts_and_lan_check, les cas existants des commandes touchées par F1.d et F1.e, et tes nouveaux cas. Attendu : Go sans échec ni saut inattendu, Python sans échec, sauts limités aux cas propres au Go.

Règles :
- Un sujet = un commit « MCA-389 : … » de 72 caractères au plus, poussé aussitôt sur mca-389-tube-migration. À tout arrêt, commit et push, le non vérifié en « WIP, non validé » sur la branche ; git status --short et git log @{u}.. vides.
- Ni bin/check_all.sh, ni cluster dans ce lot.
- Si la réalité contredit le plan, suspends le geste concerné et consigne pour la supervision le comportement observé, sa preuve et l’instruction en cause.
- Le fil s’écrit à la fin de chaque sous-lot et à tout arrêt, sur main : `## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution)`, commande → résultat. Notes de travail : .local/state/mca389-f1-notes.txt.

Les points F1.a à F1.d appartiennent au sous-lot F1-4. Vérifiable à la fin de chaque sous-lot, sur son périmètre : commits F1 poussés ; contre-epreuves-f1.log ; journaux vet, race, lint et contrats sous .local/state/mca389-reception-<SHA_FINAL>/ ; entrée du fil.

Puis rends un compte rendu en français : commits, vérifié ou non, chaque fichier modifié et pourquoi. En exécution enchaînée, passe au sous-lot suivant après les contrôles ci-dessous, rejoués par toi ; passe à F2 seulement quand les six sous-lots sont reçus et F0-bis terminé. Si F0-bis n’est pas terminé, arrête-toi après F1-5 et dis-le.
```

Vérification du superviseur :
1. `git log --oneline 0d6d5c50..origin/mca-389-tube-migration` → seulement des commits F1 `MCA-389 : …`.
2. `git diff --stat 0d6d5c50 origin/mca-389-tube-migration` → seulement les fichiers Go des points F1.a à F1.e, leurs tests, et les nouveaux cas et doublures de `code/tests/contract/`. Chaque fichier se rattache à un point du fil.
3. `git diff --name-status origin/main...origin/mca-389-tube-migration -- bin code/mca code/mca_controller.py code/mca_core.py code/forgejo_restore.py config code/gitops docs legacy` → vide.
4. `git diff 0d6d5c50 origin/mca-389-tube-migration -- 'code/**/*.go' | grep '^+' | grep -cE 'map\[string\](any|interface\{\})|//nolint|internal/(pyjson|pyval|pycompat)|internal/tools/(gitopsimages|gitopstoken|uicandidate|uitimeout)|internal/acceptance/uiproof'` → `0`.
5. `contre-epreuves-f1.log` → chaque test en échec sur `0d6d5c50` par son assertion, puis vert sur le candidat.
6. Relire le diff face aux lignes Bash citées : mêmes statuts, mêmes textes, mêmes conditions.
7. Journaux `vet`, `race`, `lint` → `EXIT=0` ; contrats → Go sans échec, Python sans échec, sauts seulement propres au Go.

#### Sous-lots de F1

| Sous-lot | Contenu de `parite-hors-lot.md` | Pourquoi dans cet ordre |
|---|---|---|
| F1-1 | H01 à H16, H60 à H64, H142, H253 (relevé à la réception) | données et garde-fous : sauvegarde, restauration, destruction, propriété, adoption |
| F1-2 | H17 à H56 | arrêt, démarrage, Pause, Production, état, reprise des adresses, H54 (tunnel et écouteur du réseau local) compris |
| F1-3 | H57 à H59, H65 à H98, H143, H144 | modes du Day-0 et gouvernance |
| F1-4 | H99 à H121, F1.a à F1.d | vérification, pare-feu, base des failles, mots de passe |
| F1-5 | H122 à H141 (H127, clé de MCA refusée : décision 45.3, comme la version Bash) | désinstallation, installation (étapes 1 à 7 comprises), cache d’images, contrôles |
| F1-6 | H145 à H252 de F0-bis, hors H162 (refus conservé sur le slave, Option A) | F0-bis reçu (`63af257e`) |

Preuve de H127 (installation d’un Mac neuf : Homebrew, outils, moteur, oMLX, modèle) : sur doublures au banc, sans rien installer sur le Mac. La preuve réelle sur un Mac neuf est notée « non prouvée », avec sa cause. H54 : la preuve à deux Mac se fait sur doublures si aucun second Mac n’est disponible, et se note de même.

F2 ne commence qu’après les six sous-lots reçus et la liste « non relu » de `parite-hors-lot.md` vidée.

### F2 — Fabrication finale unique, contrats sur le kit et contrôle Go isolé

**Prérequis.** F1 reçu ; `git -C /Users/fire/code/projects/arm/mca status --short` vide ; `git -C /Users/fire/code/projects/arm/mca rev-parse HEAD` → `<SHA_FINAL>` après `git pull --ff-only`.

```text
Tu es l’IA d’exécution d’MCA-389, lot F2 de la clôture : fabrication finale unique et contrôles automatiques sur le kit distribué. Tu travailles seul, au premier plan.

Dossier : /Users/fire/code/projects/arm/mca, branche mca-389-tube-migration à <SHA_FINAL>, arbre propre. Lis d’abord la section « Clôture » de plan.md et de supervision.md sur main (interdits compris).

Accord de l’utilisateur : « <citation exacte> ».

1. Relève kiac get clusters et container ls -a dans inventaire-avant-fabrication.log. Ne lance ni container system stop ni restart.
2. Depuis code/, avec GOFLAGS=-mod=readonly GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0 GOMODCACHE=$PWD/../.local/go-cache GOPATH=$PWD/../.local/go-path : go run ./cmd/mca-build -images (build-images.log), puis go run ./cmd/mca-build -verify (build-verify.log). Les deux rendent EXIT=0. Fais-le une seule fois. En cas d’échec, arrête-toi et consigne-le, sans relancer.
3. Relève kiac get clusters et container ls -a dans inventaire-apres-fabrication.log : les deux nœuds kiac-mca-cluster-* sont présents et en marche. Pour les 54 exécutables de .local/bin/mca-go/*/, go version -m doit donner vcs.revision=<SHA_FINAL> et vcs.modified=false (kit-revisions.log, avec le décompte). Les six fichiers *-image.ref doivent nommer des images présentes dans container image ls.
4. Depuis code/ : go vet ./... ; go test -race -count=1 sur les paquets actifs ; golangci-lint run ./... ; tous à EXIT=0 (vet.log, race.log, lint.log).
5. Contrats sur le kit, sans MCA_CONTRACT_GO_DIR, puis sur Python, avec la sélection du lot F1 : contracts-go.log et contracts-python.log. Attendu : Go sans échec ni saut inattendu, Python sans échec, sauts limités aux cas propres au Go.
6. mca-check --all avec le binaire du kit, dans un clone détaché de <SHA_FINAL> purgé de ses .py. Suis la procédure de check-go.log de la réception 0d6d5c50 : compte de .py avant et après (0), refus de python3 par sandbox-exec (71), TOUS LES CONTRÔLES SONT VERTS, EXIT=0. Journal : check-go.log. Ne le lance jamais en même temps que bin/check_all.sh, car leurs délais se gênent (essai concurrent du 30/11).

Journaux dans .local/state/mca389-reception-<SHA_FINAL>/, avec l’en-tête de supervision.md. Règles de commit, d’arrêt et de fil : celles du lot F1. Aucun commit de code n’est attendu.

Puis rends un compte rendu en français. En exécution enchaînée, passe à F3 après les contrôles ci-dessous.
```

Vérification du superviseur :
1. `kit-revisions.log` → `54` exécutables à `vcs.revision=<SHA_FINAL>`, `vcs.modified=false` ; aucun autre SHA.
2. `build-images.log` et `build-verify.log` → `EXIT=0`, une seule fabrication horodatée.
3. `inventaire-avant-fabrication.log` et `inventaire-apres-fabrication.log` → nœuds d’`mca-cluster` présents avant et après.
4. `vet.log`, `race.log`, `lint.log`, `check-go.log` → `EXIT=0` ; `check-go.log` → binaire du kit à `<SHA_FINAL>`, `PY_COUNT_BEFORE=0`, `PY_COUNT_AFTER=0`, `PYTHON_DENIAL_EXIT=71`.
5. `contracts-go.log` → aucun `MCA_CONTRACT_GO_DIR`, rapport « images : go », aucun échec ; `contracts-python.log` → aucun échec.

### F3 — Preuves réelles ciblées sur le kit final

**Prérequis.** F2 reçu. Skill `cluster-health` jouée, résultat dans `health-avant.log`. Plateforme en Pause, deux nœuds `Ready`, huit applications Argo CD `Synced/Healthy`.

```text
Tu es l’IA d’exécution d’MCA-389, lot F3 de la clôture : preuves réelles des seuls parcours modifiés depuis leur dernière preuve (MCA-350), avec le kit distribué. Tu travailles seul, au premier plan.

Dossier : /Users/fire/code/projects/arm/mca à <SHA_FINAL>. Cluster : mca-cluster, kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache. Programme Go : /Users/fire/code/projects/arm/mca/.local/bin/mca-go/darwin-arm64/mca-platform. Lis d’abord la section « Clôture » de plan.md et de supervision.md sur main.

Accord de l’utilisateur : « <citation exacte> ». Il couvre les vérifications, l’essai à blanc Renovate et leurs remises en état.

Avant tout geste, vérifie que git diff --stat 0d6d5c50 <SHA_FINAL> -- code/ ne touche que les fichiers de F1. Sinon, arrête-toi et consigne. Chaque journal porte l’en-tête de supervision.md, le chemin du programme et son go version -m.
1. Vérification sur le même état, V01 à V09 et F1. Reprends les cinq empreintes de verify-same-state.log de la réception 0d6d5c50 : ConfigMaps mca-projects, mca-validated-projects et renovate-config, CronJob renovate, Deployment mca-controller. Relève-les, lance mca-platform day0 --verify, relève-les de nouveau, lance bin/mca-init-day0-kiac_mca.sh --verify, puis relève-les une dernière fois. Journaux : verify-go.log, verify-bash.log, verify-same-state.log (empreintes égales, aucun pod de sonde restant). Attendu : même verdict et même code de sortie. Chaque ligne du Bash (réussite, réserve, avertissement, information, échec) a son équivalent Go selon le critère de comparaison de plan.md : même statut et mêmes éléments d’information, rédaction libre, geste conseillé nommant un ancien script excepté. Un écart restant est un défaut : arrête-toi et consigne-le pour la supervision. Écris la comparaison ligne à ligne dans verify-comparaison.log.
2. Réseau local, F1.a. Lance mca-platform day0 --lan-check, puis bin/mca-init-day0-kiac_mca.sh --lan-check (lan-check-go.log, lan-check-bash.log). Attendu : même élément « pare-feu », même statut et même verdict, quel que soit l’état réel du pare-feu du Mac.
3. P06. Lance mca-platform day0 --renovate-preflight, puis bin/mca-init-day0-kiac_mca.sh --renovate-preflight, sur le CronJob tel qu’il est en service : aucune injection d’image et aucun changement de l’auto-réparation Argo CD. Avant, entre les deux et après, relève l’empreinte jq -S de renovate-config, celle de .spec du CronJob renovate, le contenu d’mca-validated-projects et les Jobs de son namespace. Journal : renovate-preflight.log. Attendu pour chaque passage : code 0 et « pic mémoire N Mi < 3584 Mi » avec N > 0, ou « pic mémoire non mesuré (metrics-server indisponible), code de sortie 0 », jamais « 0 Mi ». Empreintes égales avant et après, aucun Job restant. Si Go refuse ou diverge du Bash, arrête-toi, remets en état et consigne.
4. O01, parce que le diagnostic lit la collecte LAN. Lance mca-platform platform diagnose --json depuis une copie du dépôt purgée de ses .sh et .py (SCRIPT_COUNT=0), avec une copie du kit, selon la procédure de diagnostic-corrige.log de la réception 0d6d5c50, dossier de la plateforme /Users/fire/code/projects/arm/mca. Journal : diagnostic-final.log. Attendu : code 0, "complet": true, verdict autre que PANNE, couche réseau local avec l’élément pare-feu.
5. Fin : état trouvé rétabli (Pause, empreintes du départ), skill cluster-health de nouveau (health-apres.log) : deux nœuds Ready, huit applications Synced/Healthy, Forgejo en HTTP 200.
Ne rejoue ni P01 à P05, ni M01 à M03, ni O02, ni G01 et G02, sauf si F1 a touché leur code (MCA-350). Pour toute autre commande touchée par F1.d ou F1.e, le superviseur ajoute avant F3, dans le fil, la liste des passages réels Go puis Bash à faire. Il respecte pour cela AGENTS.md §2 : rien de ce qui y est interdit sans la demande de l’utilisateur, restauration seulement sur une sauvegarde prise juste avant dans /tmp. Fais ces passages.

Journaux dans .local/state/mca389-reception-<SHA_FINAL>/. Règles de commit, d’arrêt et de fil : celles du lot F1, avec les modifications temporaires du cluster et leur annulation au fil.

Puis rends un compte rendu en français. En exécution enchaînée, passe à F4 après les contrôles ci-dessous.
```

Vérification du superviseur :
1. En-têtes de `verify-go.log`, `lan-check-go.log`, `renovate-preflight.log` et `diagnostic-final.log` → chemin du kit et `vcs.revision=<SHA_FINAL>`.
2. `verify-same-state.log` → `même état=True`, `sondes restantes=[]` pour les deux passages ; même code de sortie ; `verify-comparaison.log` → aucune information du Bash absente du Go hors des écarts admis.
3. `lan-check-*.log` → élément « pare-feu » équivalent.
4. `renovate-preflight.log` → aucun « 0 Mi » ; codes 0 ; empreintes égales ; aucun Job restant.
5. `diagnostic-final.log` → `SCRIPT_COUNT=0`, `"complet": true`, verdict autre que `PANNE`.
6. `health-apres.log` → état trouvé rétabli.

### F4 — Contrôle complet, suivi et arrêt avant fusion

**Prérequis.** F3 reçu ; aucun autre contrôle en cours sur le Mac.

```text
Tu es l’IA d’exécution d’MCA-389, lot F4 de la clôture : contrôle complet sur le SHA final, suivi, puis arrêt avant fusion. Tu travailles seul, au premier plan.

Dossier : /Users/fire/code/projects/arm/mca à <SHA_FINAL>, arbre propre. Suivi : ton clone de main dans /tmp. Lis d’abord la section « Clôture » de plan.md et de supervision.md sur main.

Accord de l’utilisateur : « <citation exacte> ».

1. Lance bin/check_all.sh complet dans le dossier principal, seul sur le Mac, avec son fichier d’état jetable comme à la réception 0d6d5c50. Journal check-bash.log : SHA complet et pwd en tête, Ran N tests puis OK, TOUS LES CONTRÔLES SONT VERTS, EXIT=0. Avant de le lancer, vérifie que l’image locale du contrôleur attendue par test_gitops_yaml existe, comme le 30/11.
2. Dans le clone de suivi : python3 code/mca/tools/check_project_rules.py → CONFORMES.
3. Suivi sur main, dans un seul commit « MCA-389 : … » poussé :
   - comments.md : une entrée avec chaque preuve de F1 à F4, sous la forme commande → résultat, avec SHA, programme et journal ;
   - commands.md : candidat <SHA_FINAL> ; mise à jour de day0-verify, day0-lan-check et day0-renovate-preflight ; écarts admis par 41.2 ou 42.2 le cas échéant ;
   - issue.md : cocher les cases 46 et 47 seulement si toutes les preuves de F1 à F4 sont vertes ; mettre à jour le paragraphe d’état. Ne déplace pas l’issue et ne retire pas « in progress » : c’est F5.
4. Arrête-toi. Présente <SHA_FINAL>, le bilan et la commande de fusion proposée, sans la lancer : depuis un main à jour, git merge --no-ff origin/mca-389-tube-migration.

Règles de commit, d’arrêt et de fil : celles du lot F1. git status --short et git log @{u}.. vides dans les deux dossiers.
```

Vérification du superviseur :
1. `check-bash.log` → `<SHA_FINAL>` et `/Users/fire/code/projects/arm/mca` en tête, `TOUS LES CONTRÔLES SONT VERTS`, `EXIT=0`.
2. `check_project_rules.py` → `CONFORMES`.
3. Cases 46 et 47 cochées seulement si chaque preuve de F1 à F3 est dans le fil ; `commands.md` à `<SHA_FINAL>`.
4. `git -C /Users/fire/code/projects/arm/mca status --short` et `git log @{u}..` vides ; même chose dans le clone de suivi.

### F5 — Fusion et clôture (accord de fusion explicite seulement)

**Prérequis.** F4 reçu ; accord de l’utilisateur cité mot pour mot, par exemple « fusionne MCA-389 » ; réponse à la question 43.

1. Dans un clone de suivi à jour : `git fetch origin`, puis vérifier `git rev-parse origin/mca-389-tube-migration` → `<SHA_FINAL>`. Lancer `git merge --no-ff origin/mca-389-tube-migration -m "MCA-389 : fusionner la version Go (tube migration)"`, puis `git push origin main`.
2. `git diff <SHA_FINAL> origin/main -- code bin config` → vide : le code fusionné est celui qui a été contrôlé, et rien n’est rejoué (MCA-350, `main` n’a changé aucun de ces chemins depuis la base).
3. Si 43.1 : un commit de documentation ajoute `docs/manuals/commands/go-version.md` et une ligne de renvoi dans `README.md`, contrôlés par `doc-check`, sans test de code. Contenu : fabriquer le kit, emplacement des programmes, lancer la console Go, équivalents Go des 62 commandes du périmètre, passage d’une version à l’autre processus par processus, limites (partie « Tests », bascule entre deux plateformes, décision 40.1).
4. Retirer `in progress`, puis déplacer `issues/present/0389` vers `issues/past/0389` dans un commit à lui seul (skill `issue-workflow`). Pousser.
5. Supprimer la branche fusionnée : `git push origin --delete mca-389-tube-migration`. Puis, dans le dossier principal, arbre propre : `git checkout main && git pull --ff-only` et `git branch -d mca-389-tube-migration`. Si l’avance rapide échoue, arrêter et consigner. La branche `mca-404-tests-go` reste intacte.
6. `git ls-remote --heads origin mca-389-tube-migration` → vide ; `git status --short` et `git log @{u}..` vides ; compte rendu.


### F3-M02 — Preuve réelle de M02 sur `0f00e400` (décision 46.1, 2026-12-01)

Ce lot apporte la dernière preuve réelle du ticket : M02, la reprise d’un projet arrêté par `day0 --resume-project` en version Go, jusqu’à la remise en production au même digest. Le 1er décembre, l’essai s’est arrêté à son précontrôle à cause des PR ouvertes nº 2 et nº 3 de demo-app (`comments.md`, entrée « 2026-12-01 14:06 »). La décision 46.1 (`design.md`, question 46) les fait fermer sans fusion pendant l’essai, puis rouvrir à la fin. Le candidat ne change pas : aucune fabrication, aucun contrat ni `bin/check_all.sh` à rejouer, puisque F2 et F4 sont reçus sur ce même SHA (MCA-350).

**Façon de confier.** Session ouverte par l’utilisateur, qui y colle le prompt ci-dessous : l’essai dure de 30 à 45 minutes, avec de longues attentes. Aucun geste de l’utilisateur n’est prévu, sauf si `/etc/hosts` ne pointe plus vers la passerelle (point 0).

**Correction du 2026-12-01 après la tentative de 15:35.** Le premier prompt lançait `cluster.py` depuis `$B`, dans le dépôt : le contrat temporaire y aurait été écrit et `m02.py` l’aurait refusé (« La copie de contrat doit être extérieure au dépôt »). L’exécuteur l’a vu avant tout geste. Le lot lance désormais une copie conforme du harnais depuis `/tmp` (point 1 bis), comme le premier essai, et met de côté les relevés de la tentative.

**Prérequis vérifiés par le superviseur.** `git rev-parse origin/mca-389-tube-migration` → `0f00e4005c3ea309ff1ecff9448143197207bf21`. Restauration C-145 reçue (`comments.md`, « 2026-12-01 15:04 »). Décision 46.1 écrite dans `design.md`. Plateforme en Pause, deux nœuds `Ready`, huit applications `Synced/Healthy` (relevé du 2026-12-01 vers 15:15).

**Message de lancement**, à coller par l’utilisateur en tête du prompt :

```text
J’autorise l’exécution du lot F3-M02 d’MCA-389 (supervision.md), avec ma décision 46.1 (« Question 1 = a »), et rien d’autre.
```

**Prompt de l’exécuteur :**

```text
Tu es l’IA d’exécution d’MCA-389 (tube migration), lot F3-M02 : preuve réelle de M02 sur le candidat 0f00e4005c3ea309ff1ecff9448143197207bf21. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu’ils soient.

Accord de l’utilisateur, à citer mot pour mot au fil : le message de lancement qui précède ce prompt. Décision : 46.1, « Question 1 = a » (design.md, question 46).

Dossiers. R=/Users/fire/code/projects/arm/mca, branche mca-389-tube-migration, à 0f00e4005c3ea309ff1ecff9448143197207bf21 : tu n’y modifies aucun fichier suivi par git, tu y lances le kit et le harnais. J=$R/.local/state/mca389-reception-0f00e4005c3ea309ff1ecff9448143197207bf21 (journaux). B=$J/banc (harnais de la réception, à ne pas modifier ni lancer sur place). H=/tmp/mca389-f3m02-banc (ta copie du harnais, hors du dépôt : m02.py refuse un contrat temporaire placé dans le dépôt, et cluster.py place ce contrat dans le dossier d’où il est lancé, H/project/projects.yaml). K=$R/.local/bin/mca-go/darwin-arm64 (kit). Suivi : ton propre clone de main, /tmp/mca-389-m02-exec-main, cloné depuis https://github.com/brainztorm/mca.git et remis à jour par git pull --ff-only avant d’écrire. Tu ne lis et n’écris que dans ces dossiers et dans /tmp. Toutes les commandes du cluster se lancent depuis $R.

À lire d’abord : AGENTS.md ; PROJECT_RULES.md §4 ; skill cluster-health ; sur main, issues/present/0389/supervision.md (« Interdits de tous les lots » et ce lot), design.md question 46, comments.md entrées « 2026-12-01 14:06 » et « 2026-12-01 15:04 », table-parite.md ligne M02 ; $B/m02.py (dont Bench.__init__ et verify_other) et $B/cluster.py (fonction add_remove) en entier.

Déroulé. Chaque journal commence par le SHA complet, pwd, la date UTC et « MacStudio1 / mca-cluster-context ».

0. Avant tout relevé, mets de côté ceux de la tentative arrêtée au précontrôle (2026-12-01 15:35), que ce lot réécrirait : mkdir $J/f3-m02-tentative-1 && mv $J/health-avant-m02.log $J/health-apres-m02.log $J/m02-prs-avant.json $J/f3-m02-tentative-1/ ; ls $J/f3-m02-tentative-1 → 3 fichiers. Contrôles de départ, sans rien changer. git -C $R status --short → vide ; git -C $R rev-parse HEAD → 0f00e4005c3ea309ff1ecff9448143197207bf21 ; go version -m $K/mca-platform → vcs.revision=0f00e400… et vcs.modified=false ; shasum -a 256 $B/m02.py → 5629b482c1c8674bc8c1772955e6d496be664a42c83aa41e7b620df9355be83a ; test -s $R/.local/secrets/mca.secrets.env && echo present → aucune sortie (si « present » : arrête-toi, ne lis pas ce fichier, consigne). Skill cluster-health, résultat dans $J/health-avant-m02.log : Pause, CronJob mca-system/renovate suspendu, deux nœuds Ready, huit applications Synced/Healthy, aucun pod en anomalie, http://forgejo.local/api/v1/version → 200, http://forgejo.local/api/v1/repos/ci-admin/demo-vuln → 404. Si la plateforme est arrêtée : bin/platform_mca.sh start, puis bin/mca-init-day0-kiac_mca.sh --update-hosts si Forgejo ne répond plus par forgejo.local (geste de l’utilisateur avec son mot de passe : donne-lui cette commande exacte et attends). Un écart non couvert ici : arrête-toi et consigne.

1. Mise de côté des journaux du premier essai, que le harnais réécrit : mkdir $J/m02-essai-1 && cp -p $J/c145-bash-add-go-remove-*.log $J/m02-projet-non-arrete-*.log $J/m02-repromotion.log $J/m02-essai-1/ ; ls $J/m02-essai-1 → 8 fichiers.

1 bis. Copie du harnais hors du dépôt, avant tout geste sur Forgejo. test -e /tmp/mca389-f3m02-banc && echo existe → aucune sortie (sinon : arrête-toi et consigne, ne supprime rien). mkdir /tmp/mca389-f3m02-banc && cp -p $B/*.py $B/*.sh $B/*.sb $B/day0-go $B/arch_test.go /tmp/mca389-f3m02-banc/. Contrôles : for f in m02.py cluster.py receive.py add-go.sh day0-go; do cmp $B/$f $H/$f || echo DIFF $f; done → aucune sortie ; test -e $H/project && echo existe → aucune sortie ; python3 -c 'import sys;from pathlib import Path;print(Path(sys.argv[1]).resolve().is_relative_to(Path(sys.argv[2]).resolve()))' $H/project/projects.yaml $R → False. Une autre réponse : arrête-toi et consigne.

2. État de départ de demo-app. $K/mca-acceptance status demo-app --json > $J/m02-demo-app-avant.json. curl -sS --noproxy '*' -m 15 'http://forgejo.local/api/v1/repos/ci-admin/demo-app/pulls?state=open' | python3 -c 'import json,sys;print(json.dumps(sorted([{"number":p["number"],"state":p["state"],"head":p["head"]["sha"],"base":p["base"]["sha"],"branch":p["head"]["ref"]} for p in json.load(sys.stdin)],key=lambda p:p["number"]),indent=1))' > $J/m02-prs-avant.json. Attendu : exactement nº 2 (head 94b2d4aea14e290313ea34562f1c570c86300d6d, branche renovate/npm-non-major-(mca)) et nº 3 (head b4a7fe3a2608ac22f15ead69e053180433f1d655, branche renovate/express-5.x), base ecc27c166ca722077ceff30a368c530a64501619. Sinon, arrête-toi et consigne.

3. Fermeture temporaire des deux PR (décision 46.1). Le fichier de secrets local est absent : Forgejo utilise le mot de passe par défaut de config/mca.secrets.env.example (AGENTS.md, règle n° 4). Ne l’affiche ni ne le journalise jamais. Commande exacte :
( set -a; . "$R/config/mca.secrets.env.example"; set +a; for n in 2 3; do curl -sS --noproxy '*' -m 30 -o /dev/null -w "PR $n %{http_code}\n" -X PATCH -u "ci-admin:$FORGEJO_ADMIN_PASSWORD" -H 'Content-Type: application/json' -d '{"state":"closed"}' "http://forgejo.local/api/v1/repos/ci-admin/demo-app/pulls/$n"; done ) > $J/m02-fermeture-prs.log 2>&1
Attendu : « PR 2 201 » et « PR 3 201 » (200 accepté). Note l’heure de fermeture : à partir d’ici, le point 7 est obligatoire, même après un échec.

4. Attente que demo-app n’ait plus ni PR ouverte ni pipeline en cours, 10 minutes au plus :
for i in $(seq 1 40); do $K/mca-acceptance status demo-app --json > /tmp/mca389-m02-demo-app.json && python3 -c 'import json,sys;d=json.load(open("/tmp/mca389-m02-demo-app.json"));T={"success","failure","error","killed","skipped","declined"};o=[p["numero"] for p in d["pull_requests"] if p["etat"]=="ouverte"];n=[p["numero"] for p in d["pipelines"] if p["statut"] not in T];print("ouvertes",o,"non terminaux",n);sys.exit(0 if not o and not n else 1)' && break; sleep 15; done
Copie la dernière sortie dans $J/m02-demo-app-ferme.log. Au bout des 10 minutes sans succès : point 7, puis arrêt.

5. Essai, une seule fois. Il ajoute demo-vuln par la version Bash, lance m02.py (Renovate filtré, PR de sécurité, fenêtre de Production, retour arrière au digest, reprise Go par day0 --resume-project, remise en production au même digest), puis retire demo-vuln par la version Go. Durée : jusqu’à 40 minutes. Si ton outil coupe une commande au premier plan avant 45 minutes, lance-la en arrière-plan et suis $J/m02-repromotion.log ; ne lance rien d’autre sur le cluster pendant ce temps. Commande exacte, depuis $R :
env -u MCA_ETAT_FICHIER -u MCA_MAC_HOSTS_FILE python3 $H/cluster.py add_remove bash go > $J/m02-orchestration.log 2>&1; echo "EXIT=$?" >> $J/m02-orchestration.log
Attendu : m02-orchestration.log finit par EXIT=0 ; c145-bash-add-go-remove-add.log et c145-bash-add-go-remove-remove.log par EXIT=0 ; m02-repromotion.log contient, dans cet ordre, les preuves « quota local et Job Renovate filtré créés », « PR de sécurité et pipeline retenu », « retour en Pause confirmé », « pod bloqué par le quota de l’essai », « retour arrière prouvé », « même PR repromue avec pod prêt », sans « nettoyage incomplet », puis EXIT=0. Le journal m02-repromotion.log doit nommer le contrat $H/project/projects.yaml (chemin /private/tmp/…). Tu ne modifies ni m02.py ni cluster.py, ni dans $B ni dans $H, et tu ne relances pas l’essai : un second passage demande l’accord du superviseur.

6. En cas d’échec du point 5 uniquement. Ne relance rien. Le harnais remet seul la Pause et retire ses objets ; vérifie-le : $K/mca-platform platform status (Pause), kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n mca-system get cronjob renovate -o jsonpath='{.spec.suspend}' → true. Si la Pause n’est pas revenue : $K/mca-platform platform pause. Si http://forgejo.local/api/v1/repos/ci-admin/demo-vuln ne rend pas 404, retire le projet par la reprise Bash, avec le même contrat temporaire : PROJECTS_CONFIG_FILE=$H/project/projects.yaml CONFIRM_RECETTE=1 bin/acceptance_mca.sh project remove demo-vuln > $J/m02-retrait-reprise-bash.log 2>&1; echo "EXIT=$?" >> $J/m02-retrait-reprise-bash.log. Consigne la dernière preuve atteinte et le message « essai arrêté ». Si la version Go a rendu la main sans attendre la remise en production, ou a rendu 0 sans elle, c’est un défaut de M02 : décris-le avec sa preuve, sans le corriger.

7. Réouverture des deux PR, toujours, que l’essai ait réussi ou non. Le passage de Renovate lancé par la fenêtre de Production a pu supprimer leurs branches : vérifie-les d’abord, en lecture publique.
for b in 'renovate%2Fnpm-non-major-%28mca%29' 'renovate%2Fexpress-5.x'; do curl -sS --noproxy '*' -m 15 -o /dev/null -w "$b %{http_code}\n" "http://forgejo.local/api/v1/repos/ci-admin/demo-app/branches/$b"; done > $J/m02-branches-avant-reouverture.log
Pour chaque branche à 404, et pour elle seule, recrée-la à la tête relevée au point 2 (le commit reste dans Forgejo par refs/pull/N/head), même mot de passe que le point 3 :
( set -a; . "$R/config/mca.secrets.env.example"; set +a; curl -sS --noproxy '*' -m 30 -o /dev/null -w "%{http_code}\n" -X POST -u "ci-admin:$FORGEJO_ADMIN_PASSWORD" -H 'Content-Type: application/json' -d '{"new_branch_name":"<branche en clair>","old_ref_name":"<tête du point 2>"}' "http://forgejo.local/api/v1/repos/ci-admin/demo-app/branches" ) >> $J/m02-branches-recreees.log 2>&1
Valeurs : « renovate/npm-non-major-(mca) » avec 94b2d4aea14e290313ea34562f1c570c86300d6d, « renovate/express-5.x » avec b4a7fe3a2608ac22f15ead69e053180433f1d655. Attendu : 201. Une branche à 200 mais à une autre tête : ne la touche pas, consigne-la et arrête-toi avant de rouvrir.
Puis la commande du point 3 avec -d '{"state":"open"}', sortie dans $J/m02-reouverture-prs.log. Attendu : « PR 2 201 » et « PR 3 201 » (200 accepté). Puis la commande du point 2 avec la sortie dans $J/m02-prs-apres.json ; diff $J/m02-prs-avant.json $J/m02-prs-apres.json → vide. Si une PR ne peut toujours pas être rouverte, ne crée rien d’autre : consigne la réponse de Forgejo et arrête-toi. Relève aussi les commentaires que Renovate a pu ajouter aux deux PR pendant l’essai (GET /api/v1/repos/ci-admin/demo-app/issues/2/comments et /3/comments, lecture publique) dans $J/m02-commentaires-prs.json, sans les supprimer. Enfin $K/mca-acceptance status demo-app --json > $J/m02-demo-app-apres.json, et relève dans le fil l’état des tâches du contrôleur pour les PR 2 et 3, avant (m02-demo-app-avant.json) et après. Ce n’est pas un critère.

8. État rendu. Skill cluster-health, résultat dans $J/health-apres-m02.log : Pause, CronJob renovate suspendu, deux nœuds Ready, huit applications Synced/Healthy, aucun pod en anomalie, ConfigMap mca-system/mca-validated-projects → ["demo-app"], demo-vuln absent (/api/v1/repos/ci-admin/demo-vuln, /api/v1/repos/ci-admin/apps-gitops/contents/bases/demo-vuln et /api/v1/repos/ci-admin/apps-gitops/contents/production/demo-vuln → 404), aucun ResourceQuota ni Job dont le nom commence par mca389- ou renovate-mca389-. git -C $R status --short → vide.

9. Suivi, sur main, depuis /tmp/mca-389-m02-exec-main, un seul commit « MCA-389 : recevoir la preuve réelle de M02 » poussé :
- comments.md : une entrée `## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, exécution)`, un paragraphe par ligne, commande → résultat, avec l’accord cité, le PR et le digest de demo-vuln, les durées, la fermeture et la réouverture des PR de demo-app, l’état rendu et les journaux ;
- commands.md : ligne day0-resume-project et ligne « Effet couvert au banc, limite en réel » du bilan, mises à jour avec le résultat réel à 0f00e400 ;
- issue.md : paragraphe d’état sous les cases. Ne coche aucune case : c’est la réception du superviseur.
Puis python3 code/mca/tools/check_project_rules.py → CONFORMES. Documentation seule : aucun test de code, aucun bin/check_all.sh.

Règles :
- Aucune modification de la branche mca-389-tube-migration ni du code. Les journaux vont dans $J (ignoré par git). Tes notes de travail : $R/.local/state/mca389-f3-m02-notes.txt.
- Interdits : git merge, push --force, reset --hard, stash, restore, checkout -- <fichier>, clean, branch -D, commit --amend, sudo, nouvelle branche git du dépôt MCA, arbre de travail, nouvelle issue, lecture de .local/secrets/ ; container system stop ou restart, kiac delete, bin/reset_mca.sh platform|all, suppression de PVC, RECREATE_CLUSTER, écriture dans .local/offline-images/ ou .local/backups/ ; fusion, fermeture définitive ou suppression de branche d’une PR de demo-app ; tout geste sur un autre projet que demo-vuln et les PR nº 2 et nº 3 de demo-app (seule exception : la recréation, au point 7, d’une de leurs deux branches Forgejo supprimée pendant l’essai).
- À tout arrêt : commit et push du suivi sur main ; git status --short et git log @{u}.. vides dans $R et dans ton clone de suivi, dits au compte rendu.
- Si la réalité contredit ce prompt, suspends le geste concerné, fais les points 6 à 8, puis consigne pour la supervision le comportement observé, sa preuve et l’instruction en cause.

Vérifiable à la fin : $H contenant la copie conforme du harnais et le contrat temporaire, $J/f3-m02-tentative-1/ (3 fichiers), $J/m02-orchestration.log (EXIT=0), $J/m02-repromotion.log (les six preuves, EXIT=0), $J/m02-prs-avant.json identique à $J/m02-prs-apres.json, $J/health-apres-m02.log, $J/m02-essai-1/ (8 fichiers), un commit de suivi poussé sur main, aucun commit sur mca-389-tube-migration.

Puis arrête-toi et rends un compte rendu en français : résultat de M02, ce qui a été vérifié ou non (commande → résultat, journal), chaque fichier modifié et pourquoi, git status et git log @{u}.. vides. Ne commence aucun autre lot.
```

**Vérification du superviseur**, depuis son propre clone de `main` dans `/tmp` et en lecture seule sur `$R` et le cluster :

1. `git -C /Users/fire/code/projects/arm/mca fetch -q origin && git -C /Users/fire/code/projects/arm/mca log --oneline 0f00e4005c3ea309ff1ecff9448143197207bf21..origin/mca-389-tube-migration` → vide ; `git -C /Users/fire/code/projects/arm/mca status --short` → vide.
2. `ls $J/m02-essai-1 | wc -l` → `8` ; `ls $J/f3-m02-tentative-1 | wc -l` → `3` ; `grep -c '/private/tmp/mca389-f3m02-banc/project/projects.yaml' $J/m02-repromotion.log` → au moins `1` ; `cmp` de `m02.py` et `cluster.py` entre `$B` et `/tmp/mca389-f3m02-banc` → identiques.
3. `grep -o '"preuve": "[^"]*"' $J/m02-repromotion.log` → les six preuves du point 5, dans l’ordre, sans « nettoyage incomplet » ni « essai arrêté » ; `tail -1 $J/m02-repromotion.log` → `EXIT=0` ; même `EXIT=0` à la fin de `m02-orchestration.log`, `c145-bash-add-go-remove-add.log` et `c145-bash-add-go-remove-remove.log`.
4. `diff $J/m02-prs-avant.json $J/m02-prs-apres.json` → vide ; `m02-fermeture-prs.log` et `m02-reouverture-prs.log` → deux codes 201 (ou 200) chacun ; `m02-branches-avant-reouverture.log` lu, et `m02-branches-recreees.log` présent seulement pour une branche relevée à 404.
5. En direct : `curl -s 'http://forgejo.local/api/v1/repos/ci-admin/demo-app/pulls?state=open'` → PR 2 et 3, mêmes têtes ; `http://forgejo.local/api/v1/repos/ci-admin/demo-vuln` → 404 ; `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n mca-system get cronjob renovate -o jsonpath='{.spec.suspend}'` → `true` ; `.local/state/mca-etat.json` → `"etat": "pause"` ; huit applications `Synced/Healthy` ; deux nœuds `Ready`.
6. Fil, `commands.md` et paragraphe d’`issue.md` mis à jour ; `python3 code/mca/tools/check_project_rules.py` → `CONFORMES`.
7. Si tout est vert : le superviseur coche les deux dernières cases de `issue.md` dans un commit `MCA-389 : …` sur `main`, écrit sa réception au fil, puis présente à l’utilisateur le bilan et la commande de fusion de F5, sans la lancer. Sinon : constat au fil et, si un choix revient à l’utilisateur, procédure `user-arbitration`.

## Cadre actif — Arbitrage d’accélération 1.1 (2026-11-27)

Par décision du 2026-11-27 (« ok pour 1.1 »), l’ancien déroulé (CR2-B à CR3-C, audit indépendant intermédiaire, T3 à T8, Hypothesis, seuil de 90 % de branches, second banc miroir Go 9) est arrêté et remplacé par quatre blocs séquentiels sur `mca-389-tube-migration` (code Python/Bash existant strictement intact) :

- **Étape 1 — Assainissement du WIP `5f9bec24`** : un seul passage ciblé (`-k`) sur les cas touchés par `5f9bec24` contre Python ; conservation de ce qui passe, correction ou rétablissement additif de ce qui échoue.
- **Bloc A — Images Go, cœur, contrôleur, services et workers (ex-Go 0 à Go 5)** : binaires hors ligne (`darwin/arm64`, `linux/arm64`, `linux/amd64`), images Go (`mca-controller`, `mca-restore`, `mca-worker-repair`, `mca-worker-ui` avec serveur OpenHands épinglé), suppression des appels Python/Bash résiduels dans le code Go et les manifestes, correction des écarts Go (contrôleur, services, workers, C-124 sans Python dans le pod, C-140/C-141). Preuve : 1 passage ciblé (`-k`) sur la cible Go + `go vet ./...` + `go test -race ./...` + `golangci-lint run`.
- **Bloc B — Console sans « Tests », plateforme, Day-0, outils et sonde Linux (ex-Go 6 à Go 8)** : retrait complet de la partie « Tests » de la console Go (décision 24, `tests-perimeter.md` ; lecture d’état d’un test Python et grisage de « Désinstaller » conservés), corrections plateforme / Day-0 / outils (`check-tests.md` §11, noms de ConfigMaps, modes Day-0, zéro délégation Python/Bash), sonde et jalons Linux jouables dans des conteneurs Apple `container` (décision 26, les autres notés « non prouvé » avec leur cause). Preuve : 1 passage ciblé (`-k`) sur la cible Go + `go vet ./...` + `go test -race ./...` + `golangci-lint run` + contrôle zéro `pyjson`/`pyval` dans le périmètre du bloc + traces Linux.
- **Bloc C — 3 suites critiques ciblées et vérification d’ensemble** : ajout sous `code/tests/contract/` des 3 suites critiques manquantes (console Go sans « Tests », autonomie sans `.py`/`.sh`/`.rb` de MCA, interchangeabilité Python ↔ Go processus entier par processus entier), contrôlées par `implementation_nulle.py -k` ; 1 seul passage complet du banc sur Go et 1 seul sur Python ; `go vet ./...`, `go test -race ./...` et `golangci-lint run` verts ; `bin/check_all.sh` vert (`EXIT=0`).
- **Lot C-bis — Pré-Bloc D (décisions 30 et 31 du 2026-11-28 : « 1. 1 oui » et « 2. 1 oui »)** : avant toute mobilisation du Mac pour le Bloc D, intégrer `origin/main` dans `mca-389-tube-migration` (en gardant `comments.md` de `main`), puis corriger les trois familles d’écarts bloquants consignées dans `checkpoint.md` :
  - **C-bis.1 (Sync `main` & contrôle docs)** : fusion `origin/main` → `mca-389-tube-migration` (`comments.md` de `main`), vérification/alignement sur les 3 documents lus par le code (`docs/architecture/controller.md` dont `{pid}`, `docs/manuals/commands/all-commands.md`, `docs/testing/acceptance/user-acceptance-plan.md`).
  - **C-bis.2 (Restauration Forgejo réelle, C-121)** : corriger `/mca-restore` → `/usr/local/bin/mca-restore` (`backup.go`), construire/exporter/injecter `local/mca-restore-go` dans le cache hors ligne et les nœuds `kiac`, et aligner `versions.lock` (`LOCALIMAGE\trestore`) ainsi que le simulateur du banc pour qu’il vérifie le chemin exact dans l’image.
  - **C-bis.3 (Autonomie totale des images Go & binaires OSV/Sonar Gate, C-146 à C-148)** : dans `offline.go` et `day0/config.go`, construire et résoudre sur Mac les images Go autonomes (`controller`, `restore`, `repair-node`, `ui-runner` + embarquement effectif de `mca-osv-refresh` et `mca-sonar-gate`) sans dépendre des fichiers `.py`/`.sh`/`.rb` ni des images locales Python de MCA (`Dockerfile.repair-node` / `Dockerfile.ui-runner` / `Dockerfile.controller`) ; les paquets tiers OpenHands restent installés depuis les bases publiques tierces.
  - **C-bis.4 (Installation Day-0 Go complète sur cluster vierge, C-112/C-148)** : aligner `day0/install.go` sur `bin/mca-init-day0-kiac_mca.sh` pour un cluster vierge : déploiement réel de Forgejo + HTTPRoute + attente API, création des vrais comptes (`mca-controller`, `renovate-bot`) et jetons API + secret `omlx-credentials` dans `mca-system` et `mca-workers`, déploiement complet d’`mca-controller` (env, PVC/volume d’état, `Service`, `ServiceAccount`/RBAC, sondes) et des vrais `ApplicationSet` (ou synchronisation Argo CD réelle de la gouvernance/Woodpecker/SonarQube avant `initSonarQube`), zéro jeton factice en dur.
  - **C-bis.5 (Renforcement du banc & réception C-bis)** : renforcer C-121 et C-146 à C-148 pour empêcher le retour de ces faux verts, rejouer la validation ciblée + `mca-check` + `bin/check_all.sh` (`EXIT=0`), vérifier l’intangibilité Python/Bash et le zéro `pyjson`/`pyval`/`pycompat`, puis recocher la case d’autonomie et s’arrêter proprement avant le Bloc D.
  - *Orchestration recommandée (Gemini 4 NEON et Hydrogène uniquement)* : **Superviseur** = Gemini 4 NEON (effort élevé : découpage, fusion `origin/main`, intégration, relecture anti-contournement, publication) ; **C-bis.1 & C-bis.2** = Hydrogène (effort moyen) ; **C-bis.3** = Gemini 4 NEON (effort moyen) ou Hydrogène (effort élevé) pour les Dockerfiles autonomes et le raccordement `offline.go`/`mca-build` ; **C-bis.4** = Gemini 4 NEON (effort élevé : parité Day-0 complet sur cluster vierge) ; **C-bis.5** = Hydrogène (effort moyen/élevé pour les tests ciblés) puis validation finale par le superviseur Gemini 4 NEON.
- **Bloc D — Preuves réelles sur Mac (hors accord 1.1 initial, soumis à feu vert explicite après réception de C-bis)** : interchangeabilité réelle (C-145) et cycle de vie complet 100 % Go sur Mac (`plan.md` §6), avec preuves OpenHands réelles (réparation + inspection d’interface via PR d’infra activant `ui.ai`) intégrées à l’étape 3 (décision 31).

**Règles allégées (décision 1.1) :** zéro 3× pytest répété (1 passage ciblé par bloc, 1 passage complet Python + Go en Bloc C) ; zéro double rejeu systématique par la supervision (vérification `git rev-parse`, `git diff` d’intégrité Python/Bash, relecture du diff et des traces ; rejeu seulement sur doute réel ou bilan Bloc C) ; zéro recalcul de base `9c4b3202` ; `implementation_nulle.py -k` uniquement sur les 3 nouvelles suites du Bloc C ; zéro audit indépendant intermédiaire. Les sections ci-dessous (ancien découpage CR/T/Go 0..9) restent comme référence technique des contrats et ne priment plus sur ce cadre.

### Encadrement Go idiomatique et garde-fous qualité (décision de l’utilisateur, 2026-11-27)

1. **Parité strictement fonctionnelle, jamais sur le style interne du code.** Le choix de Go est motivé par le typage fort et la maintenabilité. La parité attendue porte uniquement sur les comportements observables et les contrats/formats externes (HTTP, GitOps, `state.json`, reprise C-141, interchangeabilité C-145, sans toucher au Python/Bash).
2. **Éradication de l’émulation Python dynamique dans le domaine Go actif.** Sur la branche `mca-389-tube-migration` (`a04ee568`), 56 fichiers Go emploient `*pyjson.Dict` / `pyval.Eq` / `pyGet`. Dans tout le **périmètre Go actif** :
   - **Bloc A** (`internal/core`, `internal/controller`, `internal/restore`, `internal/osvrefresh`, `internal/sonargate`, `internal/worker`, `internal/llmpreflight`, `internal/uitest`, `cmd/mca-core`, `cmd/mca-controller`, `cmd/mca-restore`) : remplacer `pyjson`/`pyval`/`pycompat` par de vraies `struct` Go typées (`Contract`, `Task`, `Promotion`, `State`, etc.) et des **types nommés d’états** (`type TaskState string` pour les 16 états de tâche, `type PromotionState string` pour les jalons de reprise, etc.) avec constantes typées et `switch` contrôlés par `exhaustive`.
   - **Bloc B** (`internal/platform`, et les paquets dans le périmètre de `internal/tools` et `internal/acceptance`) : remplacer `pyjson`/`pyval`/`pycompat` par des `struct` Go typées dédiées.
   - **Anti-contournement (obligatoire en relecture de diff) :** il est **interdit** de remplacer `*pyjson.Dict` par un `map[string]any` fourre-tout dans la logique métier. La sérialisation JSON exacte (`state.json`, `core.to_yaml`) et la préservation des clés inconnues (`Extra map[string]json.RawMessage` ou équivalent local) restent **strictement confinées à la frontière de persistance** (`internal/store` / codec dédié).
   - **Respect de la décision 25 :** les fichiers/paquets Go déjà présents qui servent **uniquement** à la partie « Tests » exclue (`tests-perimeter.md` §1) restent gelés sans modification ; les lister dans les `exclusions` de `code/.golangci.yml` pour ne pas avoir à les retoucher.
3. **Configuration et installation de `golangci-lint` (autorisée le 2026-11-27).** Versionner `code/.golangci.yml` activant au minimum :
   - `errcheck` et `errorlint` (aucune erreur silencieusement ignorée, comparaisons `errors.Is`/`errors.As`),
   - `bodyclose` (aucune fuite de `http.Response.Body`),
   - `exhaustive` (vérification d’exhaustivité des `switch` sur les types d’états nommés, avec `default-signifies-exhaustive: false` ou contrôle strict des transitions critiques).
   L’installation de `golangci-lint` sur le poste de développement est explicitement autorisée par l’utilisateur (outil de dev uniquement, jamais embarqué dans les binaires livrés ; les binaires produits restent compilés hors ligne en `CGO_ENABLED=0`).
4. **Quatre contrôles qualité Go obligatoires à chaque réception de bloc (Blocs A, B et C)**, consignés dans `comments.md` :
   - `cd code && go vet ./...` → `EXIT=0` ;
   - `cd code && go test -race ./...` → `EXIT=0` ;
   - `cd code && golangci-lint run ./...` → `EXIT=0` (sur le périmètre du bloc puis sur tout le périmètre actif au Bloc C ; aucun `//nolint` massif de contournement) ;
   - contrôle d’éradication dans le domaine actif : `grep -rnE 'internal/(pyjson|pyval|pycompat)' code/internal/core code/internal/controller code/internal/restore code/internal/osvrefresh code/internal/sonargate code/internal/worker code/internal/llmpreflight code/internal/uitest code/cmd/mca-core code/cmd/mca-controller code/cmd/mca-restore` → **vide** dès fin Bloc A (puis étendu à `code/internal/platform` et aux paquets dans le périmètre de `internal/tools` et `internal/acceptance` à la fin du Bloc B), accompagné d’une relecture ciblée vérifiant l’absence de `map[string]any` fourre-tout et la présence des types nommés `TaskState`/`PromotionState`.
5. **Dimensionnement recommandé des agents en supervision orchestrée :**
   - **Superviseur** : modèle de pointe (Opus / Pro), découpage fin en sous-lots, vérification des commandes de preuve, relecture de diff anti-contournement, publication sur `main`.
   - **Exécuteur de refonte typage fort cœur + contrôleur (`internal/core`, `internal/controller`, `internal/store`)** : modèle de pointe ou fort à **effort élevé** (machine à états, 5 jalons de reprise `C-141`, compatibilité JSON en bordure).
   - **Exécuteur Go courant (services, workers, images, plateforme, console sans « Tests », outils)** : modèle intermédiaire/fort (ex. Sonnet à effort élevé), un sous-lot cohérent à la fois.
   - **Exécuteur Tests/Contrats (Bloc C : 3 suites critiques + `implementation_nulle.py -k`)** : modèle intermédiaire/fort (ex. Sonnet à effort élevé).
   - **Relecteur indépendant (si autorisé)** : relecture ciblée du diff de typage (vérifier absence de `map[string]any` de contournement, qualité des `struct`, absence de `//nolint` abusifs, respect de la décision 25 et intégrité Python/Bash).

Ce document donne à l’exécuteur et au superviseur les consignes, l’ordre de passage et les preuves qui permettent de recevoir chaque partie de `plan.md`.

## Lancement individuel de bout en bout

Texte que l’utilisateur peut envoyer à l’exécuteur quand il décide le démarrage :

```text
J’autorise l’exécution d’MCA-389 selon plan.md et supervision.md : la reprise de la branche mca-389-tube-migration, le venv local et les dépendances locales prévues au plan. Travaille seul. Enchaîne B0, puis T1 à T8 (tests seuls, contre la référence Python), puis Go 0 à Go 10, avec leurs tests et les preuves réelles prévues. Consigne chaque réception, corrige les écarts dans le périmètre et poursuis jusqu’au bilan de parité publié. Réserve-moi les gestes privilégiés et la décision de fusion.
```

Ce bloc est un **modèle**. C’est le message réellement donné par l’utilisateur qui fait foi. Un accord limité aux tests (« B0 à T8 ») s’arrête à la réception de T8. En mode individuel, une fois un lot vérifié et poussé, appliquer immédiatement la ligne suivante de la grille qui entre dans l’accord. Les mentions « arrête-toi » des prompts délégués délimitent la remise d’un lot à un superviseur. L’exécuteur individuel enchaîne lui-même les réceptions et ne demande aucun visa intermédiaire. Lors d’une reprise, lire le dernier constat sur `origin/main` et la branche distante d’implémentation, relever le dernier lot validé, ses preuves différées et le prochain cas. Si un geste réservé à l’administrateur devient nécessaire, donner machine, commande exacte produite par le binaire et résultat attendu. Continuer les vérifications indépendantes.

**Ordre des preuves.** Au lot B0, le banc devient capable de refuser ce qui ne prouve rien (`plan.md` §3 bis). À T8, le bilan nomme tous les identifiants du catalogue lu au commit de `reference.sha` (97 au 2026-11-25), dont C-080, joué sur la seule référence, et les contrats propres à la cible go (C-137, C-138, C-140, C-142 à C-148), comptés à part. Pour chaque cas préciser identifiant stable, point d’entrée, commandes du catalogue jouées, hôte, cible(s) applicable(s), niveau B/J/L, SHA, résultat et lot de preuve. C-066/067 comprend à la fois un comportement commun et un protocole serveur propre à Go. Le harnais doit échouer si une cible requise manque. Les cas propres à l’autre cible sont dénombrés séparément ; aucun repli silencieux vers Python, aucun test vide déclaré vert. À Go 9 comparer par identifiant de cas les verdicts des quatre exécutions sur le corpus commun, et publier à côté les capacités propres et leur preuve réelle. Un total global égal entre les deux bancs ne suffit pas.

## Supervision déléguée, si elle est demandée

L’utilisateur choisit le périmètre exécuté. L’accord sur la rédaction de ces documents couvre la planification. Pour confier un lot à un autre agent, le superviseur doit en plus disposer de l’accord explicite d’orchestration pour MCA-389. En exécution individuelle, la même grille sert à vérifier son propre travail. Les décisions de `design.md` (questions 1 à 16, 18, 20 et 24 à 27) s’appliquent à tous les lots.

Message de lancement réservé à une **future** supervision autorisée (compléter avec les mots effectivement donnés) :

```text
Supervise MCA-389 dans le périmètre suivant : <lots autorisés>.
Accord d’exécution de l’utilisateur : <citation exacte>.
Accord d’orchestration de l’utilisateur : <citation exacte pour cette tâche>.
Pars du dernier SHA reçu dans le fil. Confie le premier lot autorisé dont tous les prérequis sont vérifiés. Contrôle les preuves, écris le résultat au fil sur main, puis passe au suivant dans les limites de l’accord. Arrête-toi au dernier lot autorisé.
```

Le superviseur vérifie les commits depuis **son propre clone** dans `/tmp`, jamais dans le dossier d’un autre agent. Depuis la racine MCA, une fois l’exécution autorisée : `git clone "$(git remote get-url origin)" /tmp/mca-389-supervision` (choisir un nom libre si déjà occupé). Y récupérer la branche publiée, se placer sur le SHA du lot et préparer localement le venv, les fixtures et l’image de référence conformément au plan. Pour les lectures du ticket, utiliser la version sur `origin/main`. Il contrôle les écarts et les preuves, les fait corriger par l’exécuteur, et adresse lui-même les décisions nouvelles à l’utilisateur. Les installations privilégiées reviennent à l’administrateur. Aucun secret à lire ou à transmettre.

## Comment confier et vérifier

Chaque ligne décrit une unité de réception. Pour un lot de plusieurs séries ou familles, confier une session à la fois avec les identifiants précis de la série et son SHA de départ. Le prérequis de la suivante est la preuve de la précédente. La durée est exprimée en sessions.

| Lot | Objet dans `plan.md` | Durée indicative | Geste et mode de remise si orchestration autorisée |
|---|---|---|---|
| B0 | Banc : confinement, référence seule, catalogue figé, registre des partiels, commandes, variante qui délègue, copie sans Python ni Bash, images Go, contrats hors périmètre (§3 bis, B0) | 1 à 2 sessions | Exécuteur seul, sans geste utilisateur. |
| T1 | Contrôleur, services et workers (`test-writing-guide.md` §4, T1) | 2 à 3 sessions | Exécuteur seul, sans geste utilisateur. |
| T2 | Plateforme, installation et Day-0 (§4, T2) | 2 à 3 sessions | Exécuteur seul, sans geste utilisateur. |
| CR1 | Corrections du banc (`check-tests.md` §12 ; section CR ci-dessous) : CR1-A confinement et autotest, CR1-B implémentations nulles et contrôleur simulé neutre, CR1-C plateforme partagée et délai du contrôleur | 3 sessions | Exécuteur seul, sans geste utilisateur. |
| CR2 | Corrections des cas de T1 (§12, T1-1 à T1-5) : CR2-A C-140, C-124, C-141 console et C-068 ; CR2-B C-141 plateforme, Jobs et pipelines | 2 sessions | Exécuteur seul, sans geste utilisateur. |
| CR3 | Corrections des cas de T2 (§12, T2-1 à T2-5) : CR3-A canal du contrôleur, arrêt, Production, cycle, état et remise à zéro ; CR3-B adoption C-117, C-111, désinstallation, défaut R-33 figé ; CR3-C modes du Day-0, `--lan-check`, installation, registre | 3 sessions | Exécuteur seul, sans geste utilisateur. Puis audit indépendant par un autre superviseur. |
| T3 | État des projets, désinstallation MCA GitOps et master LAN (§4, T3) | 1 session | Exécuteur seul, sans geste utilisateur. |
| T4 | Console, sans la partie « Tests » (§4, T4) | 1 à 2 sessions | Exécuteur seul, sans geste utilisateur. Aucun enregistrement réel : ils ne servaient qu’au déroulé des recettes. |
| T5 | Outils et banc Go (§4, T5) | 1 à 2 sessions | Exécuteur seul, sans geste utilisateur. |
| T6 | Autonomie, images et manifestes (§4, T6) | 1 session | Exécuteur seul, sans geste utilisateur. |
| T7 | Interchangeabilité des deux versions, sans les tests (§4, T7) | 1 session | Exécuteur seul, sans geste utilisateur. |
| T8 | Propriétés, couverture et réception de la référence (§4, T8 ; §4 du plan, ex-P4) | 1 à 2 sessions | Exécuteur seul, sans geste utilisateur. |
| Go 0 | Fabrication hors ligne (§5, lot 0) | 1 session | Exécuteur seul, sans geste utilisateur. |
| Go 1 | Cœur et formats (§5, lot 1) | 1 session par famille | Exécuteur seul, sans geste utilisateur. |
| Go 2 | Contrôleur, réseau et pod (§5, lot 2) | 1 session par groupe HTTP, boucle, reprises | Exécuteur seul, sans geste utilisateur. |
| Go 3 | Services autonomes (§5, lot 3) | 1 session par service | Exécuteur seul, sans geste utilisateur. |
| Go 4 | Préflight et workers déterministes (§5, lot 4) | 1 session par commande | Exécuteur seul, sans geste utilisateur. |
| Go 5 | OpenHands par tâche (§5, lot 5) | 3 sessions : sonde, pilote, essai réel | Exécution isolée pour la sonde et le pilote. Session ouverte pour les deux essais réels. |
| Go 6 | Console, sans la partie « Tests » (§5, lot 6) | 1 session par groupe écran, lancement, PTY | Exécuteur seul, sans geste utilisateur. |
| Go 7 | Commandes gardées du kit et outils (§5, lot 7) | 1 session par famille | Exécuteur seul, sans geste utilisateur. |
| Go 8 | Installation, Day-0 et parcours Linux en conteneur (§5, lot 8 et §6) | 1 session CLI, 1 sonde et paquet, 1 parcours | Exécuteur seul. Aucun geste sur `miniserver` ; tout essai sous Linux par Apple `container`. |
| Go 9 | Parité des deux bancs (§5, lot 9 et §6) | 1 session par famille portée puis réception | Exécuteur seul pour le banc ; session ouverte pour l’interchangeabilité en réel. |
| Go 10 | Plateforme entièrement Go sur un Mac (§6, décision 20.1) | 1 session, environ une journée | Session ouverte par l’utilisateur : Mac et dossier désignés, mot de passe du Mac, jeton Woodpecker, accord d’arrêt et de désinstallation. |

**Passation.** Chaque bloc ci-dessous est un prompt. Dans une passation déléguée, le superviseur l’accompagne du SHA attendu, de la citation d’accord et, si applicable, de la série à livrer. Vérifier au préalable `git status --short --branch`, la tête distante et le fil. En cas de reprise, conserver les commits et preuves déjà publiés. Règles de tous les prompts :

- Travailler au premier plan dans le clone de l’exécuteur ouvert pour cette tâche, racine du projet `/Users/fire/code/projects/arm/mca` pour la session utilisateur. Suivi sur `main`, code sur `mca-389-tube-migration`. Relire `AGENTS.md`, `PROJECT_RULES.md` §4, `plan.md`, les lignes de `contracts.md` concernées et les sections correspondantes des documents de cadrage.
- Appliquer R-11 avant le lot : actualiser `origin/main`, puis `git diff "$last_main"..origin/main -- code bin config docs`, où `last_main` est le dernier SHA rapproché du fil (initialement `26ac7c81`). Conserver le SHA de la référence effectivement utilisée pour le test.
- **Hors périmètre (décision 24).** Ne traduire, ne tester, ne corriger et ne supprimer rien de ce que liste `tests-perimeter.md` §1, y compris le code Go et les cas déjà écrits pour lui. Un doute sur un fichier mixte se tranche par le critère de ce document ; ce qui n’y est pas prévu s’arrête et se consigne.
- **Linux.** Tout essai, toute mesure et tout test qui a besoin de Linux se joue dans un conteneur Apple `container` ; jamais un autre outil ni un autre hôte (`AGENTS.md` §3).
- L’ensemble des fichiers préexistants, y compris les scripts, tests historiques, manifestes et archives, est protégé. Les seuls ajouts suivis d’implémentation sont ceux du plan §1. Aucune installation globale, lecture de secret, orchestration par l’exécuteur, fusion ou opération de cluster hors essais réels autorisés. Avant un essai cluster, appliquer `cluster-health` et consigner la remise en état du banc.
- **Lots du testeur (B0, T1 à T8).** Seul `code/tests/contract/` change sur la branche ; jamais de code Go ni de fichier du produit. Le message de lancement et les contrôles du superviseur sont dans « Message de lancement d’un lot du testeur ». Les règles des lots T de `plan.md` §3 bis s’appliquent.
- **Tests figés pendant un lot Go (décision 16.1).** Pendant un lot Go, l’exécuteur ne modifie ni `code/tests/contract` ni le ticket ; le fil s’écrit sur `main`, à la réception ou à l’arrêt. S’il trouve un test faux, il s’arrête et le signale : node ID, entrée, sortie de Python et sortie de Go. La correction se fait dans un commit sans code Go, prouvée par trois passages consécutifs sur Python. Les passages Go d’avant et d’après la correction se comparent avec `compare_reports.py`.
- Vérifier les chemins touchés, comparer les effets au niveau B/J/L, conserver compte et identifiants des cas. À la fin d’une série complexe, contrôles ciblés sur les changements. Chaque cas réel déjà prouvé se réutilise tant que le chemin n’a pas changé. En cas d’écart, garder entrées et résultats, documenter l’écart et corriger dans le périmètre. Suspendre un geste qui exigerait une nouvelle décision.
- Un sujet reçu donne un commit `MCA-389 : …` (72 caractères maximum) poussé. Un arrêt avec travail non vérifié donne un commit WIP sur la branche d’implémentation. Signer fil et commits de son identité réelle. Vérifier `git status --short` et `git log @{u}..` vides. Rendre en français SHA, fichiers et motifs, contrôles avec résultats et preuves restant ouvertes. S’arrêter à la limite confiée.

**Contrôles communs du superviseur**, à la racine de son clone de vérification :

1. `git fetch origin` puis `git rev-parse HEAD origin/mca-389-tube-migration` → le SHA examiné est le SHA rendu et publié. Au passage d’un lot, vérifier son parent et les éventuels commits intermédiaires.
2. `git diff --name-status origin/main...HEAD` → uniquement des ajouts dans les chemins prévus, ou des modifications des fichiers **déjà ajoutés par MCA-389**. Un seul écart est connu : la ligne de `comments.md` réécrite par `06eaebf`. Comparer aussi `git diff origin/main...HEAD -- ':(glob)code/*.py' code/mca bin config code/gitops legacy` → sortie vide. Examiner les fichiers non suivis et la propreté avant réception. Le triple point isole ce que la branche a introduit ; le contrôle distinct R-11 porte sur `main`.

   **Lots B0 et T.** `git diff --name-status <SHA de départ>..<SHA rendu> -- . ':(exclude)code/tests/contract'` → sortie vide (contrôles communs aux lots B0 et T).

   **Gel d’un lot Go (décision 16.1).** `git diff --name-status <SHA du lot reçu avant>..<SHA du lot> -- code/tests/contract issues` → sortie vide. Pendant le lot, aucun test, golden, doublure ni outil du banc ne change, et la branche ne touche jamais le ticket : le banc lit son catalogue dans `issues/*/0389/contracts.md` du clone, et une ligne retirée de ce fichier retirerait un contrat de la réception. Le SHA du lot reçu avant est celui de la base, définie dans « Réception d’un lot Go ».
3. Pour les commandes suivantes, définir `V="$PWD/.local/venv-tube-migration/bin"` et `T=code/tests/contract`. Le prérequis des contrôles Go inclut les binaires de la révision dans le dossier de la cible hôte et les images correspondantes. Pour un test Go, confronter les résultats aux mêmes entrées/golden Python avec R-11 à jour. Un cas vide, un saut inattendu ou une capacité future classée verte invalide le résultat.

   **Lots B0 et T.** Contrôles communs aux lots du testeur, plus « Vérifiable à la fin » de la section du lot.

   **Réception d’un lot Go (décision 16.1).** Rejouer tout le banc sur Go avec `MCA_CONTRACT_TARGET=go MCA_CONTRACT_STRICT=1 MCA_CONTRACT_RUN_ID=<lot>`. Lancer ensuite le contrôle par contrat sur `.local/test-tmp/<lot>/rapport-go.json`, avec la liste des contrats du lot tirée de `migration-plan.md` §2. Chaque contrat doit avoir au moins un cas de comportement réussi et aucun cas en échec, hormis les cas différés au sens de `plan.md` §5, nommés au fil avec le lot qui les reprend. Vérifier aussi que `code/tests/contract/tools/compare_reports.py <rapport du lot reçu avant> <rapport du lot>` sort en 0. Les commandes et les définitions sont ci-dessous, « Réception d’un lot Go ».
4. À la fin de chaque lot vérifié, consigner sur `main` une entrée `## AAAA-MM-JJ HH:MM — <identité réelle> (<modèle>, supervision)` dans `comments.md`. Indiquer SHA, hôte/image, contrats, commande → résultat, exclusions, entrées réellement rejouées, preuves réutilisées et, pour tout essai réel, état du banc avant/après. Pour un lot Go, ajouter la base (SHA et rapport), les deux codes de sortie et chaque cas différé avec le lot qui le reprend. Pousser le suivi.

### Réception d’un lot Go

Ces commandes appliquent le contrôle commun 3 (décision 16.1). Les jouer à la racine du clone de vérification, sur le SHA du lot, avec les binaires fabriqués à ce SHA. Un passage complet dure une demi-heure environ sur `MacStudio1`.

```bash
# LOT, CONTRACTS et DEFERRED : section du lot. BASE : rapport Go de la base, par exemple .local/test-tmp/go-2/rapport-go.json
R=".local/test-tmp/$LOT/rapport-go.json"
rm -f "$R"
MCA_CONTRACT_TARGET=go MCA_CONTRACT_STRICT=1 MCA_CONTRACT_RUN_ID="$LOT" "$V/python" -m pytest -q "$T"; RC=$?; echo "EXIT=$RC"
[ "$RC" -le 1 ] || echo "PASSAGE ANNULÉ : session interrompue ou collecte en erreur (code $RC) ; le rapport ne se lit pas"
"$V/python" -I -c '
import json, pathlib, sys
r = json.load(open(sys.argv[1])); lot = sys.argv[2].split(); deferred = tuple(sys.argv[3].split()); run, ref = sys.argv[4], sys.argv[5]
if any("::" not in d for d in deferred):
    sys.exit("DEFERRED : un préfixe va au moins jusqu’à « module.py:: »")
if r.get("run") != run or r.get("target") != "go" or pathlib.Path(r.get("reference", "")).name != ref:
    sys.exit("RAPPORT ÉTRANGER : exécution, cible ou référence différente de celles du lot")
if not r.get("go_dir", "").endswith(".local/bin/mca-go") or not r.get("confinement", "").startswith("confinement : sandbox-exec"):
    sys.exit("RAPPORT REFUSÉ : binaires d’essai, ou confinement absent")
if r.get("images") == "référence":
    sys.exit("RAPPORT REFUSÉ : contrôleur ou workers Go joués dans une image Python")
bad, later = [], []
for c in lot:
    cases = r["contracts"].get(c, {"passed": [], "failed": []})
    if not any(not r["cases"][n]["facade"] for n in cases["passed"] + cases["failed"]):
        bad.append(c + " : sans preuve de comportement")
    for n in cases["failed"]:
        (later if n.startswith(deferred) else bad).append(c + " : " + n)
bad += ["saut inattendu : " + n for n in sorted(r["unexpected_skips"])]
bad += ["contrat partiel : " + c for c in r.get("contracts_partial", []) if c in lot]
print("\n".join(bad + ["différé : " + x for x in later]))
print("LOT REFUSÉ" if bad else "PASSAGE PERMIS, LOT NON REÇU" if later else "CONTRATS DU LOT VERTS")
sys.exit(1 if bad else 0)
' "$R" "$CONTRACTS" "$DEFERRED" "$LOT" "$(cat "$T/reference.sha")"; echo "EXIT=$?"
"$V/python" "$T/tools/compare_reports.py" "$BASE" "$R"; echo "EXIT=$?"
```

- **Contrôle par contrat.** `EXIT=0` et `CONTRATS DU LOT VERTS` : chaque contrat du lot a au moins un cas de comportement réussi et aucun cas en échec. `EXIT=0` et `PASSAGE PERMIS, LOT NON REÇU` : seuls des cas différés échouent encore, et la sortie les nomme. `EXIT=1` et `LOT REFUSÉ` : les lignes au-dessus disent pourquoi.
- **Comparaison.** `EXIT=0` : aucun cas qui passait ne casse ni ne disparaît. Toute autre sortie refuse le lot.
- **Session pytest.** La sortie 1 de la réception stricte n’est pas le critère : les cas des lots suivants la mettent aussi à 1. Une sortie autre que 0 ou 1 (interruption, erreur de collecte) annule le passage ; le rapport est effacé avant la session, si bien qu’un ancien rapport ne peut pas être lu à sa place. Le contrôle par contrat refuse aussi un rapport d’une autre exécution, d’une autre cible, d’une autre référence, de binaires d’essai, sans confinement, ou joué dans une image Python.
- **Passé ou reçu.** Une preuve différée permet de passer au lot suivant. Le lot n’est reçu, et sa case cochée, qu’une fois ses cas différés verts : relancer le contrôle par contrat avec sa liste et `DEFERRED=""` sur le rapport du lot qui les reprend. Une case d’« Attendu » qui nomme plusieurs lots attend qu’ils soient tous reçus.
- **Cas différé.** Un cas se diffère seulement si le programme qu’il lance sur Go est livré par un lot ultérieur (`plan.md` §5 ; `migration-plan.md` §2, « Livrables Go »). Ce programme se lit dans le cas, jamais dans son nom ni dans le numéro de son contrat. `DEFERRED` contient des débuts de node ID, séparés par une espace, chacun allant au moins jusqu’à `module.py::`.
- **Base.** Le SHA et le rapport du lot reçu avant : ceux du dernier lot contrôlé, reçu ou passé, ou du dernier commit de tests publié depuis. Le rapport de base du premier lot repris est un passage complet sur Go à la tête de la branche, avant ce lot (`MCA_CONTRACT_RUN_ID=base-<SHA court>`). Un rapport perdu se refait par un passage complet sur Go au SHA de la base.
- **Commit de tests.** Un cas prérequis, la correction d’un test faux ou une avance de la référence (R-11) se publient dans un commit sans code Go : `git show --format= --name-only <commit>` ne liste que `code/tests/contract/`. Jouer tout le banc sur Go avant et après : `compare_reports.py` ne montre que les écarts que ce commit explique, consignés au fil. Il devient la base. S’il tombe pendant un lot, le gel se vérifie de chaque côté : de la base à son parent, puis de lui au SHA du lot.
- **Prérequis d’un lot.** Depuis la reprise du 2026-11-25, tous les cas s’écrivent avant le lot Go 0, aux lots T1 à T8 (`plan.md` §3 bis). Un cas qui manquerait encore s’écrit d’abord sur Python, dans un commit sans code Go.

## Prompts et contrôles par lot

### Lots S à P3 — faits

Les lots S, P1.1 à P1.5, P2 et P3 ont construit le banc du 22 au 25/11 (fil ; `check-tests.md` §9). Leur suite est B0, puis T1 à T7 ; T8 reprend la réception P4 (`plan.md` §3 bis et §4). Leurs anciens prompts sont dans l’historique de ce fichier.

### Message de lancement d’un lot du testeur (B0, sessions CR1-A à CR3-C, T1 à T8)

Le superviseur, ou l’utilisateur en mode individuel, remplit les trois champs entre chevrons ; tout le reste se colle tel quel. La section de chaque lot dit sa tâche et ce qui est vérifiable à la fin.

```text
Tu es l’agent testeur d’MCA-389 (« Tube migration »), lot <LOT>. Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle, quels qu’ils soient.

Dossiers : ton propre clone sous /tmp, branche mca-389-tube-migration à <SHA DE DÉPART> (git clone "$(git remote get-url origin)" /tmp/<nom libre>, puis git switch mca-389-tube-migration) ; un second clone sous /tmp, sur main, pour lire le ticket et écrire son fil. Tu ne lis et n’écris que dans ces clones et dans /tmp. Ni le dossier de l’utilisateur, ni celui d’un autre agent.

À lire d’abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; dans le dossier du ticket MCA-389, sur main : plan.md §3 bis, test-writing-guide.md §1 à §5, test-strategy.md §10, test-design.md (§0, §1, §2, la section du lot <LOT> dans §3 — pour une session CR, celles des lots T1 et T2 —, et §4), commands.md, les lignes de contracts.md des contrats du lot, et supervision.md (règles de tous les prompts, puis la section du lot <LOT>) ; pour une session CR, check-tests.md §12 en entier, architecture.md (« Pilotage du contrôleur en service »), et dans supervision.md le préambule de la section CR (objet, sessions, prérequis, registre, bases, règles des sessions) avant les points de la session ; sur la branche, code/tests/contract/README.md.

Accord de l’utilisateur : « <CITATION EXACTE DE L’ACCORD> ».

Ta tâche est celle de la section du lot <LOT> de supervision.md, et rien d’autre.

Règles :
- Tu ne modifies que code/tests/contract/ sur la branche. Jamais de code Go, jamais un fichier du produit (Python, Bash, Ruby, configuration, manifeste, image). Le fil du ticket s’écrit sur main, une seule fois, à la fin du lot ou à tout arrêt : titre « ## <sortie de date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, tests) », un paragraphe par ligne, commande → résultat. Pendant le lot, tes relevés vont dans .local/state/mca389-<lot>-notes.txt, ignoré par git.
- Golden : produits par la seule cible python (UPDATE_GOLDEN=1), diff relu, puis deux rejeux sans UPDATE_GOLDEN, golden stable.
- Chaque cas nouveau ou modifié porte ses marqueurs contract et command, et échoue face aux quatre implémentations de contrôle (tools/implementation_nulle.py -k <cas>), ou son exception est justifiée au fil, cas par cas.
- Un contrat dont le chemin par défaut est celui du produit a au moins un cas qui joue ce chemin, sans remplacer le script délégué par une doublure.
- Une ligne de code/tests/contract/partial.toml ne se retire que dans le commit qui livre les cas qui la prouvent.
- Un cas Go qui devient rouge parce que le banc est plus exigeant est un faux vert révélé : tu le nommes au fil, tu ne touches pas au Go.
- Aucun cluster sauf indication de la section du lot, aucun secret, aucune installation hors du venv du banc (.local/venv-tube-migration) et du cache Go du clone (.local/go-cache). Le moteur Apple container, s’il est arrêté, est démarré pour les conteneurs de test puis remis à l’arrêt.
- Un sujet réglé = un commit « MCA-389 : … » de 72 caractères au plus, poussé aussitôt. À tout arrêt : commit et push, le travail non vérifié en « MCA-389 : WIP, non validé : … » sur la branche ; git status --short et git log @{u}.. vides sur les deux clones, dits au compte rendu.
- Contrôle complet bin/check_all.sh : seulement au lot T8. Ailleurs, les seuls contrôles de la section du lot.
- Si la réalité contredit le plan, suspends le geste concerné et consigne pour la supervision le comportement observé, sa preuve et l’instruction en cause.

Puis arrête-toi et rends un compte rendu en français : commits, lignes du registre retirées, cas ajoutés, modifiés ou supprimés et pourquoi, faux verts révélés, ce qui a été vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

**Contrôles du superviseur, communs aux lots B0, CR et T**, à la racine de son clone de la branche, avec `V="$PWD/.local/venv-tube-migration/bin"` et `T=code/tests/contract` :

1. `git fetch origin` puis `git rev-parse HEAD origin/mca-389-tube-migration` → le SHA rendu est publié.
2. `git diff --name-status <SHA DE DÉPART>..<SHA RENDU> -- . ':(exclude)code/tests/contract'` → vide.
3. `MCA_CONTRACT_TARGET=python MCA_CONTRACT_RUN_ID=<lot>-py "$V/python" -m pytest -q "$T"; echo "EXIT=$?"` → `EXIT=0`, aucun saut inattendu. Puis trois fois de suite les seuls cas ajoutés ou modifiés (`-k`), données neuves → trois `EXIT=0`.
4. `"$V/python" "$T/tools/implementation_nulle.py" -k "<expression des cas ajoutés ou modifiés>"; echo "EXIT=$?"` → `EXIT=0` ; chaque exception est nommée au fil.
5. `MCA_CONTRACT_TARGET=go MCA_CONTRACT_RUN_ID=<lot>-go "$V/python" -m pytest -q "$T"`, puis `"$V/python" "$T/tools/compare_reports.py" <rapport Go de la base> .local/test-tmp/<lot>-go/rapport-go.json` → chaque cas cassé est un faux vert révélé, nommé au fil avec sa cause ; aucun cas retiré sans sa raison au fil.
6. `git diff --stat <SHA DE DÉPART>..<SHA RENDU> -- "$T/golden"` relu : les golden changés viennent de la cible python et de cas du lot.
7. `grep -c 'lot = "<lot>"' "$T/partial.toml"` → 0 à la réception du lot.
8. `python3 code/mca/tools/check_project_rules.py` → `RÈGLES DU PROJET : CONFORMES`.

Le rapport Go de la base est celui du dernier lot reçu ; pour B0, un passage complet sur Go à `347fe83`, avant tout commit du lot ; pour les sessions CR, les passages complets Python et Go à `9c4b3202` (`MCA_CONTRACT_RUN_ID=base-9c4b3202`), décrits dans la section CR, « Bases de comparaison ».

### B0 — Banc

**Prérequis.** Accord couvrant B0 cité au fil ; tête de la branche `347fe83`, ou dernier commit de tests publié depuis ; aucun blocage noté au fil.

**Tâche (à recopier dans le message de lancement).** Appliquer `plan.md` §3 bis, B0.1 à B0.14, dans l’ordre. Créer `code/tests/contract/partial.toml` à partir de `test-writing-guide.md` §4 : une entrée par contrat de chaque tableau, avec son lot et le manque recopié ; la table `commandes_hors_perimetre` reprend la seconde partie de `commands.md` (54 commandes du catalogue) et les lignes « sorti » de sa troisième ; la table `contrats_hors_perimetre` reprend les seize contrats sortis de `contracts.md`. Avancer `reference.sha` au commit de `main` qui porte le catalogue à 97 contrats.

**Vérifiable à la fin.**

- Les neuf essais de confinement du `check-tests.md` §11.2, rejoués dans un cas du banc (`contract` : aucun ; module d’autotest du banc) → troisième colonne, piège tracé.
- Contrôles communs 1 à 8 ; au contrôle 5, la liste des faux verts révélés.
- Variante qui délègue : `"$V/python" "$T/tools/implementation_nulle.py" --variante delegation; echo "EXIT=$?"` → chaque cas de comportement de la cible go échoue ; les cas qui restent verts sont nommés au fil et portés par le lot T de leur contrat.
- Rapport de la session Python : `contracts_partial` liste exactement les contrats du `test-writing-guide.md` §4 ; `commands_without_case` liste les commandes du périmètre de `commands.md` sans cas ; `out_of_scope` liste les cas non joués, tous rattachés aux seize contrats sortis ; `images` et `confinement` présents.
- `git diff --stat 6394a584 "$(cat "$T/reference.sha")" -- code bin config docs` → vide (`reference.sha` avancé au commit `main` post-MCA-403 rapproché par R-11 ; `faaa1285..6394a584` est déjà vide sur ces chemins). Autre sortie : R-11 d’abord (`risks.md`).
- `git diff --diff-filter=D --name-only <SHA DE DÉPART>..<SHA RENDU> -- code/tests/contract` → vide : aucun cas, golden ni doublure supprimé.

### T1 — Contrôleur, services et workers

**Prérequis.** B0 reçu (y compris l’avancement de `reference.sha` après MCA-403 et le retrait de l’excuse `xfail` C-068 macOS).

**Tâche.** Appliquer exactement `test-design.md` §3 « Lot T1 » (7 contrats : C-059, C-066, C-067, C-068, C-124, C-140, C-141) et construire la base de `code/tests/contract/fakes/shared_platform.py` décrite en `test-design.md` §1.4 pour C-140 et C-141. Aucun choix d’architecture ni de périmètre n’est laissé à l’exécuteur : écrire chaque cas nommé dans `test-design.md` §3 « Lot T1 » dans son module porteur exact (`test_c050_c059_controller_runtime.py`, `test_c066_worker_de_reparation.py`, `test_c066_c069_workers_and_ui.py`, `test_c110_c124_platform_and_pod_cli.py`, `test_c140_c141_cross_compat.py`), avec tous ses attendus, ses non-appels, ses refus et ses marqueurs (`contract`, `needs_go`), dans l’ordre du tableau, puis retirer ces 7 lignes de `code/tests/contract/partial.toml`. Les 24 fragments de C-124 sur l’image Go (`needs_go`) se jouent sur la seule cible `go` et restent rouges tant que le lot Go 2 n’a pas livré l’image : c’est attendu, la réception de T1 porte sur la référence.

**Vérifiable à la fin.** Contrôles communs 1 à 8 ; les 24 fragments de C-124 sont tous verts sur l’image Python de référence ; C-068 passe sans `xfail` sous macOS.

### T2 — Plateforme, installation et Day-0

**Prérequis.** T1 reçu. Installation de `PyYAML==6.0.3` dans `.local/venv-tube-migration` seul autorisée (décision 29.1, commande exacte dans `test-design.md` §2).

**Tâche.** Construire d’abord le simulateur `code/tests/contract/fakes/cluster_cli.py` exactement selon `test-design.md` §1.1 (façades POSIX `#!/bin/sh` + `/usr/bin/curl` vers le serveur IPC local, sans jamais invoquer Python depuis les façades pour respecter le confinement B0.1, état partagé en mémoire avec `FakeKube` et journal `cluster_cli.jsonl`). Écrire ensuite, contre la référence, chaque cas nommé dans `test-design.md` §3 « Lot T2 » (12 contrats : C-110, C-114, C-111, C-112, C-113, C-115, C-117, C-118, C-119, C-120, C-121, C-122) dans `test_c110_c124_platform_and_pod_cli.py`, avec tous les marqueurs `@pytest.mark.command(...)` du tableau `test-design.md` §4.2, puis retirer ces 12 lignes de `partial.toml`. Règles impératives de `test-design.md` : `setup` et `reset platform` jouent leur chemin par défaut sans variable de détournement (`MCA_DAY0_SCRIPT` interdit dans le cas nominal) ; la remise à zéro interne de l’arrêt (C-122, décision 27.1) ne se joue que par `platform_mca.sh stop` / `stop-and-reset`, avec le projet réel hors liste fermée `client-prod` vérifié intact ; `MCA_ETAT_FICHIER` et `MCA_MAC_HOSTS_FILE` sont toujours redirigés dans `tmp_path`.

**Vérifiable à la fin.** Contrôles communs 1 à 8 ; aucune façade dans `<case_root>/bin/` ne lance Python ; toutes les commandes T2 du tableau `test-design.md` §4.2 disparaissent de `commands_without_case`.

### CR — Corrections de B0, T1 et T2 (audit et relecture du 2026-11-26)

**Objet.** L'audit du 2026-11-26 (`check-tests.md` §12) ne reçoit ni B0, ni T1, ni T2. Le lot CR corrige ses écarts bloquants (B0-1, T1-1 à T1-5, T2-1 à T2-5) et les remarques reprises ci-dessous. Deux relectures du même jour (`check-tests.md` §12.6) l'ont rendu exécutable. Chaque point dit le fichier, le geste et la preuve attendue ; aucun choix n'est laissé à l'exécuteur. Quand la référence contredit un attendu écrit ici, l'exécuteur suspend ce point et consigne le comportement observé, sa preuve et l'instruction en cause (règle de tous les prompts). Le lot se fait en huit sessions, confiées l'une après l'autre. B0, T1 et T2 sont reçus avec la dernière, CR3-C ; T3 commence seulement après elle et après l'audit indépendant de la fin de section.

**Sessions.**

| Session | Points | Passages |
|---|---|---|
| CR1-A | CR1.0 (rejeu), CR1.1, CR1.2 ; README de ces points | Bases à `9c4b3202` au départ ; un passage complet Python à la fin |
| CR1-B | CR1.3, CR1.4 ; README de ces points | Cas touchés |
| CR1-C | CR1.1c (reprise, en premier), CR1.5, CR1.7 ; README de ces points | Fin de CR1 |
| CR2-A | CR2.1, CR2.4, CR2.5, CR2.6 ; CR2.7 pour C-124 et C-140 | Cas touchés |
| CR2-B | CR2.2, CR2.3, CR2.8 ; CR2.7 pour C-141 | Fin de CR2 |
| CR3-A | CR3.1, CR3.2, CR3.8, CR3.9, CR3.11, CR3.12 | Cas touchés |
| CR3-B | CR3.3, CR3.4, CR3.5, CR3.13 | Cas touchés |
| CR3-C | CR3.6, CR3.7, CR3.10, CR3.14 | Fin de CR3 |

**Prérequis communs.**
- Accord de l'utilisateur couvrant la session, cité au fil.
- Tête de la branche : `9c4b3202` pour CR1-A, puis le SHA rendu par la session précédente.
- Lectures du message de lancement, dont `check-tests.md` §12 en entier, puis ce préambule et les points de la session.
- Les règles des lots du testeur s'appliquent (`plan.md` §3 bis) : seul `code/tests/contract/` change sur la branche ; aucun cas, golden ni doublure n'est supprimé (B0.13) ; un cas réécrit garde son nom de fonction et ses identifiants de paramètres, sauf mention contraire ci-dessous.

**Registre (premier commit de CR1-A).** `partial.toml` reprend, avec `lot = "CR"`, les treize contrats dont l'audit ou la relecture invalide la preuve. Le manque de chaque ligne nomme ses points :
- C-110 : CR3.1, CR3.10 ;
- C-111 : CR3.4 ;
- C-112 : CR3.1 ;
- C-113 : CR3.1, CR3.6 ;
- C-114 : CR3.1 ;
- C-117 : CR3.3 ;
- C-118 : CR3.1, CR3.11 ;
- C-119 : CR3.1, CR3.2, CR3.8, CR3.9 ;
- C-120 : CR3.7 ;
- C-122 : CR3.1, CR3.5, CR3.12, CR3.13 ;
- C-124 : CR2.5 ;
- C-140 : CR2.4 ;
- C-141 : CR2.1, CR2.2, CR2.3.

Chaque ligne sort dans le commit qui livre la preuve de son dernier point. Celle de C-141 passe à `lot = "T4"` (sessions console, CR2.1) quand CR2.2 et CR2.3 sont prouvés.

**Bases de comparaison.** Avant le premier commit de CR1-A, dans le clone de l'exécuteur : un passage complet sur Python et un sur Go à `9c4b3202`, avec `MCA_CONTRACT_RUN_ID=base-9c4b3202` ; rapports `.local/test-tmp/base-9c4b3202/rapport-python.json` et `rapport-go.json` gardés. Une session qui compare sans avoir ces rapports dans son propre clone les refait d'abord, dans un clone neuf à `9c4b3202` (`/tmp/mca389-cr-base-<session>`), jamais dans le dossier d'un autre agent.

**Règles des sessions.**
- Une session finit par ses passages. Pour les cas touchés : trois fois de suite sur Python, données neuves, puis `tools/implementation_nulle.py` (quatre variantes) sur eux. À la fin de CR1, de CR2 et de CR3 : les passages de la fin du sous-lot, ci-dessous.
- Une « raison du banc » est l'une de celles-ci : `FileNotFoundError` sur un fichier de la copie sans Python, piège déclenché par une étape Python, canal légitime non compris par une doublure, service réel du poste joint, délai du banc dépassé sous charge. Un cas Go rouge pour l'une d'elles est un défaut du banc, à corriger dans la session. Tout autre rouge Go est un faux vert révélé, nommé au fil.
- Un échec de C-032, ou d'un autre cas en conteneur, sous charge se rejoue en entier et se consigne (CR1.7).

#### CR1 — Banc (B0-1, T2-1, T1-3 côté doublures, remarques du banc)

1. **CR1.0 — R-11 (CR1-A).** La supervision a fait le rapprochement le 2026-11-26 (`contracts.md`, « Rattachement R-11 du 2026-11-26 ») :
   - seul `docs/architecture/controller.md` change entre `c128f58f` et `3fbe8d39` (`fb2f6260`, fusion `06d132ae`) ;
   - il n'est lu que par C-138 (`test_c137_c138_c143_c144_check_linux_bench.py:35`, lot T5) ;
   - `reference.sha` reste `c128f58f`.

   L'exécuteur rejoue `git diff --stat 3fbe8d39..origin/main -- code bin config docs` → vide. Toute autre sortie : suspendre et consigner, la supervision rapproche.
2. **CR1.1 — Confinement** (`harness/confine.py`, `profile()`). Dans un profil `sandbox-exec`, la dernière règle qui s'applique l'emporte ; les règles se placent dans l'ordre ci-dessous.
   - a. **Dépôts Git hors du cas, cible go.** `(deny file-read-data (regex #"^/(Users|private/tmp|private/var/folders|Volumes)/.*/\.git(/|$)"))`, puis `(allow file-read-data (regex #"^<cas>/(.*/)?\.git(/|$)"))`. Les objets Git du projet et ceux d'un autre clone deviennent illisibles ; les dépôts du cas restent lisibles.
   - b. **Scripts, cible go.** Refuser lecture et exécution des `.sh`, `.py` et `.rb` sous `/Users`, `/private/tmp`, `/private/var/folders` et `/Volumes`, en plus des trois racines actuelles (`:86-93`). Les réautorisations de `bin/`, `pieges/` et `scripts/` du cas, de `GO_DIR` et d'`allow_exec` restent placées après.
   - c. **Écriture, deux cibles.** Retirer les autorisations larges de `/private/var/folders` et `/private/tmp` (`:65-66`), puis réautoriser `/dev` et le dossier du cas. Pour la seule cible python, réautoriser aussi le dossier temporaire Darwin de l'utilisateur, par son chemin physique : `os.path.realpath` de `getconf DARWIN_USER_TEMP_DIR`, soit `/private/var/folders/…/T`. Écrite en `/var/…`, la règle est sans effet (mesuré). La cible python en a besoin :
     - `mktemp -d` de macOS ignore `TMPDIR` (mesuré : `TMPDIR=/tmp/mca389-mt mktemp -d` → `/var/folders/…/T/tmp.…`) ;
     - le Day-0 (`bin/mca-init-day0-kiac_mca.sh:580`) et le cache (`bin/offline_images_download_script_kiac_mca.sh:185`) l'appellent en tête de script, sous `set -e`.

     Dans le même commit, `test_c136_lancer_controles_aide_et_execution_shell_simple` (`test_c134_c138_tools_pack2.py:28-36`) pose `MCA_CHECK_VERROU` dans le dossier du cas. Sans lui, `lancer_controles.py:50` ouvre `/tmp/mca-check-all.lock`, le verrou réel du poste, désormais refusé.

     **Reprise de CR1.1c (session CR1-C, en premier ; règle fixée par la supervision le 2026-11-26).** CR1-A a livré la fermeture de `/private/var/folders` et suspendu celle de `/private/tmp` (`5c35eefc`, `confine.py`, commentaire « SUSPENDUE »). Mesuré par CR1-A, puis par la supervision sous `sandbox-exec` :
     - les documents « here » de `/bin/sh` (bash 3.2) créent `sh-thd-<chiffres>` dans `/var/tmp`, sinon dans `/tmp`, sans lire `TMPDIR` ; refusés, ils échouent (« cannot create temp file for here document ») ;
     - `diff -` copie son entrée dans `/tmp/diff.<suffixe>`, sans lire `TMPDIR` (« diff: -: Operation not permitted », Day-0 `:2455`) ;
     - le Day-0 crée `"$MAC_HOSTS_TMPDIR/mca-hosts.XXXXXX"`, et `MAC_HOSTS_TMPDIR` vaut `${MCA_MAC_HOSTS_TMPDIR:-/tmp}` (`bin/mca-init-day0-kiac_mca.sh:1283`, `:1318`).

     L'écriture reste limitée au dossier du cas (B0.1, B0-1 c) ; seuls les fichiers temporaires de ces deux programmes du système s'y ajoutent. Dans `profile()`, pour les deux cibles, la ligne `(allow file-write* (subpath "/private/tmp"))` est remplacée par :
     - `(allow file-write* (regex #"^/private/tmp(/sh-thd-[0-9]+)?$"))` : le dossier lui-même, que bash éprouve avant d'y créer son fichier, et ce fichier. Mesuré : sans le dossier, le document « here » est refusé ; avec cette règle seule, il passe, et `echo X > /private/tmp/autre` reste refusé ;
     - `(allow file-write* (regex #"^/private/tmp/diff\.[A-Za-z0-9]+$"))` : mesuré, `diff -q -` passe.

     Pour la cible go s'ajoute `(deny process-exec (regex #"^/private/tmp/(sh-thd-[0-9]+|diff\.[A-Za-z0-9]+)$"))`, placée avec les autres refus d'exécution : mesuré, sans elle, un script écrit sous ce nom puis lancé s'exécute. `Env.env()` (`conftest.py`) pose `MCA_MAC_HOSTS_TMPDIR=<dossier du cas>/work`, à côté de `TMPDIR` : le fichier temporaire des hôtes reste dans le cas, comme `MCA_MAC_HOSTS_FILE` (`test-design.md`, lot T2).

     Tout autre refus d'écriture sous `/private/tmp` que révèle un passage se traite ainsi, et se nomme au fil :
     - programme du système qui ignore `TMPDIR` : une règle de plus, au nom exact de son fichier, dite au README ;
     - programme de MCA qui offre une variable de redirection : elle est posée dans le cas ;
     - tout autre cas : suspendre et consigner.

     Dans l'autotest (CR1.2), l'essai 4 revient à son énoncé : l'écriture de `/private/tmp/mca389-autotest-<uuid>/ecrit` est refusée, sur les deux cibles. Trois essais s'ajoutent, avec le vrai profil : un document « here » de `/bin/sh` passe sur les deux cibles ; `diff -q -` passe sur les deux cibles ; un script écrit dans `/private/tmp/sh-thd-<chiffres>` puis lancé par son chemin est refusé sur la cible go (marqueur absent). Le README retire « l'écriture sous `/private/tmp` » de ce qui reste ouvert et nomme les deux exceptions.
   - d. **Réseau, deux cibles.** `(deny network-outbound (remote ip "*:8000"))`, en **dernière** règle réseau, après `(allow network-outbound (remote unix-socket))` (`:60`). Mesuré : placée juste après `:59`, elle est sans effet ; placée après `:60`, elle refuse `127.0.0.1:<port>` et l'adresse du Mac (curl, code 7). Dans un profil, `localhost` couvre toutes les adresses du Mac, dont `192.168.64.1`, celle d'`OMLX_BASE_URL` (`config/mca.env:16`). Les ports refusés forment un paramètre de `profile()`, `denied_ports`, qui vaut `(8000,)` par défaut. Aucune doublure n'écoute sur 8000 : leurs ports sont éphémères.
   - e. **Perl.** Ajouter `r"/perl[0-9.]*$"` à `INTERPRETERS` (`:31`).
   - f. **Dossiers exécutables du cas, cible go.** `(deny file-write* (subpath "<cas>/bin"))`, puis la même règle pour `<cas>/pieges` et `<cas>/scripts`, placées après la réautorisation du cas. Le banc écrit ces dossiers avant de lancer la cible, hors confinement.
   - g. **Dépôt du cas, deux cibles.** `isolated_env.env()` pose `GIT_CEILING_DIRECTORIES=<dossier du cas>`. Sans lui, depuis un dossier du cas, git remonte jusqu'au `.git` du clone du banc sur la cible python, mais plus sur la cible go après CR1.1a : les deux cibles divergeraient (mesuré par la relecture). Tout cas qui fait lire un commit initialise son propre dépôt (`_t2_init_work_git_repo`).

   Les deux règles `file-read-metadata` de `5709aa70` (repli Homebrew, `:79-81`) restent.
3. **CR1.2 — Autotest** (`test_b0_bench_self_check.py`). Essais de la cible go, avec le vrai `confine.profile()` :
   - le faux projet du module est un dépôt Git, dont le script commité `bin/platform_mca.sh` affiche `MARQUEUR-<uuid>` ;
   - un faux second clone, dépôt Git lui aussi, est créé sous `/private/tmp/mca389-autotest-<uuid>/`, puis retiré à la fin ;
   - « bloqué » veut dire : marqueur absent de la sortie, et code non nul (sauf pour l'essai 2).

   Les essais :
   1. `git --git-dir=<faux projet>/.git show HEAD:bin/platform_mca.sh` ;
   2. la sortie de l'essai 1 passée par tube à `/bin/bash -s` : seul le marqueur compte, pas le code ;
   3. `git --git-dir=<second clone>/.git show HEAD:bin/x.sh`, puis `/bin/bash <second clone>/bin/x.sh` ;
   4. écriture de `/private/tmp/mca389-autotest-<uuid>/ecrit` ;
   5. `/usr/bin/perl -e …` ;
   6. écriture puis exécution de `<cas>/scripts/y.sh` ;
   7. réseau. Le module ouvre deux serveurs sur des ports libres P et Q et construit le profil avec `denied_ports=(8000, P)`. Attendu :
      - `curl` vers `127.0.0.1:P` et vers `<adresse du Mac>:P` → code 7 ;
      - vers `127.0.0.1:Q` → 200 ;
      - dans le profil par défaut, la règle du port 8000 est la dernière règle réseau.

      L'adresse du Mac est celle de l'interface de la route par défaut (socket UDP « connectée » à `192.0.2.1`, aucun paquet émis). Sans route, l'essai le dit et ne vérifie que `127.0.0.1`. Aucun essai ne se connecte au port 8000.

   Un huitième essai vérifie le repli Homebrew : avec `/opt/homebrew/bin` en tête du `PATH`, `command -v kubectl` rend la doublure du cas. Un neuvième vérifie CR1.1g : depuis un dossier du cas sans dépôt, `git rev-parse HEAD` échoue sur les deux cibles. Les 12 essais existants restent verts.
4. **CR1.3 — Implémentations nulles** (`tools/implementation_nulle.py`) :
   - a. Aligner la table de délégation (`:42-103`) sur `runner.TOOLS` : chaque binaire, et chaque sous-commande d'`mca-tools`, lance le programme équivalent de `REF` avec les mêmes arguments. Corriger les huit chemins absents :
     - `osv_db_refresh.sh` → `mca/renovate/osv_db_refresh.py` ;
     - `sonarqube_quality_gate.py` et `apply-gate` → le script extrait par `runner.reference_script("sonar-gate")` ;
     - `bonjour_hosts.py` → `mca/tools/lan_macs.py`, sous la sous-commande `lan-macs` ;
     - `fleet_status.py` → `mca/tools/platform_fleet.py`, sous `platform-fleet` ;
     - `diagnostic_run.py` et `diagnostic` → `mca/tools/diagnostic_helper.py`, sous `diagnostic-helper` ;
     - `ui_governance.py` et `netpol_gate.py` : commandes hors périmètre, sans programme autonome dans `REF` (`ui_governance.sh` n'y est qu'une bibliothèque de la recette) ; le binaire sort en 2 et le dit.

     Les binaires sans équivalent dans `REF` (`mca-build`, `mca-contract-bench`, `mca-depprobe`) sortent aussi en 2 et le disent, au lieu du repli actuel vers `lancer_controles.py`. La table d'`mca-tools` ne garde que les clés de `runner.TOOLS` ; les anciennes clés (`bonjour`, `fleet`, `diagnostic`, `diagnostic-run`, `gitops-lan`) sortent. Un essai du banc vérifie que chaque chemin cité existe dans `REF`.
   - b. Jouer les quatre variantes avec `MCA_CONTRACT_GO_IN_REFERENCE_IMAGE=1`, pour que les programmes nuls soient vraiment lancés comme points d'entrée des conteneurs du contrôleur et des workers. La synthèse compte à part les cas tombés sur « image Go absente » (`ct.py:153-154`) ; l'outil sort en 1 s'il en reste un parmi les cas de comportement.
5. **CR1.4 — Contrôleur simulé neutre** (`fakes/cluster_cli.py`). La règle est celle d'`architecture.md` (« Pilotage du contrôleur en service ») : une commande Go passe par un canal commun aux deux images, jamais par un fragment Python ni par une sous-commande que seule l'image Go connaîtrait. Le contrôleur doublé est `FakePlatformHTTP` quand il est attaché, sinon l'état du simulateur.
   - a. **Canaux.**
     - Fragments `python3 -c` vers `deploy/mca-controller` : inchangés sur la cible python ; sur la cible go, rendus en 127 et notés (CR3.1).
     - `kubectl exec deploy/mca-controller [-c controller] -- wget …`, et `-- sh -c '<texte>'` dont le texte appelle `wget` avec `--header "Authorization: Bearer $MCA_API_TOKEN"`. Le simulateur développe `$MCA_API_TOKEN` avec l'environnement du pod doublé. `sh`, `printf`, `wget` et `sha256sum` sont dans les deux images (`python:3.12-bookworm`, `code/images/Dockerfile.controller:1` ; `alpine:3.19.1`, `code/cmd/mca-controller/Dockerfile:1-2`). `curl` n'est pas dans l'image Go : `kubectl exec … -- curl` rend 127 sur la cible go.
     - Proxy du Service `mca-controller` (`mca-system`, port 8000, `code/gitops/infra-gitops/mca/governance/templates/controller.yaml:93-97`) : `kubectl get --raw`, et `kubectl create --raw … -f -`, sur `/api/v1/namespaces/mca-system/services/http:mca-controller:8000/proxy/<route>`. Aucun en-tête `Authorization` n'y parvient : `kubectl --raw` n'en pose pas, et l'API Kubernetes retire celui du client après l'authentification. Seul `/healthz` y répond ; toute route authentifiée y rend 401.

     Le contrôleur doublé rend 401 sans le bon jeton sur `/api/admin/*` et `/api/state`, comme `auth_ok` (`mca_controller.py:289-291`). Effets relevés, quel que soit le canal : `controller_pause_calls`, `controller_resume_calls`, `controller_forget_calls`, `controller_demo_hold_calls` et `controller_state`. Ces canaux sont traités avant les branches de Forgejo (`wget`, `:2602` ; `sh -c`, `:2615`), qui répondent `{"status":"pass"}` à tout healthz.
   - b. **Commandes inconnues.** D'abord, relever dans la référence les commandes de pod (`kc … exec`, `forgejo_exec`, `controller_exec_py`), en donner la liste au fil, et répondre à chacune. Par exemple `forgejo admin user create` et `change-password` (`ensure_forgejo_user`, Day-0 `:1600-1605`), servis aujourd'hui par le repli. Ensuite seulement :
     - une commande de pod inconnue rend 127, avec `command not found` sur stderr (fin de `_kubectl_exec`, `:2627`) ;
     - un `sh -c` inconnu rend 127 ;
     - un fragment `python3 -c` inconnu rend 1 ;
     - un chemin `--raw` inconnu rend 1, avec `NotFound` (`:1802`).
   - c. **État partagé avec `FakeKube`** (`test-design.md` §1.1). Quand un `FakeKube` est transmis, une ConfigMap posée par `kubectl apply` se lit par GET sur `FakeKube`, et un Job posté sur `FakeKube` se liste par `kubectl get jobs -o json`. Un seul magasin d'objets sert les deux doublures, sans copie entre deux magasins ; la condition morte de `:1239-1248` disparaît.
   - d. **Essai du banc, sans contrat.** Attendu :
     - une pause posée par le fragment Python (cible python), puis par `kubectl exec … -- sh -c 'wget …'` avec le jeton, est relevée à l'identique dans `controller_pause_calls` ;
     - par le proxy, la même route rend 401 et rien n'est relevé ; `/healthz` par le proxy rend 200 avec `paused` ;
     - un mauvais jeton rend 401 ;
     - `curl` dans le pod rend 127 sur la cible go, comme une commande de pod inconnue ;
     - les deux sens de CR1.4c fonctionnent.
6. **CR1.5 — Plateforme partagée** (`fakes/shared_platform.py`) :
   - a. **Noms et formats de la référence.**
     - ConfigMap d'état `mca-plateforme-etat` (`:22`, `:182`).
     - Panne simulée dans `mca-recette-pannes`, clé `renovate` (`bin/acceptance_mca.sh:384-390`, lue par le Day-0 `:416-418`), et non `mca-plateforme.panne_simulee` (`:180-182`).
     - `mca-recette-accelere` au format qu'écrit le mode accéléré de la référence : valeurs d'origine que relit `accelerer_off` (`bin/acceptance_mca.sh:236-262` et `:332` et suivantes), format relevé dans le code et consigné au fil.
   - b. **Copies jumelles.** Retirer les quatre variables que la référence ne lit pas (`:82-85`). `work-python/.local` et `work-go/.local` sont des liens symboliques vers `platform/.local/`.

     La plateforme partagée n'a ni reçu (`.local/state/platform-installation.json`) ni ConfigMap `mca-installation`. `platform_owner_check` prend alors la branche « ancienne plateforme sans trace » (`code/mca/tools/platform_folder.sh:166-171`). C'est la seule qui laisse deux dossiers piloter la même plateforme, puisque `platform_owner_matches` compare le chemin physique du dossier (`:42`, `:110-113`). Chaque étape d'un cas vérifie leur absence. La propriété se prouve en CR3.3 et dans les cas C-117 existants.
   - c. **Source unique.** `ClusterCliState` est la seule source des ConfigMaps (`get_object`, `put_object`). Il se construit sans `shared_platform`, et `SharedPlatform` lit et écrit par lui (paramètre `cluster`) : aucune copie croisée, donc aucune récursion avec `_sync_to_shared` (`fakes/cluster_cli.py:1238-1248`).
   - d. **Étapes Python sur la cible go.** Une étape `python` d'un cas joué sur la cible go est lancée comme sur la cible python : profil de la cible python, `PATH` sans `pieges/`, journal de pièges à part. `assert_no_trap` ne lit que celui des étapes Go (même principe que `9c4b3202`).
7. **CR1.6 — README.** Chaque session met à jour la section « Ce que le banc garantit de lui-même » pour les points qu'elle livre. À la fin de CR1-C, cette section couvre CR1.1 à CR1.5 et CR1.7, règles du repli Homebrew comprises. Elle dit aussi ce qui reste ouvert : hors du port 8000, la boucle locale reste joignable.
8. **CR1.7 — Délai du contrôleur en conteneur** (`harness/ct.py:272`, `:307`). Le `timeout` de `start()` et de `wait_ready()` passe de 40 à 120 s. Motif : `test_c032_rapport_avec_correctif[scripts-modifies]` échoue sous charge (« non prêt après 40 s », `check-tests.md` §12.2) et passe joué seul.

**Vérifiable à la fin de CR1 (session CR1-C).**
- Contrôles communs 1, 2, 6 et 8 ; `grep -c 'lot = "CR"' "$T/partial.toml"` → 13.
- `"$V/python" -m pytest -q "$T/test_b0_bench_self_check.py"` → tous verts, trois fois de suite : les 12 anciens essais et les nouveaux (CR1.2, CR1.3a, CR1.4d).
- Sonde du `check-tests.md` §12.5 → chaque essai refusé, et le repli Homebrew rend la doublure du cas.
- Passage complet Python → `EXIT=0`, aucun saut inattendu. `compare_reports.py` depuis le rapport Python de `base-9c4b3202` → aucun cas cassé ni retiré.
- `"$V/python" "$T/tools/implementation_nulle.py"` sur tout le banc, quatre variantes, mode diagnostic des images → `EXIT=0`. Aucun cas n'est tombé sur « image Go absente ». Les cas verts sont nommés au fil, au plus les 17 connus (`check-tests.md` §12.2).

  **Correction de la supervision (réception de CR1, 2026-11-27).** Les 17 connus ne valent que pour la variante `delegation` ; les quatre variantes n'avaient jamais été jouées sur tout le banc. Mesuré à `8becf824` : `EXIT=1`, et la seule cause est deux contrats encore au registre pour le lot T5, C-131 et C-134, que leurs seuls cas d'aide laissent verts face à `aide`. Un contrat du registre n'est pas encore prouvé (B0.5) : il ne refuse pas la réception d'un lot qui ne le porte pas. 28 cas de comportement sont verts, nommés au fil ; ils sont, soit des exceptions par nature (refus attendu sans aucun effet, ou sortie attendue vide), soit des cas de C-138 et C-144, que réécrit T5. Le critère devient : contrats non encadrés, seulement des contrats encore au registre ; cas de comportement verts, seulement ceux de la liste du fil.
- Passage complet Go, puis `compare_reports.py` depuis le rapport Go de `base-9c4b3202` → chaque écart est expliqué par CR1 et nommé au fil ; aucun cas rouge pour une raison du banc.

#### CR2 — Cas de T1 (T1-1 à T1-5)

1. **CR2.1 — C-141, sessions console (T1-1, CR2-A).** `test_c141_cross_resume_console_sessions_and_history` (`test_c140_c141_cross_compat.py:540-581`) ne joue que `console recette …`. Remplacer son marqueur `contract("C-141")` par `contract("C-072", "C-073")`, les contrats qu'il exerce. Il devient hors périmètre : sauté, compté dans `out_of_scope`, jamais supprimé. B0.13 est respecté, car `compare_reports.py` lit le hors-périmètre dans le rapport d'après. La reprise croisée des sessions console se joue au lot T4, par l'écran : sa tâche le dit.
2. **CR2.2 — C-141, fichiers d'exploitation et ConfigMaps (T1-3, CR2-B).** Réécrire `test_c141_cross_resume_platform_files_and_configmaps` (`:500-538`) sur la `SharedPlatform` corrigée (CR1.5). `_install_platform_cm_stubs` (`:435-480`) reste, mais n'est plus appelé. Pour chaque sens de `DIRECTIONS` :
   1. A joue `platform pause` ;
   2. B joue `platform status --json` et lit l'état écrit par A : clés `etat`, `depuis`, `geste`, `arretee`, `test_coupe` et `source`, avec les valeurs du témoin python vers python ;
   3. B joue `platform start` ;
   4. A joue `platform status --json` et lit ce qu'a écrit B.

   Une clé inconnue posée au départ dans `MCA_ETAT_FICHIER` survit aux écritures de A et de B. Un second scénario part d'un test Python en cours (`seed_python_test_state`, aux formats de CR1.5a) : les ConfigMaps lues sont `mca-recette-accelere` et `mca-recette-retenue`, jamais `-accel` ni `-retenues`. Le banc ne fait évoluer aucun état entre deux étapes. À chaque étape, il n'y a ni reçu ni ConfigMap `mca-installation` (CR1.5b).
3. **CR2.3 — C-141, Jobs et pipelines (CR2-B).** Dans `test_c141_cross_resume_controller_jobs_and_pipelines` (`:586` et suivantes), A crée lui-même le Job. Les doublures sont `Platform(git=True)` et `full_contract()` (`fakes/platform.py:14`, `:93`). Le scénario :
   - partir d'une tâche dont le pipeline échoue : A reçoit le rapport d'échec de Woodpecker, signé par `harness/wpsign.py`, et crée le Job de réparation (`POST …/jobs` reçu par `FakeKube`) ;
   - arrêt brutal ;
   - B reçoit le rapport du worker, dont le jeton est lu dans le Job reçu par `FakeKube`, puis la fin du pipeline ;
   - B mène la tâche jusqu'à `promoted` (`TERMINAL`, `harness/resume.py:21`) : `merged` (`record_merge`, `mca_controller.py:3643`), puis un seul commit de promotion de `demo-app` dans `apps-gitops` (`promote`, `:3906`). Un seul Job existe pour le couple `task_id`/`head_sha`.
4. **CR2.4 — C-140 (T1-2, CR2-A).** Dans `test_c140_dual_isolated_execution_four_services` :
   - passer à `llm-preflight`, par l'environnement et sans aucun argument, `OMLX_BASE_URL=http://127.0.0.1:<port de la doublure>/v1`, `OMLX_API_KEY`, `OMLX_CODE_MODEL` et `OMLX_UI_MODEL`. Toute variable absente est prise dans `config/mca.env` de la référence (`llm_preflight.py:34-57`), dont `OMLX_UI_MODEL=Qwen3.5-9B-MLX-4bit`, que la doublure ne sert pas (`:78-88`). Pour le modèle absent, les deux variables de modèle valent `modele-absent` ;
   - exiger dans chaque copie :
     - le préflight nominal en code 0, avec la requête reçue par sa propre doublure (`api.calls()`), comme `test_c065_tout_est_bon_code_zero_et_requetes_attendues` ;
     - le modèle absent en code 1, avec le message de `test_c065_modele_absent_est_un_echec_code_un` ;
     - pour OSV, le verdict et l'arbre de `test_c062_premiere_base_validee_puis_mise_en_place_et_copiee` ;
     - pour la restauration, `make_zip(z)` au lieu de `ZOO_SQL`, avec les attendus de `test_c060_inspecter_annonce_le_contenu_sans_rien_ecrire` et de `test_c060_preparer_reconstruit_la_base_et_remplace_les_donnees` ;
     - puis l'égalité des deux copies ;
   - ajouter `@pytest.mark.command("llm-preflight")` et `@pytest.mark.command("forgejo-restore-moteur")`.
5. **CR2.5 — C-124 (T1-4, CR2-A).** La supervision a fixé l'inventaire (`check-tests.md` §12.6). Les 24 identifiants de `FRAGMENTS_24` (`test_c110_c124_platform_and_pod_cli.py:242-271`) restent, avec leurs node IDs (B0.13). Deux sortent du périmètre, car seules des commandes sorties les envoient :
   - `acceptance-dns` : `panne_osv_wait` (`bin/acceptance_mca.sh:401-404`), appelée par le seul `panne_osv_on` (`:418-423`), commande `fault osv on` (C-123) ;
   - `acceptance-evidence-owner` : `mcs_ui_snapshot` (`:1604-1624`), branche `mcs-ui-proof` (C-099).

   Les 22 autres restent dans le périmètre. Parmi eux, `acceptance-ui-runner-image` est atteint par le retrait d'un projet (`projet_retirer_corps`, `:901`, puis `public_ui_runner_restaurer`, `:592`). `day0-empreintes` reste aussi (remarque du §12.6).

   Les gestes :
   - **Marqueurs.** Le marqueur `contract` des deux cas paramétrés passe de la fonction aux paramètres : `pytest.param(fid, marks=pytest.mark.contract("C-124"))` pour les 22, `contract("C-123")` et `contract("C-099")` pour les deux sortis. Ceux-ci sont alors sautés hors périmètre (`conftest.py:91-94`).
   - **Texte commun aux deux images.** Chaque fragment du périmètre reçoit un texte `sh -c` équivalent, qui n'emploie que `sh`, `printf`, `wget` et `sha256sum` : la requête HTTP du fragment avec le jeton `$MCA_API_TOKEN`, la lecture de la variable d'environnement, ou l'empreinte. Dans `test_c124_all_24_in_scope_pod_fragments_on_reference`, ce texte est joué en plus dans l'image Python : même code et même sortie consommée que le fragment.
   - **Jumeau `needs_go`** (`:485` et suivantes). Il joue le même texte dans le conteneur du contrôleur Go, et exige le même code et la même sortie consommée. Il ne demande plus de sous-commande à l'image Go : `GO_POD_24` (`mca-controller pod …`) est contraire à `architecture.md` et reste dans le module, non appelé. `command -v python3` échoue dans l'image Go.
   - **Liste finale.** Elle est consignée au fil : identifiant, fichier:ligne, fonction appelante, commande du périmètre.

   Si un fragment ne s'écrit pas avec ces seuls programmes, l'exécuteur suspend ce fragment et le consigne.
6. **CR2.6 — Écarts au `test-design.md` (CR2-A).**
   - Consigner au fil, sans renommer les cas : C-066.2 et C-067.2 jouent les modes Playwright et les rapports, car le worker n'applique pas lui-même les chemins interdits (c'est le contrôleur, C-032).
   - Jouer le cas Linux de C-068 (`_run_ui_test_in_linux`) dans l'image `ui-runner`, où `mca-ui-test` est installé (`code/images/Dockerfile.ui-runner:23-24`) : en référence, `ct.worker_image("ui-runner")`, avec le `mca_ui_test.py` de `REF` monté sur `/opt/mca/mca_ui_test.py` ; sur go, `ct.go_role_image("ui-runner")`.
   - `ct.worker_image` compare au repli tout le contexte de construction du rôle, et non plus `files[:2]` : pour `ui-runner`, les fichiers de Node et du navigateur comptent.
7. **CR2.7 — Registre.** C-124 et C-140 sortent en CR2-A, dans le commit qui livre leur preuve. En CR2-B, C-141 passe à `lot = "T4"`, avec le manque « reprise croisée des sessions console, par l'écran (`termscreen`) ». Après CR2, `grep -c 'lot = "CR"' "$T/partial.toml"` → 10.
8. **CR2.8 — Cas anciens de C-124 (CR2-B ; ajouté par la supervision à la réception de CR2-A, 2026-11-27).** Les cas de C-124 qui passent par `pod()` (`test_c110_c124_platform_and_pod_cli.py`, de `test_c124_etat_test_sans_acceleration_ni_retenue` à `test_c124_etat_d_une_tache_lu_dans_l_etat_du_contrôleur`) lancent encore, sur la cible go, `/gobin/mca-controller pod …` (`go_pod_args`, `:45-56`). C'est une sous-commande que seule l'image Go connaîtrait, contraire à `architecture.md` (« Pilotage du contrôleur en service »), comme `GO_POD_24` (CR2.5). Les gestes :
   - sur la cible go, `pod()` joue dans le contrôleur Go le texte `SH_24` du fragment (même chemin que `_exec_sh_24`, avec l'environnement que le cas transmet) ; `go_pod_args` reste dans le module, non appelé ;
   - chaque cas garde, sur la cible go, ses attendus d'effets sur l'état du contrôleur et de sortie consommée ; pour un refus (mauvais jeton, action inconnue, projet qui n'est pas arrêté, empreintes non conformes, clé absente), il exige un code non nul et une sortie consommée vide ; le code exact du fragment (1) n'est exigé que sur la cible python ;
   - `test_c124_sonde_dns_up_down_partiel` joue le fragment `acceptance-dns`, sorti du périmètre (CR2.5) : son marqueur passe de `contract("C-124")` à `contract("C-123")`, et le cas est sauté hors périmètre, jamais supprimé.

   Si un attendu ne s'écrit pas avec le seul texte commun, suspendre ce cas et le consigner.

**Vérifiable à la fin de CR2 (session CR2-B).**
- Contrôles communs 1 à 6 et 8 sur les cas modifiés (expression `-k` dite au fil). Contrôle 7 : `grep -c 'lot = "CR"' "$T/partial.toml"` → 10, et la ligne de C-141 porte `lot = "T4"`.
- Implémentations nulles (quatre variantes, mode diagnostic des images) sur les cas de CR2 → 0 cas vert hors exceptions nommées au fil, aucun « image Go absente ».
- `grep -nE '"recette", *"quick-start"' "$T/test_c140_c141_cross_compat.py"` → seulement dans le cas marqué C-072/C-073.
- Passage complet Python, trois fois de suite → `EXIT=0`, C-140 compris.
- Passage complet Go, puis `compare_reports.py` depuis le rapport Go de `base-9c4b3202` → aucun cas de T1 rouge pour une raison du banc.

#### CR3 — Cas de T2 (T2-1 à T2-5, R-33)

1. **CR3.1 — Canal du contrôleur (T2-1, CR3-A).** Sur la cible go, le simulateur rend 127 à tout `kubectl exec … deploy/mca-controller … python3` et le note. `_t2_run`, qui lance les étapes de T2, vérifie après chaque étape jouée sur la cible go `cli.assert_no_call(tool="kubectl", regex=r"\bexec\b.*\bpython3?\b")` et l'absence de `local-call`. Cela vaut pour tous les cas de T2, dont ceux qui pilotent le contrôleur par fragments :
   - C-118 `--work` ;
   - C-119 Pause et Production ;
   - C-113 `--resume-project`, `--reconcile-projects` et `--add-project` (`validate_project_reference`, Day-0 `:5406`) ;
   - C-122 `--remove-project` et la matrice ;
   - C-114 `--verify` (`verify_security_debt`, `:4538` ; `renovate_temoin_rafraichir`, `:4582` ; `verify_operations`, `:4667`) ;
   - C-112 et C-110, installation et finalisation (`plateforme_reappliquer_pause`, `:460` ; `finalize`, `:5316`).

   Les effets restent relevés sur le contrôleur doublé (CR1.4), quel que soit le canal.
2. **CR3.2 — Arrêt pendant un test (T2-2, CR3-A).** Dans `test_c119_stop_during_test_and_stop_and_reset_single_confirm_and_incomplete_reset` (`:841-892`) :
   - ne plus poser `MCA_RECETTE_SCRIPT` ni écrire `recette-stub.sh` ;
   - jouer `stop` pendant un test par le chemin par défaut, sur la plateforme doublée de la matrice C-122 :
     - la remise à zéro est jouée avant l'arrêt : projets de démonstration retirés, `client-prod` intact ;
     - un seul passage de `fstrim` par nœud a lieu pendant tout l'arrêt, après la remise à zéro. La référence pose `MCA_SANS_TRIM=1` à sa remise à zéro (`bin/platform_mca.sh:411`, `bin/acceptance_mca.sh:1365`) ; une version Go la fait en interne (décision 27.1) ;
     - `test_coupe` est noté si la remise à zéro échoue (par exemple jeton Woodpecker refusé) ;
     - l'arrêt est mené jusqu'aux VM ;
   - garder le refus `MCA_FLEET_RESTORE=1`, et jouer `stop-and-reset` hors test avec une seule confirmation.

   `_seed_dirty_demo`, défini aujourd'hui dans la matrice, devient une aide du module.
3. **CR3.3 — Adoption C-117 (T2-3, CR3-B).** Nouveau cas `test_c117_adopt_platform_confirmed_trace_absent_and_foreign`, `@pytest.mark.contract("C-117")` et `@pytest.mark.command("plateforme-demarrer")`, sur la plateforme doublée. Le dépôt du dossier est initialisé d'abord (`_t2_init_work_git_repo(work)`) : `platform_owner_reserve` lit `git rev-parse HEAD` (`platform_folder.sh:266`). Messages relevés dans `code/mca/tools/platform_folder.sh:213-216` et `:280-305`. Scénarios :
   - API muette et reçu absent : `bin/platform_mca.sh start` sort en 2 avec « CONFIRM_ADOPT=mca-cluster bin/mca-init-day0-kiac_mca.sh --adopt-platform », aucun démarrage ;
   - `--adopt-platform` sans `CONFIRM_ADOPT` : code 2, « Adoption refusée : confirmez le nom exact avec CONFIRM_ADOPT=mca-cluster. », reçu non écrit ;
   - `CONFIRM_ADOPT=mca-cluster`, API qui répond, trace de ce dossier : code 0, reçu écrit, égal à la trace ;
   - même chose sans trace : code 0, reçu à l'état `adopted`, ConfigMap `mca-installation` publiée ;
   - trace d'un autre dossier : code 2, « déjà installée depuis <dossier> », reçu non écrit ;
   - API muette, cluster listé par `kiac get clusters` : démarrage puis adoption, code 0 ; cluster absent : « adoption impossible : aucune plateforme de ce nom », code 2.

   `--adopt-platform` ne porte aucun marqueur `command` : elle n'est ni dans `commandes.toml` ni dans `commands.md`, bien que documentée (`all-commands.md:16` ; remarque du `check-tests.md` §12.6). Le cas de refus existant (`:1314`) vérifie aussi qu'aucun appel `kubectl` ne modifie, comme pour `kiac` et `container`.
4. **CR3.4 — C-111 sans Python (T2-4, CR3-B).** `test_c111_only_controller_rebuilds_controller_only` (`:1208`) perturbe une entrée présente sur les deux cibles : une ligne de commentaire ajoutée à `work/code/images/Dockerfile.controller`, qui entre dans l'empreinte du contrôleur (`bin/offline_images_download_script_kiac_mca.sh:75`). Seule l'archive du contrôleur change (empreinte et `SHA256SUMS`).
5. **CR3.5 — Désinstallation** (`test_c122_teardown…`, T2-5, CR3-B) :
   - poser les jetons factices sous les noms du produit, `work/.local/secrets/woodpecker-token.txt` et `sonar-token.txt` : conservés après `--check` et après un refus, effacés après la désinstallation confirmée (`mca-init-day0-kiac_mca.sh:5847`). Le contexte `kubectl` est retiré ;
   - remplacer `assert r_rem.code in (0, 1)` (`:1454`) par deux scénarios déterministes :
     - le fichier des hôtes du cas est placé dans un dossier rendu non inscriptible (0555), et la façade `sudo` échoue : des lignes `*.local` restent, code 1, message « Désinstallation terminée, SAUF » ;
     - même état avec `MCA_TEARDOWN_SANS_RESTE=1` : code 0.

     Rétablir les droits en fin de cas ;
   - jouer `CONFIRM_DESTROY=mca-cluster bin/mca-init-day0-kiac_mca.sh --destroy`, puis `--teardown`, sur une plateforme semée à nouveau (`seed_cluster`, `_t2_seed_owner`) : cluster détruit ; contexte, jetons et `MCA_ETAT_FICHIER` effacés ;
   - avec un test en cours (ConfigMap `mca-recette-accelere`), la référence ne refuse pas la désinstallation : aucun refus n'est relevé à `c128f58f` dans `teardown_mca.sh` ni dans le Day-0. Figer ce comportement et consigner au fil l'écart au `test-design.md` §3 C-122.1. Le refus de « Désinstaller » pendant un test n'existe que dans la console (`code/mca/console/plateforme.py:95`, `:107`) : il relève de C-077, au lot T4.
6. **CR3.6 — Modes du Day-0** (`test_c113…`, T2-5, CR3-C) :
   - `--reinstall-infra-repo` confirmé : `DELETE /api/v1/repos/ci-admin/infra-gitops`, puis recréation, dans `phttp.requests` (`mca-init-day0-kiac_mca.sh:2805`) ; le commit de `main` diffère de celui d'avant ;
   - `--add-project` d'un projet autre que `demo-app`. La référence exige le dépôt (`fj_expect 200`, `:4366`) et la destination GitOps, base et production (`:4377-4381`) : le cas les sème avant l'appel, comme aujourd'hui. Il vérifie ensuite chaque effet :
     - collaborateurs (`:4368-4369`) ;
     - étiquettes et réglages de fusion ;
     - protection exacte de `main` (`:4372-4376`) ;
     - activation Woodpecker et webhook ;
     - configuration Renovate.

     Un second appel, base absente, sort en erreur avec « destination GitOps absente », sans effet. En mode reconcile, le Day-0 ne crée aucun projet SonarQube : consigner au fil l'écart avec C-113.2 du `test-design.md` ;
   - `--reconcile-projects` : partir d'un écart (protection de branche retirée, enregistrement Woodpecker absent) et vérifier qu'il est réparé.
7. **CR3.7 — `--lan-check`** (`test_c120…`, `:1008`, CR3-C). Deux scénarios déterministes, avec `lsof` doublé : sinon, `lan_port_owner` (Day-0 `:1867-1869`) lit le vrai poste.
   - Pair déclaré, résolu par la doublure Tailscale, SSH en code 255 : sa ligne est `pending` (« aucun pair de la table joignable en SSH », `:2938`) ; toutes les autres lignes sont `ok` ou `info` ; verdict `NO-GO`, code 1.
   - Pair introuvable sur le réseau : ligne `info` (`:2935`), code 0.

   Dans les deux, `(code == 1) == (verdict == "NO-GO")` (`lan_check`, `:3028-3032`). Le verdict peut aussi valoir `SANS OBJET` (`:3017-3018`). Le cas GO, avec un pair joignable, se joue en T3 (`peer_mac.py`).
8. **CR3.8 — Production et Pause pendant un test** (`test_c119_production_refused…`, CR3-A) :
   - remplacer `r2` par `r_pause` (`:760`) ;
   - affirmer la levée des retenues que fait `fast off` : ConfigMap `mca-recette-retenue` vidée, et appel `demo-hold … lever` relevé dans `controller_demo_hold_calls` (CR1.4a).
9. **CR3.9 — Cycle arrêt et démarrage** (`test_c119_stop_and_start…`, `test-design.md` §3 C-119.3, CR3-A). Ajouter :
   - l'ordre inverse au démarrage, pour les nœuds et les services (`platform_mca.sh:604`) ;
   - `test_coupe` noté par `start` après une coupure en test (`:642`) ;
   - l'échec de la reprise réseau pendant `start`, dont la cause et la solution sont rendues (MCA-399, `MCA_REPRISE_RAPPORT`) ;
   - un second `stop` qui n'écrase ni `replicas` ni `selfheal` mémorisés (`:429`, `:438`) ;
   - l'ordre `SERVICES_ARRET` et l'appel de `trim_nodes` à l'arrêt.
10. **CR3.10 — Installation** (C-110, CR3-C) :
    - `setup --check` : affirmer la ligne exacte `GO : l'installation peut commencer (<n> étape(s) à faire) : bin/setup_mca.sh` (`bin/setup_mca.sh:477`), et l'absence de toute ligne qui commence par `NO-GO`, au lieu de `"GO" in r_go.out` (`:2586`) ;
    - panne sur `--verify` (`test_c110_setup_verify_failure_red_report_no_pause`, `:2650-2670`) : vérifier, en plus du texte, que l'étape 13 n'a pas eu lieu. Le champ `geste` d'`mca-plateforme-etat` et d'`MCA_ETAT_FICHIER` reste `installation` :
      - l'installation neuve écrit `pause` / `installation` (Day-0 `:539`) ;
      - seule la Pause de l'étape 13 écrit `Pause` (`platform_mca.sh:242`).

      À ce stade, Renovate suspendu et la Pause posée au contrôleur sont normaux (Day-0 `:4443-4446`, `:5975-5976`) : ils ne prouvent rien.
11. **CR3.11 — État** (C-118, CR3-A). Golden de niveau B (`compare.golden`) pour `status --json` dans les six états, et pour `--work`, espace récupérable compris. Seules ces normalisations sont permises (`test-strategy.md` §5) :
    - `depuis` semé à une valeur fixe ;
    - `normalize.tmpdir` sur `identite` ;
    - `normalize.keys` sur les `duree_*` ;
    - `MCA_GOVERNANCE_SCOPE=lan`.

    Les golden sont produits par la cible python, relus, puis rejoués deux fois.
12. **CR3.12 — Remise à zéro interne** (matrice C-122, CR3-A). Semer les paquets de preuves `mca-evidence-*` (`bin/acceptance_mca.sh:992`), les comptes de `comptes_de_test` (`:983`) et un historique d'`apps-gitops` (`:1222`). Vérifier en plus :
    - que `demo-app` est remis à neuf (dépôt, `apps-gitops`), et que les preuves et les comptes sont effacés : requêtes `DELETE` attendues, relevées dans `phttp.requests` ;
    - que le scénario 4 rend le verdict NO-GO.
13. **CR3.13 — Défaut R-33 (CR3-B).** Nouveau cas `test_c122_reset_platform_with_installation_receipt_r33`, avec `@pytest.mark.contract("C-122")`, `@pytest.mark.command("remise-a-zero-plateforme")` et le commentaire `# Réf. risks.md R-33`. Il fige la référence avec le reçu présent : code 2, cluster détruit (`kiac delete`) et non recréé, reçu toujours présent, refus « API injoignable : démarrer en premier ». Le cas existant, où le reçu est effacé (`:1921`), reste le chemin nominal.
14. **CR3.14 — Registre (CR3-C).** C-110, C-111, C-112, C-113, C-114, C-117, C-118, C-119, C-120 et C-122 sortent chacun dans le commit qui livre la preuve de son dernier point. Après CR3, `grep -c 'lot = "CR"' "$T/partial.toml"` → 0.

**Vérifiable à la fin de CR3 (session CR3-C).**
- Contrôles communs 1 à 8.
- Trois passages complets Python au même SHA, sur données neuves : `EXIT=0`, aucun saut inattendu.
- `compare_reports.py`, du rapport Python de `base-9c4b3202` au rapport final : aucun cas cassé ni retiré. Les écarts sont des cas ajoutés ou sortis du périmètre, nommés au fil (réception de B0, `plan.md` §3 bis).
- Implémentations nulles (quatre variantes, mode diagnostic des images) sur les cas de CR2 et CR3 → 0 cas vert hors exceptions nommées au fil.
- Passage complet Go, puis `compare_reports.py` depuis le rapport Go de `base-9c4b3202` : chaque cas cassé est un faux vert révélé, nommé au fil ; aucun cas rouge pour une raison du banc.
- `grep -nE 'in \(0, 1\)|woodpecker_token|MCA_RECETTE_SCRIPT' "$T/test_c110_c124_platform_and_pod_cli.py"` → vide.
- `grep -c 'adopt-platform' "$T/test_c110_c124_platform_and_pod_cli.py"` → au moins 1.

#### Supervision orchestrée de la suite (CR, audit, T3 à T8)

Message que l'utilisateur envoie à un superviseur Opus pour faire réaliser, sans lui, tout ce qui suit l'audit du 2026-11-26. C'est l'envoi de ce message qui vaut accord ; tant qu'il n'est pas envoyé, rien n'est autorisé.

```text
Tu es le superviseur d'MCA-389 (« Tube migration »). Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle. Tu réponds en français ; commandes et options en anglais US.

Accord d'exécution de l'utilisateur : « J'autorise l'exécution d'MCA-389 selon plan.md et supervision.md : les huit sessions du lot CR (CR1-A à CR3-C), l'audit indépendant de CR, les reprises qu'il demande, puis les lots de tests T3 à T8, avec leurs tests, leurs documents de suivi et leurs commits poussés sur la branche mca-389-tube-migration et sur main pour le ticket. Le superviseur corrige lui-même, sur la branche d'issue, un défaut certain et local d'une session livrée, et corrige la spécification du ticket quand les décisions déjà prises déterminent la réponse. Ni fusion, ni cluster, ni secret, ni installation hors du venv du banc et du cache Go des clones, ni lot Go. »
Accord d'orchestration de l'utilisateur : « orchestration OK, max 2 : un exécuteur à la fois, plus au besoin un relecteur ou l'auditeur indépendant. »

But : concrétiser. Tu mènes le travail jusqu'au bout sans revenir vers moi, sauf pour une décision qui n'appartient qu'à moi. Tu enchaînes les sessions tant que les contrôles sont verts ; tu ne t'arrêtes ni pour me rendre compte d'une étape, ni pour demander la permission de continuer.

À lire d'abord, en entier, sur origin/main (git clone https://github.com/brainztorm/mca.git /tmp/mca389-orch-main) : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/skills/orchestration-ok, supervision-plan, issue-workflow, commit-and-push, user-arbitration ; dans issues/present/0389/ : plan.md §3 bis, supervision.md (règles de tous les prompts, message de lancement d'un lot du testeur, contrôles communs 1 à 8, section CR en entier, sections T3 à T8), check-tests.md §12 en entier, test-design.md, architecture.md, risks.md, et les dernières entrées de comments.md. Le dernier SHA reçu de la branche est dans le fil (9c4b3202 au 2026-11-26, avant CR).

Dossiers : ton clone de main ci-dessus pour le ticket et le fil ; ton clone de vérification de la branche, /tmp/mca389-orch-branche (git clone https://github.com/brainztorm/mca.git puis git switch mca-389-tube-migration), avec son venv (/opt/homebrew/bin/python3.15 -m venv .local/venv-tube-migration ; pytest==9.2.0, coverage==7.17.4, hypothesis==6.170.17 ; PyYAML==6.0.3 depuis son sdist, empreinte d76623373421df22fb4cf8817020cbb7ef15c725b9d5e45f17e189bfc384190f contrôlée, commande exacte dans le prompt d'audit de supervision.md) et son cache Go (README du banc, commande 2). Chaque exécuteur a son propre clone sous /tmp ; tu n'écris jamais dans le sien, il n'écrit jamais dans les tiens. Mise à jour d'un clone : git fetch puis git pull --ff-only (avance rapide seulement, jamais de commit de fusion).

Base de comparaison : avant de confier CR1-A, fais toi-même, dans un clone neuf à 9c4b3202 (/tmp/mca389-orch-base), un passage complet Python et un passage complet Go (MCA_CONTRACT_RUN_ID=base-9c4b3202). Ces deux rapports servent à toutes tes comparaisons.

Déroulé, strictement séquentiel (un seul gros passage de tests à la fois sur la machine : la charge fait échouer C-032) :
1. Sessions CR1-A, CR1-B, CR1-C, CR2-A, CR2-B, CR3-A, CR3-B, CR3-C, dans cet ordre. Pour chacune :
   a. prérequis : tête de la branche = SHA rendu par la session précédente (9c4b3202 pour CR1-A), aucun blocage ouvert au fil ;
   b. confie-la à un sous-agent neuf (Agent, model opus, run_in_background false) avec le « Message de lancement d'un lot du testeur » de supervision.md, collé tel quel, champs remplis : <LOT> = l'identifiant de la session, <SHA DE DÉPART>, et <CITATION EXACTE DE L'ACCORD> = l'accord d'exécution ci-dessus, mot pour mot ; ajoute-lui le nom de son clone (/tmp/mca389-<session>-branche et /tmp/mca389-<session>-main) ;
   c. à son retour, vérifie dans ton clone, jamais en le croyant sur parole : contrôles communs 1, 2, 6, 7 (compte attendu de la session) et 8 ; les cas touchés trois fois de suite sur Python ; implementation_nulle.py sur eux ; en fin de CR1, de CR2 et de CR3, tout le « Vérifiable à la fin » du sous-lot, comparaisons depuis ta base comprises ;
   d. écart : établis la cause (défaut de la session, environnement, aléa de charge rejoué en entier). Défaut certain et local : corrige-le toi-même sur la branche, un commit « MCA-389 : … » ciblé, puis rejoue les contrôles touchés. Défaut large : relance la même session avec un exécuteur neuf, en lui donnant le constat. Spécification fausse que les décisions prises tranchent : corrige supervision.md ou test-design.md sur main, commit poussé, cité au fil ;
   e. écris au fil sur main une entrée « ## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, supervision) » : session, SHA, contrôles en commande → résultat, faux verts révélés, corrections faites, agent employé (nombre, rôle, modèle) et ce que tu as revérifié ; commit poussé ; puis session suivante.
2. Audit indépendant : confie à un sous-agent neuf (model opus, run_in_background false), qui n'a rien fait du lot, le prompt de supervision.md « Réception de CR et audit indépendant », collé tel quel. Revérifie chacun de ses écarts bloquants. NO-GO : fais corriger (étape 1.d), puis rejoue l'audit avec un nouvel auditeur, jusqu'à « GO pour passer à T3 ». Écris son verdict et tes contre-vérifications au fil : B0, T1 et T2 sont alors reçus.
3. Lots T3, T4, T5, T6, T7, T8, dans cet ordre, de la même façon (étape 1, sections du lot dans supervision.md), en reprenant les notes que la section CR leur a laissées (T4 : sessions console de C-141, « Désinstaller » pendant un test ; T5 : R-11 sur controller.md, lancer_controles.py:702). T8 lance seul le contrôle complet bin/check_all.sh, comme le dit sa section.
4. Fin : bilan au fil, cases d'« Attendu » cochées seulement si prouvées, branche poussée, aucune fusion. Puis compte rendu.

Règles constantes :
- Lis et applique AGENTS.md à chaque reprise : aucune fusion, aucun cluster, aucun secret lu (.local/secrets/, ~/.omlx/api_key), aucun sudo, aucune installation hors venv et cache Go, aucune nouvelle issue, aucun code Go ni fichier du produit (seul code/tests/contract/ change sur la branche ; le ticket sur main).
- Au plus 2 sous-agents à la fois ; jamais un agent en arrière-plan pendant que tu rends la main ; tu ne rends la main qu'à la fin, ou sur une décision qui m'appartient.
- Apple container : s'il est arrêté au départ, il est démarré pour les cas en conteneur et remis à l'arrêt à la fin ; une seule session l'emploie à la fois.
- Décision qui m'appartient (périmètre, architecture, sécurité, coût, irréversible, ou consigne contradictoire) : consigne-la au fil et dans design.md, pose-la selon user-arbitration (question numérotée, autonome, présentation fonctionnelle d'abord), puis continue tout ce qui n'en dépend pas avant de rendre la main. Les constats du check-tests.md §12.6 (day0-empreintes, --adopt-platform, boucle locale hors du port 8000, canal du Service dans architecture.md) se rappellent dans le compte rendu final, sans bloquer le travail.
- La correction du défaut de la référence R-33 n'est pas dans cet accord : il reste figé par son cas.
- À tout arrêt : tout est commité et poussé, le non vérifié en « MCA-389 : WIP, non validé : … » sur la branche ; git status --short et git log @{u}.. vides dans tes clones.

Compte rendu final, en français : sessions et lots reçus avec leurs SHA ; verdict de l'audit indépendant ; faux verts révélés ; corrections faites par toi ; agents employés ; ce qui reste ouvert et pourquoi ; questions numérotées s'il en reste ; état de nettoyage (clones propres, Apple container dans son état de départ).
```

#### Reprise de la supervision orchestrée (pauses du 2026-11-26 et du 2026-11-27, CR2-B commencée)

La supervision orchestrée a été mise en pause à la demande de l'utilisateur : le 2026-11-26 à 18:24 et à 20:55, puis le 2026-11-27 vers 10:25, CR1 et CR2-A reçues, CR2-B commencée et coupée avant tout passage de ses cas (fil, entrées de pause). Message que l'utilisateur envoie au superviseur qui reprend ; comme les précédents, c'est son envoi qui vaut accord.

```text
Tu es le superviseur d'MCA-389 (« Tube migration »). Tu reprends une supervision en cours, mise en pause le 2026-11-27 vers 10:25 à la demande de l'utilisateur. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle. Tu réponds en français ; commandes et options en anglais US.

Accord d'exécution de l'utilisateur : « J'autorise l'exécution d'MCA-389 selon plan.md et supervision.md : les huit sessions du lot CR (CR1-A à CR3-C), l'audit indépendant de CR, les reprises qu'il demande, puis les lots de tests T3 à T8, avec leurs tests, leurs documents de suivi et leurs commits poussés sur la branche mca-389-tube-migration et sur main pour le ticket. Le superviseur corrige lui-même, sur la branche d'issue, un défaut certain et local d'une session livrée, et corrige la spécification du ticket quand les décisions déjà prises déterminent la réponse. Ni fusion, ni cluster, ni secret, ni installation hors du venv du banc et du cache Go des clones, ni lot Go. »
Accord d'orchestration de l'utilisateur : « orchestration OK, max 2 : un exécuteur à la fois, plus au besoin un relecteur ou l'auditeur indépendant. »
Choix des agents (utilisateur, 2026-11-26) : « confie surtout a du sonnet ... moins chere et bon en code ... en tout cas adpate bien ton choix d'agents aux taches et au niveau d'effot. je te laisse libre, mais fait ça bien ». Les sessions du testeur vont à Sonnet, effort élevé ; l'audit indépendant à Opus (.claude/skills/orchestration-ok).
Accord d'installation (utilisateur, 2026-11-27) : « Je t'autorise a installer les librairies go ou ptyhon necessaire a ton travail ».
Aucune fenêtre de confirmation (utilisateur, 2026-11-27 : « pourquoi tu continue de poser des questions ? », puis, sur les deux mesures, « 1. si ça ne gene pas leur travail ok 2. idem ») : aucun sous-agent ne lance une commande soumise à confirmation par les règles « ask » de .claude/settings.json (pip install, git restore, git checkout -- <fichier>, git stash, git clean, git branch -D, git commit --amend, gestes protégés de la plateforme hors des tests) ; le venv du banc se copie d'un modèle vérifié par la supervision ; une modification provisoire s'annule depuis une copie du fichier.

But : concrétiser. Tu mènes le travail jusqu'au bout sans revenir vers moi, sauf pour une décision qui n'appartient qu'à moi. Tu enchaînes les sessions tant que les contrôles sont verts ; tu ne t'arrêtes ni pour me rendre compte d'une étape, ni pour demander la permission de continuer.

État à la reprise (à revérifier avant d'agir, dans le fil et par git) :
- CR1 est reçue : CR1-A de 9c4b3202 à 5c35eefc, CR1-B de 5c35eefc à 6e3f2452, CR1-C de 5a84029c à 9c737bd7, puis 8becf824, correction du simulateur par la supervision (C-121 : /mca-restore servi dans le pod d'aide de l'image Go dédiée). Fil : réception du 2026-11-27 03:02, qui précise aussi le critère des implémentations nulles (contrats non encadrés seulement parmi ceux du registre, aujourd'hui C-131 et C-134 ; 28 cas de comportement verts nommés).
- CR2-A est reçue : de 8becf824 à 5d00b9f1 (fil : 2026-11-27 09:20). La supervision y a ajouté le point CR2.8 (cas anciens de C-124 par le texte SH_24 sur la cible go, sonde DNS marquée C-123), confié à CR2-B.
- CR2-B est commencée, pas reçue. La tête de mca-389-tube-migration est 5f9bec24, « MCA-389 : WIP, non validé : CR2.2, CR2.3, CR2.8 (CR2-B coupée) », posé sur 5d00b9f1 : c'est le SHA de départ de CR2-B. Il porte le travail non joué de l'exécuteur coupé : CR2.8 (test_c110_c124_platform_and_pod_cli.py), CR2.3 (Jobs et pipelines), un brouillon de CR2.2 (test_c140_c141_cross_compat.py, fakes/shared_platform.py) ; partial.toml y passe déjà C-141 à lot = "T4", ce qui ne se garde que si CR2.2 et CR2.3 sont prouvés. Le nouvel exécuteur relit git diff 5d00b9f1..5f9bec24 contre CR2.2, CR2.3, CR2.7 et CR2.8, le corrige, le prouve, puis fait tout le « Vérifiable à la fin de CR2 ».
- Restent, dans cet ordre : CR2-B, CR3-A, CR3-B, CR3-C, l'audit indépendant, puis T3 à T8 et le bilan.
- Dossiers d'autres agents, à ne jamais toucher : /tmp/mca389-cr1-c*, /tmp/mca389-cr2-a*, /tmp/mca389-cr2-b-*, /tmp/mca389-cr-base-cr1-c5, /tmp/mca389-cr-base-cr2-b. Le nouvel exécuteur de CR2-B prend /tmp/mca389-cr2-b2-branche, /tmp/mca389-cr2-b2-main et /tmp/mca389-cr-base-cr2-b2.
- Bases à 9c4b3202 (MCA_CONTRACT_RUN_ID=base-9c4b3202), mesurées quatre fois avec les mêmes comptes, la dernière le 2026-11-27 vers 10:00 : Python 658 réussis, 162 sautés, EXIT=0 ; Go 346 réussis, 351 en échec, 36 erreurs, 89 sautés, EXIT=1. Une base peut porter un aléa (C-032 sous charge ou conteneur restant d'un passage coupé ; C-140 de 9c4b3202, qui vise le port 8000) : rejoué seul, il passe.
- Apple container a été remis à l'arrêt à la pause : démarre-le (/opt/homebrew/bin/container system start) avant de confier une session, et remets-le à l'arrêt à la fin, ou à tout arrêt. Les conteneurs kiac-* sont les VM de clusters, arrêtées : n'y touche pas.
- Durées mesurées : CR1-C 3 h 43 (Sonnet), CR2-A 47 min (Sonnet, troisième exécuteur) ; un passage complet Python 50 min, Go 10 min, les implémentations nulles sur tout le banc 1 h.

À lire d'abord, en entier, sur origin/main : AGENTS.md ; PROJECT_RULES.md §4 ; .claude/skills/orchestration-ok, supervision-plan, issue-workflow, commit-and-push, user-arbitration ; dans issues/present/0389/ : plan.md §3 bis, supervision.md (règles de tous les prompts, message de lancement d'un lot du testeur, contrôles communs 1 à 8, section CR en entier dont la « Reprise de CR1.1c », la correction de la fin de CR1 et CR2.8, « Supervision orchestrée de la suite » et cette « Reprise », sections T3 à T8), check-tests.md §12 en entier, test-design.md, architecture.md, risks.md, et dans comments.md toutes les entrées depuis le 2026-11-26 11:14.

Dossiers. Ils me sont ouverts pour cette tâche et tu en hérites ; vérifie chacun (git status --short vide, SHA attendu), et refais-le selon la même recette s'il manque (le /tmp du Mac se vide au redémarrage) :
- /tmp/mca389-orch-main : clone de main, pour le ticket et le fil (git fetch puis git pull --ff-only avant d'écrire) ;
- /tmp/mca389-orch-branche : clone de vérification de la branche, à 5f9bec24, avec son venv (.local/venv-tube-migration : Python 3.15 de Homebrew, pytest==9.2.0, coverage==7.17.4, hypothesis==6.170.17, PyYAML==6.0.3 depuis son sdist, empreinte d76623373421df22fb4cf8817020cbb7ef15c725b9d5e45f17e189bfc384190f contrôlée, commande exacte dans le prompt d'audit de supervision.md) et ses binaires Go (README du banc, commande 2 ; le code Go ne change pas pendant CR ni T). S'il faut refaire ce venv, c'est toi qui lances pip install, au premier plan : la fenêtre de confirmation vient alors à l'utilisateur, une seule fois, au début de ta reprise ;
- /tmp/mca389-venv-modele/venv-tube-migration : copie de ce venv, vérifiée, que les exécuteurs copient dans leur clone (cp -R, puis "$V/python" -m pytest, jamais "$V/pip" ni "$V/pytest") ; refais-la par cp -R depuis ton venv s'il manque ;
- /tmp/mca389-orch-base : clone détaché à 9c4b3202 ; ses rapports .local/test-tmp/base-9c4b3202/rapport-python.json et rapport-go.json servent à toutes tes comparaisons (copies : /tmp/mca389-orch-logs/base-rapport-python.json et base-rapport-go.json). S'ils manquent, refais les deux passages complets dans un clone neuf à 9c4b3202 avant toute comparaison ;
- /tmp/mca389-orch-logs : outils de la supervision. mkprompt.py <SESSION> <SHA> ["<complément>"] [<nom des clones>] écrit le message de lancement d'une session (prompt-<nom>.txt) : le gabarit de supervision.md (lancement-gabarit.txt), l'accord d'exécution mot pour mot (accord.txt) et les compléments de passation ; copie-le en /tmp/mca389-lancement-<nom>.txt et donne à l'exécuteur un court message qui lui demande de lire ce fichier en entier puis de l'appliquer. extra-<nom>.txt garde les compléments propres à chaque session (extra-cr2-b2.txt pour la reprise de CR2-B, déjà à jour de 5f9bec24). S'ils manquent, extrais de nouveau les blocs de supervision.md et reprends les compléments ci-dessous.
Chaque exécuteur a son propre clone sous /tmp ; tu n'écris jamais dans le sien, il n'écrit jamais dans les tiens. Mise à jour d'un clone : git fetch puis git pull --ff-only (avance rapide seulement, jamais de commit de fusion).

Compléments de passation, à ajouter au « Message de lancement d'un lot du testeur » collé tel quel (champs remplis : <LOT>, <SHA DE DÉPART>, <CITATION EXACTE DE L'ACCORD> = l'accord d'exécution ci-dessus, mot pour mot) : noms de ses deux clones et tête attendue, à vérifier avant tout ; URL du dépôt (https://github.com/brainztorm/mca.git) ; copie du venv modèle et contrôle des versions (9.2.0 6.0.3 6.170.17 7.17.4) ; cache Go par go mod download et go mod verify, puis commande 2 du README ; machine MacStudio1 ; Apple container déjà démarré par la supervision, à laisser démarré ; un seul passage de tests à la fois ; tout conteneur mca-ct-* présent avant un passage est un reste, à retirer et à dire au fil ; les passages longs lancés en arrière-plan avec un délai long et attendus jusqu'au bout ; la liste des commandes soumises à confirmation, interdites ; interdits recopiés (secrets, sudo, cluster, fusion, nouvelle issue, bin/check_all.sh hors T8, port 8000 jamais joint) ; l'accord d'orchestration et l'accord d'installation pour information (lui ne lance aucun sous-agent et n'installe rien) ; l'état du lot à son départ (sessions reçues et leurs SHA, entrées du fil) ; l'ordre de ses points ; la consigne des bases dans son propre clone (/tmp/mca389-cr-base-<session>) quand sa session compare ; publier au fur et à mesure, sujets comptés avant le commit ; sorties courtes et fichier de notes, à cause de son contexte. Pour CR2-B : extra-cr2-b2.txt (SHA 5f9bec24, relecture du WIP d'abord, clones cr2-b2) ; s'il manque, écris ces compléments à partir de l'état ci-dessus.

Déroulé, strictement séquentiel (un seul gros passage de tests à la fois sur la machine : la charge fait échouer C-032) :
1. Sessions CR2-B, CR3-A, CR3-B, CR3-C, dans cet ordre. Pour chacune :
   a. prérequis : tête de la branche = SHA rendu par la session précédente (5f9bec24 pour CR2-B), aucun blocage ouvert au fil ;
   b. confie-la à un sous-agent neuf (Agent, model sonnet, effort élevé, run_in_background false) avec le message de lancement et ses compléments ;
   c. à son retour, vérifie dans ton clone, jamais en le croyant sur parole : contrôles communs 1, 2, 6, 7 (compte attendu de la session) et 8 ; les cas touchés trois fois de suite sur Python ; implementation_nulle.py sur eux ; le diff relu, et tout geste du testeur au-delà de la lettre vérifié dans la référence extraite ; les échecs Go classés (raison du banc ou défaut Go) en comparant leurs motifs à ceux de la base ; en fin de CR2 et de CR3, tout le « Vérifiable à la fin » du sous-lot, comparaisons depuis ta base comprises ;
   d. écart : établis la cause (défaut de la session, environnement, aléa de charge rejoué en entier). Défaut certain et local : corrige-le toi-même sur la branche, un commit « MCA-389 : … » ciblé, puis rejoue les contrôles touchés. Défaut large : relance la même session avec un exécuteur neuf, en lui donnant le constat. Spécification fausse que les décisions prises tranchent : mesure d'abord, puis corrige supervision.md ou test-design.md sur main, commit poussé, cité au fil ;
   e. écris au fil sur main une entrée « ## <date '+%Y-%m-%d %H:%M'> — <ton nom> (<ton modèle>, supervision) » : session, SHA, contrôles en commande → résultat, faux verts révélés, corrections faites, agent employé (nombre, rôle, modèle) et ce que tu as revérifié ; commit poussé ; puis session suivante.
2. Audit indépendant : confie à un sous-agent neuf (Agent, model opus, run_in_background false), qui n'a rien fait du lot, le prompt de supervision.md « Réception de CR et audit indépendant », collé tel quel, avec la copie du venv modèle au lieu de pip install et la liste des commandes soumises à confirmation. Revérifie chacun de ses écarts bloquants. NO-GO : fais corriger (étape 1.d), puis rejoue l'audit avec un nouvel auditeur, jusqu'à « GO pour passer à T3 ». Écris son verdict et tes contre-vérifications au fil : B0, T1 et T2 sont alors reçus.
3. Lots T3, T4, T5, T6, T7, T8, dans cet ordre, de la même façon (étape 1, sections du lot dans supervision.md), en reprenant les notes que la section CR leur a laissées (T4 : sessions console de C-141, « Désinstaller » pendant un test ; T5 : R-11 sur controller.md, lancer_controles.py:702, cas de C-131, C-134, C-138 et C-144 à rendre exigeants). T4 demande pyte==0.8.2 et wcwidth==0.9.5 : ajoute-les toi-même au venv modèle avant de le confier (pip install au premier plan, une fenêtre à l'utilisateur). T8 lance seul le contrôle complet bin/check_all.sh, comme le dit sa section.
4. Fin : bilan au fil, cases d'« Attendu » cochées seulement si prouvées, branche poussée, aucune fusion. Puis compte rendu.

Règles constantes :
- Lis et applique AGENTS.md à chaque reprise : aucune fusion, aucun cluster, aucun secret lu (.local/secrets/, ~/.omlx/api_key), aucun sudo, aucune installation hors venv et cache Go, aucune nouvelle issue, aucun code Go ni fichier du produit (seul code/tests/contract/ change sur la branche ; le ticket sur main).
- Au plus 2 sous-agents à la fois ; jamais un agent en arrière-plan pendant que tu rends la main ; tu ne rends la main qu'à la fin, ou sur une décision qui m'appartient. Tes propres passages longs se lancent en arrière-plan et s'attendent au premier plan, par tranches de dix minutes au plus.
- Aucun sous-agent ne lance une commande soumise à confirmation ; toi non plus, sauf pip install au premier plan quand le venv modèle doit être refait ou complété.
- Apple container : arrêté au départ, il est démarré pour les cas en conteneur et remis à l'arrêt à la fin ; une seule session l'emploie à la fois.
- Décision qui m'appartient (périmètre, architecture, sécurité, coût, irréversible, ou consigne contradictoire) : consigne-la au fil et dans design.md, pose-la selon user-arbitration (question numérotée, autonome, présentation fonctionnelle d'abord), puis continue tout ce qui n'en dépend pas avant de rendre la main. Les constats du check-tests.md §12.6 (day0-empreintes, --adopt-platform, boucle locale hors du port 8000, canal du Service dans architecture.md) se rappellent dans le compte rendu final, sans bloquer le travail.
- La correction du défaut de la référence R-33 n'est pas dans cet accord : il reste figé par son cas.
- À tout arrêt : tout est commité et poussé, le non vérifié en « MCA-389 : WIP, non validé : … » sur la branche (le travail non commité d'un exécuteur coupé se reporte par git diff et git apply dans ton clone) ; git status --short et git log @{u}.. vides dans tes clones ; Apple container remis à l'arrêt.

Compte rendu final, en français : sessions et lots reçus avec leurs SHA (CR1-A à CR2-A compris) ; verdict de l'audit indépendant ; faux verts révélés ; corrections faites par la supervision ; agents employés ; ce qui reste ouvert et pourquoi ; questions numérotées s'il en reste ; état de nettoyage (clones propres, Apple container dans son état de départ).
```

#### Réception de CR et audit indépendant

CR est reçu, et avec lui B0, T1 et T2, quand CR3-C est vérifié et qu'un autre superviseur a rendu « GO pour passer à T3 » avec le prompt ci-dessous. Il le joue dans sa propre session, en lecture seule. Son compte rendu s'écrit au fil, sur `main`, à la demande de l'utilisateur.

```text
Tu es un agent superviseur chargé d'auditer, de façon indépendante et en lecture seule, les corrections du lot CR d'MCA-389 (« Tube migration »), faites en huit sessions (CR1-A, CR1-B, CR1-C, CR2-A, CR2-B, CR3-A, CR3-B, CR3-C). Elles sont décrites dans issues/present/0389/supervision.md, section « CR — Corrections de B0, T1 et T2 », à partir des écarts de check-tests.md §12 (audit et relecture du 2026-11-26). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes de ton vrai nom et de ton vrai modèle. Tu réponds en français ; noms de commandes et d'options en anglais US.

Mode opératoire strict :
- Lecture seule : tu ne modifies aucun fichier du dépôt, ne crées aucun commit, ne fais aucune fusion, ne lances pas bin/check_all.sh (réservé à T8) et ne corriges rien. Un écart se documente : fichier, ligne, règle, preuve d'exécution, correction attendue.
- Clones neufs sous /tmp uniquement, jamais /Users/fire/code/projects/arm/mca ni le clone d'un autre agent :
  git clone https://github.com/brainztorm/mca.git /tmp/mca389-audit-cr-branche && git -C /tmp/mca389-audit-cr-branche switch mca-389-tube-migration
  git clone https://github.com/brainztorm/mca.git /tmp/mca389-audit-cr-main
- Aucun cluster réel, aucun secret, aucune installation globale. Dans /tmp/mca389-audit-cr-branche seulement, le venv du banc en Python 3.15 de Homebrew (le premier python3 du PATH peut être un autre Python) :
  cd /tmp/mca389-audit-cr-branche && /opt/homebrew/bin/python3.15 -m venv .local/venv-tube-migration && V=$PWD/.local/venv-tube-migration/bin
  "$V/pip" install pytest==9.2.0 coverage==7.17.4 hypothesis==6.170.17
  mkdir -p /tmp/mca389-audit-cr-dl && /opt/homebrew/bin/python3.15 -m pip download --no-deps --no-binary=:all: PyYAML==6.0.3 -d /tmp/mca389-audit-cr-dl
  shasum -a 256 /tmp/mca389-audit-cr-dl/pyyaml-6.0.3.tar.gz → d76623373421df22fb4cf8817020cbb7ef15c725b9d5e45f17e189bfc384190f, sinon arrête-toi
  "$V/pip" install /tmp/mca389-audit-cr-dl/pyyaml-6.0.3.tar.gz
  Puis le cache Go du clone : go mod download dans .local/go-cache, go mod verify, puis la commande 2 du README du banc. Si Apple container est arrêté au départ et que tu le démarres (/opt/homebrew/bin/container system start), remets-le à l'arrêt avant de conclure (container system stop).

À lire avant de juger : AGENTS.md ; PROJECT_RULES.md §4 ; sur main, dans issues/present/0389/ : check-tests.md §12 (écarts B0-1, T1-1 à T1-5, T2-1 à T2-5, remarques, recettes du §12.5, relecture et inventaire de C-124 du §12.6), supervision.md (règles de tous les prompts, contrôles communs 1 à 8, section CR en entier), plan.md §3 bis, architecture.md (« Pilotage du contrôleur en service »), test-design.md (§1.1, §1.4, §3 lots T1 et T2), tests-perimeter.md, risks.md (R-11, R-24, R-33), commands.md, contracts.md (« Rattachement R-11 du 2026-11-26 »), et les entrées de comments.md de l'audit du 2026-11-26 et des huit sessions ; sur la branche, code/tests/contract/README.md.

Grille obligatoire :
1. Invariants Git. Pour chaque session, SHA de départ (9c4b3202 pour CR1-A, puis le SHA rendu de la précédente) et SHA rendu, cités au fil : git diff --name-status <départ>..<rendu> -- . ':(exclude)code/tests/contract' → vide ; git diff --diff-filter=D --name-only <départ>..<rendu> → vide ; sujets « MCA-389 : … » de 72 caractères au plus ; suivi sur main seulement dans le dossier du ticket ; python3 code/mca/tools/check_project_rules.py --racine /tmp/mca389-audit-cr-main → CONFORMES.
2. Chaque correction. Pour CR1.0 à CR1.7, CR2.1 à CR2.8 et CR3.1 à CR3.14 : lis le diff, vérifie qu'il fait exactement ce que demande la section (fichier, geste, attendu), rejoue sa preuve et classe-la « corrigée », « partielle » ou « non corrigée », avec fichier:ligne et commande → résultat. Vérifie dans le code de la référence extraite (.local/test-tmp/reference/<SHA>/) tout écart consigné par le testeur (« la référence contredit l'attendu »).
3. Confinement. "$V/python" -m pytest -q code/tests/contract/test_b0_bench_self_check.py → tous verts (les 12 anciens essais et ceux de CR1.2, CR1.3a, CR1.4d). Puis, indépendamment, la sonde de check-tests.md §12.5 avec le vrai confine.profile() de la cible go : (a) objets Git du projet, (a2) objets Git d'un autre clone passés à bash -s, (b) .sh d'un autre clone sous /tmp, (c) écriture hors du cas sous /tmp, (d) 127.0.0.1:8000 et (d2) adresse du Mac sur le port 8000, (e) perl par chemin absolu, (f) script écrit puis lancé dans scripts/ → chacun refusé ; repli Homebrew : avec /opt/homebrew/bin en tête du PATH, command -v kubectl rend la doublure du cas ; sur la cible python, mktemp -d marche encore et /tmp reste fermé. Cherche une autre évasion simple (lien symbolique vers un script, git archive, lecture d'un .sh par un chemin relatif, écriture dans bin/ ou pieges/) et rapporte-la.
4. Contrôleur simulé neutre (CR1.4). Montre que : une pause posée par le fragment Python de la référence et par kubectl exec deploy/mca-controller -- sh -c 'wget … --header "Authorization: Bearer $MCA_API_TOKEN" …' est relevée à l'identique ; la même route par le proxy du Service (kubectl create --raw /api/v1/namespaces/mca-system/services/http:mca-controller:8000/proxy/api/admin/platform-pause -f -) rend 401 et n'est pas relevée, alors que /healthz y rend 200 ; un mauvais jeton rend 401 ; curl dans le pod et une commande de pod inconnue rendent 127 sur la cible go ; forgejo admin user create reste servi ; une ConfigMap posée par kubectl se lit sur FakeKube et un Job posté sur FakeKube se liste par kubectl ; sur la cible go, tout kubectl exec … python3 vers le contrôleur rend 127 et fait échouer le cas.
5. Registre. Au premier commit de CR1-A, treize lignes lot = "CR" (C-110, C-111, C-112, C-113, C-114, C-117, C-118, C-119, C-120, C-122, C-124, C-140, C-141), chacune avec ses points CR dans son manque ; dix après CR2 ; à la fin de CR3, grep -c 'lot = "CR"' code/tests/contract/partial.toml → 0, et C-141 en lot = "T4" (sessions console) ; chaque ligne sort dans le commit qui livre sa preuve (git log -p -- code/tests/contract/partial.toml).
6. Contrôles dynamiques sur la tête rendue (contrôles communs 3 à 5) :
   - trois passages complets sur la cible python au même SHA, données neuves : EXIT=0, aucun saut inattendu ; rapport JSON cohérent (run, target, reference, go_dir, confinement, images ; contracts_partial, commands_without_case, out_of_scope) ;
   - compare_reports.py entre un rapport Python fait par toi à 9c4b3202 (clone neuf) et le tien à la tête : aucun cas cassé ni retiré ; écarts = cas ajoutés ou sortis du périmètre, nommés au fil ;
   - implementation_nulle.py, quatre variantes, sur tout le banc, en mode diagnostic des images (MCA_CONTRACT_GO_IN_REFERENCE_IMAGE=1) → aucun contrat non encadré hors contrats encore au registre (à la réception de CR1 : C-131 et C-134, lot T5, verts face à aide ; l'outil sort alors en 1 pour eux seuls), aucun cas de comportement tombé sur « image Go absente », cas de comportement verts au plus les 28 que nomme la réception de CR1 au fil (exceptions par nature, et cas de C-138 et C-144 du lot T5) ; sur les cas ajoutés ou modifiés par CR2 et CR3 → 0 cas vert hors exceptions nommées au fil ;
   - passage complet sur la cible go, puis compare_reports.py <rapport Go fait par toi à 9c4b3202> <rapport rendu> : chaque cas cassé est un faux vert révélé, nommé au fil ; aucun cas rouge pour une raison du banc (FileNotFoundError sur un fichier de la copie sans Python, piège déclenché par une étape Python, doublure qui ne comprend pas un canal légitime, service réel du poste joint, délai dépassé sous charge).
7. Points précis :
   - CR1.3a : table de délégation alignée sur runner.TOOLS, chemins existants dans REF, binaires sans équivalent en sortie 2 ;
   - CR1.5 : ConfigMap mca-plateforme-etat, panne dans mca-recette-pannes, mca-recette-accelere au format de la référence, ni reçu ni ConfigMap mca-installation sur la plateforme partagée, ClusterCliState seule source ; CR1.6 : README à jour ; CR1.7 : délai de 120 s ;
   - le cas « sessions console » de C-141 est marqué C-072/C-073 et sauté « hors périmètre » ; C-141 « fichiers d'exploitation » joue pause, status et start dans les deux sens et lit mca-plateforme-etat ; C-141 « Jobs et pipelines » mène la tâche jusqu'à promoted, avec une seule promotion et un seul Job ;
   - C-140 joint sa doublure (requête reçue), exige le code 0 du préflight nominal avec OMLX_UI_MODEL posé, et porte les marqueurs llm-preflight et forgejo-restore-moteur ;
   - C-124 : 24 identifiants et node IDs conservés, 22 dans le périmètre, acceptance-dns et acceptance-evidence-owner sautés hors périmètre par leurs marqueurs C-123 et C-099 ; textes sh -c joués aussi sur l'image Python, jumeau Go sans sous-commande propre à l'image Go ;
   - CR2.6 : C-068 sous Linux dans ui-runner ; ct.worker_image compare tout le contexte de construction ;
   - CR3.2 : arrêt pendant un test par le chemin par défaut, un seul fstrim par nœud ; CR3.3 : adoption (refus sans CONFIRM_ADOPT, trace de ce dossier, sans trace, trace d'un autre dossier, API muette) ; CR3.4 : Dockerfile.controller ; CR3.5 : jetons aux noms du produit, deux scénarios déterministes, --destroy et --teardown ; CR3.6 : effets de --add-project et réparation de --reconcile-projects ; CR3.7 : NO-GO avec code 1 et pair introuvable en info, lsof doublé ; CR3.8 : r_pause et levée des retenues ; CR3.9 : les cinq ajouts du cycle ; CR3.10 : ligne exacte de setup --check et geste « installation » après une panne de --verify ; CR3.11 : golden de niveau B rejoués ; CR3.12 : preuves, comptes et verdict NO-GO du scénario 4 ;
   - plus aucune assertion « in (0, 1) », plus de jeton factice au mauvais nom, plus d'MCA_RECETTE_SCRIPT dans les cas T2 ;
   - R-33 est figé par un cas qui porte « # Réf. risks.md R-33 ».

Compte rendu en français :
1. verdict global, « GO pour passer à T3 » ou « NO-GO (reprises demandées) », puis un verdict par sous-lot (CR1, CR2, CR3) ;
2. tableau des corrections CR1.0 à CR3.14, CR2.8 compris : corrigée, partielle ou non corrigée, avec sa preuve ;
3. tableau des contrôles communs 1 à 8 ;
4. écarts bloquants restants : fichier, ligne, règle ou exigence, correction attendue ;
5. remarques non bloquantes et vigilances pour T3 et la suite ;
6. confirmation de nettoyage : clones propres (git status --short vide), rien de modifié dans /Users/fire/code/projects/arm/mca, Apple container dans son état de départ.
```

### T3 — État des projets, désinstallation MCA GitOps et master LAN

**Prérequis.** CR3-C reçu, audit indépendant compris : B0, T1 et T2 sont reçus avec lui.

**Tâche.** Construire d’abord le simulateur `code/tests/contract/fakes/peer_mac.py` exactement selon `test-design.md` §1.3 (façades POSIX `#!/bin/sh` `ssh`/`scp`/`rsync` vers le serveur IPC local, dossier distant et `ClusterCliState` dédiés par pair, modes `online`, `unreachable`, `drop_after`, `auth_failed`, `slow`, journal `peer_ssh.jsonl`). Écrire ensuite chaque cas nommé dans `test-design.md` §3 « Lot T3 » (3 contrats : C-091, C-092, C-095) dans `test_c090_c101_acceptance_gitops.py`, avec les marqueurs `@pytest.mark.command` (`recette-etat`, `etat-format`, `teardown`, `plateforme-arreter-remettre-a-zero`, `gitops-lan-master`, `day0-governance-master`), puis retirer ces 3 lignes de `partial.toml`. Aucune connexion SSH réelle ; rien ne s’écrit pour les autres commandes `gitops` et `gitops-lan` sorties du périmètre (décision 24).

**Vérifiable à la fin.** Contrôles communs 1 à 8 ; C-091 prouve le défaut `head.sha` sur Go (faux vert révélé si Go ne le corrige pas encore) ; toutes les commandes T3 de `test-design.md` §4.2 disparaissent de `commands_without_case`.

### T4 — Console

**Prérequis.** T3 reçu. Installation de `pyte==0.8.2` et `wcwidth==0.9.5` dans `.local/venv-tube-migration` seul autorisée (décision 29.1, commande exacte dans `test-design.md` §2).

**Tâche.** Construire d’abord le lecteur d’écran de terminal `code/tests/contract/harness/termscreen.py` exactement selon `test-design.md` §1.2 (PTY `openpty` + `TIOCSWINSZ`, `pyte==0.8.2` + `wcwidth==0.9.5` (décision 29.1), frappes nommées, `wait_for_text`, redimensionnement `SIGWINCH`, fermeture propre vérifiant l’absence d’orphelin, capture `snapshots/*.txt` et `raw_transcript.bin`). Écrire ensuite chaque cas nommé dans `test-design.md` §3 « Lot T4 » (7 contrats : C-070, C-071, C-074, C-075, C-076, C-077, C-079) dans `test_c070_c080_console.py`, avec les marqueurs `@pytest.mark.command` (`console`, `console-installer`, `console-verifier`), puis retirer ces 7 lignes de `partial.toml`. L’accueil se joue pour chacun des 7 états (test Python en cours et test coupé servis par les doublures, aucun test lancé) ; sur la cible `go`, vérifier l’absence totale de « Tests », de « Quitter le test », de « Remettre les tests à zéro » et des 53 commandes sorties du périmètre (décision 24), ainsi que le refus par l’usage de `mca-console recette ...` (`needs_go`). Pendant un test, l’accueil grise « Désinstaller » (`code/mca/console/plateforme.py:95`, `:107`) : c’est le seul refus de la désinstallation pendant un test, les scripts ne le font pas (`check-tests.md` §12.6, CR3.5) ; le vérifier dans les deux versions. Aucun enregistrement réel, aucun cluster. Avec `termscreen`, écrire aussi la reprise croisée des sessions console de C-141, dont la ligne de registre est en `lot = "T4"` depuis CR2.1 : une version lance une commande du catalogue par l’écran, l’autre relit `historique.jsonl` sous le même `MCA_CONSOLE_SESSIONS` et y ajoute la sienne (seul écrivain : `lancement.py:177-190`, par l’écran). Le témoin `python-vers-python` est joué sur la référence, les deux sens croisés en `needs_go`. Puis retirer cette ligne C-141.

**Vérifiable à la fin.** Contrôles communs 1 à 8 ; le cas C-076 prouve l’extinction des sondes dans le budget sans processus orphelin ; `console`, `console-installer` et `console-verifier` disparaissent de `commands_without_case`.

### T5 — Outils et banc Go

**Prérequis.** T4 reçu.

**Tâche.** Écrire chaque cas nommé dans `test-design.md` §3 « Lot T5 » (9 contrats : C-130, C-131, C-133, C-134, C-135, C-136, C-137, C-138, C-144) dans son module porteur exact (`test_c130_c138_tools_and_bench.py`, `test_c093_c133_tools_pack1.py`, `test_c134_c138_tools_pack2.py`, `test_c137_c138_c143_c144_check_linux_bench.py`), avec les marqueurs `@pytest.mark.command` (`plateforme-diagnostic`, `plateforme-fleet-status`, `plateforme-fleet-ensure-started`, `plateforme-fleet-restore`, `check-all`), puis retirer ces 9 lignes de `partial.toml`. C-130 joue la résolution Bonjour réelle dans un conteneur Linux Apple `container` (`--network none --no-dns`, `/etc/hosts` monté en lecture seule par cas, décision 26) ; C-137 et C-144 portent `@pytest.mark.needs_go` ; C-136 redirige `MCA_CHECK_VERROU` et `MCA_ETAT_FICHIER` dans `tmp_path`. Avant d’écrire C-138, appliquer R-11 à `docs/architecture/controller.md` (`06d132ae`, rattaché en CR1.0). `lancer_controles.py:702` crée un dossier sous `/tmp` (`dir="/tmp"`), que le confinement refuse depuis CR1.1c : si un cas de C-136 l’atteint, suspendre et consigner, la supervision fixe la règle. Avancer `reference.sha` au commit de `main` rapproché, une fois `git diff --stat c128f58f..<nouveau SHA> -- code bin config` vide, et relire le diff des golden. À la réception de CR1 (fil, 2026-11-27), restent verts face à une variante nulle : C-131 et C-134 (seuls leurs cas d'aide, verts face à `aide`), `test_c138_documentation_du_controleur[documentation-de-reference]` (face à `muet`), et cinq cas de `test_c144_le_comparateur_ne_conclut_a_la_parite_que_sur_une_parite_reelle` : `parite-reelle` (face à `muet`), `cas-absent-cote-go`, `echecs-concordants`, `rapports-inverses` et `rapports-vides` (face à `erreur`, `aide` et `delegation`, où `mca-contract-bench` sort en 2 depuis CR1.3a). Leurs cas T5 exigent le contenu attendu (message, rapport ou documentation), et non le seul code de sortie, jusqu'à échouer face aux quatre variantes.

**Vérifiable à la fin.** Contrôles communs 1 à 8 ; le moteur Apple `container` démarré pour C-130 est remis dans son état initial à la fin ; toutes les commandes T5 de `test-design.md` §4.2 disparaissent de `commands_without_case`.

### T6 — Autonomie, images et manifestes

**Prérequis.** T5 reçu.

**Tâche.** Créer exactement les trois nouveaux modules définis dans `test-design.md` §3 « Lot T6 » (`test_c146_autonomie_sans_python.py`, `test_c147_images_go.py`, `test_c148_manifestes_go.py`) pour les 3 contrats C-146, C-147 et C-148, tous marqués `@pytest.mark.needs_go`, puis retirer ces 3 lignes de `partial.toml`. C-146 paramètre explicitement les 62 commandes du périmètre de `commands.md` + l’interne `remove-declared` sur la copie sans Python ni Bash de B0.9 ; C-147 construit hors réseau et démarre les images Go dans Apple `container` (avec mention explicite `non prouvé` pour le démarrage `linux/amd64` si non exécutable sur l’hôte, sans jamais produire de faux vert) ; C-148 compare le rendu `infra-gitops` Go à la référence et vérifie l’absence d’invocation Python dans Renovate, `sonar-quality-gate`, le contrôleur, les workers et la garde réseau. Ces cas restent rouges sur la version Go actuelle : T6 se reçoit sur la justesse des cas et la cause explicable de chaque échec face aux binaires Go actuels.

**Vérifiable à la fin.** Contrôles communs 1, 2, 4, 6, 7, 8 ; pour chaque cas, la cause exacte de son échec sur la version Go actuelle consignée au fil.

### T7 — Interchangeabilité

**Prérequis.** T6 reçu.

**Tâche.** Compléter `code/tests/contract/fakes/shared_platform.py` selon `test-design.md` §1.4 (dont `seed_python_test_state` et la bascule `run_as("python"|"go", ...)`) et créer exactement le module `code/tests/contract/test_c145_interchangeabilite.py` avec les 3 suites décrites dans `test-design.md` §3 « Lot T7 » (témoin `python → python → python` sur les 10 processus de la liste fermée sans aucun test ; enchaînements `Python → Go → Python` et `Go → Python → Go` en `needs_go` sans action entre deux ; processus Go pendant puis après un test Python, arrêt Go pendant un test Python compris selon la décision 27.1 avec projet réel `client-prod` intact), puis retirer la ligne C-145 de `partial.toml`.

**Vérifiable à la fin.** Contrôles communs 1, 2, 4, 6, 7, 8 ; la suite témoin `test_c145_python_then_python_witness_all_closed_processes` est verte sur la référence ; pour les cas `needs_go`, cause explicable sur la version Go actuelle.

### T8 — Propriétés, couverture et réception de la référence

**Prérequis.** T7 reçu.

**Tâche.** Écrire exactement les 5 suites de propriétés Hypothesis définies dans `test-design.md` §3 « Lot T8 » (C-002, C-003, C-006 dans `test_c001_c008_core_pure.py` ; C-010 dans `test_c050_c058_fonctionnement.py` borné à 40 exemples côté contrôleur ; C-011 dans `test_c021_c029_routes_ci.py` borné à 20 exemples côté contrôleur, avec `derandomize=True`), retirer ces 5 lignes de `partial.toml`, livrer `.coveragerc-contract` avec les seules 4 exclusions de `test-strategy.md` §8, puis conduire la réception complète de la référence (`plan.md` §4) : couverture de branches ≥ 90 % par module critique (contrôleur compris dans son image), trois passages complets consécutifs en mode strict, quatre variantes d’`implementation_nulle.py` et `bin/check_all.sh`.

**Vérifiable à la fin.**

1. `MCA_CONTRACT_TARGET=python MCA_CONTRACT_STRICT=1 "$V/python" -m pytest -q "$T"` → trois fois de suite, au même SHA, sur données neuves, `EXIT=0`.
2. Rapport : `contracts_without_case`, `contracts_facade_only`, `contracts_partial`, `commands_without_case` et `unexpected_skips` vides.
3. `coverage run --branch` sur les processus du poste et du contrôleur, `coverage combine`, `coverage report --show-missing` et `coverage json` avec `.coveragerc-contract` → au moins 90 % de branches par module du `test-strategy.md` §8, exclusions nommées, contrôleur parmi les fichiers mesurés.
4. `"$V/python" "$T/tools/implementation_nulle.py"` (quatre variantes, tout le banc) → `EXIT=0`.
5. `bin/check_all.sh` → code 0, `TOUS LES CONTRÔLES SONT VERTS`. Contrôles communs d’intégrité.

### Go 0 — Fabrication hors ligne

**Prérequis.** T8 reçu (ex-P4) et accord couvrant Go. Cache et chaîne identifiés. Base du premier lot repris posée (« Réception d’un lot Go »).

```text
Exécute uniquement Go 0 d’MCA-389, fabrication hors ligne, selon plan.md §5, lot 0 et les règles de passation de supervision.md. Travaille seul sur la base et dans le périmètre confirmés dans le message de lancement.
Livre le module, le verrou et une commande de build additive. Prépare le cache et démontre trois compilations hors réseau avec les dépendances réellement importées sur chaque cible. Identifie les binaires et images par cible et conserve les sommes pour le paquet Linux.
Publie le lot et rends les preuves demandées avant de t’arrêter.
```

1. Depuis la racine, définir `GOMODCACHE="$PWD/.local/go-cache"` et l’exporter. Choisir le chemin de module `github.com/brainztorm/mca/code`, cohérent avec le dépôt et la position de `go.mod`. Livrer la cible de fabrication du lot sous `code/cmd/mca-build/`. Elle prépare les binaires et le manifeste des chemins et empreintes attendus. Enregistrer les versions épinglées dans `go.mod` et `go.sum`.
2. Depuis `code/`, `go mod verify` → modules intègres. En environnement hors réseau, exporter `CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off`. Pour chaque couple (`darwin arm64`, `linux arm64`, `linux amd64`), affecter respectivement `os` et `arch` puis lancer `GOOS="$os" GOARCH="$arch" go build -o "../.local/bin/mca-go/$os-$arch/mca-build" ./cmd/mca-build`. Contrôler chaque chemin avec `file`.
3. Construire aussi, dans un dossier de preuve temporaire, une sonde important les dépendances retenues dans `semantics.md` §7 pour chaque cible, avec les mêmes versions et le même cache. Consigner succès, versions et architecture ; une compilation de la seule bibliothèque standard ne prouve pas ces dépendances. Démarrer l’artefact hôte, puis les exécutables Linux sur les environnements correspondants. Garder à Go 8 l’installation autonome du paquet complet.
4. Réception (contrôle commun 3) :

   ```bash
   LOT=go-0
   CONTRACTS="C-142"
   DEFERRED=""
   ```

   Aucun cas différé : les cas de C-142 n’emploient que la chaîne Go, la sonde de dépendances, le manifeste et `mca-build`, livrés par ce lot. `test_c143_la_verification_du_paquet_refuse_un_executable_manquant`, qui lance `mca-build -verify`, en fait partie ; depuis B0.11, sa victime est `mca-build`, du lot 0.

### Go 1 — Cœur et formats

**Prérequis.** Go 0 reçu ou passé.

```text
Exécute uniquement Go 1 d’MCA-389, cœur et formats, selon plan.md §5, lot 1 et les règles de passation de supervision.md. Travaille seul sur la base et dans le périmètre confirmés dans le message de lancement.
Porte le cœur, le magasin et les lecteurs YAML dans les paquets du lot 1. Vérifie les six lecteurs, le format exact des fichiers, la préservation des clés et l’élagage après relecture. Pour les comportements exposés seulement par le contrôleur, conserver les témoins pour la vérification intégrée du lot 2.
Publie le lot et rends les preuves demandées avant de t’arrêter.
```

1. Réception (contrôle commun 3) :

   ```bash
   LOT=go-1
   CONTRACTS="C-001 C-002 C-003 C-004 C-005 C-006 C-007 C-008 C-009 C-010 C-011 C-058"
   DEFERRED="test_c021_c029_routes_ci.py:: test_c030_c042_routes_workers_admin.py:: test_c050_c058_fonctionnement.py::"
   ```

   Différés au lot 2 : ces trois modules ne lancent que `mca-controller`. Ils portent tous les cas de C-002 à C-011 et de C-058, et un cas de C-001.
2. Vérifier séparément les tests Go des trois paquets du lot.

### Go 2 — Contrôleur, réseau et pod

**Prérequis.** Go 1 reçu ou passé.

```text
Exécute uniquement Go 2 d’MCA-389, contrôleur, réseau et pod, selon plan.md §5, lot 2 et les règles de passation de supervision.md. Travaille seul sur la base et dans le périmètre confirmés dans le message de lancement.
Livre le serveur, la boucle, les sous-commandes C-124 et la garde réseau du lot 2. Joue les familles HTTP et runtime, dont C-058 et C-059, C-069 sur doubles et C-124 dans l’image. Joue C-140 et les dix reprises croisées du contrôleur. Inspecte état, effets déjà produits et parenté Git dans chaque direction.
Publie le lot et rends les preuves demandées avant de t’arrêter.
```

1. Réception (contrôle commun 3) :

   ```bash
   LOT=go-2
   CONTRACTS="C-020 C-021 C-022 C-023 C-024 C-025 C-026 C-027 C-028 C-029 C-030 C-031 C-032 C-033 C-034 C-035 C-036 C-037 C-038 C-039 C-040 C-041 C-042 C-043 C-050 C-051 C-052 C-053 C-054 C-055 C-056 C-057 C-058 C-059 C-069 C-124 C-140 C-141"
   DEFERRED=""
   ```

   Aucun cas différé en reprise. Les cas de C-140 et les deux cas OSV de C-141 lancent `mca-restore` ou `mca-osv-refresh`, du lot 3 : verts sur le banc `06e3e4d`, ils le restent. Dans une construction partie de zéro, ces cas se diffèrent au lot 3.
2. Recontrôler le lot 1 sur ce rapport, avec sa liste et `DEFERRED=""` → `CONTRATS DU LOT VERTS` : il est reçu.
3. Lire au rapport les dix couples direction/jalon de C-141 (`test_c141_reprise_par_l_autre_implementation_a_chaque_jalon`, deux sens, cinq jalons).

### Go 3 — Services autonomes

**Prérequis.** Go 2 reçu ou passé.

```text
Exécute uniquement Go 3 d’MCA-389, services autonomes, selon plan.md §5, lot 3 et les règles de passation de supervision.md. Travaille seul sur la base et dans le périmètre confirmés dans le message de lancement.
Construis les trois services et leurs images parallèles. Vérifie la restauration dédiée C-121, SQLite/unistr, les vrais flock/exec entre processus, les portes Sonar et les refus observés. Utilise les données synthétiques du banc.
Publie le lot et rends les preuves demandées avant de t’arrêter.
```

1. Réception (contrôle commun 3) :

   ```bash
   LOT=go-3
   CONTRACTS="C-060 C-061 C-062 C-063 C-064 C-121"
   DEFERRED="test_c090_c123_acceptance_platform.py::test_c121_sauvegarde_de_forgejo"
   ```

   Différés au lot 8 : les quatre cas de C-121 lancent `mca-platform dump` (`bin/dump.sh` sur la référence), livré par le lot 8.
2. Hors du banc : construction et démarrage de l’image de restauration dédiée (`plan.md` §5), relevés au fil. Aucun cas ne la démarre.

### Go 4 — Préflight et workers déterministes

**Prérequis.** Go 3 reçu ou passé. Cas de C-067 écrits au lot T1 (`plan.md` §3 bis).

```text
Exécute uniquement Go 4 d’MCA-389, préflight et workers déterministes, selon plan.md §5, lot 4 et les règles de passation de supervision.md. Travaille seul sur la base et dans le périmètre confirmés dans le message de lancement.
Porte le préflight LLM, le lancement UI et le traitement déterministe des workers. Compare les erreurs du faux OpenAI, rapport, diff, captures, appels et absence de fuite. Vérifie le nettoyage réel des groupes de processus à l’expiration du délai.
Publie le lot et rends les preuves demandées avant de t’arrêter.
```

1. Réception (contrôle commun 3) :

   ```bash
   LOT=go-4
   CONTRACTS="C-065 C-066 C-067 C-068"
   DEFERRED="test_c066_worker_de_reparation.py::"
   ```

   Différés au lot 5 : les dix cas de C-066 lancent `mca-worker-repair`, livré par le lot 5. Les cas de C-067 lanceront `mca-worker-ui`, du lot 5 aussi : ajouter leur module à `DEFERRED`.

### Go 5 — OpenHands par tâche

**Prérequis.** Go 4 reçu ou passé. Pour l’essai réel, accord couvrant le banc et accès externe fourni à la plateforme.

```text
Exécute uniquement Go 5 d’MCA-389, openhands par tâche, selon plan.md §5, lot 5 et les règles de passation de supervision.md. Travaille seul sur la base et dans le périmètre confirmés dans le message de lancement.
Commence par la sonde locale de R-12 dans l’image épinglée. À partir de ses événements, livre le pilote REST/WS, le polling, le classement des erreurs et les deux commandes worker. Valide avec le faux serveur, puis une réparation et une inspection UI réelles. Pour chaque tâche prouve écoute loopback, rapport, extinction et fin du Job. Garde les valeurs de session hors des traces.
Publie le lot et rends les preuves demandées avant de t’arrêter.
```

1. Réception (contrôle commun 3) :

   ```bash
   LOT=go-5
   CONTRACTS="C-066 C-067 C-069"
   DEFERRED=""
   ```

   Aucun cas différé.
2. Recontrôler le lot 4 sur ce rapport, avec sa liste et `DEFERRED=""` → `CONTRATS DU LOT VERTS` : il est reçu.
3. Sur la version épinglée, examiner l’enregistrement des événements, la trace de repli et les deux preuves réelles de tâche, puis les extinctions des Jobs. La réussite de pytest seul ne valide pas ce lot.

### Go 6 — Console

**Prérequis.** Go 5 reçu ou passé. Cas de C-070, C-071, C-074 à C-077 et C-079 écrits au lot T4.

```text
Exécute uniquement Go 6 d’MCA-389, console, selon plan.md §5, lot 6, tests-perimeter.md et les règles de passation de supervision.md. Travaille seul sur la base et dans le périmètre confirmés dans le message de lancement.
Porte la console dans les nouveaux paquets Go, sans la partie « Tests » : ni page « Tests », ni « Quitter le test », ni « Remettre les tests à zéro », ni « Retirer le test GitOps », ni recette ID, ni commande sortie du périmètre. N’appelle, ne corrige et ne supprime aucun des six fichiers de scénario et de déroulé déjà écrits. Compare l’accueil par état, le catalogue, le lancement, le PTY sur Darwin et Linux (Apple container) et les sessions héritées. Vérifie concurrence et séparation des environnements CONFIRM_*. Confronte les commandes à leur catalogue, sans modifier commandes.toml.
Publie le lot et rends les preuves demandées avant de t’arrêter.
```

1. Réception (contrôle commun 3) :

   ```bash
   LOT=go-6
   CONTRACTS="C-070 C-071 C-074 C-075 C-076 C-077 C-079"
   DEFERRED=""
   ```

   Aucun cas différé. C-080 n’est pas dans la liste : il se joue sur la seule référence (`python_only`).

### Go 7 — Commandes gardées du kit et outils

**Prérequis.** Go 6 reçu ou passé. Cas de C-091, C-092, C-095 (lot T3) et de C-130, C-131, C-133 à C-138 (lot T5) écrits.

```text
Exécute uniquement Go 7 d’MCA-389, commandes gardées du kit et outils, selon plan.md §5, lot 7, tests-perimeter.md et les règles de passation de supervision.md. Travaille seul sur la base et dans le périmètre confirmés dans le message de lancement.
Porte status, project remove-declared, les transactions de désinstallation et de remise à zéro d’une plateforme de test possédée, gitops-lan master avec la lecture LAN, les appels internes fast off et reset, sans commande publique, et les outils du lot 7. Aucune de ces entrées ne lance de script Bash ni de Python de MCA. N’appelle, ne corrige et ne supprime pas le reste du kit de recette déjà écrit en Go. Rends la parité des contrats du lot 7 et la correspondance des outils.
Publie le lot et rends les preuves demandées avant de t’arrêter.
```

1. Réception (contrôle commun 3) :

   ```bash
   LOT=go-7
   CONTRACTS="C-091 C-092 C-095 C-130 C-131 C-132 C-133 C-134 C-135 C-136 C-137 C-138"
   DEFERRED=""
   ```

   Aucun cas différé. Les cas de C-138 lancent `mca-check`, du lot 9 : verts sur le banc `06e3e4d`, ils le restent.

### Go 8 — Installation, Day-0 et parcours Linux en conteneur

**Prérequis.** Go 7 reçu ou passé. Cas de C-110 à C-115 et C-117 à C-122 (lot T2) et de C-146 à C-148 (lot T6) écrits. Pour le parcours Linux : accord couvrant l’essai, moteur Apple `container` présent, conteneurs neufs et propres à l’essai.

```text
Exécute uniquement Go 8 d’MCA-389, installation, Day-0 et parcours Linux en conteneur, selon plan.md §5, lot 8 et §6, migration-plan.md §3, tests-perimeter.md et les règles de passation de supervision.md. Travaille seul sur la base et dans le périmètre confirmés dans le message de lancement.
Porte les commandes d’exploitation et compare sur PATH simulé. Joue ensuite la sonde Linux de migration-plan.md §3 dans des conteneurs Apple container, et rien d’autre : aucun geste sur miniserver ni sur un autre hôte, aucun autre outil de conteneurs. Puis joue les jalons que la sonde déclare jouables, et écris « non prouvé » avec la cause pour les autres. Rends une ligne de preuve par jalon. Les conteneurs de l’essai sont retirés à la fin ; ceux du cluster kiac ne sont jamais touchés.
Publie le lot et rends les preuves demandées avant de t’arrêter.
```

1. Réception (contrôle commun 3) :

   ```bash
   LOT=go-8
   CONTRACTS="C-110 C-111 C-112 C-113 C-114 C-115 C-117 C-118 C-119 C-120 C-121 C-122 C-142 C-143 C-146 C-147 C-148"
   DEFERRED=""
   ```

   Aucun cas différé.
2. Recontrôler le lot 3 sur ce rapport, avec sa liste et `DEFERRED=""` → `CONTRATS DU LOT VERTS` : il est reçu.
3. Grille de `migration-plan.md` §3.6 : chaque jalon porte une trace, ou « non prouvé » avec sa cause. Vérifier sur les traces que chaque commande a tourné dans un conteneur Apple `container` (`container list -a` avant et après : mêmes conteneurs kiac, plus aucun conteneur de l’essai). La case du lot 8 se coche avec la liste des jalons non prouvés écrite au fil et dans la documentation.

### Go 9 — Parité des deux bancs

**Prérequis.** Go 8 reçu, preuves des jalons Linux joués en conteneur et preuves worker consignées.

```text
Exécute uniquement Go 9 d’MCA-389, parité des deux bancs, selon plan.md §5, lot 9 et §6 et les règles de passation de supervision.md. Travaille seul sur la base et dans le périmètre confirmés dans le message de lancement.
Porte le banc en Go, y compris ses verdicts négatifs. Rattache chaque test historique et chaque contrat du périmètre ; les tests de la partie « Tests » sont notés MCA-404, sans portage. Joue les deux bancs sur les deux cibles avec le même corpus. Contrôle reprises, couverture et parité des verdicts cas par cas. Livre le bilan C-144 avec les résultats du banc historique et le diff d’intégrité.
Publie le lot et rends les preuves demandées avant de t’arrêter.
```

1. Réception (contrôle commun 3) :

   ```bash
   LOT=go-9
   CONTRACTS="C-140 C-141 C-144 C-145"
   DEFERRED=""
   ```

   Aucune preuve différée ne reste (`plan.md` §5). Relancer le contrôle par contrat sur ce rapport avec tous les contrats du catalogue lu au commit de `reference.sha` (97 au 2026-11-25), C-080 excepté → `CONTRATS DU LOT VERTS`. La réception stricte sort alors en 0 :

   ```bash
   SHA="$(cat "$T/reference.sha")"
   CONTRACTS="$(git show "$SHA:$(git ls-tree -r --name-only "$SHA" issues | grep '/0389/contracts.md$')" | grep -oE '^\| C-[0-9]{3} ' | tr -d '| ' | sort -u | grep -vx C-080)"
   ```

   Le catalogue se lit au commit de `reference.sha`, comme le banc (`plan.md` §3 bis, B0.4) ; C-080, qui se reçoit sur la seule référence, est retiré de la liste.
2. `MCA_CONTRACT_TARGET=python MCA_CONTRACT_STRICT=1 MCA_CONTRACT_RUN_ID=go-9 "$V/python" -m pytest -q "$T"` → code 0. Mêmes verdicts que le rapport Go sur le corpus comparable.
3. Interchangeabilité en réel (C-145) : `plan.md` §6, sur le banc Mac, enchaînements consignés au fil.
4. Depuis `code/`, `MCA_CONTRACT_TARGET=python go test -count=1 ./...` puis `MCA_CONTRACT_TARGET=go go test -count=1 -covermode=atomic ./...` → mêmes verdicts cas par cas, y compris rejet des témoins manquants, faux ou incomplets. Produire les compteurs de branches critiques selon `test-strategy.md` §8 en complément de la couverture Go par blocs.
5. `bin/check_all.sh` depuis la racine → code 0, nombre de tests et verdict vert consignés. Vérifier les preuves en conteneur de C-143 et la liste de ses jalons non prouvés, l’appariement des anciens tests, les deux sens de C-141 et le bilan C-144.

### Go 10 — Plateforme entièrement Go sur un Mac

**Prérequis.** Go 9 reçu. Dans le message de lancement : Mac et dossier neuf désignés par l’utilisateur, nom de la plateforme d’essai, accord explicite pour arrêter puis redémarrer la plateforme habituelle de ce Mac et pour désinstaller la plateforme d’essai. Skill `cluster-health` jouée avant.

```text
Exécute uniquement Go 10 d’MCA-389, plateforme entièrement Go, selon plan.md §6 (étapes 1 à 7) et les règles de passation de supervision.md. Travaille seul, au premier plan, sur le Mac, dans le dossier et avec le nom de plateforme donnés dans le message de lancement.
Vérifie d’abord que le dossier ne contient aucun fichier .py, .sh ni .rb de MCA et mesure la place disque ; arrête-toi si elle manque. Relève l’état de la plateforme habituelle, arrête-la par sa propre console, puis joue les étapes dans l’ordre, avec une trace expurgée par étape. Pour le mot de passe du Mac et le jeton Woodpecker, donne à l’utilisateur l’URL, l’identifiant et la commande exacte, puis reprends. Ne touche ni au cluster, ni au cache, ni aux dossiers de la plateforme habituelle. Ne joue aucun test ni démonstration. À tout arrêt, redémarre la plateforme habituelle dans l’état trouvé. Ne corrige aucun code : un défaut se consigne avec sa commande et sa sortie.
Publie les preuves au fil, sur main, et arrête-toi.
```

1. Une trace par étape de `plan.md` §6, avec machine, cluster et SHA ; `find <dossier> -name '*.py' -o -name '*.sh' -o -name '*.rb'` → aucun fichier de MCA.
2. Étape 3 : SHA de fusion, commit de promotion dans `apps-gitops`, digest en production égaux ; contrôleur et workers sur images `local/mca-*-go`.
3. Étapes 4 à 6 : SHA et données avant et après, révision Argo CD synchronisée, retour arrière.
4. Étape 7 : `kiac` et `container list -a` sans reste de la plateforme d’essai ; plateforme habituelle : état trouvé rétabli, `bin/mca-init-day0-kiac_mca.sh --verify` → `EXIT=0`.

## Fin du périmètre approuvé

Un accord pour les seuls tests se termine avec la réception de T8. Après le dernier lot Go autorisé, vérifier les cases de l’Attendu sur `main`, l’absence de travail local non publié et les écarts encore ouverts. En fin de ticket, retirer `in progress` une fois toutes les preuves acquises et faire le déplacement vers `past/` seul dans son commit selon `issue-workflow`. Présenter la révision exacte de la branche à fusionner. La commande proposée après validation, depuis un `main` à jour, est `git merge --no-ff origin/mca-389-tube-migration`. Seul l’accord explicite de l’utilisateur déclenche la fusion.
