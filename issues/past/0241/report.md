# Point d'étape du 29/10/2026 : vérification complète du projet MCA

> Vérification demandée par l'utilisateur le 29/10/2026 (*« Fais une vérification complète de ce projet. Tu peux orchestrer autant d'agents que tu veux »*).
> **Lecture seule** : aucun code, script ni manifeste n'a été modifié. Rien de ce qui suit n'est corrigé : chaque correction attend l'accord explicite de l'utilisateur (règle n° 1).
> Les constats retenus ne sont pas encore des fiches `Txx` du plan. Pour qu'ils le deviennent, il suffit de le demander.

## 1. En bref
- **La santé est bonne** : le contrôle complet est vert, la plateforme répond à `--verify` (EXIT=0), le cluster est sain et en Pause, et le dépôt git est propre et poussé.
- **L'audit du code** a été fait par 7 auditeurs en lecture seule. Chaque constat a ensuite été soumis à un contradicteur chargé de le réfuter. Sur 84 constats, **64 ont été maintenus et 20 rejetés**. Les 64 maintenus se répartissent ainsi :
  - **aucun critique** : un seul constat avait été jugé critique par son auditeur, et le contradicteur l'a ramené à majeur ;
  - **12 majeurs** ;
  - **52 mineurs**.
- **Le plus important, en mots simples** :
  1. Le contrôleur peut **perdre une PR en silence** dans trois cas. La PR reste alors immobile, sans réparation, sans escalade et sans message.
  2. Un **correctif de sécurité fusionné peut ne jamais partir en production**, alors que la dette l'annonce comme réglé.
  3. Le **jeton du contrôleur** peut apparaître dans un commentaire de PR.
  4. Le **mot de passe administrateur de SonarQube** est écrit dans un dépôt Forgejo public, que le code non fiable d'une PR peut lire.
  5. Les **préproductions** n'ont aucune limite réseau de sortie.
  6. `reset_mca.sh platform` peut **croire avoir supprimé le cluster** alors que la suppression a échoué.
  7. Un test du contrôle complet **tue tout `sleep 30…` de la machine**.

  Les points 1 et 2 contredisent la règle R1 (« patch le plus vite possible »).

## 2. Vérifications exécutées (commande → résultat)
| Vérification | Résultat |
|---|---|
| `./check_all.sh` (contrôle complet, en parallèle) | `EXIT=0` ; Python : `Ran 1100 tests` `OK (skipped=1)` ; écran de la console : `Ran 267 tests` `OK` ; **TOUS LES CONTRÔLES SONT VERTS** |
| `./platform_mca.sh status` | EN PAUSE (depuis 21 h 17) |
| `kubectl get nodes` | 2 nœuds Ready, en k3s v1.37.0. Le worker est en 192.168.64.175, adresse identique à celle de `/etc/hosts` |
| Pods hors Running/Completed | aucun |
| Applications Argo CD | toutes Synced Healthy |
| `curl http://forgejo.local/api/healthz` | 200 |
| Place libre sur le Mac | 225 Go |
| `./mca-init-day0-kiac_mca.sh --verify` | `EXIT=0`. Trois avertissements attendus : la Pause, les mots de passe par défaut, et l'état inconnu de la base de failles de Renovate, faute d'un passage depuis la Pause |
| git | sur `main`, arbre propre, rien à pousser (`git log @{u}..` vide) ; une seule branche, aucun worktree ; aucun secret, dump ni archive suivi par git |
| Audit du code (7 dimensions, 14 agents en lecture seule) | 84 constats, 64 maintenus après contradiction. Quatre d'entre eux ont été relus par l'orchestrateur dans le code : l. 288 de `test_lancer_controles.py`, l. 1507 et 2767-2770 du Day-0, l. 984 du contrôleur |

**Non vérifié** :
- aucun constat n'a été rejoué sur le cluster réel. Deux constats du contrôleur ont été reproduits hors cluster par l'auditeur, avec les doublures des tests ;
- les schémas de séquence de `CONTROLEUR_MCA.md` §2.7 n'ont pas été comparés un à un au code ;
- un constat est seulement **plausible**, faute d'avoir été observé : le n° 11 (mot de passe Forgejo remis à la valeur par défaut).

