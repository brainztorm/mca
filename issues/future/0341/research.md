# Recherche : miroir des issues MCA dans ForgejoStudio

Faits relevés le 01/11/2026, en lecture seule. Rien n'a été écrit sur ForgejoStudio ni sur le cluster.

## 1. L'existant

- 328 issues dans `issues/` (95 `future/`, 8 `present/`, 225 `past/`), 3,5 Mo ; 23 branches sur `origin`.
- **Numéro servi deux fois** : relevé sur toutes les branches de `origin` (numéro → titres distincts de `issue.md`). Un seul vrai cas,
  MCA-330 :
  - sur `main`, `issues/past/0330` : « Toute question posée à l'utilisateur suit les règles d'arbitrage » ;
  - sur `origin/mca-330-reset-all-mca-149`, `issues/future/0330` : « Deux décisions contraires sur l'effacement complet de la
    plateforme, cache d'images compris », reprise ensuite sous MCA-335 (`origin/mca-335-reset-all-mca-149`).

  Les autres numéros vus avec deux titres (MCA-10, MCA-310, MCA-313) sont la même issue dont le titre a changé d'une branche à l'autre.
- Coût d'une lecture naïve de toutes les branches (`git show` fichier par fichier, 23 branches) : plus de 2 minutes. Une lecture groupée
  (`git cat-file --batch`) est nécessaire pour un outil.

## 2. L'API de ForgejoStudio

Source : `http://10.0.0.2:3000/swagger.v1.json`, lisible sans compte (fichier public) ; `/api/v1/version` répond « Only signed in user is
allowed to call APIs » : **toute lecture par l'API demande un compte et un jeton**, que seul l'utilisateur crée (`AGENTS.md` §2).

- Version : **Forgejo API 17.0.1**, 331 routes.
- **Aucune route pour les projets (tableaux kanban)** : zéro chemin contenant `project`. Ce n'est pas un réglage : la fonction n'existe
  pas dans le code de Forgejo. Les tentatives d'ajout sont celles des contributeurs de Forgejo (proposition `forgejo/discussions` n° 466,
  PR `forgejo/forgejo` n° 11761 fermée) ; les outils tiers qui manipulent les tableaux pilotent l'interface web avec une session
  d'utilisateur (ForgejoProjectsMCP, forgejo-web), ce qu'un agent ne fait pas ici (aucune session créée à la place de l'utilisateur) et
  qui casse à chaque mise à jour de Forgejo.
- Routes utiles au miroir, présentes : création et modification d'issue (titre, corps, état ouvert ou fermé, étiquettes), commentaires,
  étiquettes du dépôt, recherche (`/repos/issues/search`), verrouillage d'une issue (`/issues/{index}/lock`).
- `CreateIssueOption` : `assignee`, `assignees`, `body`, `closed`, `due_date`, `labels`, `milestone`, `ref`, `title`. **Aucun champ de
  numéro** : la forge choisit le sien (partagé avec les PR), d'où la correspondance MCA-n ↔ numéro de forge prévue au §4.2.
- Dépendances entre issues (`/issues/{index}/dependencies`, `/blocks`) : présentes sur Forgejo et GitHub, mais les issues bloquantes
  sont réservées aux offres payantes de GitLab : **exclues** par `PROJECT_RULES.md` §1, point 1. Les relations restent en texte (§4.5).

## 3. Le serveur MCP de Forgejo

- Le serveur officiel (`forgejo/forgejo-mcp`) appelle la même API REST : il ne peut rien faire de plus qu'elle, donc pas les tableaux.
- Coût en jetons d'un MCP : la description de chacun de ses outils entre dans le contexte de l'agent, et chaque réponse est un objet JSON
  complet (auteur, dépôt, étiquettes, dates…), bien plus long que la ligne utile.
- Pour un miroir, il n'apporte rien : un programme appelle l'API REST et répond en une ligne ; l'agent lance ce programme. Rien à
  installer, aucun jeton chargé dans le contexte de l'agent.

## 4. La numérotation et git

- Git n'a pas de numéros qui se suivent : il identifie les objets par leur empreinte (unique sans coordination, mais illisible et sans
  ordre). Les numéros `#n` d'une forge viennent de sa base de données, pas de git.
