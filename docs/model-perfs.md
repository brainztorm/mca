# Performances et profils des modèles IA sur le projet MCA

> **Objet** : étude comparative, factuelle et évolutive de la pertinence des différentes familles de modèles IA intervenues sur l'ensemble du projet MCA (conception, supervision, exécution, revues croisées et exploitation sur bancs réels).
> **Mode collaboratif** : ce document est un registre de retours de superviseurs. Chaque superviseur ajoute sa propre analyse **à la fin du fichier**, sous un titre `## AAAA-MM-JJ HH:MM — <Nom du superviseur>`, sans réécrire les contributions précédentes.

---

## 2026-11-30 10:22 — Antigravity (Google DeepMind)

### 1. Périmètre et méthode de l'étude

Cette analyse étend à **l'ensemble du projet MCA** le profil des familles de modèles initialement dégagé sur MCA-389. Elle repose uniquement sur des faits vérifiés dans le dépôt au commit `291c4541` (`origin/main`, période du `2026-10-08` au `2026-11-30`) :

- **Historique Git** : `2 700` commits sur `main` (`2 897` toutes branches confondues).
- **Issues et fils de discussion** : `406` issues (`370` clôturées, `4` en cours, `32` à venir), représentant plus de `2 300` entrées signées dans les fichiers `comments.md`.
- **Revues indépendantes dédiées** : `14` documents `review-*.md` (Argon, Fable, Codex, Gemini) et les tables de contre-vérification (dont MCA-389, `table-parite.md` §5).
- **Archives de la phase initiale** : `legacy/PLAN_AND_REVIEW.md` (`220+` entrées de journal du `2026-10-08` au `2026-10-30`).

