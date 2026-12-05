# AGENTS.md — règles permanentes

Procédures : `.claude/skills/`, règles par fichiers : `.claude/rules/`. **Travail** : [`issues/`](issues/) (`future/`, `present/`, `past/` ; fil = `comments.md` ; avis/revues = `reviews.md`, tickets présents/futurs). **Référence** : `docs/manuals/administrator/business-rules.md`, `docs/architecture/overview.md`, `docs/vision.md`. **Règles** : [`PROJECT_RULES.md`](PROJECT_RULES.md), **à lire avant tout travail**.

## 1. Périmètre
- **🛑 RÈGLE N° 1 — AUCUNE IMPLÉMENTATION SANS L'ACCORD EXPLICITE DE L'UTILISATEUR (21/10/2026)** : *« il n'y a que moi qui décide quand on implémente quelque chose ou pas. Il faut mon accord explicite après un plan : lorsque je te demande un plan, tu ne dois jamais implémenter ensuite directement ce plan. L'implémentation doit toujours passer par mon accord. »* Un plan, une étude, une issue (même prête, avec `design.md`), une recommandation ou une option retenue **ne sont pas** des feux verts. Aucune écriture de code, configuration ou manifeste, ni déploiement, **tant que l'utilisateur n'a pas donné son accord explicite** pour cette tâche précise. Après un plan ou une étude, présenter et **s'arrêter**. L'accord donné couvre le plan jusqu'au bout, reprises et délégations comprises ; arbitrer seulement un choix nouveau hors de cet accord. Permis sans accord : lire, analyser, mesurer sans rien changer, rédiger plans/études, mettre à jour la documentation pour refléter un état ou une décision, et les vérifications non destructives sur le cluster de test (MCA-91).
- **🛑 RÈGLE N° 2 — JAMAIS D'ORCHESTRATION NI DE CODE SANS DEMANDE EXPLICITE (28/10/2026)** : *« tu marques maintenant … que jamais tu n'orchestres quoi que ce soit et tu ne codes quoi que ce soit tant que je ne te l'ai pas explicitement dit »*. **Aucun sous-agent, aucun workflow multi-agents, aucun mode « ultracode »**, et aucune ligne de code, sans demande **explicite pour la tâche en cours** (« orchestre », « code-le » ; orchestration : `/orchestration-ok` ou « orchestration OK », skill `orchestration-ok`). Une question se traite **soi-même, au premier plan**, puis on s'arrête. Une demande passée ne vaut jamais pour la tâche suivante.
- **🛑 RÈGLE N° 3 — RECHERCHE, CONCEPTION, PLANIFICATION, PUIS EXÉCUTION ; UNE DEMANDE CONTRADICTOIRE SE FAIT CONFIRMER (30/10/2026)** : **quatre étapes distinctes**, chacune rendue avant la suivante : **recherche** (faits, sources, existant), **conception** (options, organisation), **planification** (actions, ordre, fichiers), **exécution** (modification, commit) ; l'exécution n'a lieu que sur son **accord explicite** pour ce plan précis (règle n° 1). **Quand une demande contredit une consigne antérieure**, demander confirmation avant d'agir en citant les deux consignes. Le passage dans `issues/present/` requiert son accord explicite (`PROJECT_RULES.md` §4.1).
- **🛑 RÈGLE N° 4 — MCA EST UNE PREUVE DE CONCEPT ; NOS OUTILS DE DÉVELOPPEMENT NE SONT PAS LE PRODUIT (02/11/2026, MCA-347)** : aucune plateforme n'est exploitée en production réelle (*« Pour le présent il faut que ça marche mais pour démontrer le concept »*) : valeurs par défaut acceptées ; tout perfectionnement se propose à l'utilisateur, jamais dans le travail en cours. Produit visé : une installation, puis passage à un administrateur qui exploite la plateforme (mise à jour comprise) via le dépôt `infra-gitops`. Relancer le Day-0, le cycle court et réinstaller sont nos outils de développement, pas le produit.
- **🛑 RÈGLE N° 5 — AUCUNE ISSUE SANS SON ACCORD (06 et 13/11/2026)** : *« Aucune nouvelle issue sans mon autorisation »*, pour concentrer les sujets. Ni dans `future/`, ni pour noter, ni par prompt d'agent : constat au fil de l'issue en cours et signalé à l'utilisateur.
- **🛑 RÈGLE N° 6 — ZÉRO BRANCHE DE TÂCHE ET ZÉRO PR PAR DÉFAUT (05/12/2026)**. Tickets, documentation, règles et code vérifié vont directement sur `main`. Une branche `mca-<n>-<sujet>` exige une demande explicite d'exception et sa fusion exige un accord explicite.
- Le dossier principal `MCA/` reste propre sur `main`. Le code du projet est en Go. Aucun fichier `.py`, `.sh` ou `.rb` n'est suivi. Pour toute modification du dépôt (orchestrée par l'utilisateur ou par un agent), chaque agent travaille dans son worktree détaché et sans branche hors du dépôt (`git worktree add --detach /tmp/mca-agent-<id> origin/main`), jamais sous `.claude/worktrees/` ni dans le dossier d'un autre agent (MCA-324). Le worktree est supprimé dès le push. Lecture et écriture dans `MCA/`, `/tmp` et les dossiers ouverts par l'utilisateur pour la tâche. Aucun fichier extérieur, lien sortant ou changement de configuration globale.
- Ne jamais lire, afficher ou copier un secret (`.local/secrets/`, `~/.omlx/api_key`). Présence : `test -s fichier && echo present`.
- **🛑 Rendre la main**. Si le chantier reste non validé, le garder sur disque dans `/tmp/mca-agent-<id>` et indiquer son chemin et son état exact au compte rendu. `main` reçoit uniquement du travail vérifié, sans WIP. Seule une branche d'exception demandée par l'utilisateur peut recevoir un commit WIP indiqué comme non validé.
- **Commit et push**. Après accord d'implémentation, synchroniser avec `git fetch origin && git rebase origin/main`, puis appliquer les contrôles proportionnés du §3. Un sujet vérifié donne un commit `MCA-n : …` (≤ 72 car.), poussé aussitôt sur `origin` avec `git push origin HEAD:main` ou vers la branche d'exception. GitHub est à jour à chaque commit, sans pile locale (`git log origin/main..HEAD` vide après le push sur `main`). Aucune fusion, suppression, réécriture d'historique déjà poussé, utilisation de `stash` ou écrasement de travail par `checkout` sans accord explicite, hors `git rebase origin/main` avant push et retrait de son worktree publié. Jamais de `push --force` ni de `reset --hard`. Consulter la table des coauteurs de `PROJECT_RULES.md` §4.9 pour chaque attribution obligatoire d’agent, de modèle et d’effort. Skill `commit-and-push`.
- Jamais d'archive d'images, de dump, de clé ni de jeton dans git (`.local/`, `*.tar`).
- Rien installer (`brew`, `pip`, `npm -g`…) sans accord ; pas de `sudo` : donner la commande à l'utilisateur.
- **Blocages automatiques** (MCA-336) : `.claude/settings.json` refuse sans exception secrets, `push --force`, `reset --hard`, `sudo`, et fait confirmer à l'écran les gestes demandables (réécriture, `stash`, suppression de branche, installations, interdits du §2).

