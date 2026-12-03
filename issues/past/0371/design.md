# Conception — les tests se passent d'oMLX quand il n'est pas disponible

Ce document pose les cinq questions que soulève l'issue, avec leurs options et leurs effets, au format d'arbitrage (skill `user-arbitration`). Les faits sont dans `research.md`. Principe imposé par l'utilisateur et retenu partout : **ce qui dépend d'oMLX est « non joué », jamais « en échec » ; tout autre échec reste un échec.** Contrainte (règle n° 4, preuve de concept) : la solution la plus simple qui démontre le concept, sans perfectionnement.

Les recommandations de ce document sont celles qui ont été retenues pour la mission, au titre de l'accord délégué cité dans le fil.

## Question 1 — Quel code de sortie quand seul oMLX manque ?

**Situation actuelle.** `--verify` rend `0` (tout va bien) ou `1` (au moins un échec). Le préflight oMLX en échec compte comme un échec : `EXIT=1`, verdict « LA PLATEFORME NE FONCTIONNE PAS ENTIÈREMENT » (`research.md` §2, ligne 6).

**Question et pourquoi c'est à l'utilisateur.** Un script qui lance `--verify` (l'étape 12 de l'installation, la remise à zéro, la console) doit savoir si la plateforme est entièrement prouvée. Le critère est l'exploitation : que doit faire un automate quand l'IA locale manque ?

**Options.**
- **1.1 — Garder 1.** *Ce qui se passe* : rien ne change, une panne d'oMLX est une panne de la plateforme. *Développeurs* : la console arrête les tests avec « l'IA locale ne répond pas ». *Administrateur* : lit « 1 contrôle en échec » alors que seul le serveur d'IA, extérieur à la plateforme, manque : c'est le défaut dénoncé. *Applications dans la chaîne* : aucune. *Coût* : nul ; réversible.
- **1.2 — Un code à part, `3`, pour « les tests passent sauf oMLX »** (même numéro que « non concluant » dans la console). *Ce qui se passe* : `0` = tout est prouvé ; `1` = au moins un échec ; `3` = aucun échec, mais le contrôle d'oMLX n'a pas pu être joué. *Développeurs* : la console reconnaît `3` et dit « non joué faute d'oMLX », sans verdict KO. *Administrateur* : ne confond plus plateforme en panne et serveur d'IA absent ; un script qui exige `0` voit qu'il manque une preuve. *Applications dans la chaîne* : aucune. *Coût* : quelques lignes ; les deux appelants de `--verify` (installation étape 12, remise à zéro) doivent traiter `3`. Réversible.
- **1.3 — `0` avec une mention.** *Ce qui se passe* : `--verify` réussit comme si tout était prouvé. *Développeurs* : le Quick Start démarre et s'arrête plus tard, au chapitre de la réparation par l'IA. *Administrateur* : un `EXIT=0` ne dit plus que l'IA a été testée : faux vert possible pour un automate qui ne lit pas le texte. *Coût* : le plus faible ; réversible.

**Si l'utilisateur ne décide pas.** `1.1` reste : chaque absence d'oMLX fait échouer `--verify`.

**Recommandation : 1.2.** Elle seule dit la vérité aux deux publics (l'humain lit le verdict, l'automate lit le code). `1` garde la priorité : s'il y a un échec et un contrôle non joué, le code est `1`.

**Tâches bloquées / libres.** Bloque : la rédaction du verdict (question 2) et le traitement par la console (question 4). Libre : la détection (question 3).

*Détails techniques pour l'agent.* `exit 3` en fin de Day-0 si `ST_FAILED` est vide et `ST_SKIPPED` non vide ; `bin/setup_mca.sh` étape 12 et `bin/reset_mca.sh` (ligne 77) traitent `3` ; `code/mca/console/deroule.py` : `CODE_NON_CONCLUANT = 3` existe déjà.

## Question 2 — Que dit la ligne de verdict d'MCA-352 ?

