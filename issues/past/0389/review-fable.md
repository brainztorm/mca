# Avis indépendant sur l’architecture cible Go et l’inventaire des contrats

Ce document est l’avis d’un second superviseur (Claude Fable 5.2) sur `architecture.md` et `contracts.md` : il dit si un autre développeur peut s’en servir pour écrire les tests de comparaison et préparer les bascules, et ce qui mérite d’être corrigé. Il ne modifie aucun de ces deux documents : l’utilisateur décide des corrections à appliquer.

## Révision examinée

- Ticket lu à `841bc755`. Il n’a pas changé depuis : à `f0c2d497`, aucun fichier du ticket ne diffère.
- Code lu à `841bc755`, identique à `460e1acb` pour `code/`, `bin/`, `config/` et `docs/`. **Tous les numéros de ligne ci-dessous sont ceux de `841bc755`.**
- Pendant la lecture, `origin/main` est passé à `f0c2d497` (fusions MCA-393 et MCA-394) : 24 fichiers de `code/` et `bin/` touchés, 2 183 lignes ajoutées, dans la console et le kit de recette (constat 2).

## Verdict

Oui, ces deux documents permettent de passer à la définition des tests, à condition de corriger d’abord un écart. L’inventaire ne couvre pas les appels locaux que les commandes du poste font dans le pod du contrôleur (une trentaine de `kubectl exec … python3 -c`), ni le pod d’aide de `restore.sh`, qui emprunte l’image du contrôleur. C’est l’écart qui gêne le plus : cette famille n’a aucun `C-xxx`, aucun test n’en exécute le programme, et elle fixe la première contrainte d’ordre des bascules.

Les constats 1 à 7 sont des corrections substantielles. Les suivants sont des précisions.

## Constats, par importance

### 1. Appels locaux dans le pod du contrôleur : aucun contrat

- **Où** : `architecture.md`, première ligne du tableau des points d’entrée (« sous-commande locale »), sans équivalent dans `contracts.md` ni dans son paragraphe final sur les dépendances.
- **Source** :
  - `controller_exec_py` : `bin/mca-init-day0-kiac_mca.sh:4486`, `bin/acceptance_mca.sh:146`.
  - Appelants : `bin/platform_mca.sh:136-139`, `:263`, `:510` ; `bin/acceptance_mca.sh:400-408`, `:555`, `:1429` ; `bin/mca-init-day0-kiac_mca.sh:457`, `:5565-5568` ; `code/mca/tools/diagnostic_helper.py:817`, `:1131`.
  - Pod d’aide : `bin/restore.sh:137` (image du contrôleur) et `:164` (`python3 /tmp/forgejo_restore.py`).
  - Les suites remplacent la fonction par un texte tout fait : `code/tests/test_day0_generation.sh:313`, `:385`, `:893` ; `code/tests/test_recette_helpers.sh:307`, `:1070`.
- **Cas** :
  - Le Day-0 compare la sortie à la chaîne Python `True` (`:457`). Une sous-commande Go qui imprime `true` lit bien la santé, mais l’avertissement « contrôleur en pause alors que… » ne sort plus, sans erreur.
  - Si le contrôleur bascule seul, son image perd `python3` : `--verify`, `status`, Pause, oubli de projet et restauration cassent alors que C-020 à C-043 restent verts.
- **Correction** : une ligne nouvelle (identifiant libre) et une phrase au paragraphe final de `contracts.md`.

```
| C-124 | Appels locaux dans le pod du contrôleur (`kubectl exec … python3 -c`) depuis le Day-0, la recette, les états et le diagnostic, et pod d’aide de `restore.sh` lancé avec l’image du contrôleur. Pour chaque site : argv reçu par `kubectl`, texte imprimé (valeurs au format Python `True`, `False`, `None`, entier ou JSON), code, branche prise par l’appelant. Quatre sortes : lecture de `/healthz` et `/api/state`, appel d’une route d’administration, lecture de l’environnement ou d’un fichier du conteneur, sonde réseau vue du pod. | À établir. Les suites shell remplacent `controller_exec_py` par un texte fixe : aucun cas n’exécute le programme transmis au pod. |
```