- Ce que git garantit : sur le dépôt distant, **la mise à jour d'une référence est atomique**. Un `git push` sans `--force` est refusé si
  la référence a bougé entre-temps (non-fast-forward), et la création d'une étiquette (tag) est refusée si elle existe déjà. C'est une
  « comparaison puis échange » : deux agents qui réservent le même numéro en même temps, un seul gagne, l'autre est refusé et réessaie.
- Deux formes possibles, à comparer à la conception :
  - une **branche registre**, où chaque réservation est un commit qui ajoute une ligne `0342 titre` ; poussée en avance rapide seulement ;
  - une **étiquette git par numéro** (`mca-0342`), dont la création échoue si le numéro est pris ; elles apparaîtraient dans la liste des
    étiquettes de ForgejoStudio.
- La branche `mca-<n>-<sujet>` ne suffit pas comme réservation : deux sujets différents donnent deux noms différents pour le même `<n>`,
  ce qui s'est produit pour MCA-330.
- À vérifier : que ForgejoStudio accepte une référence hors de `refs/heads/` et `refs/tags/` (sinon, branche ordinaire) ; qu'une
  protection de branche y interdit la poussée forcée ; que faire sans accès au Mac Studio (pas de réservation possible).

## 5. Une vue unique de l'état

- L'état de toutes les issues se **calcule** à partir de toutes les branches de `origin`, sans rien saisir (`PROJECT_RULES.md` §1,
  point 2) : l'issue n se lit sur sa branche `mca-<n>-…` tant que celle-ci n'est pas fusionnée (`git merge-base --is-ancestor`), sinon
  sur `main`.
- Une branche qui touche l'issue d'une autre (`git diff --name-only main...<branche> -- issues/`) se signale à part.
- Le même calcul alimente deux sorties : une commande locale (le tableau dans le terminal) et le miroir de ForgejoStudio. Le miroir
  devient ainsi la vue unique, à jour de toutes les branches.

## 6. Contexte des agents et DeltaDB — recherche du 2026-11-04

L'utilisateur rapproche la visualisation des tickets et du kanban du partage du contexte avec le code. Ce sont trois besoins distincts : suivi du travail, décisions durables, et traces détaillées des sessions. Le miroir prévu par MCA-341 couvre le premier ; les documents et fils actuels couvrent une partie du deuxième.

DeltaDB enregistre les modifications de texte, messages et changements de l'arbre de fichiers dans un même graphe causal. Chaque delta identifie son auteur et la version sur laquelle il repose. Les clients disposent de répliques SQLite ; des CRDT assurent la convergence des modifications concurrentes. Les fils partagés sont synchronisés par WebSocket avec un serveur (Cloudflare Durable Object par fil). Les fichiers sont matérialisés dans un checkout pour les outils habituels ; Git conserve commits, branches et remotes. Cette couche permet de partager un travail non commité et de revenir à un message avec les fichiers correspondants. La convergence des textes ne garantit pas la correction fonctionnelle du code. L'historique enregistré ne constitue pas une sauvegarde de l'état interne du modèle, des processus ou de toute la machine.

Sources officielles : https://delta.dev/deltadb ; https://delta.dev/blog/fine-grained-version-control-for-agents ; https://delta.dev/blog/future-of-version-control . Aucun déploiement autonome ouvert complet n'a été établi par cette recherche.

Pistes ouvertes vérifiées, sans installation ni essai :