**Situation actuelle.** Trois verdicts (`design.md` d'MCA-352) : « TOUT FONCTIONNE », « TOUT FONCTIONNE … points à connaître », « LA PLATEFORME NE FONCTIONNE PAS ENTIÈREMENT ». Aucun ne sait dire « sauf oMLX ».

**Question.** Quels mots lit l'utilisateur à la fin de `--verify` ? (L'utilisateur a donné la formule : « les tests passent sauf omlx ».)

**Options.**
- **2.1 — Un quatrième verdict.** *Ce qui se passe* : si aucun échec et oMLX non joué : ` ✔ VERDICT : LES TESTS PASSENT SAUF oMLX — 18 contrôles réussis, aucun échec ; 1 contrôle non joué faute d'oMLX, détail dans « NON JOUÉ » ci-dessus.` S'il y a des échecs, le verdict d'échec garde sa forme et ajoute : ` En plus, le contrôle d'oMLX n'a pas été joué.` *Développeurs / administrateur* : la formule demandée apparaît telle quelle ; un autre échec reste dit comme un échec. *Applications* : aucune. *Coût* : une fonction à compléter (`print_verdict`) et une rubrique de plus au résumé. Réversible.
- **2.2 — Garder les trois verdicts et ranger oMLX dans « EN ATTENTE D'AMORÇAGE ».** *Ce qui se passe* : « TOUT FONCTIONNE … 1 point à connaître ». *Administrateur* : un point d'attente ordinaire (Pause) et un serveur d'IA absent se ressemblent ; la formule demandée n'apparaît pas. *Coût* : le plus faible.

**Si l'utilisateur ne décide pas.** Trois verdicts seulement : le cas reste un échec (question 1.1) ou un point noyé (2.2).

**Recommandation : 2.1.** C'est la demande de l'utilisateur, mot pour mot. Une rubrique « NON JOUÉ » à part garde « EN ATTENTE D'AMORÇAGE » pour les attentes normales (Pause, jeton).

**Tâches bloquées / libres.** Bloque : les tests du verdict. Libre : la détection.

*Détails techniques pour l'agent.* Nouveau tableau `ST_SKIPPED` ; `add_status skipped "texte"` ; la rubrique « NON JOUÉ (oMLX indisponible) : » s'imprime entre « EN ATTENTE D'AMORÇAGE » et « ÉCHECS / NON CONCLUANT » ; le total « sur N » du verdict d'échec reste réussis + échecs (les non joués n'y entrent pas). La console lit « ÉCHECS / NON CONCLUANT » (`_RUBRIQUE_ECHECS`) : la nouvelle rubrique ne la perturbe pas.

## Question 3 — Comment détecter qu'oMLX n'est pas disponible (arrêté, injoignable, clé refusée) ?

**Situation actuelle.** `llm_preflight.py` écrit déjà les trois cas dans son texte mais n'a qu'un code de sortie, `1`, pour tout (`research.md` §3). Le statut `0` (aucune réponse) mêle oMLX arrêté et un chemin réseau cassé côté plateforme alors qu'oMLX tourne.

**Question.** Comment reconnaître sans se tromper les cas qui sont « oMLX n'est pas là » et seulement eux ? (Une erreur de détection transformerait un défaut de la plateforme en « non joué », donc en faux vert.)

**Options.**
- **3.1 — Le pod rend un code précis ; une sonde du Mac départage « injoignable ».** *Ce qui se passe* : `llm_preflight.py` sort avec `3` quand `GET /models` n'obtient aucune réponse (arrêté, adresse fausse, délai) ou répond `401`/`403` (clé refusée ou absente) ; tout autre échec (modèle absent, appel minimal, appel d'outil, autre statut HTTP) garde `1`. Le Day-0 lit le code de sortie du conteneur. Pour le cas « aucune réponse », il sonde la même adresse depuis le Mac : une réponse HTTP prouve qu'oMLX est là, donc que le chemin des pods est cassé : c'est un **échec**. Pas de réponse non plus : « non joué ». *Développeurs* : rien à faire. *Administrateur* : le message dit lequel des trois cas s'applique ; un défaut réseau de la plateforme reste rouge. *Coût* : environ 40 lignes de code et leurs tests ; réversible.
- **3.2 — Seulement une sonde depuis le Mac.** *Ce qui se passe* : le Mac interroge oMLX, sans le pod. *Administrateur* : ne voit pas un chemin réseau cassé côté pods et ne peut pas savoir si la clé du cluster est refusée sans la lire (interdit) : deux des trois cas ne sont pas détectés. *Coût* : plus faible ; réversible.
- **3.3 — Le pod seul, sans sonde du Mac.** *Ce qui se passe* : tout « aucune réponse » devient « non joué ». *Administrateur* : un défaut de NetworkPolicy ou d'adresse (`OMLX_ALLOW_CIDR`) serait caché comme un oMLX arrêté. Contraire au principe « tout autre échec reste un échec ». *Coût* : un peu plus faible que 3.1.