```
Le Python de l’image du contrôleur est consommé par ces appels et par le pod d’aide de la restauration (C-124, C-121) : l’image ne perd `python3` qu’après la bascule de ces appelants, ou porte les deux exécutables pendant la transition.
```

### 2. La référence dérive, et aucune liste fermée ne borne les points d’entrée

- **Où** : en-tête de `contracts.md` (référence `460e1acb`), C-073, C-092, C-095.
- **Source** :
  - `code/mca/acceptance/gitops.sh:333-334` expose déjà `status [--json]`, `prepare [--check]`, `finish`, `remove` ; C-092 n’en nomme que trois.
  - `bin/acceptance_mca.sh:40-50` liste onze formes de `gitops-lan` (`check`, `master`, `prove`, `prove-protection`, `finish`, `admin-baseline`…) qu’aucune ligne ne nomme.
  - `f0c2d497` ajoute `gitops fast-preflight`, `gitops fast-pause`, leurs équivalents `gitops-lan` et deux scénarios `quick-start-gitops-rapide` et `quick-start-gitops-lan-rapide`. `code/mca/console/commandes.toml` passe de 112 à 116 commandes.
- **Cas** : `gitops finish` restaure le master puis met le peer en Pause. Un développeur qui part de C-092 n’écrit aucun test pour lui.
- **Correction** : compléter C-073, C-092 et C-095 avec ces noms, et ajouter à l’en-tête :

```
Une fusion sur `main` qui touche `code/`, `bin/` ou `config/` fait rapprocher l’inventaire avant d’écrire les tests du composant touché. La liste fermée des commandes publiques est celle de `docs/manuals/commands/all-commands.md` et de `code/mca/console/commandes.toml` : chaque commande se rattache à un C-xxx.
```

### 3. Reprise croisée : l’exemple ne relit qu’un état terminal

- **Où** : `architecture.md`, « Coexistence pendant la comparaison » ; C-052 et C-141.
- **Source** :
  - Marques persistées dans `code/mca_controller.py` : `merge_accepted` (`:3811-3813`), promotion `committing` (`:3849`), `waiting` (`:3855`), `rolling-back` (`:3916`), nouvel essai (`:3610`) ; aiguillage `resume_stuck` (`:3680-3708`).
  - `gitops_commit` rend la tête de `main` quand il n’y a rien à commiter (`:708-709`).
  - `MergeResumeTests.test_interrupted_commit_keeps_the_digest_noted_before_it` ne vérifie que le digest précédent, avec une doublure d’écriture.
- **Parcours suivi** : fusion, promotion interrompue, reprise, retour arrière. Chaque écrivain et chaque lecteur a été retrouvé, mais seulement dans le code. Les documents ne nomment aucune de ces marques.

| Étape | Écrit par le contrôleur | Relu par |
|---|---|---|
| Annonce du SHA avant la fusion (`:3764-3769`) | `merged_shas` dans `state.json` | `POST /api/main/verify`, appelé par le pipeline de `main` |
| Fusion (`:3796`) | demande de fusion à Forgejo, puis marque `merge_accepted` | Forgejo, Woodpecker (webhook `push`), reprise après redémarrage |
| Enregistrement (`record_merge`, `:3578-3596`, puis `sync_debt_issue`, `:3823`) | état `merged`, référence des failles, dette de qualité, puis ticket de dette dans Forgejo | `/api/state`, `--verify`, `bin/platform_mca.sh status` |
| Promotion (`promote`, `:3838-3858`) | `promotion` à `committing`, commit dans le dépôt applicatif, puis `waiting` avec la révision | Argo CD, reprise après redémarrage |
| Attente (`wait_production`, `:3881-3905`) | annotation de rafraîchissement sur l’application Argo CD | lecture de l’application, des pods et de la santé HTTP |
| Retour arrière (`rollback`, `:3908-3943`) | `halted` écrit avant le commit, commit de retour, commentaire sur la PR | `/api/state`, `POST /api/admin/resume-project`, Argo CD |