## 3. Constats majeurs (12), par ordre d'importance
| # | Domaine | Constat (ce qui se passe) | Où | Correction proposée |
|---|---|---|---|---|
| 1 | Contrôleur | **Une erreur après une fusion réussie laisse le correctif hors de la production.** Si la promotion GitOps échoue après la fusion (par exemple, poussée vers apps-gitops impossible), la PR passe « escaladée ». Personne ne rejoue la promotion, la dette affiche la faille comme corrigée, et l'alerte « fusionné non déployé » (T18) ne la voit pas. La production reste vulnérable sans alerte | `mca_controller.py:3369-3376`, `2765`, `3270` | Après une fusion acceptée, ne jamais escalader : laisser `merged` pour que la promotion soit rejouée, ou la compter dans l'alerte « non déployé » |
| 2 | Contrôleur | **Une erreur réseau pendant le traitement d'un échec fige la PR en « validation » pour toujours.** Le fil `handle_failure` n'a pas de protection : un 502 de Forgejo pendant le rebase ou la préparation de la réparation l'arrête. La PR ne reçoit ni réparation, ni escalade, ni commentaire. C'est le même symptôme que DR-10, par un autre chemin | `mca_controller.py:3138`, `2977-2980`, `1345-1377` | Envelopper le fil : en cas d'erreur, planifier une relance, ou escalader avec un message sans détail sensible |
| 3 | Contrôleur | **Une relance de pipeline ratée laisse la PR immobile.** L'état « attente de CI » est posé avant la relance ; si Woodpecker est injoignable à cet instant, rien ne reprend la PR. Même défaut dans `resume_security_wait` | `mca_controller.py:3669-3678`, `668-671` | Relancer d'abord, ou remettre « à relancer » avec un nouveau délai en cas d'échec |
| 4 | Contrôleur | **Une PR escaladée ou « obsolète » corrigée à la main ne repasse pas normalement.** Son nouveau pipeline est arrêté à l'étape `preview-ready` (409 « sans objet »). La PR repart après un pipeline perdu, mais reste bloquée pour de bon si son compteur de pannes techniques est épuisé (il n'est jamais remis à zéro) ou si un ancien « l'application plante » est resté mémorisé. Avec D24, une PR de sécurité dans ce cas bloque tout le projet. Ce comportement contredit `CONTROLEUR_MCA.md` §2.6, §2.11 et `MANUEL_DEVELOPPEUR.md` §6 | `mca_controller.py:984`, `1140-1143`, `3018`, `1163` | Accepter un nouveau SHA depuis `escalated`/`obsolete` ; remettre à zéro les compteurs liés à l'ancien SHA ; ajouter un test « escalade → correction humaine → validée » |
| 5 | Contrôleur / sécurité | **Le jeton Forgejo du contrôleur peut finir dans un commentaire de PR et dans le journal.** Il est passé en argument de `git`. Si `git` dépasse 300 s, le message d'expiration contient toute la commande, et ce message est publié tel quel dans le commentaire d'escalade | `mca_controller.py:268-275`, `491-492`, `3376` | Passer le jeton par l'environnement ; masquer le jeton dans toute exception ; ne jamais publier une exception brute |
| 6 | Sécurité | **Le mot de passe administrateur de SonarQube (et celui de sa base) est écrit dans le dépôt Forgejo `infra-gitops`, qui est public.** Le code d'une dépendance piégée qui s'exécute pendant les tests peut le lire, puis vider la porte qualité « MCA » | `mca-init-day0-kiac_mca.sh:1507` (`ensure_repo infra-gitops false`), `1525`, `1533-1534` | Créer `infra-gitops` en privé ; mettre les mots de passe dans des Secrets Kubernetes |
| 7 | Sécurité | **Préproductions, production et SonarQube n'ont aucune limite réseau de sortie** (seulement des règles d'entrée). Le code non fusionné d'une PR, une fois en préproduction, joint la base de SonarQube (identifiants fixes), Forgejo, Woodpecker et Argo CD | `mca/gitops/apps-gitops/bases/demo-app/networkpolicy.yaml:10` ; Day-0 `apply_network_policies` (`1224-1339`) | Interdire toute sortie par défaut dans ces namespaces (sauf le DNS et ce que le contrat déclare) ; règle d'entrée pour `sonarqube` ; mot de passe PostgreSQL aléatoire |
| 8 | Scripts | **`--destroy`, et donc `reset_mca.sh platform`, annonce « cluster supprimé » même si `kiac` a échoué.** Le Day-0 qui suit reprend alors l'ancien cluster avec toutes ses données, et l'utilisateur croit avoir réinstallé. Le moteur `container` arrêté après un redémarrage du Mac suffit à provoquer ce cas, ce qui concerne directement la campagne de mise en service (T10, T38) | `mca-init-day0-kiac_mca.sh:2767-2770` (`kiac delete … \|\| true` puis `ok`) | Vérifier le code de retour, contrôler ensuite que le cluster a disparu, et s'arrêter sinon |
| 9 | Tests | **Un test tue tout processus `sleep 30…` de la machine** (`pkill -f "sleep 30"`), y compris le `sleep 300` de `acceptance_mca.sh scheduled-end` que programme la console. Un `./check_all.sh` lancé pendant un test de la plateforme, comme les règles l'encouragent, coupe donc cette fin de test programmée | `test_lancer_controles.py:288` | Tuer seulement le groupe de processus du contrôle (`os.killpg`) |
| 10 | Tests | **La vérification de la signature Woodpecker, seule authentification de la CI auprès du contrôleur, n'est jamais testée** : le test est sauté parce que `cryptography` manque sur le Mac (c'est le `skipped=1`). Ses parties sans cryptographie (`_parse_sig_headers`, `verify_content_digest`) ne sont pas testées non plus | `test_mca_core.py:618-623` ; `mca_core.py:450-533` | Tester les parties sans cryptographie ; jouer le test complet avec un Python qui a `cryptography` (`.venv-console` ou l'image du contrôleur) |
| 11 | Sécurité (*plausible*) | **Le mot de passe Forgejo personnalisé serait remis à la valeur de laboratoire à chaque redémarrage de Forgejo** : `passwordMode: keepUpdated` avec la valeur codée en dur dans `forgejo-values.yaml`, et le Day-0 ne la remplace pas. Cela rend U2 (changer les mots de passe) inopérant | `forgejo-values.yaml:19-23` ; Day-0 `1349-1379` | Passer le mot de passe à Helm (ou par `existingSecret`) ; retirer la valeur en dur. À confirmer par un essai |
| 12 | Tests | **Des fonctions décisives du contrôleur ne sont jamais exécutées par un test**, dont `wait_production`, qui décide du retour arrière (les tests la remplacent toujours par une doublure) | `mca_controller.py:3425-3450` | Tests de `wait_production` avec doublures d'Argo CD, du déploiement et du smoke test |

## 4. Constats mineurs (52), par domaine
**Contrôleur** :
- le plafond de préproductions simultanées peut être dépassé par deux demandes au même instant (`mca_controller.py:1108-1128`) ;
- `forget-project` oublie tout sauf les failles sous exception (`1764-1767`).

**Scripts** :
- la remise à zéro de la recette perd la seule copie du code de demo-app si la poussée échoue après la suppression du dépôt (`acceptance_mca.sh:649-671`) ;
- après un `force-stop` pendant un test, `start` ne note pas « test coupé » (`platform_mca.sh:443-457`) ;
- `acceptance renovate run` réactive Renovate malgré une panne simulée ou une retenue (`acceptance_mca.sh:805-812`) ;
- `restore.sh` laisse Forgejo arrêté quand son pod d'aide échoue, alors qu'aucune donnée n'a été touchée (`112-125`, `176-182`), et son message d'échec renvoie à un fichier déjà effacé (`205-208`) ;
- `resume-and-update-kiac-ips.sh` écrase `CLUSTER_NAME` et `KUBE_CONTEXT` venus de l'environnement (`9-12`) ;
- `--renovate-preflight` en mode Test remet le planning normal de Renovate (`720-723`) ;
- `RECREATE_CLUSTER=1` garde dans `.mca-etat.json` l'état de l'ancien cluster (`317`) ;
- `gitc` développe un tableau vide sous `set -u`, ce qui échoue avec le bash 3.2 de macOS (`443-447`).

**Workers, images, GitOps** :
- les contrôles de « neutralisation des tests » du correctif de l'IA se contournent en modifiant le code applicatif (`mca_core.py:130-140`) ;
- la purge des secrets du worker ne protège pas la clé oMLX ni le jeton du Job, qui restent lisibles par le code non fiable ayant accès à Internet. En cause : l'installation des dépendances se fait avant la purge (`mca/workers/run_repair.py:151`, `mca_worker_common.py:190-201`) ;
- toutes les applications Argo CD sont dans le projet `default` : écrire dans apps-gitops revient à administrer le cluster ;
- la règle de sortie vers oMLX ouvre tous les ports du Mac aux workers (Day-0 `1252-1253`) ;
- l'espace de travail de la CI est partagé : le code des tests peut réécrire le Dockerfile ou le fichier de verrouillage avant la construction par kaniko (`mca_core.py:686-715`) ;
- l'image sonar-scanner est étiquetée 8.1.0.6389 mais contient le scanner 6.1.0.4477, et le scanner et Node sont téléchargés sans somme de contrôle (`Dockerfile.sonar-scanner:4-5`) ;
- des images et paquets de construction ne sont pas épinglés, contrairement au cahier des charges (`Dockerfile.controller:1`…) ;
- le diff de la réparation est pris par rapport à HEAD : si l'agent fait lui-même un commit, son correctif disparaît (`run_repair.py:137-145`) ;
- des clés de contrat ne sont jamais lues par le code (`projects.yaml:104`, `promotion.require_ai_ui`) ;
- l'inscription semble libre sur Forgejo et Woodpecker, et les webhooks de Forgejo sont autorisés vers toute adresse, ce qui permet de viser des services internes (`forgejo-values.yaml:35`).

**Console** :
- l'accueil affiche « SERVICES ARRÊTÉS : Démarrer » alors que le geste Démarrer est grisé (`mca/console/plateforme.py:46-60`, `115-116`) ;
- un test lancé en mode texte depuis une coupure en Production suspend la production sans avertir (`deroule.py:549-560`) ;
- un mot de passe qui se termine par un seul `=` s'affiche mal (`identifiants.py:28-45`) ;
- le manuel affiché par la console cite des sous-commandes refusées, et dit à tort que quitter le suivi lève la retenue de démonstration (voir aussi Documentation).

**Tests et contrôles** :
- le contrôle ciblé ne sélectionne jamais les tests qui lisent du code Python comme du texte (`relever_tests.py:124-125`), et il ne surveille pas `.mca-etat.json` (`lancer_controles.py:386-480`) ;
- `purge_secrets_from_env`, le `main()` de la réparation et le préflight de l'IA locale n'ont aucun test ;
- un nouveau `test_*.sh` ou un script suivi par git peut être absent de `SCRIPTS` sans que rien ne le signale (`check_all.sh:28-32`) ;
- les tests du contrôleur remplacent PyYAML par `json.loads`, si bien que la promotion à partir du vrai `kustomization` n'est jamais testée (`test_mca_controller.py:106`) ;
- les fonctions de protection de branche du Day-0 ne sont pas testées (`1723-1737`) ;
- des directives `shellcheck disable` n'ont pas de raison sur leur ligne (`resume-and-update-kiac-ips.sh:9`).

**Documentation (14)** :
- `ALL_COMMANDS.md`, que la console affiche, et d'autres documents donnent encore :
  - les niveaux français de `reset_mca.sh` (`plateforme`, `tout`, `recette` ; `ALL_COMMANDS.md:371-382`, `readme_mca.md`) ;
  - les sous-commandes `etat` de `pace_mca.sh` et de `acceptance_mca.sh fast` (`ALL_COMMANDS.md:47, 50, 438, 446, 453`).

  Ces restes de T83 et de T90 dépassent T93, qui ne vise que des options ;
- le Quick Start de `readme_mca.md` ignore la Pause de fin d'installation (`84-91`, `376-380`) ;
- la variable retirée `RECETTE_ATTENTE_RENOVATE_SECONDES` est encore documentée, alors que `PLATEFORME_ATTENTE_ARGO_SECONDES` et `PANNE_WAIT_SECONDS` ne le sont nulle part ;
- des limites connues sont périmées : la perte d'un webhook est dite non détectée alors que T29 la traite (`ARCHITECTURE_ET_DECISIONS.md:237`, `README.md:135`), et la purge de l'historique, déjà faite, est classée hors périmètre (`:241`) ;
- `MANUEL_ADMINISTRATEUR.md:768` dit que `check_all.sh` n'a aucune option ;
- la convention « option inconnue = code 2 » est fausse pour `dump.sh` et `restore.sh` ;
- l'adresse `http://argocd.local` n'est jamais configurée (`readme_mca.md:715`) ;
- la règle « check_all pour toutes les tâches » (PLAN §0 et §6, `AGENTS.md` §6.1) contredit « documentation seule : aucun contrôle » ;
- PLAN §0 renvoie à l'ancien bloc de santé, aux adresses figées ;
- le statut de T35 et U5 est contradictoire dans PLAN §4 ;
- la durée annoncée de `reset_mca.sh acceptance` diffère entre l'aide et la documentation.

## 5. Constats écartés par la contradiction (20, pour mémoire)
Ces constats sont faux, voulus par une décision, déjà traités ailleurs ou irréalistes. Exemples :
- état parcouru hors verrou ;
- `restore.sh` qui démarre le cluster avant de demander confirmation ;
- jetons en arguments visibles par `ps` : risque accepté sur une machine mono-utilisateur ;
- Node 20 en fin de vie ;
- `renovate.json` non protégé ;
- jeton du registre lisible par le Dockerfile dans kaniko ;
- base SonarQube « bitnamilegacy » ;
- clés et dumps lisibles par tous les comptes du Mac ;
- T90 jugée à tort incomplète.

Le détail de chaque verdict est dans le journal de l'audit (session de l'agent), et non dans le dépôt.