- **Entire CLI**, MIT : capture par hooks, sessions et checkpoints liés aux commits ; stockage persistant dans une branche dédiée ou des références Git par checkpoint. La documentation distingue l'état local entre commits des checkpoints persistants. La CLI fonctionne sans compte pour la capture ; cela ne prouve pas que toute la plateforme hébergée soit ouverte ou auto-hébergeable. C'est la piste la plus proche pour transporter les traces avec Git, sans équivalence démontrée avec la collaboration continue de DeltaDB. Sources : https://github.com/entireio/cli ; https://raw.githubusercontent.com/entireio/cli/main/docs/architecture/sessions-and-checkpoints.md .
- **Git AI**, Apache-2.0 : attribution des lignes aux agents, modèles et sessions via Git Notes. Le stockage sécurisé des prompts est présenté séparément, hors Git, dans l'offre d'équipe ; ne pas confondre attribution ouverte et historique complet partagé. Source : https://github.com/git-ai-project/git-ai .
- **Beads**, MIT : tâches, dépendances et mémoire durable pour agents ; la version consultée utilise Dolt et ses remotes. Il ne s'agit pas d'une capture continue de toutes les conversations et éditions. Source : https://github.com/gastownhall/beads .
- **git-bug**, GPL-3.0 : tickets distribués dans Git, interfaces terminal et web. La documentation annonce des ponts GitHub, GitLab, Jira et Launchpad, sans établir de pont Forgejo ; ce n'est donc pas un remplacement validé du miroir MCA-341 ni un enregistreur de sessions. Source : https://github.com/git-bug/git-bug .

Conclusion de recherche : conserver la distinction entre une trace brute consultable, une synthèse de reprise et les décisions qui font autorité. Aucun outil étudié n'est établi comme solution ouverte complète réunissant kanban, tickets compatibles avec les trois forges, historique continu et reprise entre tous les agents. Aucune conception ni décision d'adoption n'est prise.

## 7. Capture entre commits et synchronisation — approfondissement du 2026-11-04

L'utilisateur recentre la recherche sur la capture automatique des événements et fichiers non commités, leur synchronisation, la transparence et l'interaction avec les agents. La visualisation des tickets et la synchronisation entre forges sont exclues de cet approfondissement. Notre dépôt transporte déjà un contexte structuré riche ; l'apport recherché est l'enregistrement automatique des étapes intermédiaires, sans remplacer décisions, plans et validations.

**Correction concernant Entire.** La documentation actuelle précise que l'état entre commits est local et que les commandes de restauration des fichiers intermédiaires ont été retirées. La reprise des journaux subsiste, avec le répertoire de travail laissé intact. L'envoi des références de checkpoints passe notamment par le hook pre-push : « automatique » n'est donc pas synonyme de réplication continue de tous les fichiers non commités. Sources : https://raw.githubusercontent.com/entireio/cli/main/docs/architecture/sessions-and-checkpoints.md ; https://raw.githubusercontent.com/entireio/cli/main/docs/architecture/ref-checkpoint-backend.md .

**agentspaces (`asp`), MIT ou Apache-2.0**, est une piste plus proche de la capture de fichiers : hooks Claude Code, checkpoints après opérations d'édition et commandes shell avec provenance session/outil, dépôt Git séparé dans `.asp/shadow.git`, journal d'opérations et blobs volumineux séparés. Le projet est explicitement jeune. Les checkpoints excluent par défaut les fichiers ignorés ; leur existence ne démontre ni une capture exhaustive de la conversation ni celle de toutes les écritures extérieures aux hooks. Le README liste d'autres intégrations, mais la page détaillée Codex n'a pas pu être consultée ; ne pas promettre la même automatisation partout. Source : https://github.com/ArnavBorkar/agentspaces .

Sa synchronisation documentée (`asp sync push/fetch/status`) transfère les objets et références des checkpoints vers un répertoire distant, par exemple un volume monté. La CLI limite actuellement les destinations aux systèmes de fichiers ; sa documentation dit explicitement que ce n'est pas encore un workflow complet de réconciliation entre machines. Un envoi périodique en arrière-plan serait une intégration à concevoir, pas un daemon existant établi par cette recherche. Source : https://github.com/ArnavBorkar/agentspaces/blob/main/docs/sync.md .