- **Cas** : Python s’arrête après le push du commit de promotion, avant d’écrire `waiting`. Go redémarre sur ce `state.json` : il ne doit pas refaire le commit, il note la tête courante du dépôt (pas le commit d’origine) et attend Argo CD. Même question pour un Job de worker ou un pipeline lancé par l’autre version.
- **Les deux sens sont-ils observables ?** Oui en principe (C-141 les demande), mais l’exemple d’`architecture.md` ne relit qu’un état final. Il ne fait pas reprendre par une version une opération interrompue par l’autre.
- **Correction** : ajouter à l’exemple d’`architecture.md` :

```
Rejouer aussi la reprise croisée : arrêter une version juste après chaque marque persistée (`merge_accepted`, promotion `committing`, `waiting`, `rolling-back`, nouvel essai programmé), redémarrer l’autre version sur cette copie et comparer ses effets à ceux de la première reprenant son propre état. Un commit de promotion déjà parti n’est pas refait. Faire de même avec un Job de worker et un pipeline lancés par l’autre version.
```

### 4. Tableau des écritures : les dépôts à plusieurs écrivains n’ont pas d’écrivain désigné

- **Où** : `architecture.md`, « Écritures, reprise et concurrence », et le schéma.
- **Source** :
  - Le contrôleur écrit dans Woodpecker (`wp`, `code/mca_controller.py:181-187` ; `pause_set_approval`, `:2151`). Le schéma n’a pas de flèche du contrôleur vers Woodpecker.
  - L’état Pause ou Test se lit dans des objets Kubernetes : `bin/mca-init-day0-kiac_mca.sh:368-384` (`cronjob renovate`, ConfigMaps `mca-recette-accelere` et `mca-recette-pannes`).
  - Forgejo est écrit par le contrôleur, le Day-0, la recette, la gouvernance et la restauration.
- **Cas** : la Pause modifie `require_approval` dans Woodpecker (`:2200-2202`) avant d’enregistrer la valeur d’origine dans `state.json` (`:2211-2224`). Un arrêt du processus entre les deux laisse `all_events` sans valeur d’origine, et la pose suivante mémorise `all_events` comme valeur à rétablir. C-040 couvre l’appel en échec, pas cet arrêt. Lu dans le code, non joué.
- **Correction** : ajouter une colonne « Composants MCA qui écrivent » et trois lignes : objets Kubernetes ; réglages et approbations Woodpecker (liés à `platform_pause` de `state.json`) ; fichiers du poste hors état (identifiants locaux, `config/projects.yaml` modifié par la recette, fichier hosts).

### 5. « À l’octet » n’est pas tenable partout sans décision

- **Où** : `contracts.md`, « Comment lire la couverture » ; C-010, C-030, C-042, C-060.
- **Source** : `code/mca_core.py:968`, `:974`, `:991`, `:998` ; `code/mca_controller.py:4328`.
- **Mesuré** (magasin d’état dans un dossier jetable de `/tmp`, supprimé ensuite) :
  - `state.json` ne contient aucun octet non ASCII (`échec…`), n’échappe pas `<&>`, écrit `created` en flottant et n’a pas de saut de ligne final.
  - Après relecture, les clés d’une tâche passent de l’ordre d’insertion à l’ordre alphabétique.
- **Cas** :
  - `/api/state` sert les tâches presque brutes : son corps change d’ordre de clés avant et après un redémarrage, dans la même version Python.
  - Un magasin Go qui écrit `null` pour une liste vide fait échouer le Python au retour arrière (`task["history"].append`).
  - Le fichier SQLite de C-060 porte le numéro de version de la bibliothèque qui l’écrit : il ne peut pas être identique à l’octet.
- **Correction** : ajouter à « Comment lire la couverture » :

```
Trois niveaux de comparaison, à fixer par contrat dans `semantics.md` : octets (fichiers commités, `state.json`, sorties lues par un script), valeur analysée (corps JSON dont l’ordre des clés suit l’histoire du processus : C-021, C-030, C-042), contenu logique (base SQLite de C-060 : schéma, lignes, contrôle d’intégrité). Pour `state.json`, comparer aussi l’échappement ASCII, les flottants, la différence entre clé absente, `null` et collection vide, et les clés inconnues relues puis réécrites.
```

### 6. OpenHands : comportement existant et capacité nouvelle sur la même ligne