## 6. Points forts relevés par l'audit
- **Authentification de la CI** : la signature Woodpecker est vérifiée en échec fermé, avec empreinte du corps et horodatage borné. Les jetons de Job sont propres à chaque Job, hachés, à usage unique et comparés à temps constant.
- **Contrôles indépendants** : le contrôleur revérifie lui-même la tête de PR, les étapes de CI, le verdict Sonar, la production et le smoke test.
- **Correctif de l'IA encadré** : le diff est filtré (chemins, tests neutralisés, secrets, rétrogradations), et le Job est confiné (non root, sans jeton Kubernetes, `netpol-gate` en échec fermé).
- **Ordre « sécurité d'abord » (R1, D24)** : c'est un ordre total, donc sans blocage circulaire, et la course avant la fusion est fermée (T89).
- **Fusions et promotions** : elles sont idempotentes et reprises après un redémarrage, avec retour arrière par commit GitOps.
- **Garde-fous du dépôt** : aucun secret suivi, contrôle d'hygiène actif, 1 367 tests verts.

## 7. Suite proposée (rien ne démarre sans votre accord)
Ordre recommandé, guidé par R1 (le correctif de sécurité doit arriver en production) puis par la sécurité :
1. **Contrôleur, PR perdues en silence** (constats 1 à 4), avec leurs tests. Déploiement par le cycle court.
2. **Secrets** : jeton dans les messages (5), dépôt `infra-gitops` privé et mots de passe dans des Secrets (6), mot de passe Forgejo (11, à confirmer d'abord par un essai).
3. **Sécurité réseau des préproductions** (7). Ce point touche ce que les applications peuvent faire : à valider avec vous avant toute fiche.
4. **`--destroy` qui vérifie la suppression** (8), à faire **avant** votre campagne de mise en service (T10, T38).
5. **Tests** : `pkill` (9), signature (10), `wait_production` (12), puis les mineurs des tests.
6. **Documentation** : les 14 mineurs, à faire sans décision. `ALL_COMMANDS.md` est lu par la console, donc il passe par le contrôle complet avant commit.
7. Les autres mineurs, au fil de l'eau.
