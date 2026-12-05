# Règles d'organisation du projet MCA

Ce document définit l'organisation du dépôt `brainztorm/mca` (`MCA/` pour le dossier principal local), la gestion des issues, le nommage, la documentation et les contrôles automatiques. Il s'applique à tout travail sur le projet.

---

## 1. Règles absolues

1. **Se caler sur les forges.** Tout ce qui touche aux issues (contenu, étiquettes, états, commentaires, colonnes) doit pouvoir être transféré et synchronisé **par les API des versions gratuites de GitHub, GitLab et Forgejo**, vérifié dans leur documentation, et suivre leurs réglages par défaut et les usages courants des développeurs. Ce qui n'est pas commun aux trois n'est pas utilisé, et **n'est même pas proposé**.
2. **Une information n'est saisie qu'une fois.** Un identifiant n'existe qu'à un seul endroit, comme une clé dans une base de données relationnelle ; ailleurs, on le **cite**. Ce qui se calcule (colonne d'une issue sur une forge, liste des issues, numéros sur une forge) ne s'écrit pas à la main.
3. **L'issue est l'unité de base du travail.** Toute demande de l'utilisateur qui crée du travail (idée, défaut, recherche, question à trancher, revue, incident…) **devient une issue**, rangée selon le §4 ; jamais une note posée ailleurs.
4. **La colonne d'une issue est le dossier où elle se trouve** (§4.1) ; rien d'autre ne dit la colonne.
5. **L'histoire est dans git et dans le fil des issues.** Les commits disent ce qui a changé ; le fil de chaque issue (`comments.md`, §4.4) dit ce qui a été décidé et observé, comme les commentaires d'une forge. Il n'y a pas de journal à part.
6. **Le minimum d'abord.** On n'utilise que ce qui sert. L'outil de synchronisation avec les forges est un projet à part, ultérieur.

---

## 2. Ce qui est une issue, et ce qui ne l'est pas

| Va dans une issue : le **travail** (il commence et se termine) | Va ailleurs |
|---|---|
| fonctionnalité, défaut, faille, incident | **la référence**, ce qui est vrai aujourd'hui → `docs/` (§5) et `AGENTS.md` |
| recherche (ses résultats sont dans l'issue) | **le code Go**, les images, les manifestes et les tests → `code/` (§6) |
| question à trancher, avec ses options | **la configuration** → `config/` |
| revue, audit, point d'étape (chaque constat encore ouvert devient une issue) | **les règles** : `AGENTS.md`, ce fichier, `.claude/` (§8) |

**Une décision** n'est pas une issue à part :
- **faire** = l'issue passe de `future/` à `present/` ; **ne pas faire** = l'issue part dans `past/` avec l'étiquette `wontfix` (§4.1) ; l'accord de l'utilisateur est cité dans le fil de l'issue (§4.4) ;
- une décision qui **dépasse l'issue** (architecture, vision, façon de travailler) est écrite par cette issue dans la référence (`docs/`) ou dans `AGENTS.md` ; l'issue garde la trace du débat, la référence garde la règle en vigueur.

---

## 3. Organisation du dépôt

```
MCA/
├── README.md                présentation pour l’utilisateur, en anglais
├── README.fr.md             présentation pour l’utilisateur, en français
├── AGENTS.md                règles de comportement des agents, carte du projet (< 200 lignes et < 15 000 octets)
├── PROJECT_RULES.md         ce fichier
├── code/                    tout le code Go (cmd/, internal/), images/, gitops/, demo-app/, go.mod, .golangci.yml
├── config/                  configuration, sans secret (mca.env, mca.secrets.env.example, projects.yaml, Brewfile, downloads.txt, forgejo-values.yaml)
├── issues/                  le travail (§4)
├── docs/                    la référence (§5)
├── .claude/                 commités : settings.json, rules/, skills/ — ignorés : settings.local.json, worktrees/, verrous
├── .local/                  ignoré par git : secrets/, offline-images/, bin/mca/, go-cache/, downloads/, backups/, state/, build/, test-tmp/
└── .git/, .gitignore        fichiers Git à la racine
```

- **La racine est une liste fermée** : rien d'autre que ce qui figure ci-dessus (plus, le cas échéant, `legacy/` uniquement si un archiveur explicite est recréé, non obligatoire). Aucun dossier `bin/`, aucun `.shellcheckrc`, aucun `.zed/`, aucun nouveau document à la racine. Tolérances pour les artefacts locaux non suivis et ignorés : `.DS_Store` (Finder) et `/skills/system/` (outillage d'agent ACP). `/skills/` n'est pas un emplacement de skills de projet.
- **`.local/`** n'est jamais lu par un agent quand il contient un secret ; le Finder du Mac le cache (nom à point), c'est pourquoi `docs/manuals/administrator/installation.md` dit ce qu'il contient.
- **Pas de dossier vide, pas de dossier « au cas où »** : un dossier naît avec son premier fichier.
- **Dépôts embarqués** : `code/gitops/` et `code/demo-app/` sont le contenu d'autres dépôts poussés dans Forgejo ; ils gardent leurs propres conventions (`README.md`, `Dockerfile`, arborescence lue par Argo CD).

---

## 4. Les issues

### 4.1 Les trois temps = les colonnes du kanban

| Dossier | Sens | Sur une forge (calculé à l'export) |
|---|---|---|
| `issues/future/` | pas encore décidé : recherche, conception, planification | ouverte, sans étiquette de colonne (la liste « Open » de GitLab) |
| `issues/present/` | décidé : à faire ou en cours | ouverte, étiquette `to do`, ou `in progress` si elle la porte (jamais les deux) |
| `issues/past/` | fait ou abandonné | fermée |

- **Créer** : **seulement à la demande ou sur l'accord explicite de l'utilisateur, pour cette issue précise** (règle n° 5 d'`AGENTS.md`) : ni dans `future/`, ni pour prendre note, ni par un prompt rédigé par un agent. Un constat ou un défaut se note au fil de l'issue en cours et se signale à l'utilisateur, qui décide. **Concentrer les sujets** : un sujet nouveau se rattache d'abord à l'issue ouverte la plus proche ; une nouvelle issue ne se propose que si aucune ne convient, en une ligne numérotée, et ne se crée que sur autorisation explicite.
- **Publier**. Par défaut, tickets, documentation et implémentation vérifiée vont directement sur `main`, sans branche de tâche ni PR. Pour toute modification du dépôt, chaque agent travaille dans son worktree détaché sous `/tmp/mca-agent-<id>` (voir `AGENTS.md` §1). Chaque commit vérifié est poussé immédiatement sur `origin`. Une branche `mca-<n>-<sujet>` est réservée à une exception demandée explicitement par l'utilisateur. Sa fusion requiert un accord explicite.
- **Attendre une décision** : quand une issue de `future/` attend la décision ou une information de l'utilisateur (plan prêt, question posée), elle porte l'étiquette `question`, retirée une fois la décision prise.
- **Décider de faire** = déplacer le dossier de `future/` à `present/`, **uniquement sur l'accord explicite de l'utilisateur** (règle n° 3 d'`AGENTS.md`). L'accord est cité mot pour mot, avec l'option retenue, dans le fil de l'issue (§4.4).
- **Commencer** : l'agent pose l'étiquette `in progress` sur l'issue de `present/` qu'il travaille ; il la retire en la terminant.
- **Terminer** = déplacer le dossier dans `past/` :
  - **fait** : toutes les cases d'« Attendu » sont cochées, le travail est vérifié ;
  - **abandonné** : étiquette `wontfix`, raison écrite dans le fil ;
  - **doublon** : étiquette `duplicate`, et la ligne `Doublon de : MCA-n.` (§4.5).
- **Chemin direct** : quand l'utilisateur ordonne un petit changement clair et immédiat, il se rattache à l'issue en cours, l'ordre cité dans son fil. Sans issue en cours, l'agent demande s'il en crée une (règle n° 5) ; si oui, elle naît directement dans `past/`, dans le même commit que le travail.
- **Un déplacement est un commit qui ne fait que déplacer** : aucun fichier de l'issue n'y est modifié (sinon git perd la trace de `issue.md`). Les écritures se font dans un commit à part.
- **Une issue de `past/` ne se réécrit pas.** Si le sujet revient, l'agent propose à l'utilisateur une nouvelle issue, qui citera l'ancienne.
- **Une relecture par l'utilisateur n'est jamais obligatoire** (MCA-329). Documents, études et choix de l'agent restent dans l'issue, à sa disposition. Aucune case d'« Attendu » ne demande une relecture par l'utilisateur, et aucune issue ne l'attend pour être terminée.

### 4.2 L'identifiant

- **Un numéro à 4 chiffres**, unique sur les trois dossiers, jamais réutilisé, attribué dans l'ordre de création. Il n'existe **qu'à un seul endroit : le nom du dossier**, `issues/<temps>/0042/`. Le dossier ne porte que le numéro ; le titre est dans la fiche.
- **Partout ailleurs, on le cite `MCA-42`** (autres issues, commits, documents, code), suivi du titre quand on s'adresse à l'utilisateur. `0042` et `MCA-42` désignent la même issue : les zéros de tête ne font pas partie du numéro. Pour chercher, on utilise une frontière de mot (`\bMCA-42\b`), sinon `MCA-42` trouve aussi `MCA-420`.
- **Jamais `#42`** : sur une forge, `#42` désigne l'issue 42 de cette forge, pas la nôtre. **Jamais `@nom`** : les comptes diffèrent d'une forge à l'autre.
- Chaque forge impose ses propres numéros : l'outil de synchronisation tiendra une correspondance versionnée, reconstructible grâce au `MCA-n` écrit dans chaque issue de forge.

### 4.3 Le contenu d'un dossier d'issue

```
issues/future/0042/
├── issue.md            la fiche (obligatoire)
├── comments.md         le fil : un commentaire par entrée (§4.4)
├── research.md         recherche          ┐
├── design.md           conception         ├ facultatifs : les étapes de la règle n° 3 d'AGENTS.md
├── plan.md             planification      ┘
├── supervision.md      le plan découpé en lots pour l'agent d'exécution (obligatoire avec un plan d'implémentation)
├── reviews.md          les avis et revues demandés sur le ticket, une section par avis (facultatif)
└── …                   images et autres fichiers propres à l'issue (facultatifs)
```

`issue.md` contient un en-tête (titre, étiquettes) et un corps à deux sections, **Contexte** et **Attendu** :

```yaml
---
title: Organiser les fichiers et dossiers du projet
labels: [enhancement, documentation]
---
## Contexte
Partie de : MCA-9.
Pourquoi cette issue existe, un paragraphe par ligne.

## Attendu
- [ ] premier critère d'acceptation
- [ ] deuxième critère d'acceptation
```

- **N'y figurent jamais** (§1, règle 2) : le numéro, la colonne, les dates, l'auteur, l'historique, la liste des documents du dossier.
- Les documents (`research.md`, `design.md`, `plan.md`, avis, images) sont des **fichiers du dépôt**.
- Une question à trancher suit les rubriques d'`AGENTS.md` §7 et le skill `user-arbitration` (MCA-330).
- **Un plan d'implémentation s'accompagne de son `supervision.md`** (MCA-342) : dès qu'un agent planifie l'implémentation de l'issue en cours, il rédige `plan.md` et `supervision.md` sans qu'on le lui demande (gabarit : skill `supervision-plan`).
- **Les revues demandées par l'utilisateur font partie intégrante du ticket.** Quand l'utilisateur demande plusieurs avis sur un sujet, il demande des revues. L'agent consigne chaque revue demandée exclusivement dans le `reviews.md` du ticket, avec une section par avis dont le titre indique la date, l'auteur et le modèle. Il ne reproduit ni ne résume la revue dans la discussion ou dans le fil du ticket. La règle s'applique aux nouveaux avis des tickets présents et futurs, sans réécriture rétroactive.
- **Avant de commencer une revue, même unique**, vérifier sa destination. Une demande de revue suffit pour ajouter l’avis à la fin de `reviews.md`, sous le titre `## AAAA-MM-JJ — nom (modèle), objet`. Si le message exige une réponse dans le chat ou interdit toute écriture, citer cette instruction et le présent paragraphe, demander quelle consigne appliquer et attendre la réponse avant de commencer. Dans le parcours ordinaire, réserver constats, preuves, verdict et recommandations à la section signée. Omettre les commentaires d’avancement dans le chat. Le reçu final tient en une ligne avec le lien et le commit. Si un renvoi est demandé dans `comments.md`, le limiter à une ligne vers `reviews.md`.
- Le modèle de fiche est `issues/template.md`.

### 4.4 Le fil : `comments.md`

- **Une entrée par commentaire**, ajoutée à la fin, **jamais modifiée ni supprimée**. Chaque entrée commence par un titre de niveau 2 : `## AAAA-MM-JJ HH:MM — utilisateur` ou `## AAAA-MM-JJ HH:MM — <agent>`. Seule exception (MCA-317) : une correction de mise en forme exigée par le contrôle des règles (§4.6), au contenu identique au caractère près, signalée dans une nouvelle entrée du fil.
- On y écrit : l'accord de l'utilisateur cité mot pour mot (et l'option retenue) ; les preuves de vérification (commande → résultat, sans secret) ; les modifications temporaires du cluster et leur annulation ; les blocages ; la raison d'une fermeture.
- **Une preuve réelle nomme son banc** (MCA-361) : toute preuve sur une plateforme dit sa machine (`scutil --get LocalHostName`), son cluster et le commit du code lancé. Ce qui sert à une reprise n'est jamais seulement dans `/tmp` : le résultat va dans le fil, le journal et les notes dans `.local/state/`.
- Chaque entrée fait au plus **65 536 caractères** et suit les règles de rédaction du §4.6.

### 4.5 Les relations entre issues

Les relations s'écrivent en texte, en tête de « Contexte », une ligne par relation, toujours sous la même forme : `Bloquée par : MCA-12.`, `Partie de : MCA-9.`, `Remplace : MCA-3.` ; et à la clôture d'un doublon, `Doublon de : MCA-7.`

### 4.6 La rédaction (compatible avec les trois forges)

- **Titre** : texte simple, sans Markdown, 255 caractères au plus. **Corps** : 65 536 caractères au plus.
- **Markdown permis** dans `issue.md` et `comments.md` : texte, titres, listes, tableaux, blocs de code, cases à cocher, notes de bas de page, schémas Mermaid. **Rien d'autre** (ni formules `$$`, ni encadrés `> [!NOTE]`, ni `<details>`).
- **Un paragraphe = une seule ligne** dans `issue.md` et `comments.md`, une ligne vide entre deux paragraphes. Les documents (`research.md`, `design.md`, `plan.md`…) sont des fichiers du dépôt et se rédigent normalement.
- **Aucun lien relatif** : dans une issue, ses propres fichiers se citent par leur seul nom entre accents graves (`design.md`) ; ailleurs, on cite `MCA-n` ou « MCA-n, `design.md` » ; tout chemin du dépôt s'écrit entre accents graves. **Jamais** de chemin `issues/<temps>/…`, qui change quand l'issue avance.
- **Aucune pièce jointe** : une image est un fichier du dossier de l'issue, cité par son nom.
- **Aucun secret**, jamais, dans une issue, un fil ou un document.
- Les références suivent le §4.2 (`MCA-n`, jamais `#n` ni `@nom`).

### 4.7 Les étiquettes

- Définies **une seule fois** dans `issues/labels.yaml` : nom, couleur, description.
- Pour celles qui existent par défaut sur les forges, **nom, couleur et description sont ceux de GitHub, à l'identique, en anglais**.
- **Nom** : mots anglais en minuscules séparés par une espace ; 50 caractères au plus ; jamais `/`, `::` ni `,`. **Couleur** : 6 chiffres hexadécimaux, sans `#`. **Description** : 100 caractères au plus.
- **Pas d'étiquettes exclusives** : « une seule étiquette de colonne » est garanti par l'export.
- **Le jeu** :

| Étiquette | Chez nous | Par défaut sur |
|---|---|---|
| `bug` | défaut, incident | GitHub, GitLab, Forgejo |
| `enhancement` | fonctionnalité nouvelle ou améliorée | GitHub, GitLab, Forgejo |
| `documentation` | documentation | GitHub, GitLab (Forgejo : jeu avancé) |
| `question` | attend la décision ou une information de l'utilisateur (dans `future/`) | GitHub, Forgejo |
| `wontfix` | abandonné (dans `past/`) | GitHub, Forgejo |
| `duplicate` | doublon (dans `past/`) | GitHub, Forgejo |
| `security` | faille ou correctif de sécurité | Forgejo (jeu avancé) ; posée aussi par la plateforme sur les PR |
| `high priority` | à traiter en premier, posée sur la demande de l'utilisateur (MCA-338) | aucune par défaut |
| `to do` | décidé, pas commencé : **calculée** à l'export (issue de `present/` sans `in progress`), jamais écrite dans `issue.md` | colonne standard GitHub et Forgejo |
| `in progress` | en cours (dans `present/`), posée par l'agent | colonne standard GitHub et Forgejo |

### 4.8 Les jalons

Le projet n'utilise aucun jalon à ce jour.

### 4.9 Les commits

- Première ligne : `MCA-42 : <résultat en une phrase courte>`, 72 caractères au plus ; une ligne vide ; puis le détail. Les preuves vont dans le fil de l'issue, pas dans le commit.
- La limite se contrôle **avant** le commit (skill `commit-and-push`). Un sujet trop long **déjà poussé** se note dans le fil et reste tel quel : **jamais** de réécriture d'historique pour le raccourcir (MCA-313).
- **Attribution des contributions**. Chaque commit indique le nom de chaque agent qui a contribué à son contenu, dans un trailer `Agent: <nom de l’agent>` par agent. La signature `Co-Authored-By` donne le modèle et l’effort de cet agent. Pour un commit déjà publié, compléter l’attribution par une note Git à partir des métadonnées du commit ou d’une trace qui relie explicitement l’agent au travail livré. Quand la trace est partielle, indiquer uniquement les éléments établis.
- **Signature obligatoire de chaque agent**. Chaque agent signe les commits qu’il produit avec un trailer `Co-Authored-By: <modèle exact> (<effort exact>)` à la fin du message. Les valeurs sont celles de la session qui a produit le commit.
- **Identité générique `GPT‑6`**. Quand la session indique uniquement `GPT‑6` (ou `GPT-6` avec un trait d’union ASCII) comme identité du modèle, l’agent utilise `Co-Authored-By: gpt-6.2-sol (medium)`. Toute identité de modèle plus précise, dont Astra, conserve son propre modèle et son propre effort.
- Un commit peut citer plusieurs issues s'il les concerne toutes.

#### Nomenclature des coauteurs

Consulter cette table à chaque attribution dans un message de commit ou une note Git. Reporter le nom de l’agent et l’identifiant du modèle tels qu’ils figurent dans la table. Écrire l’effort exact de la session en minuscules entre parenthèses. Si le nom d’un agent ou l’identifiant d’un modèle est absent de la table, prévenir l’utilisateur et lui proposer la ligne exacte à ajouter à partir de l’identité indiquée par la session. Attendre son accord avant d’ajouter la ligne et d’utiliser ce nouveau nom ou identifiant dans une attribution.

| Agent (`Agent`) | Modèle affiché | Identifiant dans `Co-Authored-By` |
|---|---|---|
| `Codex` | GPT-6.2 Sol | `gpt-6.2-sol` |
| `Codex` | GPT-6.2 Astra | `gpt-6.2-astra` |
| `Claude` | Claude Sonnet 5.5 | `claude-sonnet-5-5` |
| `Claude` | Claude Opus 5.5 | `claude-opus-5-5` |
| `Claude` | Claude Fable 5.2 | `claude-fable-5-2` |
| `Antigravity` | Gemini 4 Neon | `gemini-4-neon` |

---

## 5. La référence (`docs/`)

```
docs/
├── vision.md          pourquoi le projet, périmètre, hors périmètre
├── model-perfs.md     mesures des modèles d'IA locaux (oMLX)
├── product/           requirements.md (cahier des charges)
├── architecture/      overview.md, controller.md, inventory.md, workers.md, options/, tech-choices/
├── manuals/           glossary.md ; administrator/ (dont business-rules.md et diagnostics.md) ; developer/ ; commands/ (all-commands.md, cheatsheet.md)
├── quickstart/        mca-quick-start.md (guide pas à pas)
└── testing/           strategy.md (stratégie de tests et garde-fous Go)
```

- Elle décrit **l'état présent**, sans historique ni date : l'histoire est dans git et dans les issues.
- Elle ne change **que par une issue** : le commit cite `MCA-n`.
- Les décisions qui dépassent une issue y sont écrites (§2).
- **Les règles de gestion n'ont qu'un endroit : le manuel administrateur** (`docs/manuals/administrator/business-rules.md`).
- Chaque fichier a **une seule nature** (guide pratique ou référence), y compris à l'intérieur d'un dossier par public.
- Un document lu par le code ou par un test se traite comme du code : leur liste est dans `AGENTS.md` §3 (`docs/manuals/commands/all-commands.md` et `docs/architecture/controller.md`).

---

## 6. Code, garde-fou 100 % Go et outils tiers

- **Garde-fou 100 % Go** : tout le code du projet est écrit en Go dans `code/` (`code/cmd/mca-*`, `code/internal/*`, tests `*_test.go`). **Aucun fichier `.py`, `.sh` ou `.rb` suivi dans le dépôt** : `mca-tools check-project-rules` rejette toute extension `.py`, `.sh` ou `.rb` suivie par Git.
- **Outils tiers documentés** : les binaires externes de l'hôte sont déclarés dans `config/Brewfile` (`kubernetes-cli`, `helm`, `crane`, `go`, `golangci-lint`, `kiac`) et `container` (Apple `container`). À l'intérieur des images conteneurs des workers (`code/cmd/mca-worker-repair/Dockerfile`, `code/cmd/mca-worker-ui/Dockerfile`) figurent uniquement les moteurs tiers nécessaires à leur fonction (OpenHands SDK, Playwright, Chromium, Node.js, et le point d'entrée upstream `/usr/local/sbin/renovate-entrypoint.sh` dans Renovate).
- **Binaires produits** : `go -C code run ./cmd/mca-build` compile les 15 binaires `mca-*` pour 3 cibles (`darwin-arm64`, `linux-arm64`, `linux-amd64`) dans `.local/bin/mca/` avec empreintes `MANIFEST.sha256`, et `-images-only` construit les 7 images OCI `linux/arm64` (`local/mca-*`).
- **Configuration** : `config/`, sans secret ; les secrets vivent uniquement dans `.local/secrets/`.
- **Qualité Go** : `code/.golangci.yml` sans aucune exclusion de chemin ; `mca-check --all` exécute `go vet ./...`, `go test -race -count=1 ./...`, `golangci-lint run ./...`, `check-project-rules` et `controller-doc`. Les règles de déclenchement sont dans `AGENTS.md` §3.

---

## 7. Nommage

- **Dossiers dans le dépôt** : minuscules, en anglais, mots séparés par des tirets, caractères ASCII. Exceptions : dossiers cachés imposés par les outils (`.claude/`, `.local/`…), noms de paquets Go (`code/internal/`), numéros des issues, contenu des dépôts embarqués (`code/gitops/`, `code/demo-app/`).
- **Fichiers en majuscules : liste fermée** : `README.md`, `AGENTS.md`, `PROJECT_RULES.md`, `SKILL.md`, les noms imposés par un outil (`Dockerfile`, `Brewfile`…), et si besoin `LICENSE`, `CHANGELOG.md`, `CONTRIBUTING.md`, `SECURITY.md`. `README.fr.md` est permis uniquement à la racine. **Jamais de `CLAUDE.local.md`**. Pas de `CLAUDE.md` tant qu'`AGENTS.md` suffit.
- **Autres documents** : nom en minuscules, en anglais, avec des tirets (`business-rules.md`) ; contenu en français.
- **Ni espace, ni accent, ni caractère spécial** dans un nom de fichier ou de dossier ; **aucun suffixe de version ou d'état** (`_v2`, `_final`, `_old`, `.bak`).
- **Dates** au format `AAAA-MM-JJ` quand il en faut une.
- **Code Go** : conventions standard Go (`gofmt`, `snake_case.go`, tests `<sujet>_test.go`). Les noms de commandes et d'options CLI sont en anglais US standard (`AGENTS.md` §6).
- **Changer seulement la casse d'un nom sous macOS** : `git mv` en deux temps (`a` → `a-tmp` → `A`) ; ne jamais modifier `core.ignorecase`.

---

## 8. Documentation et fichiers des agents

- **Un fichier = un sujet = une nature** : on ne mélange pas tutoriel, guide pratique, référence et explication.
- **Fonctionnel d'abord, technique ensuite**, avec des schémas (séquence, interactions, architecture, états).
- **Lisibilité à deux niveaux et repérage dans la chaîne** : chaque document technique ou sous-partie s'ouvre sur un court bloc « En bref » (de quoi parle-t-on, quel problème cela résout et à quoi cela sert dans MCA) et, pour les sous-parties d'une chaîne, un petit schéma de repérage situant le sujet dans le flux global ; le détail technique suit sans ralentir le lecteur averti.
- **Aucun sigle ni concept technique non trivial posé « tout sec »** : tout acronyme ou notion métier/sécurité (SBOM, SAST, SCA, SARIF, lockfile…) est défini brièvement à sa première apparition ou relié au glossaire central (`docs/manuals/glossary.md`).
- **Chaque document commence par une phrase qui dit son objet.**
- **Un résumé et un lien plutôt qu'une copie** (§1, règle 2).
- **Mise à jour dans le même commit** que ce qu'elle décrit ; ce qui devient faux est corrigé ou supprimé.
- **`AGENTS.md`** : strictement moins de 200 lignes **et** moins de 15 000 octets. C'est une carte (règles absolues, commandes de vérification, pièges, liens), sans historique. Les pièges du cluster vont dans la skill `cluster-health`, ceux du code et des tests dans `.claude/rules/checks-and-tests.md` (MCA-336). Une règle propre à certains fichiers va dans `.claude/rules/` avec un filtre `paths:`.
- **Skills** : une procédure répétable par dossier **`.claude/skills/<nom>/SKILL.md`**. Le `nom` fait au plus 64 caractères (minuscules, chiffres, tirets, sans tiret double) et est identique au nom du dossier ; la `description` (1 024 caractères au plus) dit ce que fait la procédure et quand s'en servir ; moins de 500 lignes ; fichiers référencés à un seul niveau.
- **Une règle qui ne souffre aucune exception devient un contrôle automatique** (test, hook, interdit) plutôt qu'une phrase de plus (§9).
- **Les interdits d'`AGENTS.md` sont aussi des règles de permission** de `.claude/settings.json` (MCA-336) : `deny` pour ce qui ne souffre aucune exception, `ask` pour ce qui est permis sur demande explicite de l'utilisateur.

---

## 9. Contrôles automatiques

Le contrôle des règles (`mca-tools check-project-rules`) est intégré à `mca-check --all` (`AGENTS.md` §3). Il contrôle :

- **la racine** : exactement la liste fermée du §3 ;
- **le garde-fou 100 % Go** : aucun fichier suivi en `.py`, `.sh` ou `.rb` dans le dépôt ;
- **les noms** : majuscules de la liste fermée, dossiers en minuscules avec des tirets (exceptions du §7), absence de dossiers français interdits ;
- **les issues** :
  - si l'issue en cours d'implémentation (étiquette `in progress` ou branche d'exception courante `mca-<n>-…`, hors `past/`) a un `plan.md`, elle a aussi son `supervision.md` (§4.3) ;
  - numéros à 4 chiffres à partir de `0001`, uniques sur les trois dossiers ;
  - `issue.md` présent, en-tête limité à `title` et `labels` ; titre ≤ 255 car., corps ≤ 65 536 car., sections « Contexte » puis « Attendu » ;
  - étiquettes existant dans `labels.yaml`, `to do` jamais écrite, `question` seulement dans `future/`, `in progress` seulement dans `present/`, `wontfix` et `duplicate` seulement dans `past/` ;
  - dans `past/`, une issue sans `wontfix` ni `duplicate` a toutes ses cases cochées ;
  - rédaction du §4.6 dans `issue.md` et `comments.md` : un paragraphe sur une seule ligne ; ni `> [!…]`, ni `<details>`, ni `$$`, ni lien relatif, ni image, ni `#n`, ni `@nom` ;
  - relations `Mot : MCA-n.` en tête de « Contexte » pointant vers une issue existante ; `Doublon de` si et seulement si `duplicate` ;
  - ligne « Reprise de … » au plus une fois ; entrées de `comments.md` bien formées (≤ 65 536 car.) ;
- **le contenu vivant** :
  - `MCA-n` sans zéro de tête ; aucune mention résiduelle du préfixe historique ;
  - aucun chemin d'issue précise (`issues/<temps>/<num>`) dans les issues ni dans les documents Markdown hors blocs de code ;
  - aucune ancienne référence de fiche antérieure à la numérotation `MCA-n` hors lignes « Reprise de » ;
- **l’ancien nom de l’auteur** : aucune mention dans les chemins et les contenus des fichiers visibles par Git ;
- **les étiquettes** : format du §4.7, noms uniques ;
- **les secrets** : aucun motif de jeton (dont JWT), de clé privée ou de mot de passe dans `issues/` et `docs/` ;
- **`AGENTS.md`** : strictement moins de 200 lignes et moins de 15 000 octets.

---

## 10. Sources

| Sujet | Sources |
|---|---|
| Étiquettes et tableaux des forges | GitHub, [étiquettes par défaut](https://docs.github.com/en/issues/using-labels-and-milestones-to-track-work/managing-labels) ; GitLab, [étiquettes](https://docs.gitlab.com/user/project/labels/) et [tableaux](https://docs.gitlab.com/user/project/issue_board/) ; Gitea / Forgejo, [étiquettes](https://forgejo.org/docs/latest/user/labels/) |
| API des forges | GitHub [issues](https://docs.github.com/en/rest/issues/issues#create-an-issue) et [limites](https://github.com/dead-claudia/github-limits) ; GitLab [issues](https://docs.gitlab.com/api/issues/) ; Forgejo [Markdown](https://docs.codeberg.org/markdown/introduction-to-markdown/) |
| Fichiers pour agents | [agents.md](https://agents.md/) ; Claude Code : [mémoire](https://code.claude.com/docs/en/memory), [skills](https://code.claude.com/docs/en/skills) ; [Agent Skills](https://agentskills.io/specification) |
| Documentation | Google, [bonnes pratiques](https://google.github.io/styleguide/docguide/best_practices.html) et [noms de fichiers](https://developers.google.com/style/filenames) ; [Diátaxis](https://diataxis.fr/) |