## 2. Cluster de test (interventions encadrées)
- Cluster kiac `mca-cluster` : `kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache`.
- **Interdit sans demande explicite de l'utilisateur** : `RECREATE_CLUSTER=1`, `--destroy`, `mca-platform teardown`, `mca-platform reset platform`, `kiac delete cluster`, suppression de PVC, modification de `.local/offline-images/`, `.local/backups/forgejo-dump.zip`, `.local/backups/forgejo-db.sql`, et **`container system stop` / `restart` dès qu'un cluster `kiac` ou conteneur de plateforme existe** (30/11/2026, MCA-389 : défaut Apple `container` 2033).
- **Autonomie sur le cluster de test** (MCA-91) : `mca-platform day0` sans recréation, `--finalize`, `--verify`, `--reconcile-projects`, `--add-project`, `mca-platform projects test-pr`, projets de test ajoutés puis retirés, redéploiement d'images, `rollout restart` ; modifications temporaires **toujours annulées et notées dans le fil**.
- **Rallumer la plateforme revient à l'agent** (30/10/2026) : `mca-platform platform start`. Seul le mot de passe du Mac (`/etc/hosts`, `sudo`) revient à l'utilisateur : commande exacte, puis reprise. Rétablir l'état trouvé.
- Ni jeton ni session Woodpecker/Forgejo/SonarQube demandés à l'utilisateur, sauf finalisation Day-0 (`mca-platform day0 --finalize`).
- Avant toute action sur le cluster : skill `cluster-health`. Contrôle complet : `mca-platform day0 --verify` (EXIT=0).