- **Où** : C-066, C-067, C-069.
- **Source** : `code/mca/workers/run_repair.py:217-253` (kit OpenHands appelé dans le processus) ; `code/mca/workers/mca_worker_common.py:174-187` (panne classée d’après le nom des classes d’exception Python) ; `code/tests/test_run_repair.py:233-243` (le kit est remplacé par des objets factices).
- **Cas** : « à événements moteur identiques » n’a pas de frontière commune. La référence reçoit des objets Python, la version Go recevra des messages de l’API. Deux doublures différentes ne prouvent pas l’équivalence. Les deux versions ne partagent que les routes du contrôleur et l’appel HTTP au modèle.
- **Correction** : reformuler C-066 (C-067 de même) et ranger l’échange avec l’API parmi les capacités nouvelles.

```
| C-066 | Worker de réparation : à fiche, archive et réponses du modèle identiques (faux service de modèle commun aux deux versions), comparer consigne envoyée, tests exécutés, diff par rapport au commit **initial** et rapport `patch`, `no_patch` ou `infra` remis au contrôleur. L’échange avec l’API d’OpenHands n’a pas de référence Python : la version du serveur, le classement d’une panne du moteur et l’endroit où s’exécutent les outils restent à décider. |
```

### 7. YAML : plus de deux lecteurs

- **Où** : C-011, C-009.
- **Source** : lecteurs par lignes dans `code/mca/console/lancement.py:80-106`, `code/mca/acceptance/gitops_images.py:58`, `code/mca/tools/governance_diff.py:71`, `code/mca/tools/check_project_rules.py:372-396` ; édition de texte dans `code/mca/acceptance/ui_timeout.rb`.
- **Cas** :
  - Une valeur entre apostrophes dans `values-published.yaml` est ignorée par l’expression régulière et lue par une vraie bibliothèque.
  - Côté contrôleur, une date nue dans la kustomization devient une date PyYAML que `json.dumps` refuse (`code/mca_core.py:949`) : aucun commit, nouvel essai sans fin. Go pourrait l’écrire comme un texte en respectant « comportement des dates ». Déduit du code, non exécuté (PyYAML est absent du poste).
- **Hors des deux documents** : `design.md` (question 6) dit encore que la migration ne touche pas le lecteur Ruby, ce que la décision 9.4 contredit.
- **Correction** : ajouter à C-011 :

```
Références : PyYAML 6.0.1 de l’image du contrôleur, Psych 3.1.0 du Ruby 2.6.10 de macOS. Les lecteurs par lignes de la console, du banc GitOps, de la comparaison de gouvernance et du contrôle des règles gardent leur propre grammaire (C-074, C-093, C-132, C-134). Fixer aussi l’effet en aval : clé en double, date nue non sérialisable, clé non textuelle, ancre.
```

### 8. Mentions de couverture

| Contrat | Mention | Ce que portent les assertions | Avis |
|---|---|---|---|
| C-001 | Interface | Processus réel `validate-policy`, code et stdout (`code/tests/test_mca_core.py:575-583`) | Justifiée. `validate-contract`, celle du Day-0 (`bin/mca-init-day0-kiac_mca.sh:4299`), est aussi lancée par `code/tests/test_recette_helpers.sh:71`, non cité |
| C-025 | Interne, requêtes simultanées | Second fil réel retenu dans l’écriture GitOps, 202, réservation vidée (`code/tests/test_mca_controller.py:771-826`) | Justifiée |
| C-032 | Interne, vrais dépôts | Vrai `git` sur dépôts nus : branche, auteur, parent, rien de poussé au refus (`RealGitTests`, `:5112-5129`) | Justifiée |
| C-009 | Partiel | Vrai PyYAML dans l’image, document relu puis comparé en valeurs (`code/tests/gitops_yaml_suite.py:125-128`) | Exacte, réserve sur les octets comprise |
| C-064 | Interface | Script du manifeste lancé en processus (`code/tests/test_sonar_gate.py:113`) | Justifiée |
| C-052 | Interne | Le « redémarrage » est un dictionnaire modifié en mémoire puis `reconcile_once()` (`code/tests/test_mca_controller.py:2944-2952`) | Exacte, mais aucun cas ne relit `state.json` avant la reprise |
| C-060 | Interne et interface | `R.main([...])` appelé dans le processus du test (`code/tests/test_forgejo_restore.py:193-203`) | **Surestimée** |
| C-062 | Interne | Programme lancé en processus, faux `curl` et `renovate`, vrai verrou, code relayé (`code/tests/test_osv_db_refresh.py:90-91`, `:121`, `:316-323`) | Sous-estimée : c’est une mention Interface |
| C-020 | Interne | Seul cas à vraie signature sauté sur le poste (`code/tests/test_mca_core.py:709-713`), joué dans l’image par `code/tests/gitops_yaml_suite.py:153-160` | À préciser |
| C-051 | « course de deux fusions » | `MergeRaceTests` teste le webhook `push` reçu pendant la fusion (`code/tests/test_mca_controller.py:2858-2870`) | Libellé à corriger |