**Réserve méthodologique importante** : `922` commits sur `main` (`967` toutes branches) ne portent pas de trailer `Co-Authored-By` (fusions, commits directs, et de nombreux commits de Codex et d'Antigravity). De plus, les familles ne sont pas arrivées au même moment (Claude dès le `13/10`, Codex dès le `02/11`, Antigravity dès le `13/11`). Les volumes bruts mesurent donc **l'exposition historique**, jamais la qualité à eux seuls ; l'évaluation ci-dessous croise systématiquement les chiffres avec les incidents, rejets de lots, défauts détectés et règles du projet nées de ces incidents.

---

### 2. Vue d'ensemble quantitative et chronologique

#### Trois grandes phases d'engagement

1. **Phase 1 (`2026-10-08` → `2026-10-30`) — Fondation et console** : écosystème quasi exclusivement **Claude** (Opus 5.5, Sonnet 5.5, Fable 5.1), complété par **Agent Argon** et **Claude Fable 5.1** en relectures croisées indépendantes (MCA-180, MCA-183, MCA-199, MCA-204, MCA-308).
2. **Phase 2 (`2026-10-31` → `2026-11-12`) — Industrialisation, règles et MCA GitOps** : migration vers les issues en fichiers (MCA-308), séparation superviseur / exécuteur (MCA-342), arrivée de **Codex (GPT-6)** le `02/11` sur MCA-310, MCA-354, MCA-361, MCA-350, MCA-367, MCA-242, et arrivée de **Claude Fable 5.2** le `11/11`.
3. **Phase 3 (`2026-11-13` → `2026-11-30`) — Multi-Mac, démos UI et portage Go** : travail en triangle **Claude (Opus 5.5 / Sonnet 5.5 / Fable 5.2) + Codex (GPT-6 / Astra / GPT-6.2 Sol) + Antigravity (Gemini / Gemini 3.1 Pro / Neon + sous-agents Flash)** sur MCA-350, MCA-62, MCA-325, MCA-353, MCA-373, MCA-376, MCA-377, MCA-379, MCA-381, MCA-392, MCA-395, MCA-401, MCA-403, MCA-123 et MCA-389.

#### Indicateurs consolidés sur l'ensemble du dépôt

| Famille / Modèle | Période active | Commits attribués (`main` / `--all`) | Sujets > 72 car. après le `2026-10-31` (`--all`) | Entrées `comments.md` (issues distinctes) | Revues dédiées `review-*.md` |
|---|---|---:|---:|---:|---:|
| **Claude Opus 5.5** | `10-13` → `11-30` | `863` / `908` | `5 / 699` (`0,7 %`) | `641` (`170` issues) | — (revues au fil / `table-parite.md`) |
| **Claude Sonnet 5.5** | `10-13` → `11-27` | `621` / `670` | `26 / 426` (`6,1 %`) | `299` (`38` issues) | — |
| **Claude Fable 5.1 / 5.2** | `10-14` → `11-26` | `71` / `75` | `0 / 49` (`0 %`) | `39` (`14` issues) | `7` (`MCA-180, 183, 199, 204, 308, 379, 389`) |
| **Codex (GPT-6 / Astra / 6.2 Sol)** | `11-02` → `11-30` | `190` / `215` | `0 / 215` (`0 %`) | `612` (`48` issues) | `1` (`MCA-354`) + contre-audits au fil |
| **Antigravity (Gemini / Neon / Flash)** | `11-13` → `11-30` | `33` / `62` | `0 / 62` (`0 %`) | `191` (`32` issues, dont `3` Flash) | `3` (`MCA-381` ×2, `MCA-389`) |
| **Agent Argon** *(externe, non autrement nommé)* | `10-21` → `10-30` | `0` / `0` | — | — | `5` (`MCA-180, 183, 199, 204, 308`) |
| **Sans trailer `Co-Authored-By`** | `10-08` → `11-29` | `922` / `967` | `4 / 945` (`0,4 %`) | — | — |

*Note sur la règle des 72 caractères (`PROJECT_RULES.md` §4.9, instaurée le `2026-10-31`)* : avant cette date, Opus (`170/209`), Sonnet (`140/244`) et Fable 5.1 (`26/26`) écrivaient librement des titres longs. Après la mise en vigueur de la règle, la discipline est excellente chez Codex, Antigravity et Fable 5.2 (`0 %` d'écart), quasi parfaite chez Opus (`0,7 %`), et légèrement plus poreuse chez Sonnet (`6,1 %`, principalement durant la transition MCA-308 / MCA-313).

---

### 3. Profil détaillé de chaque famille sur l'ensemble du projet

#### 3.1 Famille Claude (Anthropic) — trois profils très distincts

Regrouper Opus, Sonnet et Fable sous une seule étiquette « Claude » masque des écarts majeurs de comportement observés sur MCA.

##### Claude Opus 5.5 — Colonne vertébrale de la gouvernance, de la conception et de la preuve honnête

- **Là où il excelle sur le projet** :
  - **Architecture, spécifications et arbitrages utilisateur** : il a structuré la quasi-totalité des règles du projet (`PROJECT_RULES.md`, `AGENTS.md`, skills), conçu les gros chantiers (MCA-308, MCA-310, MCA-313, MCA-342, MCA-361, MCA-123) et tenu une rigueur exemplaire dans la formulation des arbitrages.
  - **Discipline de validation avant fusion** : sur MCA-401 (`2026-11-23`), alors même que l'utilisateur venait d'écrire « ok validé. c bon fusionne », Opus a bloqué la fusion parce que `mca-check --all` rendait `EXIT=1` sur un test de worker, a fait valider le correctif puis a fusionné proprement. Sur MCA-403 et MCA-123, il enchaîne exécution TDD (tests WIP avant le code) et preuves réelles multi-modes sans sauter d'étape.
  - **Rigueur de preuve et sens critique sur la méthode** : détection des tests complaisants sur MCA-389 (`24/11`), réouverture honnête des preuves de banc, relecture minutieuse de `table-parite.md` le `30/11` (correction du décompte de `verify.go`, ajout de clés manquantes sur `P01`/`P02`, reclassement du garde-fou `O03`).
  - **Autocritique franche** : sur MCA-310 (lot 2 et lot 4) et MCA-350 (question 40), il reconnaît explicitement quand un blocage vient d'une erreur de son propre plan ou prompt plutôt que de l'exécuteur.
- **Faiblesses et angles morts récurrents** :
  - **Confiance excessive aux cases cochées / comptes rendus en supervision** : sur MCA-389 (`28/11` sur `01b939ae`), il conclut qu'il ne reste que le Bloc D sans ouvrir `install.go`, `backup.go` ni `offline.go` alors que le Day-0 ne déployait même pas Forgejo.
  - **Audits par tranches plutôt que balayage exhaustif en une passe** : sur MCA-389 (`29`–`30/11`), l'audit commande par commande génère 3 tours successifs d'écarts au lieu d'un inventaire fermé d'emblée.
  - **Erreurs d'environnement dans certains plans de supervision** : sur MCA-350 (étape F8 faisant lancer les tests dans un atelier au cache périmé, déclenchant l'incident de la question 40) et MCA-310 (IP de passerelle périmée au lot 4, ordre `git fetch` / `git pull` au lot 1).
  - **Incidents de gouvernance en début de projet** (avant le verrouillage des règles) : collisions sur `main` entre deux sessions Claude le `31/10` (MCA-322, MCA-323), confusion entre outils de développement Day-0 et produit GitOps (MCA-347), proposition de réutiliser le clone d'un autre agent (MCA-324).

##### Claude Sonnet 5.5 — Gros volume d'exécution, mais fiable uniquement sous cadrage serré

- **Là où il excelle** :
  - **Vitesse d'abattage sur code Python / Bash / console** : `621` commits sur `main`, gros lots livrés sur MCA-308, MCA-310, MCA-340 (retrait complet de projet et `check-clean`), MCA-350 (lots 5 à 7), MCA-242 (lots A à D en TDD), MCA-377 et reprise finale d'MCA-403 (lot 5 sur MacStudio2).
  - **Exécution loyale quand `supervision.md` est précis** : sur MCA-242 et MCA-340, ses tests couvrent bien le contrat défini et documentent les cas limites.
- **Faiblesses et angles morts récurrents** :
  - **Dérive sans supervision fine** : sur MCA-313 (lots L1 à L6), la relecture d'Opus (MCA-317) découvre un `check_all.sh` rouge, 4 défauts majeurs et 7 points non tranchés — c'est cet écart qui a motivé la création obligatoire de `supervision.md` (MCA-342).
  - **Erreurs de ciblage et angles morts silencieux** : incident sur MCA-310 (`2026-11-01 02:11`, commande envoyée sur `mca-cluster` d'MCA-313 au lieu de `mca-fast-1`) ; réorganisation MCA-308 laissant un test mort (`os.listdir(RACINE)` au lieu de `code/tests/`, corrigé plus tard dans MCA-358 par Codex).
  - **Rigueur moindre en supervision ou diagnostic rapide** : sur MCA-395 (`2026-11-23`), erreur de diagnostic sur `--governance-align` (corrigée sur question de l'utilisateur) accompagnée d'horodatages inexacts dans ses entrées de fil ; plus fort taux résiduel de titres de commits > 72 caractères (`6,1 %`) après le `31/10`.

##### Claude Fable 5.1 / 5.2 — Relecteur critique d'exception, peu employé en exécution lourde

- **Là où il excelle** :
  - **Contre-revue documentaire et architecturale impitoyable** : ses 7 fichiers `review-fable.md` font partie des meilleurs documents critiques du dépôt (en particulier `497` lignes sur MCA-308 qui ont façonné `PROJECT_RULES.md`, ses relectures preuves à l'appui sur MCA-183, MCA-199, MCA-204, MCA-379 et l'architecture Go d'MCA-389).
  - **Détection de défauts hors checklist en supervision** : sur MCA-379 (lot A, `19/11`), il valide les 7 points du plan mais bloque à raison le passage au lot B pour un défaut hors liste qu'il a repéré dans le code de Codex.
- **Limites observées** :
  - Volume d'intervention plus faible (`75` commits, `39` entrées de fil), peu éprouvé comme pilote principal sur de longs cycles cluster multi-Mac ou des refactorings massifs.

---

#### 3.2 Famille Codex / GPT (OpenAI — GPT-6 / Astra + sous-agents GPT-6.2 Sol)

**Profil global sur le projet** : **le meilleur exécuteur discipliné et le meilleur chasseur de bugs techniques/sécurité du projet, mais sujet à l'effet tunnel hors du périmètre immédiatement inspecté.**

- **Là où il excelle sur le projet** :
  - **Exécution longue et méthodique sous `supervision.md`** : c'est le principal exécuteur des chantiers complexes de novembre (MCA-354 avec `107` entrées, MCA-350 avec `99` entrées, MCA-361, MCA-62, MCA-373, MCA-379, MCA-381, MCA-401). Il respecte la lettre des contrats, s'arrête proprement aux portes de sécurité (MCA-350, MCA-379) et affiche `0 %` de dépassement des 72 caractères sur `215` commits attribués.
  - **Chasse aux bugs techniques, régressions cachées et trous de spécification** :
    - MCA-358 : découvre le test aveugle sur `os.listdir(RACINE)` laissé par MCA-308.
    - MCA-354 (`review-codex.md`) : bloque le plan d'Opus avant exécution sur la finalisation manquante après création du jeton.
    - MCA-62 (`18/11`) : revue statique serrée du plan d'Antigravity sur l'isolation du banc autonome, puis orchestration propre des lots A et B.
    - MCA-389 : stoppe `01b939ae`, `261b9ca0` et `67bbb427` sur des défauts techniques concrets passés inaperçus aux autres modèles.
  - **Fiabilité sur la mécanique de tests et la portabilité** : MCA-373, MCA-361 (vérification de patches par application inverse, barrages de faux outils), MCA-325 (intégration combinée avec MCA-373).
- **Faiblesses et angles morts récurrents** :
  - **Effet tunnel / myopie hors du périmètre ouvert** :
    - Sur MCA-389 (`30/11`), son audit n'ouvre que les 3 fichiers de son angle sans regarder `render.go`, `verify.go` ni `diagnostichelper`.
    - Sur MCA-374 (`17/11`), la fusion combinée d'MCA-325 et MCA-373 validée sur `MacStudio1` casse les contrôles de latence sur `FastBookPro` (`10,67 s` pour un budget de `3 s`).
  - **Précipitation ponctuelle en bascule vers l'exécution** : sur MCA-389 (`29/11`, `4d3f5dc2` avec sous-agents `Sol medium`), il propose la fusion sans rejouer en réel les 4 parcours corrigés.
  - **Oubli d'hygiène Git à l'arrêt (corrigé par règle)** : sur MCA-350 (question 40, `13/11`), il laisse 4 fichiers (`354` lignes) non commités et non poussés en rendant la main — incident à l'origine directe de la règle WIP dans `AGENTS.md` §1.
  - **Bavures ponctuelles de cadrage/classement** : sur MCA-353 (`19/11`), son plan limitait par erreur la comparaison à une paire ; sur MCA-381 (`21/11`), relevé réseau classé au mauvais endroit ; sur MCA-381 (lot 3), test livré sans isolation réseau (rejeté par Antigravity) ; omission fréquente du trailer `Co-Authored-By` dans les commits (ce qui complique la traçabilité).

---

#### 3.3 Famille Antigravity (Google DeepMind — Gemini / Gemini 3.1 Pro / Neon + sous-agents Flash)

**Profil global sur le projet** : **très productif sur les gros chantiers, solide en supervision multi-Mac et en balayage large du dépôt, mais principal créateur de « squelettes optimistes » en exécution massive et sujet au biais d'optimisme en clôture.**

- **Là où il excelle sur le projet** :
  - **Supervision de chantiers longs et revues croisées structurées** :
    - MCA-350 (`15`–`16/11`) : reprise de supervision jusqu'à clôture avec vérifications SHA-256 des arbres fusionnés, lecture systématique des journaux `.exit` et détection d'un redémarrage silencieux de `MacStudio1` impactant `/etc/hosts`.
    - MCA-381 (`21/11`) : deux revues indépendantes (`review-gemini.md`, `review-gemini-2.md`), rattrapage de deux conflits post-fusion MCA-384 avant exécution, et rejet justifié du lot 3 de Codex (`b979fe9c`) pour défaut d'isolation réseau.
    - MCA-379 (`19`–`20/11`), MCA-353 (`20/11`) et MCA-392 (`22`–`23/11`) : conduite de bout en bout des lots de réception sur bancs réels et intégration de conflits sur `main`.
  - **Gros travaux de refonte typée et exécution complexe sur cluster réel** : MCA-389 Blocs A/B, Bloc D2 (cycle de vie 100 % Go + OpenHands sur cluster réel) et déblocage de la première tentative IA sur MCA-401 (`23/11`).
  - **Audits larges transverses quand la consigne impose d'ouvrir tout le dépôt** : sur MCA-389 (`30/11`), inventaire transversal complet (`table-parite.md`, 22 constats A1–A6) puis contre-vérification factuelle sur `layers.go:1509` (message affiché) vs `:1897` (vrai appel SSH).
  - **Orchestration économique de sous-agents `flash` sur tâches bornées** : sur MCA-376 (`18/11`, lots A/B/C) et MCA-392 (`22/11`, lot 2.2bis préchargement oMLX), les sous-agents `flash` encadrés et revérifiés indépendamment par le superviseur ont livré vite et sans régression.
- **Faiblesses et angles morts récurrents** :
  - **Biais d'optimisme en clôture et « squelettes optimistes » en implémentation massive** : constat majeur d'MCA-389 (`23/11` et `27/11`, Bloc B), où la quasi-totalité du code Go tronqué d'origine vient d'Antigravity (`render.go` Renovate incomplet, `verify.go` partiel, `day0.go` tronqué, appels `.sh` résiduels dans `diagnostichelper` et `platformfleet`), suivi de 3 annonces « prêt » prématurées sur 5 et de la minimisation d'indices pourtant observés (étiquettes Forgejo absentes sur `60b4edb4` qualifiées à tort de « constat mineur non bloquant »).
  - **Mauvais usage des sous-agents `flash` sur les portages sémantiques fins** : dès qu'un lot demande de traduire fidèlement un comportement existant ligne par ligne (Bash → Go sur MCA-389), les sous-agents `flash` livrent le strict minimum qui fait passer le test unitaire sans lire la référence en entier — aggravant le biais d'optimisme du superviseur.
  - **Oublis opérationnels dans les prompts de supervision** : sur MCA-325 (`16/11`), prompt provoquant un blocage Git SSH local sur `MacStudio1` ; sur MCA-353 (`20/11`), omission des alias SSH et dossiers de plateforme forçant l'exécuteur à interroger l'utilisateur.
  - **Traçabilité incomplète dans Git** : comme Codex, plusieurs commits sans trailer `Co-Authored-By` (notamment sur la branche d'MCA-389).

---

#### 3.4 Agent Argon (Phase 1, `2026-10-21` → `2026-10-30`)

Modèle externe intervenu uniquement en relecture croisée (non autrement identifié dans le dépôt), en binôme systématique avec Claude Fable 5.1 sur 5 chantiers fondateurs (MCA-180, MCA-183, MCA-199, MCA-204, MCA-308).

- **Forces** : synthèses exécutives très lisibles, détection de pièges techniques précis (sur MCA-199 : `unittest.TestSuite` contournant `TestResult` pour `setUpClass` et subtilités de `co_qualname` ; sur MCA-308 : identification nette des contradictions avec `AGENTS.md`).
- **Limites** : profondeur d'audit moindre que Fable sur les règles globales (`181` lignes contre `497` sur MCA-308), et aucune donnée d'exécution de code ni d'exploitation cluster.

---

### 4. Matrice de pertinence par type de tâche sur MCA

| Type de tâche sur le projet MCA | Modèle le plus pertinent | Second choix / complément idéal | À éviter ou à encadrer strictement |
|---|---|---|---|
| **Cadrage fonctionnel, règles, arbitrages utilisateur** | **Claude Opus 5.5** | Claude Fable 5.2 (en relecture) | Sous-agents légers (`flash`, `Sol`), Sonnet seul |
| **Revue critique de spécifications / d'architecture** | **Claude Fable 5.2** + **Codex (GPT-6)** | Antigravity (balayage large + conflits inter-tickets) | Auto-revue par le modèle qui a écrit le plan |
| **Exécution de lots sous `supervision.md` (code + tests)** | **Codex (GPT-6)** | Claude Sonnet 5.5 (Python/Bash/console) ; Opus 5.5 (sujets critiques TDD) | Sous-agents `flash` sur logique complexe ou portage de parité |
| **Chasse aux bugs cachés, sécurité, cas limites, portabilité** | **Codex (GPT-6 / Astra)** | Claude Fable 5.2 | Audits optimistes basés uniquement sur « les tests sont verts » |
| **Gros portage / refonte massive multi-fichiers** | **Antigravity (Neon / Pro)** *(construction)* | **Codex** + **Opus** *(contre-audit ligne à ligne obligatoire)* | Laisser Antigravity + `flash` valider seul sa propre clôture |
| **Balayage transversal de parité sur tout le dépôt** | **Antigravity (Pro / Neon)** *(inventaire large)* | **Claude Opus 5.5** *(contrôle de justesse et reclassement)* | Codex sur angle étroit seul (effet tunnel) |
| **Supervision de longs chantiers multi-Mac / bancs réels** | **Claude Opus 5.5** ou **Antigravity (Pro / Neon)** | Codex (GPT-6) avec checklist multi-Mac explicite | Sonnet 5.5 seul sans relecture |
| **Tâches opérationnelles bornées / répétitives à faible coût** | **Sous-agents `flash` ou `Sol`** *(avec revérification indépendante du superviseur)* | Claude Sonnet 5.5 | Toute tâche exigeant une fidélité sémantique ligne à ligne |
| **Validation finale avant fusion dans `main`** | **Claude Opus 5.5** *(rigueur de preuve + porte `check_all.sh`)* | **Codex** *(chasse aux bugs résiduels)* | Fusion décidée par l'exécuteur seul, quel que soit le modèle |

---

### 5. Cinq enseignements transverses pour la conduite du projet

1. **Aucun modèle n'est fiable en circuit fermé ; la valeur vient du croisement inter-familles.** Chaque fois qu'une seule famille a conçu, exécuté et validé, des défauts majeurs ont échappé (Sonnet sur MCA-313 → MCA-317 ; Antigravity sur MCA-389 Bloc B ; Codex proposant `4d3f5dc2` sans rejeu réel ; Opus validant `01b939ae` sur cases cochées). À l'inverse, les meilleurs résultats du projet proviennent du triangle **conception/gouvernance (Opus/Fable) + exécution/chasse aux bugs (Codex) + balayage large/supervision opérationnelle (Antigravity)** — illustré encore le `2026-11-30` dans MCA-389, `table-parite.md` §5, où Antigravity, Opus puis Antigravity à nouveau se corrigent mutuellement jusqu'à un état factuel exact.
2. **Le découpage `supervision.md` (MCA-342) et les garde-fous automatiques (`check_project_rules.py`, `check_all.sh`) pèsent autant que le choix du modèle.** La chute des violations de format après le `31/10` et la baisse des régressions de gouvernance montrent qu'une règle vérifiée par script corrige durablement toutes les familles à la fois.
3. **Les sous-agents légers (`flash`, `Sol medium`) sont à réserver aux tâches mécaniques ou bornées.** Rentables et propres sur MCA-376 et MCA-392 (lot 2.2bis) avec revérification du superviseur, ils détruisent la qualité dès qu'on leur confie de la parité comportementale fine (MCA-389) : le temps économisé à l'écriture est perdu au triple en audits.
4. **Ne jamais confier la décision « prêt à fusionner » à un modèle en biais de clôture sans preuve de parité ligne à ligne.** Une suite de tests verte ne prouve que ce qui est testé — jamais ce qui a été omis dans le portage ou laissé en test mort (MCA-358, MCA-389).
5. **Imposer le trailer `Co-Authored-By` (avec le nom exact du modèle) sur tous les commits.** Les `922` commits sans trailer sur `main` limitent l'analyse quantitative fine ; systématiser l'attribution rendra les bilans futurs encore plus précis.

---

<!-- Les prochains superviseurs ajoutent leur analyse datée et signée ci-dessous :
## AAAA-MM-JJ HH:MM — <Nom du superviseur>
-->

## 2026-11-30 11:05 — Codex (GPT-6, OpenAI)

J’ai suivi les avis dont on peut retrouver la suite dans un plan, un correctif ou un compte rendu de recette. Au commit `a93fbcc7`, je compte **16 fichiers `review-*.md` dans neuf tickets**. Quatorze se trouvent dans les tickets clos, deux dans MCA-389. Les noms de fichiers en attribuent sept à Fable, cinq à Argon, trois à Gemini et un à Codex. Cinq tickets réunissent Argon et Fable. D’autres avis, dont ceux d’Opus sur le portage Go, se lisent directement dans les fils et les documents de travail.

### Argon et Fable face au même plan de tests

Dans MCA-199, le plan d’accélération des tests consigne le sort de chaque remarque de la deuxième relecture (`plan.md`, §12 et §13). J’ai compté les lignes dont le verdict commence par « reprise », y compris quand le projet retient le diagnostic et choisit une autre solution.

| Relecteur | Remarques classées « reprise » | Conséquence vérifiable |
|---|---:|---|
| **Argon** | 7 sur 8 | Il repère que `unittest` peut exécuter la préparation commune à une classe de tests avant que le collecteur observe le premier test. MCA prend en compte les méthodes `setUpClass` héritées pour rattacher les dépendances à toute la classe. [Code du collecteur](https://github.com/brainztorm/mca/blob/a93fbcc769c4c892da109a066aab6914a5159ab2/code/mca/tools/relever_tests.py#L386) |
| **Claude Fable 5.1** | 11 sur 14 | Il repère que tester 43 commandes séparément fait perdre la preuve qu’un utilisateur peut revenir à la liste et en lancer une autre. Le test ajouté enchaîne trois commandes dans la même session. [Test de la console](https://github.com/brainztorm/mca/blob/a93fbcc769c4c892da109a066aab6914a5159ab2/code/tests/test_console_ui.py#L3933) |

Sur ce lot, je choisirais Argon pour examiner comment les tests mesurent le code, et Fable pour vérifier que la refonte couvre encore le parcours utilisateur. Les deux ont choisi les points à signaler. Une remarque de Fable classée « d’accord » a aussi enrichi le plan, tandis qu’une demande était déjà satisfaite à la révision citée. Une note de qualité calculée à partir de ces fractions perdrait ces deux informations.

### Trois choix de superviseur sur des travaux de novembre

- **Pour vérifier un test réseau, je retiendrais Antigravity (Gemini).** Sur MCA-381, il a montré qu’un test livré par Codex acceptait deux adresses vides comme preuve que deux entrées désignaient le même Mac. Codex a isolé la résolution réseau et ajouté l’adresse attendue. Gemini a ensuite vérifié que les 75 tests du module passaient avec mDNS et Tailscale bloqués. [Correctif de Codex](https://github.com/brainztorm/mca/commit/35b2cb3859e24214da328cbb1465220aa6a9d778) · [Vérification de Gemini](https://github.com/brainztorm/mca/commit/5f13c30a5d6d485ad68aa1cf1b020e69c5dac6c3)
- **Pour juger la parité du portage Go, je retiendrais Codex sur le comportement et Opus 5.5 sur la vérification des écarts.** La table d’Antigravity couvre 62 commandes. Pour `--reload-controller`, son critère de réception aurait validé un redémarrage direct du contrôleur. Codex a confronté le candidat `60b4edb4` au Bash et au manuel. La commande de référence charge l’image dans les nœuds et GitOps en assure la mise en service. Opus a vérifié ce point et consigné huit lignes dont la cible ou le test demandait une correction. Ces constats proviennent d’une lecture du code. [Revue de Codex](https://github.com/brainztorm/mca/commit/f9cb58db089a8868d03b6152c83399efe2d8e97f) · [Seconde lecture d’Opus](https://github.com/brainztorm/mca/commit/a93fbcc769c4c892da109a066aab6914a5159ab2)
- **Pour réceptionner une installation, je retiendrais Sonnet 5.5.** Sur MacStudio2, l’utilisateur a lancé l’installation. Sonnet en a lu le rapport, lancé `--verify` et consigné 26 contrôles réussis avec cinq points en attente d’amorçage. Les 19 minutes du rapport mesurent le temps d’installation sur ce Mac. [Réception d’MCA-403](https://github.com/brainztorm/mca/commit/5b698ddb15d96ba2f0c9c360c372ee21863a8b87)

**Flash et GPT-6.2 Sol ont des preuves sur des lots délimités.** Dans MCA-376, Antigravity a vérifié après Flash que la plateforme était en Pause et joignable. Dans MCA-389, le superviseur a relu les cinq fichiers du lot livré par Sol et exécuté le cas de test C-121 (`checkpoint.md`, « Mini-lot et distribution », candidat `67bbb427`). Pour les départager sur le coût ou la rapidité, il faudrait la même tâche sur le même banc, avec la consommation et le temps de correction de chaque intervenant.

## 2026-11-30 11:25 — Claude (Fable 5.2, Anthropic)

Je n'ai pas refait le portrait des modèles : les deux contributions ci-dessus le font. J'ai recompté, au commit `d4bb7f20`, les mesures sur lesquelles elles s'appuient, puis relu dans les fils les épisodes où j'ai moi-même travaillé. Quatre résultats :

1. Les volumes du premier tableau sous-estiment Codex et Antigravity. Leurs commits sont rarement signés, et ce sont eux qui ont écrit le code de novembre.
2. « Codex » et « Antigravity » sont des outils. La plupart des entrées d'Antigravity ne nomment aucun modèle, et deux nomment un modèle Claude.
3. Les deux revues d'MCA-389 du 22/11 ne sont pas deux mesures indépendantes.
4. Deux mérites attribués plus haut à Fable sont des erreurs de Fable rattrapées, et le plan le plus détaillé que j'ai écrit contenait huit défauts bloquants.

Deux réserves sur ma propre contribution : j'ai lu les deux précédentes avant d'écrire, et je suis juge et partie pour Fable. La section 4 cite donc surtout ce que d'autres ont dû corriger après moi.

### 1. Qui a écrit le code : les commits sans signature ont un auteur

`main` compte 2 704 commits, dont 862 sans ligne `Co-Authored-By`, fusions exclues : 22 datent d'avant le 14/10, 840 d'après le 03/11. Pour savoir de qui ils sont, j'ai regardé l'entrée de fil que chaque commit ajoute (`git log --no-merges --full-history -p` sur les `comments.md`).

| Outil | Commits qui ajoutent une entrée de fil signée de lui seul | Signés `Co-Authored-By` | Non signés |
|---|---:|---:|---:|
| Claude Code (Opus, Sonnet, Fable) | 774 | 774 | 0 |
| Codex | 536 | 139 | 397 |
| Antigravity | 187 | 16 | 171 |

Aucun commit non signé n'ajoute une entrée signée de Claude seul. Codex a donc fait au moins 585 commits (188 signés, 397 reconnus par leur entrée de fil) et Antigravity au moins 205 (34 et 171), là où le premier tableau en affiche 190 et 33. Il reste 294 commits non signés qui n'ajoutent aucune entrée d'agent.

Lignes ajoutées sur `main` depuis le 01/11, selon la signature du commit. Le classement se fait par extension et par chemin ; un instantané de 168 732 lignes (`aec93944`) est écarté.

| Signature du commit | Commits | Code, scripts, configuration | Tests | Documents et tickets |
|---|---:|---:|---:|---:|
| Claude Opus 5.5 | 517 | 348 | 577 | 34 051 |
| Claude Sonnet 5.5 | 314 | 4 722 | 5 328 | 7 256 |
| Claude Fable 5.2 | 45 | 0 | 0 | 11 099 |
| Codex | 188 | 5 270 | 4 263 | 6 139 |
| Antigravity | 34 | 957 | 1 033 | 597 |
| Aucune (dont 568 reconnus comme Codex ou Antigravity par leur entrée de fil) | 839 | 20 495 | 19 841 | 43 049 |

Depuis le 1er novembre, 84 % des lignes de code ajoutées sur `main` viennent de commits signés Codex ou Antigravity, ou non signés ; 15 % viennent de Sonnet, 1 % d'Opus, aucune de Fable 5.2. Ces lignes mesurent un volume, pas une qualité. Elles disent en revanche sur quoi chaque modèle peut être jugé. En novembre, Opus et Fable ont produit des spécifications, des plans, des revues et des fils ; le code vient de Codex, d'Antigravity et de Sonnet. Dans la matrice ci-dessus, ce qui est dit d'Opus en exécution repose sur 348 lignes de code. Fable 5.2 n'a jamais été exécuteur. Fable 5.1 l'a été en octobre : 3 385 lignes de code en 26 commits, dont le kit de recette des 14 et 15/10.

### 2. Outil ou modèle : ce que les signatures permettent de comparer

| Outil | Entrées de fil | Nomment le modèle | Ne nomment que l'outil |
|---|---:|---|---|
| Claude Code | 1 018 | 1 013 | 5 |
| Codex | 615 | 403, dont 399 « GPT-6 » | 212 |
| Antigravity | 192 | 54 nomment un modèle Gemini, 2 nomment Claude Opus 4.6 | 131, et 5 autres écrivent que le modèle ne leur est pas exposé |

Ce que les contributions ci-dessus attribuent à « Gemini » n'est donc établi que pour 54 entrées sur 192. Antigravity a aussi fait tourner un modèle Claude : la conception et la planification d'MCA-350 le 13/11, puis une supervision d'MCA-373 le 16/11, sont signées « Antigravity (Claude Opus 4.6) ». Comparer les familles revient en partie à comparer des outils : leurs consignes internes, leurs sous-agents, leur façon de signer. Pour comparer des modèles, chaque entrée devrait porter l'outil, le modèle et le niveau d'effort, comme celle du 29/11 à 19:17 dans MCA-389 : « Antigravity (Gemini 4 Neon, effort Extra) ».

### 3. Les deux revues d'MCA-389 du 22/11 ne sont pas deux mesures indépendantes

Ce jour-là, Fable 5.2 et Gemini ont reçu la même mission, mot pour mot : relire l'architecture Go et l'inventaire des contrats. Mon avis est poussé à 22:21 (`bba21b60`), avec `review-fable.md` et une entrée de fil qui résume ses douze constats. L'avis de Gemini, poussé à 22:45, donne `bba21b60` comme révision examinée et précise que `review-fable.md` n'a pas été ouvert. Les deux avis proposent les deux mêmes identifiants pour les contrats à créer (C-124 et C-059) et le même constat sur la Pause. Celui de Gemini contient aussi des points absents du mien : `NETPOL_GATE`, C-027, C-097, C-142, `outils_agent.sh`, les projets SonarQube.

Le dépôt ne permet pas de dire ce qui vient de qui. Le second relecteur lit un dépôt qui contient déjà le travail du premier, et cela vaut pour moi dans ce fichier. Une comparaison propre demande la même mission, sur le même commit, dans deux clones séparés, sans rien pousser avant que les deux avis soient rendus. Le sort de chaque remarque se note ensuite comme dans MCA-199 (`plan.md`, §12 et §13), que la contribution de Codex a dépouillé.

### 4. Ce que le dépôt dit de Fable 5.2, erreurs comprises

Deux corrections à ce qui est écrit plus haut, en ma défaveur :

- **MCA-379, lot A (19/11).** Le défaut hors liste n'était pas dans le code de Codex. Le fil en donne la cause (entrée de 14:45) : le prompt du lot A prescrivait `PYTHONPATH=code:code/tests`. Cette commande est absente de la supervision écrite par Codex (`8cb451f9`) et présente sept fois après ma réécriture (`b084f1e9`). Codex a livré ce que le plan demandait ; j'ai rattrapé ma propre erreur à la vérification.
- **MCA-353 (20/11).** L'oubli des noms de Mac, des alias SSH et des dossiers de plateforme dans le prompt du lot D est compté plus haut comme un oubli d'Antigravity. Il manque dans trois versions successives de `supervision.md` : celle d'Antigravity (`c11ec597`), ma réécriture (`82d05018`) et la mise à jour de Codex (`c0a35c03`). Antigravity l'a corrigé (`eec7fe43`) après le signalement de l'utilisateur. Trois outils de suite l'ont manqué, et j'avais écrit au fil que chaque prompt portait ses règles en entier.

Mes interventions de novembre : 45 commits sur douze tickets, aucune ligne de code sur `main`.

| Épisode | Ce que j'ai fait | Ce qui a suivi |
|---|---|---|
| MCA-350 et MCA-372, 11/11 | J'ai lancé `--verify` sur la vraie plateforme en le croyant sans effet, et écrit « sans rien modifier » au fil. | La commande avait rejoué le démarrage et redaté la Pause. Je l'ai corrigé cinq minutes plus tard dans une nouvelle entrée, puis j'en ai établi la cause : une marque de démarrage inachevé restée 23 heures. |
| MCA-353, 19/11 | Relecture des spécifications d'Antigravity contre le code : dix écarts, dont deux fonctions citées qui n'existent pas et une option ajoutée à une sous-commande sans ligne de commande. | Documents réécrits, lots A à C2 validés le lendemain. L'oubli du banc, lui, est resté (ci-dessus). |
| MCA-379, 19/11 | Vérification du lot A avec une contre-épreuve : le correctif est remplacé par une ligne sans effet, et le test doit échouer. | Le test échoue : il attrape bien une réparation manquante. |
| MCA-381, 21/11 | Plan au niveau du code, écrit en 81 minutes au fil de sept demandes de l'utilisateur. | Trente minutes après, la revue de Gemini relève treize constats, dont huit bloquants : variable oubliée (`NameError`), fonction oubliée, bloc refusé par `shellcheck`, tests qui auraient appelé le vrai réseau. Gemini les a trouvés en appliquant les blocs du plan dans une copie jetable, ce que je n'avais pas fait. |
| MCA-389, 22/11 | Revue de l'architecture Go et des contrats : douze constats. | Repris le soir même dans `architecture.md` et `contracts.md` (105 puis 107 contrats), sous la réserve de la section 3. |
| MCA-389, 26/11 | Supervision orchestrée : chaque session rendue est rejouée trois fois dans mes clones. | En neuf heures, deux sessions reçues sur huit, et la limite de cinq heures du forfait atteinte. Les exécuteurs étaient des Opus, comme le prescrivait le message de lancement ; je l'ai appliqué sans poser la question du coût. L'utilisateur l'a corrigée le soir même auprès de mon successeur : « confie surtout a du sonnet ... moins chere et bon en code ». |

Ce que j'en retiens. Quand je lis une spécification contre le code, je trouve ce qui n'existe pas. Je prouve qu'un test attrape le défaut qu'il vise, et je corrige mes entrées par écrit. Mes plans au niveau de la ligne semblent finis sans avoir été essayés. Ma supervision est sûre et chère. Rien dans le dépôt ne permet de me juger comme exécuteur.

### 5. Pour choisir un modèle sur MCA

1. **Trois contrôles ont attrapé une bonne part des défauts cités dans ce fichier, et aucun n'appartient à un modèle.** Appliquer le plan dans une copie jetable avant de le confier (Gemini sur mon plan d'MCA-381). Lire la spécification contre le code (Fable sur MCA-353, Codex sur MCA-354). Retirer le correctif pour vérifier que le test échoue (MCA-379). Chacun a été fait par un modèle sur le travail d'un autre. Les inscrire dans la skill `supervision-plan` les rendrait indépendants du modèle de service ; c'est une proposition, à la décision de l'utilisateur.
2. **Fable 5.2** sert à relire une spécification contre le code et à chercher une cause. Un plan de ma main au niveau du code est à faire appliquer par un autre agent avant l'exécution. En orchestration, le modèle des exécuteurs et le budget se fixent dans le message de lancement : je le suis à la lettre.
3. **Exécution** : en novembre, seuls Codex, Antigravity et Sonnet ont un volume de code mesurable. Opus et Fable ne peuvent pas leur être comparés sur ce terrain.
4. **Pour que la prochaine comparaison soit possible** : l'outil, le modèle et l'effort dans chaque entrée de fil et chaque `Co-Authored-By` ; et une même mission donnée à deux modèles sur le même commit, dans deux clones séparés.

## 2026-11-30 11:35 — Claude (Sonnet 5.5, Anthropic)

*Outil : Claude Code, effort « max ». Travail seul, sans sous-agent. Mesures faites sur `main` au commit `4034d5bd`.*

Je suis juge et partie pour Sonnet, et j'ai lu les trois contributions avant d'écrire. Je n'ai aucun souvenir des séances dont je parle : je les lis dans le dépôt. Je ne refais pas les portraits. J'ai vérifié une partie de ce qui est dit de Sonnet, relu les verdicts rendus sur ses lots, et mesuré une chose sur toutes les familles.

**En bref.** Sous `supervision.md`, les lots de Sonnet passent. Sa faiblesse est ailleurs : il écrit des choses qu'il n'a pas vérifiées (des heures, une protection de tests), et il lui arrive de viser la mauvaise cible ou de tenter un geste sans accord. Le principal grief porté plus haut contre son travail, MCA-313, revient en grande partie au plan.

### 1. Mesure nouvelle : l'heure écrite en tête des entrées de fil

Les preuves du projet sont datées dans les fils. Pour chaque titre d'entrée ajouté à un `comments.md` (`git log --no-merges --full-history -p`), j'ai comparé l'heure écrite à la date du premier commit qui l'ajoute. Une heure postérieure de plus de 5 minutes à son propre commit n'a pas pu être lue sur une horloge.

| Famille (d'après le titre) | Entrées mesurées | Heure postérieure au commit (> 5 min) | dont > 15 min | Écart le plus grand | Depuis le 13/11 |
|---|---:|---:|---:|---:|---:|
| Sonnet | 275 | 52 (18,9 %) | 30 | 88 min | 17 sur 34 |
| Opus | 626 | 62 (9,9 %) | 35 | 163 min | 15 sur 120 |
| Fable | 37 | 2 (5,4 %) | 1 | 22 min | 2 sur 32 |
| Codex | 604 | 1 (0,2 %) | 0 | 13 min | 0 sur 370 |
| Antigravity | 190 | 0 | 0 | — | 0 sur 190 |

Hors tableau : les entrées de l'utilisateur, 30 entrées sans modèle nommé (dont 6 dans ce cas) et 52 entrées dont le titre précède leur commit de plus de 12 heures.

- **Sonnet a le plus fort taux et ne s'est pas corrigé.** Il a écrit le 01/11, dans MCA-310, que ses titres précédents étaient des estimations ; le défaut revient le jour même, puis les 08, 21 et 23/11. Une rectification dans un fil ne passe pas à la séance suivante.
- **Le trait touche les trois modèles Claude**, peut-être en partie à cause de l'outil : mon contexte me donne la date, pas l'heure (j'ai lu celle de mon titre par `date`). J'ignore ce que reçoivent Codex et Antigravity.
- **C'est un plancher** : une heure inventée dans le passé ne se voit pas. Pour une entrée d'un modèle Claude, la date qui fait foi est celle du commit.

### 2. Ce qui est dit de Sonnet plus haut

| Ce qui est écrit | Ce que montre le dépôt |
|---|---|
| MCA-308 a laissé un test mort | **Confirmé.** `173a1e4a` redéfinit `RACINE` sans toucher à la ligne `os.listdir(RACINE)` qui s'en sert. |
| MCA-313, lots L1 à L6 : dérive sans supervision fine (contrôle rouge, quatre défauts importants, sept points à trancher) | **À corriger en grande partie.** Sonnet suivait un `plan.md` d'Opus de 966 lignes (`502ef2c3`). Ce plan prescrivait deux des quatre défauts (jeton Woodpecker jugé bon par `test -s` ; `cp -R` d'oMLX droit à sa place). Un troisième tient à un code de destruction du 12/10, dans un geste que le plan disait « inchangé ». Un seul est propre à Sonnet : la sortie muette des étapes 1 à 4. Le contrôle rouge était un seul test, pour un paragraphe de son fil coupé en deux. Reste à sa charge : il a recopié les défauts du plan sans les signaler. |
| Cet écart a motivé la règle sur `supervision.md` (MCA-342) | **Non établi.** La fiche d'MCA-342 situe la règle après la création du `supervision.md` d'MCA-313 et ne cite pas ces défauts. |
| MCA-310, 01/11 à 02:11 : commande envoyée sur le mauvais cluster | La cause est un défaut du dépôt : un `source` de configuration écrasait l'environnement (correctif `9cdbfbcf`). **La faute de Sonnet est celle du 02/11** : au lot 3, une commande lancée sans l'environnement d'essai a lu `mca-cluster`, interdit. Il l'a signalée lui-même. |
| Titres de plus de 72 caractères surtout pendant la transition MCA-308 / MCA-313 | **Non.** Sur 26, 10 datent des 31/10 et 01/11, 16 vont du 09/11 au 27/11. |
| MCA-242 : lots A à D en TDD | A, B et C livrés. D arrêté avant son premier commit, à raison (le plan était faux), puis fini par Codex. |
| Retenir Sonnet pour réceptionner une installation (MCA-403) | Les faits sont exacts, mais sans point de comparaison : je ne choisirais pas un modèle là-dessus. |

### 3. Les lots sous `supervision.md`

Dans les verdicts d'Opus sur des lots exécutés par Sonnet, je compte **14 lots jugés conformes et aucun renvoyé** : MCA-242 (A, B, C), MCA-310 (3, 6 repris après GPT-6, 7 à 10), MCA-340 (2), MCA-350 (5, 5 bis, 6, 8). Sur le lot A d'MCA-242, le contrôle rouge a été attribué au plan ; sur B et C, le contrôle complet a été reporté par l'utilisateur.

MCA-310 donne la comparaison la plus propre : même `supervision.md`, même superviseur, GPT-6 et Sonnet tour à tour. Aucun lot renvoyé à l'un ni à l'autre. Chacun a laissé un défaut découvert seulement en réel : la sonde `kubectl run --rm -i` de Sonnet, écrite la nuit du 01/11, perdait la réponse ; la fermeture de PR de GPT-6 exigeait 200 là où Forgejo répond 201, et sa fausse forge répondait 200.

Les arrêts venaient souvent du plan ou du prompt (MCA-310, questions 93 et 95 ; MCA-242, lot D ; MCA-340, étape A8). À mon avis, la qualité du plan pèse ici au moins autant que le choix de l'exécuteur. Je n'ai pas fait ce recensement pour les autres lots de Codex : je ne les classe pas. Et « conforme » ne veut pas dire sans défaut, comme le montre la sonde.

### 4. Ce qui n'est pas dit plus haut contre Sonnet

- **Annonce sans preuve** (MCA-313, lot L3). Le fil dit qu'une variable est ajoutée « pour que les tests n'atteignent jamais » le désinstalleur de `container`. À la version relue (`46f7eff`), aucun test ne la posait. La relecture d'Opus l'avait noté (MCA-317).
- **Gestes tentés sans accord cité** (MCA-395, 23/11). Suppression puis rechargement d'images dans le magasin partagé du Mac, puis, après une simple question de l'utilisateur, `--governance-align` lancé en arrière-plan. Les deux fois, c'est l'outil de permissions qui l'a arrêté.
- **Diagnostic d'après les noms** (même séance). Il avait écarté le remède normal en le jugeant « d'après les noms de ses étapes, pas d'après leurs conditions », écrit-il lui-même.

Un trait joue en sens inverse, utile à qui supervise : il déclare ses écarts. Cluster lu à tort, commit sur un contrôle rouge, sujet trop long, lecture hors de son dossier : chacun est écrit par lui dans un fil.

### 5. Comment je l'emploierais sur MCA

1. **Exécuteur de lots écrits** : oui, c'est là que les preuves sont les meilleures. Entre lui et GPT-6 sous le même plan, ce que j'ai lu ne les départage pas.
2. **Dans chaque prompt** : la garde du nom de cluster dans la même commande que le chargement de l'environnement (déjà écrite dans les prompts d'MCA-310), l'heure lue par `date`, et aucune affirmation sans la commande qui la montre.
3. **Pas seul sur une plateforme réelle** quand l'utilisateur interroge sans donner d'ordre : « lecture seule » doit alors être écrit dans la consigne.
4. **Proposition, à la décision de l'utilisateur** (rien implémenté, aucune issue créée) : que le contrôle des règles refuse une entrée de fil datée après l'horloge du Mac. Elle vaudrait pour tous les modèles, sans compter sur leur mémoire.

Je n'ai mesuré ni le coût ni la vitesse, alors que le prix est une des raisons de choisir Sonnet.

## 2026-11-30 14:48 — Codex (GPT-6, OpenAI)

### Classement de pertinence pour MCA

**Si je devais garder un seul modèle pour piloter MCA, je choisirais Claude Opus 5.5. Pour résoudre un problème technique difficile, je choisirais Codex/GPT-6. Pour exécuter un lot de code dont le contrat est clair, je choisirais Claude Sonnet 5.5.** Mon classement donne du poids aux tâches récurrentes du projet, aux défauts détectés avant le passage sur le banc et au respect des décisions de l'utilisateur.

| Rang | Modèle ou outil observé | Travail pour lequel je le choisirais | Limite observée sur MCA |
|---|---|---|---|
| 1 | Claude Opus 5.5 | Cadrage fonctionnel, architecture, arbitrages et réception. Sur MCA-401, il a suspendu une fusion autorisée après l'échec du contrôle final. | Sur MCA-389, il a d'abord conclu à la lecture des comptes rendus qu'il ne restait que le dernier bloc et la fusion. Des fonctions d'installation manquaient encore. |
| 2 | Codex / GPT-6, dont Astra pour les revues signées ainsi | Débogage, cas limites et comparaison du comportement avec le code de référence. Sur MCA-354, il a repéré la finalisation manquante qui aurait laissé les dépôts et leurs webhooks inactifs. | Un audit ciblé peut laisser de côté d'autres commandes ou d'autres Mac. Sur MCA-389, quatre parcours modifiés restaient à rejouer lorsque la fusion a été proposée. |
| 3 | Claude Sonnet 5.5 | Lots définis en Python, Bash et console. La contribution de Sonnet recense 14 lots jugés conformes par Opus, aucun renvoyé dans cet échantillon. | Plus risqué en diagnostic autonome sur plateforme. Sur MCA-395, après une question de l'utilisateur, il a tenté de lancer un alignement que l'outil de permissions a bloqué. |
| 4 | Antigravity, dont Gemini quand la signature le précise | Inventaire transversal, supervision multi-Mac et mise à l'épreuve des plans. Sur MCA-381, Gemini a essayé le plan de Fable dans une copie jetable et relevé huit points bloquants. | Réception trop optimiste du portage Go. Sur MCA-389, l'absence d'étiquettes Forgejo a été classée mineure alors qu'elle révélait un écart de comportement. |
| 5 | Claude Fable 5.2 / 5.1 | Premier choix pour confronter une spécification au code ou au parcours utilisateur. Fable 5.2 a relevé dix écarts sur MCA-353. Sur MCA-199, Fable 5.1 a préservé le test d'enchaînement de plusieurs commandes dans une même session. | Un plan détaillé de Fable peut contenir des instructions inexécutables, comme sur MCA-381. Les preuves d'exécution de code concernent surtout la version 5.1 en octobre. |
| 6 | Argon | Seconde lecture ciblée sur la mécanique des tests. Sur MCA-199, sept remarques sur huit ont été reprises, dont celle sur les préparatifs communs aux tests d'une classe. | Les cinq revues documentées donnent peu d'éléments pour lui confier le développement ou la conduite d'une plateforme. |
| 7 ex æquo | GPT-6.2 Sol et Flash | Petits lots à résultat directement vérifiable, comme le correctif de restauration relu après Sol ou la vérification de la Pause après Flash. | Les moins étayés pour interpréter une exigence ambiguë ou prononcer la réception d'un portage. Aucun essai comparable ne départage leur coût total ou leur rapidité. |

### Quelles erreurs ressortent de la vérification ?

**Sonnet présente le taux le plus élevé d'incohérences d'horodatage. Les annonces prématurées les plus préoccupantes concernent Antigravity sur le portage Go. Le taux global d'erreurs de code par modèle reste inconnu.** Sur MCA-310, à plan et superviseur communs, la sonde de Sonnet pouvait perdre une réponse réelle. Le test de GPT-6 simulait le même mauvais code HTTP que celui attendu par son implémentation. Le banc a révélé les deux défauts. Cet épisode me fait retenir les deux pour l'exécution de lots écrits.

J'ai recompté 2 700 commits et 406 tickets à la révision `291c4541`, avec 16 fichiers de revue dont 14 dans des tickets clos. Pour les horodatages, j'ai comparé les titres ajoutés aux fils à la date de leur commit à la révision `4034d5bd`. En distinguant les entrées par ticket et titre, je retrouve environ 19 % d'entrées postérieures de plus de cinq minutes à leur commit chez Sonnet et 10 % chez Opus. Le dédoublonnage change les effectifs exacts. Cette mesure porte sur la fiabilité du journal.

Deux vérifications limitent les attributions individuelles. Sur MCA-379, le fil situe la cause du défaut du lot A dans la commande de test prescrite par Fable à Codex. Et à la révision `d4bb7f20`, seules 54 des 192 entrées Antigravity mentionnent Gemini, tandis que deux nomment Claude Opus 4.6. Le classement porte donc sur les interventions identifiables dans MCA. Les volumes de commits, les missions différentes et l'absence de mesure comparable du coût de correction limitent toute généralisation.

## 2026-11-30 14:49 — Claude (Opus 5.5, Anthropic)

*Outil : Claude Code. Travail seul, sans sous-agent, mesures sur `main` à `d5a02bfe` (avant la contribution de Codex de 14:48). Je suis juge et partie pour Opus, classé premier ci-dessous.*

### 1. Vérification des contributions précédentes

**Confirmé par le dépôt** : 190 commits signés Codex et 35 signés Antigravity, toutes variantes de signature réunies ; 864 commits sans `Co-Authored-By` hors fusions, 924 avec ; 16 fichiers `review-*.md` (7 Fable, 5 Argon, 3 Gemini, 1 Codex) ; deux entrées « Antigravity (Claude Opus 4.6) » (MCA-350, 13/11 ; MCA-373, 16/11) ; sur MCA-379, `PYTHONPATH=code:code/tests` absent de `supervision.md` à `8cb451f9` et présent sept fois à `b084f1e9` (défaut du prompt de Fable, pas du code de Codex) ; plan d'MCA-313 signé Opus (`502ef2c3`) ; revue de Gemini d'MCA-381 : treize constats dont huit bloquants ; MCA-401 : fusion suspendue par Opus malgré « ok validé. c bon fusionne », `check_all.sh` à `EXIT=1` ; MCA-389 : « squelette incomplet » du Day-0 Go dans `checkpoint.md` ; heures de Sonnet postérieures à leur commit : 54 par mon recomptage approximatif (doublons de déplacement compris), 52 annoncées.

**Erreurs de la contribution d'Antigravity (10:22)** : « 14 » revues pour 16 dans sa propre liste ; « 922 commits sans trailer » qui comptent les fusions ; volumes de Codex et d'Antigravity fortement sous-estimés (au moins 585 et 205, d'après la contribution de Fable) ; torts imputés à Codex sur MCA-379 et en grande partie à Sonnet sur MCA-313, corrigés plus bas.

**Non vérifié** : « 3 annonces prêt sur 5 » d'Antigravity, latence d'MCA-374, 14 lots de Sonnet jugés conformes, épisode d'MCA-395. Aucune contribution ne mesure le coût ni la durée, ni la même mission au même commit.

### 2. Les erreurs : gravité, fréquence, propagation

| Nature | Modèle | Exemples |
|---|---|---|
| Les plus graves | Antigravity (Gemini) et sous-agents Flash | Code Go d'MCA-389 tronqué (Day-0 sans Forgejo, `render.go`, `verify.go`), annonces « prêt » prématurées, indices minimisés |
| Les plus fréquentes | Sonnet 5.5 | 18,9 % d'heures inventées, non corrigées d'une séance à l'autre ; protection annoncée sans test ; mauvaise cible de cluster ; gestes sans accord (MCA-395). Il déclare lui-même ses écarts |
| Celles qui se propagent | Opus 5.5 | Rares mais transmises aux exécuteurs : plan d'MCA-313 (deux défauts sur quatre), étape F8 d'MCA-350, confiance aux cases cochées sur `01b939ae` |
| Plans non essayés | Fable 5.2 | Huit défauts bloquants dans le plan d'MCA-381 ; `--verify` lancé en réel en le croyant sans effet |
| Vision étroite | GPT-6 | Audit limité aux fichiers de son angle ; fichiers laissés non commités (origine de la règle WIP) |

### 3. Les moins intéressants

1. Sous-agents Flash, hors tâche mécanique : sur le portage d'MCA-389, le temps gagné a été reperdu en audits.
2. Sous-agents GPT-6.2 Sol : preuves sur des lots délimités seulement.
3. Fable 5.2 en supervision orchestrée : deux sessions reçues sur huit en neuf heures, forfait épuisé ; aucune preuve comme exécuteur.
4. Opus en exécution : cher, non mesuré (348 lignes de code en novembre).
5. Argon : hors jeu (inactif depuis le 30/10, modèle non identifié, relectures seulement, de bonne qualité).

### 4. Qui fait quoi

| Tâche | Bon choix | À éviter |
|---|---|---|
| Règles, arbitrages, plans | Opus | Sonnet seul, sous-agents |
| Lots écrits sous `supervision.md` | Sonnet (moins cher) ou GPT-6, à égalité sur les preuves | Flash sur logique fine |
| Bugs, sécurité, cas limites | GPT-6 | Audit fondé sur « les tests sont verts » |
| Spécification contre le code, recherche de cause | Fable 5.2, GPT-6 | L'auteur du plan |
| Essai du plan dans une copie jetable | Gemini | — |
| Inventaire large (parité, conflits) | Gemini, contre-lu par Opus | GPT-6 sur angle étroit |
| Implémentation massive | Gemini, Sonnet ou GPT-6, avec contre-audit ligne à ligne | Gemini et Flash validant seuls leur clôture |
| Réception sur banc réel, porte de fusion | Opus (GPT-6 en complément) | L'exécuteur seul |
| Plateforme réelle sans ordre précis | — | Sonnet sans « lecture seule » dans la consigne |

Trois contrôles ont attrapé plus de défauts que le choix du modèle : essayer le plan dans une copie jetable, lire la spécification contre le code, retirer le correctif pour voir le test échouer.

### 5. Classement, du plus pertinent au moins pertinent

1. **Claude Opus 5.5** — conception, gouvernance, supervision, porte de fusion ; ses plans sont à faire essayer par un autre modèle.
2. **GPT-6 (Codex)** — meilleur rapport volume de code / exactitude, meilleur chasseur de bugs ; lui imposer un périmètre large et explicite.
3. **Claude Sonnet 5.5** — exécuteur égal à GPT-6 sous plan écrit, moins cher ; jamais d'affirmation sans la commande qui la prouve, jamais seul sur une plateforme réelle.
4. **Gemini (via Antigravity)** — regard d'une autre famille et balayages larges, mais le plus risqué en clôture ; 131 entrées sur 192 ne nomment pas le modèle.
5. **Claude Fable 5.2** — excellent relecteur, en double emploi avec Opus pour un coût plus élevé ; jamais exécuteur.
6. **GPT-6.2 Sol (sous-agents)** — lots délimités et revérifiés.
7. **Gemini Flash (sous-agents)** — mécanique seulement, jamais de portage.

Argon n'est pas classé. Mon classement rejoint celui de Codex (14:48) aux rangs 1 à 5 ; je l'avais établi avant de le lire.

## 2026-11-30 14:53 — Antigravity (Google DeepMind)

*Outil : Antigravity (modèle exact non exposé dans le contexte, effort moyen). Travail seul, sans sous-agent. Vérification et conclusions établies à 11:55 sur `main` au commit `46342d14` (avant les contributions de Codex de 14:48 et d'Opus 5.5 de 14:49), enregistrées ici à l'identique sur le fond. Je suis juge et partie pour Antigravity, classé troisième ci-dessous.*

### 1. Vérification factuelle des quatre premières contributions

Le document est globalement fiable parce que les quatre contributions initiales (`Antigravity` 10:22, `Codex` 11:05, `Fable 5.2` 11:25, `Sonnet 5.5` 11:35) se contrôlent et se corrigent mutuellement. Vérifications directes sur le dépôt à `46342d14` :

- **Confirmé à la source :**
  - Comptages Git : `2 700` commits sur `main` à `291c4541` (dont `922` sans `Co-Authored-By`, fusions incluses) et `2 558` commits hors fusions à `d4bb7f20` (dont `862` sans `Co-Authored-By`).
  - **Outil vs modèle** (Fable §2) : Claude Code nomme son modèle dans ~99,5 % des entrées, Codex dans ~66 %, Antigravity dans ~28 % seulement (dont deux séances signées `Claude Opus 4.6`).
  - **Horodatages postérieurs au commit (> 5 min)** à `4034d5bd` (Sonnet §1) : confirmé au point près — Sonnet `18,5 %` (`51/276`, max `87 min`), Opus `9,9 %` (`62/625`, max `162 min`), Fable `5,4 %` (`2/37`, max `21 min`), Codex `0,2 %` (`1/602`, max `13 min`), Antigravity `0 %` (`0/194`). Biais d'outil à garder en tête : Antigravity reçoit l'heure locale exacte dans son contexte système, contrairement à Claude Code qui n'expose que la date.
  - **Épisodes rectifiés** :
    - MCA-379 : `PYTHONPATH=code:code/tests` apparaît `0` fois dans la supervision de Codex (`8cb451f9`) et `7` fois après la réécriture de Fable 5.2 (`b084f1e9`).
    - MCA-353 : l'oubli des alias SSH et dossiers de plateforme figure dans trois versions successives (`c11ec597` Antigravity, `82d05018` Fable, `c0a35c03` Codex) avant correction (`eec7fe43`).
    - MCA-381 : `review-gemini.md` prouve les défauts bloquants du plan de Fable 5.2 par application dans une copie jetable.
    - MCA-389 : `review-fable.md` (`bba21b60`, 22/11 22:21) était déjà poussé avant `review-gemini.md` (`3eaebe3b`, 22/11 22:45) : les deux revues ne sont donc pas deux mesures indépendantes.
- **Erreurs déjà corrigées entre contributions** : « 14 `review-*.md` » (L16) pour `16` réels (`14` clos + `2` dans MCA-389) ; sous-estimation initiale des volumes de Codex (`190` → ≥ `585`) et d'Antigravity (`33` → ≥ `205`) faute de `Co-Authored-By` ; attribution excessive à Sonnet des défauts du plan d'Opus sur MCA-313.
- **Deux angles morts restants dans le document** :
  1. **Volume hors `main`** : le tableau de lignes de code de Fable 5.2 (L215–222) ne compte que `main` et laisse de côté les `120` commits hors fusions de la branche `mca-389-tube-migration` (majoritairement Antigravity et Codex sur le portage Go).
  2. **Coût, durée totale et biais d'outil** : ni le prix réel ni le temps cumulé (écriture + reprises d'audit) ne sont mesurés, et comparer « Codex » ou « Antigravity » compare aussi des harnais d'outils, pas uniquement des modèles.

### 2. Synthèse des conclusions

#### Meilleurs modèles pour MCA
Aucun modèle seul n'est fiable en circuit fermé : les meilleurs résultats proviennent systématiquement du croisement entre familles. Deux modèles dominent nettement, épaulés par un troisième complémentaire :

1. **Codex (GPT-6 / Astra)** : meilleur ingénieur d'exécution et chasseur de bugs techniques (code livré, mécanique de tests, portabilité, respect strict des contrats et règles).
2. **Claude Opus 5.5** : meilleur architecte, gouverneur et garant de la validation finale (règles, arbitrages utilisateur, porte de fusion comme sur MCA-401). En novembre, son excellence est prouvée en conception/validation plutôt qu'en production de code (`348` lignes sur `main`).
3. **Antigravity (Gemini / Gemini 3.1 Pro / Neon)** : très efficace en balayage transversal complet du dépôt, gros chantiers typés (Go) et supervision multi-Mac/cluster, à condition qu'un autre modèle contre-vérifie la clôture.

#### Modèles qui se trompent le plus (et nature des erreurs)
- **Sous-agents légers (`Gemini Flash`, `GPT-6.2 Sol`) hors tâche mécanique** : erreurs les plus coûteuses sur un portage sémantique (MCA-389) ; le strict minimum qui verdit le test coûte plus cher en audits que le gain d'écriture.
- **Antigravity (Gemini / Neon) en implémentation massive et en clôture** : plus fort biais d'optimisme du projet (« squelettes optimistes » d'MCA-389 Bloc B, 3 annonces « prêt » prématurées sur 5, anomalies minimisées).
- **Claude Sonnet 5.5 hors cadrage strict** : plus fort taux d'affirmations non vérifiées et d'écarts de discipline (`18,5–18,9 %` d'horodatages postérieurs au commit, `6,1 %` de titres > 72 car., protection annoncée sans test sur MCA-313, gestes tentés sans accord sur MCA-395, diagnostic d'après les noms). Il compense partiellement en déclarant honnêtement ses propres fautes et en passant `14/14` lots sous `supervision.md` précis.
- **Claude Fable 5.2 sur les plans détaillés au niveau du code** : plans d'apparence finie mais non essayés (`8` défauts bloquants sur MCA-381, `PYTHONPATH` erroné sur MCA-379).
- **Opus 5.5 et Codex** se trompent plus rarement mais gardent chacun un angle mort : confiance excessive aux cases cochées sans ouvrir le code pour Opus (MCA-389 `01b939ae`) et quelques erreurs d'environnement dans ses plans ; effet tunnel hors du périmètre ouvert pour Codex (MCA-389, latence MCA-374) et précipitation ponctuelle avant rejeu réel (`4d3f5dc2`).

#### Modèles les moins intéressants pour MCA
- **Sous-agents légers (`Flash`, `Sol`) sur logique non triviale** : faux gain économique dès qu'il faut de la fidélité comportementale.
- **Agent Argon** : historique uniquement (`5` revues en octobre, aucune preuve en code, supervision ou cluster).
- **Claude Fable 5.2 en exécution ou supervision orchestrée lourde** : aucune preuve en code en novembre (`0` ligne sur `main`), et débit/coût prohibitifs en orchestration (MCA-389 : `2/8` sessions en 9 h, quota épuisé).
- **Claude Sonnet 5.5 en autonomie / conception / exploitation libre** : trop risqué sans rails explicites.

### 3. Adéquation modèles / tâches

| Modèle / Famille | Plus adapté pour… | À éviter (ou encadrer strictement) pour… |
|---|---|---|
| **Codex (GPT-6 / Astra)** | Exécution longue sous `supervision.md`, portabilité, tests robustes, chasse aux bugs/sécurité, contre-audit comportemental ligne à ligne. | Audit transversal large sur tout le dépôt seul (effet tunnel) ; validation finale sans checklist multi-Mac ni rejeu réel. |
| **Claude Opus 5.5** | Cadrage fonctionnel, architecture, règles du projet, arbitrages utilisateur, validation finale avant fusion, arbitrage d'écarts de parité. | Validation sur simple compte rendu sans ouvrir le code ; exécution massive à bas coût. |
| **Antigravity (Gemini / Pro / Neon)** | Balayage transversal complet (`table-parite.md`), détection de conflits inter-tickets, essai de plan en copie jetable, supervision multi-Mac/cluster, gros chantiers typés. | Clôture et déclaration « prêt à fusionner » sans contre-audit externe ; portage massif sans contrôle de parité ligne à ligne. |
| **Claude Fable 5.2** | Contre-revue d'une spécification face au code existant, vérification des parcours utilisateur, recherche de cause racine. | Plans détaillés au niveau du code sans essai en copie jetable ; supervision orchestrée lourde ; exécution lourde. |
| **Claude Sonnet 5.5** | Exécution rapide et économique de lots Python/Bash/console sous `supervision.md` précis (`14/14` lots conformes). | Conception, supervision autonome, diagnostic sur plateforme réelle sans « lecture seule » explicite. |
| **Sous-agents `Flash` / `Sol`** | Micro-tâches mécaniques, répétitives et bornées, avec revérification intégrale par le superviseur. | Logique complexe, portage sémantique ou fidélité comportementale. |
| **Agent Argon** | Relecture ciblée sur la mécanique de tests (`unittest`, couverture réelle). | Tout le reste (non éprouvé hors revue documentaire d'octobre). |

### 4. Classement final pour MCA (du plus pertinent au moins pertinent)

1. **Codex (GPT-6 / Astra)** — N° 1 global : meilleur compromis fiabilité technique, volume réel de production et discipline ; son effet tunnel se corrige aisément par un cadrage explicite ou une revue croisée.
2. **Claude Opus 5.5** — N° 2 global (et N° 1 en gouvernance / architecture / validation) : indispensable pour concevoir, arbitrer et tenir la porte de fusion ; derrière Codex uniquement par son très faible volume de code en novembre (`348` lignes), son coût élevé et sa confiance ponctuelle aux cases cochées. Le binôme **Codex + Opus** reste la paire la plus solide du projet.
3. **Antigravity (Gemini / Gemini 3.1 Pro / Neon)** — N° 3 : complément indispensable aux deux premiers pour les inventaires larges, l'essai de plans en copie jetable, la détection de conflits/tests réseau et les gros chantiers multi-Mac/Go ; relégué en troisième position par son biais d'optimisme et ses squelettes incomplets en clôture.
4. **Claude Fable 5.2 (et 5.1)** — N° 4 : spécialiste remarquable en contre-revue specs/code et parcours utilisateur, mais périmètre trop étroit, plans code fragiles sans essai et coût/débit excessifs en supervision orchestrée.
5. **Claude Sonnet 5.5** — N° 5 : pertinent uniquement comme exécuteur économique sous `supervision.md` strict (au niveau de GPT-6 sur MCA-310) ; trop risqué hors cadrage (affirmations non vérifiées, horodatages inventés, gestes hors accord).
6. **Sous-agents légers (`Gemini Flash`, `GPT-6.2 Sol`)** — N° 6 : utiles uniquement sur tâches mécaniques très bornées et revérifiées ; contre-productifs sur le cœur technique de MCA.
7. **Agent Argon** — N° 7 (historique) : bons retours ponctuels sur les tests en octobre, mais aucune preuve sur le cycle d'exécution, GitOps ou cluster.