**Si l'utilisateur ne décide pas.** Le préflight garde un seul code : aucune distinction n'est possible, la question 1 n'a pas de base.

**Recommandation : 3.1.** Seul le pod voit le chemin réel et la clé réelle ; seul le Mac sait si oMLX tourne quand le pod ne le joint pas. La clé n'est jamais lue ni passée en argument.

**Tâches bloquées / libres.** Bloque : rien d'autre que le code. Tâches libres : documents, tests de la console.

*Détails techniques pour l'agent.* Code de sortie `3` de `llm_preflight.py` plus une ligne stable `oMLX INDISPONIBLE : arrêté ou injoignable` / `oMLX INDISPONIBLE : clé refusée ou absente` ; lecture de `.status.containerStatuses[0].state.terminated.exitCode` du pod `job-name=mca-llm-preflight` ; sonde du Mac : `curl_direct -s -o /dev/null -m 15 -w '%{http_code}' "$OMLX_BASE_URL/models"` (sans clé), `000` = aucune réponse ; `preflight_llm` rend 0 (réussi), 1 (échec), 3 (non joué). Un statut HTTP 5xx ou autre sur `/models` reste un échec : le serveur répond, il est en défaut.

## Question 4 — Que valent les recettes qui exigent l'IA ?

**Situation actuelle.** Le Quick Start et les scénarios de la recette de l'agent exigent l'IA au chapitre « L'IA locale est appelée ». Son prérequis `verifier` lance `--verify` ; un code différent de 0 arrête le test en `arret_motive` (code 4, jamais un verdict KO) avec « l'IA locale ne répond pas ».

**Question.** Une recette qui ne peut pas jouer son chapitre d'IA est-elle en échec, ou non jouée ?

**Options.**
- **4.1 — Non jouée, arrêtée dès le prérequis, avec les mots « non joué faute d'oMLX ».** *Ce qui se passe* : avec `--verify` rendant `3`, la console reconnaît ce code et dit « le test n'est pas joué : l'IA locale (oMLX) n'est pas disponible » et la commande `lancez l'application oMLX` ; code de la recette inchangé (4, arrêt motivé). *Développeurs* : un test qui exige l'IA ne s'enlise pas puis n'échoue pas : il ne démarre pas. *Administrateur* : aucun faux KO dans les relevés. *Coût* : un cas dans `diagnostic()` et son test ; réversible.
- **4.2 — La recette continue jusqu'au chapitre d'IA, puis « non concluant ».** *Administrateur* : la plateforme est accélérée, des PR de test sont créées, puis le test s'arrête et doit être défait. *Coût* : plus élevé, perte de temps (jusqu'à 20 minutes) ; réversible.
- **4.3 — Ne rien changer.** *Ce qui se passe* : `--verify` rend `3`, la console le traite comme tout échec et affiche « a échoué ». *Administrateur* : le texte contredit « non joué ».

**Si l'utilisateur ne décide pas.** 4.3 : le test s'arrête déjà, mais avec le mot « échoué ».