- **C-060** : il manque le code du processus et les deux flux séparés de `python3 forgejo_restore.py …`, tel que `bin/restore.sh:164` l’appelle, ainsi que l’usage `argparse` (code 2).
- **C-020** : le motif renvoyé (`detail`, `code/mca_controller.py:859-861`) n’est comparé nulle part. Seule `InvalidSignature` est rattrapée (`code/mca_core.py:563-567`) : une clé mal formée ou d’un autre type sort en 500 et non en 403. Déduit du code, non exécuté (`cryptography` est absent du poste).
- **C-051** : texte proposé pour la fin de ligne :

```
Le SHA est connu de `/api/main/verify` avant l’envoi de la demande de fusion, retiré si la fusion n’a pas lieu, jamais retiré s’il vient d’une fusion antérieure.
```

### 9. Le tour de réconciliation n’a pas de contrat

- **Où** : entre C-050 et C-058.
- **Source** : `code/mca_controller.py:4114-4223` et `:4303-4314` ; le détail, conforme au code, est déjà dans `inventory-controller.md` §2.
- **Cas** :
  - Forgejo en panne pendant `cleanup_previews` : le tour s’arrête, aucune relance de pipeline perdu. Une version Go qui protège chaque étape respecte C-053 à C-057 et envoie des appels en plus.
  - La purge des preuves part au premier tour de chaque démarrage, puisque `last_purge` vaut 0. C’est un effet de redémarrage.
- **Correction** :

```
| C-059 | Tour de réconciliation : ordre des étapes, étapes dont l’échec interrompt le tour (nettoyage des préproductions et des projets Sonar, escalades closes, ticket de dette) et étapes isolées, erreur d’une tâche sans effet sur les suivantes, purge quotidienne jouée au premier tour après chaque démarrage, attente après la fin du tour. | Interne, `MergeResumeTests`, `LostPipelineTests`. Ordre, interruption du tour et purge au démarrage à établir. |
```

### 10. Linux autonome et fabrication : statut clair, portée par contrat absente

- **Où** : C-110 à C-123, C-075, C-078, C-130, C-131.
- **Source** : `bin/setup_mca.sh:106` (« MCA exige une puce Apple ») ; `code/mca/console/execution.py:471-475` (`script` seulement sous `darwin`) ; kiac dans 11 fichiers, oMLX dans 23.
- **Ce qui est bien dit** : `architecture.md` distingue l’objectif, la sonde limitée et les choix ouverts (distribution, fournisseur de cluster, moteur de modèle), et C-143 n’annonce aucune référence.
- **Cas** : pour C-119, C-120 ou C-130, rien ne dit que la référence Bash ne tourne que sur macOS. Sous Linux, il ne reste que des résultats figés ou une spécification nouvelle.
- **Correction** : une phrase en tête de la section « Installation, états et exploitation », et deux points ouverts à ajouter à « Linux autonome et fabrication » : la chaîne Go elle-même comme prérequis hors ligne, et les dépendances Python qui restent à préparer (image d’OpenHands, image du contrôleur de référence pendant la comparaison).

```
Les lignes qui touchent kiac, les conteneurs d’Apple, oMLX, le fichier hosts, Bonjour, `script` ou les fenêtres décrivent le comportement macOS à préserver. Leur équivalent Linux est une capacité nouvelle (C-143), sans référence à comparer.
```

### 11. Deux reformulations mineures