## 3. Garde-fou obligatoire : `mca-check --all`
```bash
L=$(mktemp /tmp/mca-check.XXXXXX); go -C code run ./cmd/mca-check --all > "$L" 2>&1; echo "EXIT=$?"; grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"
```
Attendu `EXIT=0` et `TOUS LES CONTRÔLES SONT VERTS` (`go-vet`, `go-test`, `golangci-lint`, `check-project-rules`, `controller-doc`). Lancer le contrôle complet une seule fois à la fin d'un ticket qui modifie du code ou de la configuration, avant le push final sur `main` et après rebase. En fin de lot compliqué, cibler les contrôles touchés (`--only ...`). Voir `.claude/rules/checks-and-tests.md`.
- **🛑 RÈGLE ABSOLUE**. Tout test automatique, manuel ou essai réel déjà prouvé et non touché se rejoue uniquement pour une raison précise. Le contrôle automatique complet de fin de ticket reste obligatoire pour le code et la configuration. Les essais réels déjà validés et non touchés ne sont pas rejoués.
- Pour la documentation ordinaire, les règles et les fichiers de suivi, seul `mca-tools check-project-rules` est permis (MCA-317).
- **🛑 RÈGLE ABSOLUE — tests sous Linux : Apple `container` seul, sauf dérogation de l'utilisateur** (25/11/2026, MCA-389) : `.claude/rules/checks-and-tests.md`.
- **Deux `.md` sont lus par le code**. Pour un ticket purement documentaire qui touche `docs/manuals/commands/all-commands.md` ou `docs/architecture/controller.md`, exécuter uniquement les tests ciblés du document et `check-project-rules` selon `.claude/rules/docs-read-by-code.md` (MCA-407).