**Recommandation : 4.1.** Même arrêt qu'aujourd'hui, avec le bon mot ; aucune recette n'est modifiée dans son déroulé.

**Tâches bloquées / libres.** Bloquée par 1.2 : l'adaptation de la console. Libre : les documents des recettes.

*Détails techniques pour l'agent.* `code/mca/console/deroule.py` `diagnostic(code, lignes)` : branche `code == CODE_NON_CONCLUANT` (3) pour la commande de vérification ; test dans `code/tests/test_console_deroule.py`. L'action `verifier-fin` (fin de test) n'est pas modifiée : une panne d'oMLX en cours de test reste signalée comme aujourd'hui.

## Question 5 — Que fait le Day-0 quand oMLX manque ?

**Situation actuelle.** Fichier de clé absent ou vide : arrêt immédiat (`die`) en `install`, `verify` et `reconcile`. Clé présente mais oMLX arrêté : l'installation se termine, puis finit en `exit 1` (ÉCHECS) ; `--verify` finit en `exit 1` (`research.md` §2, lignes 1, 5 et 6).

**Question.** Une installation ou un contrôle doivent-ils s'arrêter ou échouer parce que le serveur d'IA, extérieur à la plateforme, est absent ?

**Options.**
- **5.1 — Installation : le préflight devient « en attente », elle finit en `0` ; `--verify` : « non joué », fichier de clé non exigé.** *Ce qui se passe* : l'installation se termine sans échec et le résumé dit « préflight oMLX non joué : oMLX indisponible » ; `--verify` joue ses 18 autres contrôles même sans fichier de clé (il ne le lit pas : le Secret du cluster sert). À l'installation et en `--reconcile-projects`, le fichier de clé reste exigé : il alimente le Secret `omlx-credentials` et aucune valeur factice n'est inventée. *Administrateur* : une installation sans oMLX allumé aboutit ; il rejoue `--verify` quand oMLX est là. *Applications* : aucune. *Coût* : quelques lignes ; réversible.
- **5.2 — Ne rien changer.** *Administrateur* : l'installation finit en échec à cause d'un serveur extérieur ; contraire à la demande.
- **5.3 — Aussi tolérer l'absence du fichier de clé à l'installation.** *Ce qui se passe* : un Secret factice ou absent serait créé. *Risque* : un Secret factice trompe les agents de réparation ; contraire à la règle « pas de valeur factice ». Écarté.

**Si l'utilisateur ne décide pas.** 5.2.

**Recommandation : 5.1.** `SKIP_LLM_PREFLIGHT=1` ne change pas (choix explicite, utilisé par les plateformes d'essai d'MCA-354 avec une clé factice ; MCA-313 en a déjà noté la limite). Le contrôle automatique remplace la nécessité de la poser à la main.

**Tâches bloquées / libres.** Aucune ; dépend de 3.1 pour le code d'état.

*Détails techniques pour l'agent.* `validate_inputs` : l'exigence du fichier de clé (ligne 550) ne vaut plus pour `MODE=verify`. `install_services_body` : `preflight_llm` rend 3 → `add_status pending "préflight oMLX non joué : …"` ; en `verify` → `add_status skipped`. La fin de l'installation et `--reconcile-projects` ne sortent pas en 3.

## Récapitulatif des choix retenus

| Question | Option retenue |
|---|---|
| 1. Code de sortie | 1.2 : `3` = les tests passent sauf oMLX ; `1` garde la priorité |
| 2. Verdict | 2.1 : quatrième verdict « LES TESTS PASSENT SAUF oMLX » et rubrique « NON JOUÉ » |
| 3. Détection | 3.1 : code `3` du pod (aucune réponse, 401, 403) et sonde du Mac pour départager « injoignable » |
| 4. Recettes qui exigent l'IA | 4.1 : non jouées, arrêt motivé dès le prérequis, mot « non joué » |
| 5. Day-0 | 5.1 : installation « en attente » en 0 ; `--verify` sans exigence du fichier de clé |