- **C-063** : `code/mca/renovate/osv_db_refresh.py:403` remplace le processus (`os.execvpe`). « Transmettre arguments, signaux et code » accepte aussi un processus enfant, qui change le PID et le sort de Renovate si l’enveloppe est tuée. Texte : « Avec une commande, le programme est remplacé par elle (même PID, aucun processus intermédiaire). »
- **C-001** : préciser que les deux sous-commandes jouent la même validation, et que l’usage erroné comme le JSON illisible sortent en code 1 sur stderr (`code/mca_core.py:1369-1377`).

### 12. Coexistence : la précision de l’utilisateur n’est pas écrite

- **Où** : `architecture.md`, « Coexistence pendant la comparaison » ; `design.md`, « Bascule d’un composant ».
- **Constat** : la précision de l’utilisateur (« on garde le python/bash actuel dans un premier temps en plus de go », citée dans le fil) est compatible avec `architecture.md`, mais le document ne le dit pas.
- **Point à trancher par l’utilisateur** : `design.md` verse le Python d’un composant dans `legacy/`, où rien ne s’exécute, dès sa bascule. La comparaison directe cesse alors pour ce composant, et il ne reste que les résultats figés. Garder le Python exécutable au-delà des premières bascules serait une décision à prendre avant le plan.
- **Correction** :

```
Pendant la première période, Python et Bash restent seuls en service sur les plateformes. Le code Go est construit à côté et n’est appelé que par le banc. Aucune façade `bin/` ne l’appelle avant la bascule de son composant, décidée par l’utilisateur.
```

## Réponses aux quatre questions de la mission

1. **Écrivains et lecteurs.** En partie. Le tableau d’`architecture.md` nomme les quatre lieux de stockage et leurs points difficiles, mais pas l’écrivain de chaque donnée quand ils sont plusieurs, et il omet les objets Kubernetes, les réglages Woodpecker et plusieurs fichiers du poste (constats 3 et 4). Les deux sens de compatibilité sont demandés par C-141 ; l’exemple n’en montre que la relecture d’un état final.
2. **Contrats départageables.** Les 105 lignes servent d’index de situations à exercer : la valeur attendue vient de la référence Python, ce qui convient à la méthode retenue. Les omissions relevées sont les appels dans le pod, les sous-commandes du banc GitOps, le tour de réconciliation et le code fusionné depuis (constats 1, 2, 9). Les lignes où deux implémentations peuvent diverger en respectant le texte sont C-011, C-042, C-051, C-063 et C-066 (constats 5, 6, 7, 8, 11).
3. **Couverture annoncée.** Juste dans l’ensemble : six mentions sur dix vérifiées sont exactes ou justifiées, une est surestimée (C-060), une sous-estimée (C-062), deux sont à préciser (C-020, C-051). Les 73 classes et les 72 fichiers de tests cités existent.
4. **Existant, nouveau, ouvert.** Clair pour Linux autonome, la fabrication et le cache des modules Go. Mélangé pour OpenHands (constat 6). Incomplet pour le YAML (constat 7) et pour les dépendances hors ligne, où manquent la chaîne Go et ce qui reste en Python (constat 10).

## Ce qui a été examiné, et les limites

**Lu en entier** : `PROJECT_RULES.md`, `AGENTS.md`, `architecture.md`, `contracts.md`, `issue.md`, `comments.md`, `design.md`, `research.md`.

**Lu dans le code** :

- la fusion, la promotion, la reprise et le retour arrière du contrôleur, la boucle, la Pause, la route signée, le magasin d’état ;
- les sites d’appel dans le pod, `bin/restore.sh`, la relève OSV, le pilote de réparation ;
- les assertions des dix contrats du tableau du constat 8.

**Contrôlé mécaniquement** : les 73 classes et 72 fichiers de tests cités existent, et les tableaux comptent bien 105 lignes.

**Non fait** :

- aucun test lancé ;
- rien d’exécuté sur le cluster ni sous Linux ;
- les inventaires autres que `inventory-controller.md` §2 n’ont pas été recoupés ;
- la console, le Day-0 et le kit de recette n’ont pas été suivis ligne à ligne ;
- la couverture n’est vérifiée que pour dix contrats sur 105 ;
- l’API du serveur OpenHands n’a pas été consultée ;
- le code ajouté par MCA-393 et MCA-394 n’a été vu que par son diff.