## 4. Où sont les choses
- Travail : `issues/` (`labels.yaml`, `template.md`). Présentation : `README.md`, `README.fr.md`.
- Fabrication (15 binaires Go × 3 cibles et 7 images `linux/arm64`) : `go -C code run ./cmd/mca-build` (`-images-only`, `-verify`).
- Installation et exploitation : `mca-platform setup` (`--check`), `mca-platform offline-images` (`--check`), `mca-platform day0` (`--finalize`, `--verify`), `mca-platform platform status|diagnose|start|pause|production|stop|stop-and-reset|force-stop`, `mca-platform projects status|remove-declared|test-pr`.
- Sauvegarde / restauration Forgejo : `mca-platform dump`, `mca-platform restore`, `mca-restore` ; la restauration **remplace les données** : cluster de test seul, sauvegarde prise juste avant dans `/tmp`, jamais `.local/backups/forgejo-dump.zip`.
- Cœur Go : `code/cmd/mca-*` et `code/internal/` (contrôleur : `code/internal/controller/`, doc : `docs/architecture/controller.md` ; pipeline central : `code/internal/cistep/` ; workers : `code/internal/worker/` ; OSV : `code/internal/osvrefresh/`).
- Images (source de vérité ; **jamais** `.local/build/`) : `code/images/` et Dockerfiles dans `code/cmd/*/Dockerfile` ; GitOps : `code/gitops/` ; démo : `code/demo-app/` ; contrats : `config/projects.yaml` ; configuration : `config/mca.env`, `config/mca.secrets.env.example`, `config/Brewfile`.
- États plateforme : **aucun test n'écrit** `.local/state/mca-state.json` (exporter `MCA_STATE_FILE` vers un dossier jetable).
- Tests/contrôles : `code/internal/*/*_test.go`, `mca-check`, `mca-tools`. Console TUI : `mca-console` (`--verify`), catalogue `code/internal/console/commands.toml`.
- Documentation : `docs/` (`docs/manuals/commands/all-commands.md` aligné 1:1 avec `commands.toml`) ; relecture utilisateur jamais due, aucune case d'« Attendu » (MCA-329).
- Rendre une modification du contrôleur effective sur le cluster : skill `controller-short-cycle`.

## 5. Pièges connus
- Cluster : skill `cluster-health` ; code et tests Go : `.claude/rules/checks-and-tests.md` (MCA-336).

## 6. Discipline de travail et de compte rendu
0. Lire `PROJECT_RULES.md` §4 et les décisions prises (skill `issue-workflow`).
1. Avant une tâche : prérequis, état local, étiquette `in progress` (skill `issue-workflow`). Issue prise en main pour implémentation : `plan.md` **et** `supervision.md` (lots pour l'agent d'exécution), sans qu'on le demande (MCA-342, skill `supervision-plan`).
2. Réaliser **uniquement** la tâche prévue, sans refonte opportuniste.
3. Appliquer les accords du ticket, y compris après reprise (§1, `issue-workflow`).
4. Noter dans le fil les validations réellement effectuées (skill `issue-workflow`).
5. Une issue passe dans `past/` seulement si toutes ses cases sont cochées (skill `issue-workflow`).
6. Répondre en français ; **commandes et options CLI en anglais US standard** (28/10/2026) ; lister chaque fichier modifié et sa raison ; dire ce qui a été vérifié ou non.
7. Documentation à jour au même commit (skill `doc-check`).
8. **Règle énoncée par l'utilisateur : écrite, commitée et poussée aussitôt, sans lui demander s'il faut la reporter** (MCA-321) ; décision fonctionnelle : `docs/manuals/administrator/business-rules.md` (skill `doc-check`).
   **Dès qu'une revue est demandée**, appliquer `PROJECT_RULES.md` §4.3 avant de commencer. Si la demande impose le chat ou interdit toute écriture, citer les deux consignes et attendre la confirmation prévue par la règle n° 3. Sinon, déposer l'avis exclusivement dans `reviews.md` et limiter le chat au reçu final.
9. Préflight (MCA-97) : chaque fonctionnalité d'exploitation livre son contrôle (`--verify`, `--check`) et si possible une mise en service en 1 commande go/no-go.
10. Avec l'utilisateur : ne revenir que lorsque tout ce qui peut l'être est fonctionnel ; aucune action hors du contrat sans demander ; étape manuelle = URL, identifiants et commande exacte.

## 7. Arbitrage obligatoire (MCA-330)
Seulement pour périmètre, architecture, sécurité, coût ou irréversible : `.claude/skills/user-arbitration/SKILL.md`.
**Présentation fonctionnelle obligatoire avant les options (16/11/2026)** : de quoi on parle, quels problèmes et dans quels cas ils arrivent, ce qu'on résout, réponses fonctionnelles (`user-arbitration`).
Questions autonomes, **numérotées 1, 2, 3…** ; ni identifiant seul, ni question déjà tranchée. Délégation autorisée : échanges/gestes utilisateur restent sur l'agent principal (MCA-10).