Pour la sauvegarde de tout le journal, la documentation demande de conserver `.asp/` comme un ensemble cohérent, avec snapshot atomique ou arrêt des mutations pendant une copie fichier par fichier. Ne pas promettre qu'une synchronisation naïve de ce dossier pendant les écritures fournisse un checkpoint exploitable. Source : https://github.com/ArnavBorkar/agentspaces/blob/main/docs/backup-recovery.md .

**HAPI, AGPL-3.0**, enveloppe les CLI d'agents et relaie messages et permissions vers un hub auto-hébergé SQLite. On lance par exemple `hapi claude` et retrouve la session depuis un autre client. Cela permet de piloter le processus resté sur sa machine d'origine ; cela n'établit pas une migration de ce processus et des fichiers vers une autre machine, ni un historique versionné de chaque fichier. Sources : https://github.com/tiann/hapi ; https://github.com/tiann/hapi/blob/main/docs/guide/how-it-works.md .

Autres pistes consultées : Agent Context Sync (MIT) synchronise des sessions mais n'établit pas les checkpoints de fichiers recherchés ni les adaptateurs Claude Code/Codex dans la liste actuelle ; Nautilus (GPL-3.0) associe checkpoints par tour et transfert à la demande dans un environnement OpenCode/cloud/mobile plus contraignant ; GitButler enregistre des snapshots du travail non commité sans établir un historique complet synchronisé des conversations. Sources : https://github.com/westsource/agentctxsync ; https://github.com/itamarhanan/nautilus ; https://docs.gitbutler.com/features/timeline .

AgentFS a aussi été consulté : filesystem SQLite, couche de modifications et commandes de synchronisation Turso, avec interfaces dédiées aux appels d'outils et au contexte. Cette approche change davantage l'environnement d'exécution ; elle ne démontre pas qu'envelopper une CLI capture automatiquement sa conversation. Le fichier LICENSE testé a répondu 404, donc aucune conclusion de licence exploitable n'est retenue ici. Sources : https://github.com/tursodatabase/agentfs ; https://github.com/tursodatabase/agentfs/blob/main/MANUAL.md .

**Workflow illustratif, non adopté :** session identifiée et rattachée à la branche ; hooks capturant les opérations et états de fichiers ; collecteur du transcript distinct si nécessaire ; association de chaque checkpoint à une position du transcript ; envoi des enregistrements terminés vers un stockage contrôlé ; reprise explicite sur un autre environnement après matérialisation du checkpoint et lecture des décisions du projet. Le raccord transcript/checkpoint, la synchronisation automatique et la compatibilité avec chaque client restent à démontrer. Une copie distante ne doit pas modifier le répertoire actif d'un autre agent. Les secrets et données locales hors périmètre sont exclus. Le stockage technique aurait aussi besoin d'un emplacement autorisé par les règles du projet : aucun `.asp/` ni hook ajouté ici.

Conclusion : `asp` mérite une évaluation pour la capture des fichiers ; HAPI répond plutôt à l'accès continu à une session restant sur un hôte. Aucune solution complète, éprouvée ici, n'est établie pour une reprise transparente de la conversation et de tous les états intermédiaires entre agents et machines. Recherche documentaire seulement ; aucune installation, configuration, expérimentation ni implémentation.

## Sources

- Proposition d'API des projets : https://swe1122.duckdns.org/forgejo/discussions/issues/466
- PR « project-api-openapi », fermée : https://codeberg.org/forgejo/forgejo/pulls/11761
- ForgejoProjectsMCP (pilote l'interface web) : https://glama.ai/mcp/servers/UnwantedForeignCloudProvider/ForgejoProjectsMCP
- forgejo-web : https://codeberg.org/patrickzzz/forgejo-web
- forgejo-mcp officiel : https://lobehub.com/mcp/forgejo-forgejo-mcp
