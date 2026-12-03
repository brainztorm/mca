# MCA face à GitLab : comparatif des fonctionnalités, manques classés et plan d'implémentation du top 5

> **Note d'état (29/10/2026, T90)** : depuis la rédaction, **la sécurité d'abord dans l'ordre de passage** est réalisée (D24, T85 : une PR de sécurité passe avant toutes les autres PR du projet ; D29, T89 : reconnue par son étiquette `security`, posée aussi par la CI), ainsi qu'**une PR tout de suite pour toute faille corrigeable**, bibliothèques indirectes comprises (D25 = C, T91). La ligne « Priorisation … File par ordre d'arrivée » et le rang 3 de la feuille de route sont donc à lire comme : il reste la **gravité** des failles (CVSS, EPSS, KEV) et les **délais cibles** (RF-1).

> **À quoi sert ce document.** Comparer ce que fait MCA — une chaîne CI/CD locale qui assure, de bout en bout et sans intervention,
> le maintien en condition opérationnelle et de sécurité (MCO/MCS) d'applications — avec ce que GitLab a annoncé dans le même domaine,
> de la version 18.8 (janvier 2026) à la version 19.5 (octobre 2026). Le document en tire la liste des fonctionnalités qui manquent à MCA,
> **classées de la plus utile à la moins utile pour une entreprise qui fabrique des logiciels**, puis détaille ce qu'il faudrait
> implémenter pour les **cinq premières**.
>
> **Statut : étude, aucune décision.** Rien de ce qui est proposé ici n'est décidé ni planifié. Une décision absente du registre
> `ARCHITECTURE_ET_DECISIONS.md` §4 n'est pas prise (`AGENTS.md` §6.0). Les « points à arbitrer » de la partie 5 deviendront des fiches
> `Dxx` au format d'`AGENTS.md` §7 quand l'utilisateur voudra lancer un chantier.
>
> **État de ce document : 21/10/2026.** GitLab 19.5 (publiée le 15/10/2026). MCA au commit `dc25565` (phase 1 ; `./check_all.sh` vert, 322 tests).
>
> Légende : **[Vérifié]** lu dans le code d'MCA ou dans la documentation officielle de GitLab · **[Hypothèse]** à confirmer par un essai.
> Les références `fichier:ligne` renvoient au code d'MCA ; les sources GitLab sont listées en partie 8.

**Comment lire.** Pressé : la partie 0 (une page). Décider de la suite : parties 4 (classement) et 6 (ordre de réalisation). Préparer un
chantier : la fiche correspondante de la partie 5. Vérifier une affirmation : la partie 3 (preuve dans chaque ligne) et la partie 8 (sources).

---

## 0. En bref

1. **GitLab a annoncé en 2026 la boucle même d'MCA.** Depuis la 19.2 (juillet 2026), GitLab ouvre automatiquement une demande de fusion
   qui monte une dépendance vulnérable vers sa version corrigée ; si la montée de version casse le pipeline, un agent d'IA corrige le code dans
   la même demande de fusion et relance le pipeline. C'est en bêta, réservé à l'édition Ultimate, et la partie IA consomme des crédits GitLab.
   Un acteur majeur valide ainsi l'idée d'MCA ; la différence est dans la philosophie.
2. **Ce qu'MCA fait et que GitLab ne fait pas.** MCA va **jusqu'à la production sans humain**. Il contrôle le code de l'IA par des
   règles déterministes, exige une préproduction qui démarre, promeut la même image et revient en arrière tout seul. L'IA est locale et
   gratuite. GitLab, lui, fait toujours approuver ses MR de remédiation par un humain (« rien n'est fusionné de manière autonome »).
3. **Ce qui manque surtout à MCA** : la **largeur** (un seul écosystème, npm, contre neuf chez GitLab ; rien sur les images de conteneur)
   et le **discernement** (aucune notion de gravité ni d'exploitation active, aucun délai de maturité des nouvelles versions). Viennent ensuite
   l'**information de l'équipe** et l'**approbation humaine en option**.
4. **Top 5** (détail en partie 5 ; effort = ordre de grandeur pour un agent d'IA qui travaille selon `AGENTS.md`, hors recette de l'utilisateur) :

| Rang | Fonctionnalité | En une phrase | Effort |
|---|---|---|---|
| 1 | Plusieurs langages | Protéger aussi les projets Java, Python, Go, .NET… (GitLab : neuf écosystèmes) | ≈ 2 à 3 semaines pour le premier langage, puis ≈ 1 semaine par langage |
| 2 | Images de conteneur | Voir et corriger les failles des paquets système de l'image qui tourne réellement, garder l'image de base à jour | ≈ 2 semaines |
| 3 | Priorisation et délais (RF-1) | Les failles activement exploitées et critiques d'abord, avec un délai cible et une alerte de retard | ≈ 1,5 semaine |
| 4 | Chaîne d'approvisionnement | Délai de maturité des nouvelles versions, blocage des paquets malveillants, nomenclature (SBOM) et signature de chaque version | ≈ 2 semaines, dont 3 à 4 jours pour les deux premiers volets |
| 5 | Notification de l'équipe (RF-2) | Prévenir les bonnes personnes, par courriel ou messagerie, quand la chaîne a besoin d'un humain | ≈ 1 semaine |

5. **Ordre de réalisation conseillé** (partie 6) : commencer par les gains rapides — notifications, puis délai de maturité et paquets
   malveillants (quelques jours chacun) —, puis priorisation, images, langages. Le classement dit ce qui compte le plus ; l'ordre tient compte
   de l'effort et des dépendances entre chantiers.

---

## 1. Périmètre, sources et méthode de classement

**Comparé** : les annonces de GitLab 18.8 à 19.5 dans sept domaines qui recouvrent ce que fait MCA — mises à jour de dépendances et
remédiation, réparation par l'IA, gestion des vulnérabilités, images de conteneur et chaîne d'approvisionnement, fusion et déploiement,
gouvernance de l'IA, information et pilotage.

**Hors comparaison** : les outils de développement assistés par l'IA (Duo CLI et sa commande `/goal`, chat agentique, extensions d'éditeur,
serveur MCP, agent de planification), la gestion des tickets et du wiki, la facturation des crédits. Utiles, mais sans rapport avec le
maintien en condition de sécurité.

**Sources** : notes de version officielles de GitLab (`docs.gitlab.com/releases/…`), documentation produit, blog et communiqués de GitLab
(partie 8). Pour MCA : le code et les documents du dépôt, avec `fichier:ligne`. Les fonctionnalités de GitLab ont été **lues, pas
essayées**.

**Critères de classement** (dans cet ordre) :
1. **Adoption** : sans la fonctionnalité, une entreprise peut-elle mettre la chaîne sur son parc ?
2. **Risque réel** : temps d'exposition aux failles exploitées, couverture de ce qui tourne réellement en production.
3. **Obligation réglementaire** (ci-dessous).
4. **Utilité quotidienne** pour les équipes de développement et d'exploitation.
5. **Effort** dans l'architecture d'MCA : à importance égale, le moins coûteux passe devant.

**Contexte réglementaire européen (Cyber Resilience Act, CRA).** Depuis le **11 septembre 2026**, un fabricant de produits comportant des
éléments numériques doit signaler les **vulnérabilités activement exploitées** de ses produits : alerte précoce sous 24 h, notification
sous 72 h, rapport final au plus tard 14 jours après la mise à disposition d'un correctif. À partir du **11 décembre 2027**, les autres
obligations s'appliquent, dont l'identification et la
documentation des composants, notamment par une **nomenclature logicielle (SBOM)**. Ces deux échéances pèsent sur les rangs 3 et 4.

---

## 2. La même boucle, deux philosophies

| Étape | MCA | GitLab 19.x |
|---|---|---|
| Détection d'une faille dans une dépendance | Renovate (alertes OSV, toutes les 15 min), porte OSV dans chaque pipeline, scan de la production toutes les 6 h | Analyse des dépendances par SBOM (GA 19.0), rescan continu à la publication d'un avis, sans pipeline (Ultimate) |
| Proposition du correctif | Renovate ouvre une PR étiquetée `security` ; maintenance quotidienne des dépendances transitives | Auto-remédiation : MR vers la version corrigée la plus proche, ouverte par un compte de service (bêta 19.2, Ultimate) |
| La montée de version casse les tests | L'IA locale (OpenHands + oMLX) répare, commite et pousse ; jusqu'à 3 tentatives ; CI rejouée | « Agentic Breaking Change Resolution » : l'agent lit les erreurs, les notes de version et l'usage du paquet, commite dans la même MR, relance ; s'arrête et publie ses conclusions s'il échoue (bêta 19.2, crédits) |
| Contrôle du code de l'IA | Déterministe : chemins autorisés, aucun test touché ni neutralisé, aucune dépendance ajoutée ni rétrogradée, aucun secret | Revue humaine obligatoire, approbations existantes |
| Contrôles de sécurité | OSV (absolu pour un humain, progressif pour Renovate), SonarQube (0 bug, 0 vulnérabilité) | Gamme Ultimate (SAST, secrets, dépendances, conteneurs, DAST…) et politiques d'approbation |
| Vérification que l'application démarre | Préproduction éphémère qui doit démarrer et répondre | Review apps et environnements, à écrire dans le pipeline du projet |
| Fusion | Le contrôleur seul, fast-forward, sans humain | Un humain approuve ; fusion automatique possible ensuite |
| Déploiement | Le même digest est promu en production par GitOps (Argo CD) | Défini par le pipeline du projet |
| Retour arrière | Automatique si l'application ne démarre pas ; projet arrêté ; correction redéployée à la reprise | « Auto Rollback » sur alerte critique (Ultimate) |
| Information | Commentaires de PR, étiquettes, issue « dette de sécurité », `--verify` ; aucune notification externe | Rapport de vulnérabilités, tableaux de bord, notifications, webhooks, Slack (expérience) |
| Coût et données | Local, gratuit ; le code ne quitte pas la machine | Ultimate + crédits ; modèles gérés par GitLab ou auto-hébergés |

**Ce que ça veut dire.** GitLab vise une entreprise qui garde un humain dans chaque fusion et achète la largeur (tous les langages, tous les
scanners). MCA vise le délai : **≈ 6 minutes de la faille à la production, sans intervention** (recette réelle, `README.md`). Les deux
approches se complètent : MCA gagnerait à offrir la largeur de GitLab **et** une approbation humaine en option, sans renoncer à son
mode automatique.

---

## 3. Comparatif détaillé par domaine

Colonne « Écart » : *MCA en avance* · *équivalent* · *partiel* (MCA en fait une partie) · *manquant*.

### 3.1 Mises à jour de dépendances et remédiation

| Capacité | GitLab | MCA aujourd'hui (preuve) | Écart |
|---|---|---|---|
| PR de correctif d'une dépendance vulnérable | Auto-remédiation des dépendances : expérience en 19.0 (Ruby seul, 3 MR au plus), bêta en 19.2, Ultimate | Renovate, alertes OSV : PR `security` au passage suivant (15 min) [Vérifié] `mca-init-day0-kiac_mca.sh:1523-1524` | équivalent |
| Langages couverts | 9 écosystèmes : Bundler, Maven, Gradle, pip/pipenv/poetry/setuptools/uv, npm/yarn/pnpm/bun, Go et Cargo (19.3), NuGet (19.4), Pub (19.5) | **npm seul** [Vérifié] : `PROFILE_IMAGES = {"node": …}` (`mca_core.py:525`), `enabledManagers: ["npm"]` (`mca-init-day0-kiac_mca.sh:1521`), écosystème `npm` en dur dans le scan de production (`mca_controller.py:1612`) | **manquant** |
| Seuil de gravité | Profil : gravité ≥ high par défaut | Toute faille connue d'une dépendance directe (R1) | choix différent ; MCA est plus large mais ignore la gravité (§3.3) |
| Délai de maturité des nouvelles versions | Versions corrigées publiées depuis moins de 7 jours exclues par défaut | **Aucun** : pas de `minimumReleaseAge` dans la configuration Renovate [Vérifié] `mca-init-day0-kiac_mca.sh:1518-1534` | **manquant** (à arbitrer avec R1) |
| Montées de version majeures | Seulement si la résolution agentique est activée | L'IA tente les montées majeures de sécurité (D01) | MCA en avance |
| Volume | 10 MR ouvertes par projet ; 3 failles traitées à la fois, une par pipeline | 2 PR Renovate à la fois (`prConcurrentLimit: 2`, l. 1532), montées non majeures groupées en une PR ; une préproduction à la fois | équivalent (plafonds différents) |
| Dépendances transitives | Non précisé par la documentation (seul le « chemin de montée non cassant le plus proche » est décrit) | PR quotidienne de maintenance du fichier de verrouillage (R8) | non comparable |
| Paquets malveillants | Avis `GLAM-` dans l'analyse des dépendances (bêta 19.4) et dans le rescan continu (GA 19.5), toujours de gravité critique | Rien d'explicite. Les avis `MAL-` d'OpenSSF sont publiés dans OSV : la porte absolue les bloque probablement [Hypothèse, jamais testé]. Installation sans scripts : `npm ci --ignore-scripts` (contrat), `ignoreScripts: true` (Renovate) [Vérifié] | partiel |
| Branches de version maintenues | Suivi des vulnérabilités sur les branches autres que la branche par défaut (bêta 19.2, GA 19.5) | `default_branch` seulement | manquant |

### 3.2 Réparation par l'IA

| Capacité | GitLab | MCA aujourd'hui (preuve) | Écart |
|---|---|---|---|
| Tests cassés par une montée de version | Résolution agentique des changements cassants (bêta 19.2, Ultimate, crédits) | Réparation automatique (OpenHands + oMLX), 3 tentatives au plus, commit qui explique quoi et pourquoi, CI rejouée (R2 ; prouvé en réel par le Quick Start UAT) | équivalent ; MCA va jusqu'à la production |
| Contexte donné à l'IA | Journaux du pipeline, notes de version (changelog) de la dépendance, usage du paquet dans le code, recherche web (option) | Extrait de l'échec, code, chemins autorisés ; **pas de notes de version** [Vérifié] `mca/workers/run_repair.py` | partiel |
| Pipeline en échec, en général | « Fix CI/CD Pipeline Flow » : GA en 18.8, **déclenchement manuel seulement** ; suggestions sur la MR ou nouvelle MR ; simple commentaire si l'échec touche la sécurité ; lit les 150 derniers Kio des journaux | Classement déterministe de l'échec : `infra` rejoué, `code` et `quality` réparés, `security` et `policy` escaladés (`mca_core.classify_failure`) ; réparation automatique | MCA en avance |
| Contrôle du code produit par l'IA | Revue humaine ; approbation des outils (bêta 19.1), contrôle des serveurs MCP (19.4) ; consignes `AGENTS.md` « non garanties » | Contrôle déterministe avant tout commit : chemins, tests ni touchés ni neutralisés, aucune dépendance ajoutée ni rétrogradée, aucun secret, diff obsolète refusé [Vérifié] `validate_and_publish`, `mca_controller.py:1179-1196` | MCA en avance |
| Failles du code déjà présent | « Agentic SAST Vulnerability Resolution » (GA 18.11) après tri des faux positifs (GA 18.10) ; traitement en masse (19.3) ; branches suivies (19.5) | Défauts Sonar corrigés par l'IA dans la PR qui les introduit (classe `quality`) ; ceux de `main` sont seulement listés dans l'issue de dette [Vérifié] `quality_debt`, `mca_controller.py:2245` | partiel |
| Tri des faux positifs | SAST (GA 18.10), secrets (GA 19.1), avec score de confiance | Aucun : le verdict de Sonar fait foi | manquant (secondaire) |
| Conflits de fusion | Résolution par l'IA, commitée sur la branche source (GA 19.3) | PR de robot : attente de la recréation par Renovate (T16, T28) ; PR humaine : escalade | partiel |
| Revue de code par l'IA | « Code Review Flow » (relectures de suivi : 19.5), « Security Review Flow » pour la logique métier (bêta 19.2) | Rien | manquant |
| Modèles | Modèles de pointe gérés par GitLab ; modèles auto-hébergés servis par vLLM (GLM, Kimi, MiniMax, Mistral : 19.0, 19.4) ; choix du modèle par flux (19.4) | Un modèle local, `Qwen3.5-9B-MLX-4bit` (`mca.env`) ; secours par une IA externe demandé (RF-4), non spécifié | partiel |

### 3.3 Analyse de sécurité et gestion des vulnérabilités

| Capacité | GitLab | MCA aujourd'hui (preuve) | Écart |
|---|---|---|---|
| Nouvel avis sur une version déjà en production | Rescan continu (« Continuous Vulnerability Scanning », Ultimate) : dépendances et conteneurs de la branche par défaut, sans pipeline | Scan de la production toutes les 6 h contre OSV [Vérifié] `scan_production`, `mca_controller.py:1595` | équivalent (périodique plutôt qu'à la publication) |
| Ce qui tourne réellement | Analyse des images en service dans Kubernetes (Trivy, quotidienne ou hebdomadaire, Ultimate) | Le scan lit le fichier de verrouillage de `main`, pas l'image déployée (`ARCHITECTURE_ET_DECISIONS.md` §5) | **manquant** |
| Gravité et exploitation | Gravité, EPSS (GA 17.7), catalogue KEV des failles exploitées (17.7), atteignabilité (17.11), composant de priorisation (expérience) | **Aucune** : une faille est `{id, package, version, fixed}` [Vérifié] `osv_findings`, `mca_core.py:960-976` ; file d'attente par ordre d'arrivée [Vérifié] `/api/preview`, `mca_controller.py:882` | **manquant** (RF-1) |
| Tri automatique | Politiques de gestion : résolution automatique (GA 17.9), écartement automatique (GA 18.10), changement de gravité (GA 19.0) ; profils « tri et remédiation » prudent, standard ou proactif (19.4) ; agent « Security Analyst » (GA 18.8) | Exceptions avec raison et date d'expiration (`allowed_vulnerabilities`), qui restent visibles dans la dette (T33) | partiel |
| Échéances de correction | API d'échéances (19.4) ; entonnoir de remédiation à 30, 60 ou 90 jours (19.3) | Une seule règle : correctif disponible depuis plus de 24 h = prioritaire, affichée [Vérifié] `overdue_fixable`, `mca_controller.py:1661` | partiel |
| Tableaux de bord | Rapport de vulnérabilités ; tableaux de bord de groupe et d'organisation (bêta 19.4 : tendances, CWE, âge des failles, score de risque) ; inventaire de couverture des scanners (19.4) | Issue « dette de sécurité » par dépôt, `--verify`, `/api/state`, `./acceptance_mca.sh status` | partiel |
| Analyse du code (SAST) | SAST avancé (Kotlin, Dart, Scala en 19.4 ; iOS en bêta 19.3) | SonarQube Community : porte « 0 bug, 0 vulnérabilité », projet éphémère par PR | équivalent pour JavaScript |
| Secrets | Blocage au push ; analyse de tous les commits poussés sur la branche par défaut (19.3) ; nouveau moteur (bêta 19.3) ; faux positifs (GA 19.1) ; révocation automatique des jetons fuités (19.4) | Diffs de l'IA seulement (`scan_secrets`, l. 1190) ; règles de secrets de Sonar sur le code des PR | partiel |
| Licences des dépendances | Politiques d'approbation des licences, expressions SPDX (19.3, 19.4) | Rien | manquant |
| Analyse dynamique (DAST, API) | DAST et tests de sécurité d'API (conseils de correction : 19.0) | Rien, bien que la préproduction éphémère s'y prête | manquant |
| Résultats de scanners tiers | Import SARIF (19.1) | OSV et Sonar seulement | manquant (secondaire) |

### 3.4 Images de conteneur et chaîne d'approvisionnement

| Capacité | GitLab | MCA aujourd'hui (preuve) | Écart |
|---|---|---|---|
| Analyse de l'image construite | Analyse de conteneurs dans le pipeline (plusieurs images à la fois : bêta 18.8) | **Rien** : l'image construite par Kaniko est déployée sans analyse [Vérifié] `render_candidate_pipeline`, `mca_core.py:630-722` ; « pas de scan de l'image de production pour l'instant » (`ARCHITECTURE_ET_DECISIONS.md` §4.1) | **manquant** |
| Mise à jour de l'image de base | Détection seulement : la documentation de l'auto-remédiation 19.x ne cite que des gestionnaires de paquets de langages | Rien : Renovate limité à npm, `Dockerfile` interdit aux robots (contrat `paths.forbidden`) | manquant des deux côtés : une occasion de faire mieux que GitLab |
| Nomenclature logicielle (SBOM) | Analyse par SBOM (GA 19.0), import CycloneDX, export de la liste des dépendances | Rien | manquant |
| Signature et provenance des images | Attestation de provenance **expérimentale** (`glab attestation verify`, GitLab.com seulement) | Rien | manquant des deux côtés |
| Scripts d'installation des paquets | Selon le pipeline de chaque projet | **Interdits** : `npm ci --ignore-scripts`, Renovate `ignoreScripts: true` (ce qui neutralise les vers de type « Shai-Hulud 2.0 », lancés à l'installation) | MCA en avance |
| Ajout de dépendance par l'IA | — | Interdit (anti-typosquatting) [Vérifié] `detect_added_dependencies`, `mca_core.py:183` | MCA en avance |

### 3.5 Fusion, déploiement, retour arrière

| Capacité | GitLab | MCA aujourd'hui (preuve) | Écart |
|---|---|---|---|
| Qui fusionne | Un humain approuve ; fusion automatique possible ensuite ; trains de fusion imposables (19.3) ; rebase automatique avant fusion (19.2) | Le contrôleur seul, fast-forward, sur le SHA exact validé ; Renovate ne fusionne jamais (R5) | choix opposés |
| Approbation humaine | Systématique pour l'auto-remédiation ; Code Owners assignés automatiquement (19.1) ; rôle « Security Manager » (GA 19.1) | Aucune. `promotion.auto_merge: false` arrête la chaîne à « validé », mais rien ne permet ensuite d'approuver puis de reprendre [Vérifié] `mca_controller.py:2221`, `:2308` | **manquant** (en option) |
| Préproduction | Review apps, à écrire dans le pipeline du projet | Une préproduction éphémère par PR, créée par GitOps, qui doit démarrer et répondre | MCA en avance (clé en main) |
| Même image en production | À écrire dans le pipeline du projet | Même digest promu par commit GitOps (R5) | MCA en avance |
| Retour arrière | « Auto Rollback » (Ultimate) sur alerte critique, au plus une fois toutes les 3 minutes, sauté si un déploiement est en cours | Automatique si l'application ne démarre pas ; projet arrêté ; correction redéployée à la reprise (R3, D09) | partiel des deux côtés |
| Surveillance après le démarrage | « GitLab Observability » (bêta 19.5, OpenTelemetry) et alertes | Rien après la fenêtre de démarrage (300 s) | manquant |

### 3.6 Gouvernance de l'IA, audit, coût

| Capacité | GitLab | MCA aujourd'hui (preuve) | Écart |
|---|---|---|---|
| Isolation des agents | Listes d'accès réseau des flux distants (19.0), approbation des outils (bêta 19.1), contrôle des serveurs MCP (19.4) | NetworkPolicies fermées par défaut, aucun jeton Kubernetes, profil `restricted`, porte `netpol-gate`, **vérifiés à chaque `--verify`** ; les Jobs de réparation gardent un accès Internet HTTP/HTTPS pour npm, adresses privées exclues (`repair-internet-egress`, `mca-init-day0-kiac_mca.sh:976`) | comparable ; MCA le prouve à chaque contrôle |
| Traçabilité des actions de l'IA | Rapport d'audit des sessions d'IA (bêta 19.2), envoi vers un SIEM (bêta 19.1), agents externes comme Claude Code (bêta 19.5) | Commit de l'IA qui dit quoi et pourquoi (modèle, fichiers, lignes `MCA-Task`…), commentaires de PR, évènements du contrôleur, paquets de preuves (14 jours) | partiel (rien d'exportable) |
| Données qui quittent l'entreprise | Journaux et code envoyés aux modèles (documentation de la résolution agentique), sauf auto-hébergement | Rien ne quitte le Mac, hors téléchargement des paquets et requêtes OSV | MCA en avance |
| Coût de l'IA | Ultimate et crédits GitLab (plafonds : 19.3) ; auto-hébergement : serveurs GPU | Électricité du Mac | MCA en avance (qualité limitée par un modèle de 9 milliards de paramètres) |

### 3.7 Information et pilotage

| Capacité | GitLab | MCA aujourd'hui (preuve) | Écart |
|---|---|---|---|
| Notifications | Courriels ; webhooks signés HMAC (19.0), y compris pour les relectures et approbations de déploiement (19.3) ; intégration Slack (expérience 19.4) | Aucune notification externe (R6) ; tout est dans Forgejo et `--verify` | **manquant** (RF-2) |
| Indicateurs | Analytique CI/CD (19.1), tableaux de bord de sécurité, indicateurs DORA (Ultimate) | Données déjà collectées (`vuln_first_seen`, évènements) mais aucun indicateur restitué | manquant |
| Contrôle de la plateforme elle-même | Contrôles de santé de Duo | `--verify` (verdict go/no-go), témoin de Renovate, PR sans pipeline détectées (T29), essais à blanc | MCA en avance |

### 3.8 Ce qu'MCA fait mieux, à conserver quoi qu'il arrive

1. **Zéro intervention jusqu'à la production** pour un correctif de sécurité, avec retour arrière automatique. GitLab attend toujours qu'un
   humain approuve ses MR de remédiation.
2. **Garde-fous déterministes sur le code de l'IA** (tests intouchables, aucune dépendance ajoutée ni rétrogradée, chemins autorisés, diff
   obsolète refusé). Chez GitLab, la sûreté repose sur la revue humaine et des consignes que l'agent n'est pas tenu de suivre.
3. **Porte OSV progressive** : mieux vaut corriger 5 failles sur 6 que 0. Une PR de sécurité passe si elle n'ajoute aucune faille.
4. **Démarrage vérifié en préproduction, même digest en production, retour arrière par GitOps, projet arrêté puis correction redéployée à la
   reprise**, sans rien écrire dans le pipeline du projet.
5. **IA locale, gratuite, souveraine.**
6. **La chaîne se surveille elle-même** : témoin de Renovate, PR sans pipeline relancées, `--verify`, essais à blanc.
7. **Montées majeures de sécurité tentées par l'IA** ; chez GitLab, seulement avec l'option agentique, qui consomme des crédits.

*Honnêteté sur la comparaison* : GitLab est un produit industriel (haute disponibilité, multi-équipes, support), MCA une chaîne de
laboratoire sur un seul Mac. Ce document compare des **fonctionnalités**, pas la maturité d'exploitation ; la portabilité d'MCA hors du
Mac et sa tenue en charge sont un sujet à part.

---

## 4. Les fonctionnalités manquantes, classées de la plus utile à la moins utile

Effort : **S** ≤ 3 jours · **M** 4 à 12 jours · **L** plus de 2 semaines. Ordre de grandeur pour un agent d'IA qui suit `AGENTS.md`
(petits tests d'abord, documentation dans le même commit, une campagne réelle sur le cluster de test), hors recette de l'utilisateur.

| Rang | Fonctionnalité manquante | Ce que propose GitLab | MCA aujourd'hui | Pourquoi ce rang | Effort |
|---|---|---|---|---|---|
| **1** | **Plusieurs langages** (Java, Python, Go, .NET…) | Auto-remédiation sur 9 écosystèmes (19.2 à 19.5) | npm seulement | Sans elle, la chaîne ne protège qu'une partie du parc d'un éditeur : c'est la première condition d'adoption | L : 10 à 15 j, puis ≈ 5 j par langage |
| **2** | **Images de conteneur** : failles de l'image construite et de celle qui tourne, image de base tenue à jour | Analyse de conteneurs, rescan continu, analyse des images en service (Ultimate) | Rien sur l'image ; le scan de production lit `main` | Le principe directeur (« ne pas laisser une application en production non patchée », R1) n'est tenu que pour les bibliothèques npm ; les paquets système de l'image (OpenSSL, glibc, zlib…) échappent à la chaîne | M : 8 à 12 j |
| **3** | **Priorisation par le risque et délais cibles** (RF-1) | Seuil de gravité, EPSS, KEV, atteignabilité, profils de tri, échéances | File par ordre d'arrivée ; aucune gravité lue | Dès que plusieurs correctifs attendent, l'ordre décide du temps d'exposition aux failles exploitées ; une faille du catalogue KEV peut déclencher une obligation de déclaration (CRA) | M : 6 à 8 j |
| **4** | **Chaîne d'approvisionnement** : délai de maturité des versions, paquets malveillants, SBOM, signature | Délai de 7 jours par défaut, paquets malveillants (19.4 et 19.5), SBOM (19.0) ; signature expérimentale | Installation sans scripts seulement | Une chaîne qui déploie seule en quelques minutes est la cible idéale d'une version piégée, comme pendant les vagues d'attaques npm de 2025 ; le SBOM est exigé par le CRA (décembre 2027) | M : 8 à 12 j, dont 3 à 4 j pour délai et paquets malveillants |
| **5** | **Notification de l'équipe** (RF-2) | Courriel, webhooks signés, Slack (expérience) | Aucune notification externe (R6) | Une escalade que personne ne voit est une faille qui reste ouverte ; le moins coûteux du top 5 | S à M : 4 à 6 j |
| 6 | Approbation humaine **en option** (par projet ou par type de changement) | Approbation systématique, Code Owners, rôle Security Manager | Interrupteur `auto_merge` sans parcours d'approbation | Condition d'adoption dans les secteurs réglementés ; permet une montée en confiance progressive (observation, puis approbation, puis automatique) | M : ≈ 5 j |
| 7 | Correction par l'IA du **stock de failles de code** (Sonar sur `main`) | SAST : résolution agentique (GA 18.11), tri des faux positifs (GA 18.10), en masse (19.3) | Défauts Sonar corrigés dans une PR seulement ; le stock de `main` est listé | Complète R1 (« quelle que soit sa source ») ; moins urgent que les dépendances, dont les failles sont publiques | M : 5 à 8 j |
| 8 | Maintien des **branches de version** (versions maintenues chez des clients) | Suivi des branches autres que la branche par défaut (GA 19.5) | `main` seulement | Vital pour un éditeur qui maintient plusieurs versions sous contrat ; inutile pour un service en ligne à version unique | M à L : 8 à 12 j |
| 9 | **Taux de réparation de l'IA** : notes de version données à l'agent, modèle plus fort en secours (RF-4) | L'agent lit le changelog et l'usage du paquet (19.2) ; choix du modèle par flux (19.4) | Un modèle local, sans notes de version | Chaque réparation ratée coûte une escalade ; les notes de version sont un gain rapide | S (2 à 3 j) + M (RF-4) |
| 10 | Surveillance **après** déploiement et retour arrière sur alerte | Auto Rollback sur alerte critique (Ultimate), Observability (bêta 19.5) | Retour arrière seulement si l'application ne démarre pas | Une version qui démarre mais répond en erreur reste en production | M : 5 à 8 j, hors métrologie |
| 11 | Secrets : analyse de tous les pushes, blocage, révocation | Blocage au push, nouveau moteur (19.3), faux positifs (19.1), révocation (19.4) | Diffs de l'IA et règles Sonar sur les PR | Les fuites de secrets sont fréquentes, mais hors du cœur « dépendances » d'MCA | S à M : 3 à 5 j |
| 12 | Indicateurs : délai de la faille à la production, âge des failles, taux de réparation, DORA | Tableaux de bord d'organisation (bêta 19.4), entonnoir de remédiation (19.3), analytique CI/CD | `--verify`, issue de dette, `/api/state` ; données déjà collectées | Prouver la valeur dans la durée, piloter, répondre aux audits | M : 5 à 8 j |
| 13 | Débit : plusieurs préproductions et réparations en parallèle | Trains de fusion (19.3), rebase automatique (19.2), 10 MR par projet | Une préproduction et une réparation à la fois (`mca.env`) | Devient le goulot au-delà de quelques dépôts ; limité d'abord par la machine | M, plus du matériel |
| 14 | Analyse dynamique (DAST) de la préproduction | DAST, tests de sécurité d'API | Rien, mais la préproduction éphémère existe déjà | Trouve des failles d'exécution et de configuration ; resterait non bloquante (R1) | M : 4 à 6 j |
| 15 | Revue de code et de sécurité par l'IA sur les PR | Code Review Flow, Security Review Flow (bêta 19.2), analyseur de logique métier (bêta fermée 19.5) | Rien | Sert le développement courant plus que le MCS ; limité par un modèle local de 9 milliards de paramètres | M |
| 16 | Audit exportable des actions de l'IA | Rapport d'audit (bêta 19.2), envoi vers un SIEM (bêta 19.1) | Traces complètes, non exportées | Demandé par la conformité ; l'essentiel des traces existe déjà | S : 2 à 3 j |
| 17 | Conformité outillée : référentiels, inventaire de couverture | Modèles ISO 27001, SOC 2… (bêta 19.1), inventaire (19.4), politiques planifiées (GA 19.2) | Pipeline central imposé, `--verify` | Utile aux grandes organisations multi-équipes ; faible pour un parc homogène piloté par MCA | M |
| 18 | Licences des dépendances | Politiques de licences, expressions SPDX (19.3, 19.4) | Rien | Risque juridique réel, souvent traité hors de la chaîne | S à M |

**Le classement selon le profil de l'entreprise.** Il vaut pour un éditeur « moyen ». Trois profils le déplacent :
- **service en ligne à version unique** : le rang 8 (branches de version) tombe en fin de liste ;
- **éditeur qui livre chez ses clients et maintient plusieurs versions** : le rang 8 monte au rang 4 ;
- **secteur réglementé** (défense, santé, finance, opérateurs d'importance vitale) : le rang 6 (approbation humaine) monte au rang 2 ; l'audit
  exportable (16) et la conformité (17) montent aussi.

**Hors classement** (hors du sujet MCO/MCS, ou sans valeur ajoutée nette pour MCA) : outils de développement assistés par l'IA (CLI,
chat, éditeurs, serveur MCP) ; gestionnaire de secrets de GitLab (fondé sur OpenBao, GA 19.5), sujet d'infrastructure déjà inscrit à la
roadmap technique (secrets de Woodpecker) ; résolution des conflits par l'IA (GA 19.3), dont l'apport serait faible tant que les PR de robots
sont recréées par Renovate ; gestion des crédits (MCA n'a pas de coût à l'usage).

---

## 5. Top 5 : ce qu'il faudrait implémenter

Chaque fiche suit le même plan : objectif · aujourd'hui · ce qui changera (développeurs, administrateur, applications) · travaux (*détails
techniques pour l'agent*) · contrôle automatique et mise en service (règle P3) · tests · documents · points à arbitrer · effort et risques.
Règle commune : les nouvelles portes (images, priorité, maturité) s'écrivent **indépendamment du langage** dès le départ, pour que le
chantier 5.1 n'ait pas à les reprendre.

### 5.1 Rang 1 — Plusieurs langages

**Objectif.** Faire passer un projet Python, Java (Maven ou Gradle), Go ou .NET par la même chaîne qu'un projet Node : PR de sécurité,
réparation par l'IA, portes OSV et Sonar, préproduction, même image en production, retour arrière.

**Aujourd'hui** [Vérifié]. Le seul profil est `node` (`mca_core.py:525`). Plusieurs contrôles lisent le format de `package.json` :
rétrogradation, ajout de dépendance, modification des scripts (`mca_core.py:145-240`). Les motifs de tests neutralisés sont propres à
JavaScript (`it.skip`, `xit(`, `process.exit(0)` : `mca_core.py:130-137`). Renovate n'active que le gestionnaire `npm`
(`mca-init-day0-kiac_mca.sh:1521`). Le scan de production lit `package-lock.json` et interroge OSV pour `npm`
(`mca_controller.py:1604-1612`). L'image de réparation embarque Node (`mca/build/Dockerfile.repair-node`) ; les consignes de l'agent
citent `npm ci` et `npm test` (`mca/workers/run_repair.py:14`, `:18`).

**Ce qui changera.**
- *Développeurs* : un projet Python ou Java reçoit les mêmes PR de sécurité, la même réparation par l'IA et les mêmes commentaires. Ses tests
  (pytest, JUnit, `go test`…) sont lancés par la chaîne avec la commande du contrat. Ses fichiers de tests sont protégés comme `test.js`
  aujourd'hui.
- *Administrateur* : il déclare `profile: python` (par exemple) et le fichier de verrouillage dans le contrat. Le script 1 prépare une image
  de CI et une image de réparation par langage : plus de disque sur le Mac, à mesurer (hypothèse : 0,5 à 1,5 Go par langage). `--add-project`
  refuse un profil inconnu, et un projet sans fichier de verrouillage si c'est décidé.
- *Applications* : mêmes garanties quel que soit le langage (tests, failles, démarrage, même image, retour arrière). Les contrôles
  anti-rétrogradation et anti-ajout s'appliquent au format de chaque écosystème.

**Travaux** (*détails techniques pour l'agent*). Premier langage conseillé : Python. L'image de réparation part déjà de
`python:3.12-bookworm` ; Sonar analyse Python sans compilation ; les tests sont rapides.
1. **Cœur** (`mca_core.py`) : une table `ECOSYSTEMS` remplace `PROFILE_IMAGES`. Par profil, elle donne l'image de CI, l'écosystème OSV,
   l'analyseur du manifeste et du fichier de verrouillage, les motifs de neutralisation (`pytest.mark.skip`, `@Disabled`, `t.Skip(`,
   `[Ignore]`…), la commande de couverture et sa propriété Sonar (`sonar.python.coverage.reportPaths`,
   `sonar.coverage.jacoco.xmlReportPaths`, `sonar.go.coverage.reportPaths`). `detect_downgrades`, `detect_added_dependencies` et
   `scripts_changed` comparent les versions **verrouillées** avant et après, par écosystème ; `osv_fixed_versions` n'a plus `npm` en dur
   (`mca_core.py:939`).
2. **Contrat** (`validate_contract_blocks`, `mca/projects.yaml`) : `profile` dans une liste fermée ; `lockfiles` obligatoire et cohérent
   avec le profil ; chemins de tests interdits par défaut selon le profil (`tests/**`, `test_*.py`, `src/test/**`, `*_test.go`).
3. **Contrôleur** : `candidate_policy` (`mca_controller.py:744-763`) et `validate_and_publish` (l. 1179) passent par l'analyseur du profil.
   Pour `scan_production` (l. 1595), recommandation : déléguer la lecture du fichier de verrouillage à osv-scanner, déjà dans le cache, qui lit
   la plupart des formats (`requirements.txt`, `poetry.lock`, `pom.xml`, `gradle.lockfile`, `go.mod`, `packages.lock.json`… ; liste exacte à
   vérifier sur la version 2.6.0), dans un Job court, plutôt que de réécrire chaque analyseur dans le contrôleur.
4. **Pipeline** (`render_candidate_pipeline`) : image et commandes du profil (les commandes viennent déjà du contrat). Pour Java et Kotlin,
   une compilation avant Sonar (`sonar.java.binaries`).
5. **Renovate** (`render_renovate_config`) : `enabledManagers` déduits des profils des projets validés (`pip_requirements`, `pep621`,
   `poetry`, `maven`, `gradle`, `gomod`, `nuget`) ; `packageRules` et `constraints` par gestionnaire, alignés sur les versions de l'image de
   CI, comme `node` et `npm` aujourd'hui.
6. **Images et script 1** : une image de réparation par profil (`repair-python`, `repair-jvm`…) et les images de CI, épinglées par digest
   dans le cache hors ligne ; `run_repair.py` et `mca_worker_common.py` lisent les commandes du contrat au lieu de `npm` en dur.
7. **Kit de recette** : un projet `demo-break-python`, sur le modèle de `demo-break` : une bibliothèque dont la version corrigée change
   l'API, comme `marked`.

**Contrôle automatique et mise en service (P3).** `--add-project` refuse un profil inconnu ou un fichier de verrouillage absent, avec un
message clair. La validation de référence prouve la chaîne pour le nouveau projet avant d'activer Renovate. `--verify` contrôle la présence
des images de chaque profil utilisé.

**Tests.** Petits d'abord : analyseurs (fichiers de verrouillage de démonstration), rétrogradation et ajout par écosystème, chaque nouveau
motif de neutralisation (rouge sans le code), pipeline généré par profil, `candidate_policy` et `scan_production` par profil avec doubles,
gestionnaires Renovate déduits des profils (`test_day0_generation.sh`), nouveau projet de recette (`test_recette_helpers.sh`). Puis la preuve
réelle : le Quick Start UAT rejoué avec `demo-break-python` (faille, PR, tests cassés, IA, production).

**Documents.** `ARCHITECTURE_ET_DECISIONS.md` (§2, registre), `MANUEL_ADMINISTRATEUR.md` (contrat, §5.7), `MANUEL_DEVELOPPEUR.md` (ce que
voit un projet non Node), `readme_mca.md` (inventaire), `USER_ACCEPTANCE_TEST_PLAN.md` (scénario `demo-break-python`).

**Points à arbitrer avant de commencer.**
- *Quels langages, dans quel ordre* : cela dépend du parc. Recommandation : Python, puis Java (Maven), puis Go.
- *Fichier de verrouillage obligatoire ?* Recommandation : oui. Sans lui, ni la rétrogradation ni l'ajout de dépendance ne se contrôlent de
  façon déterministe, et la porte OSV devient approximative.
- *Projets à compiler (Java)* : accepter un pipeline plus long, puisque Sonar exige le code compilé.

**Effort et risques.** ≈ 10 à 15 jours pour le premier langage (généralisation comprise), puis ≈ 5 jours par langage (Java ≈ 7 à 8 jours :
compilation, cache Maven). Risque principal : une régression du chemin npm, couverte par les tests existants qui doivent rester verts.
Risque secondaire : la diversité des outils Python (pip, poetry, uv) ; commencer par un seul.

### 5.2 Rang 2 — Images de conteneur

**Objectif.** Connaître et corriger les failles des **paquets système** de l'image qui tourne réellement en production, et garder l'image de
base à jour, avec les mêmes garanties que pour les bibliothèques.

**Aujourd'hui** [Vérifié]. Aucune analyse d'image : `build-image` (Kaniko) est suivi directement de la préproduction
(`mca_core.py:674`, `:693`). Le scan de production lit `main`, pas l'image déployée (`ARCHITECTURE_ET_DECISIONS.md` §5). Renovate n'a que le
gestionnaire `npm`, et `Dockerfile` est interdit à tout robot (contrat `paths.forbidden`) : une image de base corrigée en amont n'entre jamais
dans la chaîne.

**Ce qui changera.**
- *Développeurs* : le commentaire de PR gagne une ligne « Image (paquets système) ». Une PR peut être refusée si elle **ajoute** une faille
  dans l'image, par exemple en changeant d'image de base. Des PR Renovate « mise à jour de l'image de base » arrivent comme les PR de
  dépendances et suivent la même chaîne.
- *Administrateur* : l'issue de dette affiche les failles de l'image **effectivement en production**, même après un retour arrière.
  `--verify` donne la date du dernier scan d'image et l'âge de la base de vulnérabilités. Chaque pipeline dure un peu plus longtemps
  (hypothèse : ≈ 1 minute, à mesurer).
- *Applications* : l'image de production est reconstruite quand son image de base reçoit des correctifs, même sans changement de code, et
  passe toute la chaîne (tests, démarrage, retour arrière possible).

**Travaux** (*détails techniques pour l'agent*).
1. **Pipeline** : Kaniko écrit aussi l'image en archive (`--tar-path`) [Hypothèse : option à confirmer sur kaniko 1.28.5]. Une étape
   `image-scan` l'analyse : osv-scanner v2, déjà dans le cache (`OSV_IMAGE`), sait analyser une image (`scan image --archive`) [Hypothèse : à
   prouver hors cluster sur l'image de `demo-app`] ; Trivy en solution de repli. Une étape `image-gate` appelle ensuite
   `POST /api/candidate/image-gate`. Les deux étapes se placent entre `build-image` et `preview-request`.
2. **Contrôleur** : la route `image-gate` compare les failles de l'image candidate à celles de l'image de production (`image_baseline`), avec
   la logique de `evaluate_osv_progressive` (`mca_core.py:1005`) : seules les failles **ajoutées** bloquent, les retirées et les restantes
   sont listées. Elle ajoute une ligne à `render_summary` (`mca_controller.py:1675`) et une condition à la validation.
3. **Scan de l'image en production** : `scan_production` lit le digest en production dans `apps-gitops/production/<projet>/kustomization.yaml`
   (écrit par `apply_production_digest`, `mca_core.py:853`) et lance un Job court d'analyse de `forgejo.local/…@sha256:…` toutes les
   `PROD_SCAN_INTERVAL_SECONDS`. Résultats dans `image_baseline` et `vuln_first_seen` ; nouvelle section « Image en production » de l'issue
   de dette.
4. **Image de base** : gestionnaire Renovate `dockerfile` avec `pinDigests: true`, pour que la ligne `FROM` porte un digest et que Renovate
   propose le nouveau digest quand l'éditeur de l'image la reconstruit avec des correctifs. Le contrat autorise les robots à modifier
   `Dockerfile` **seulement sur les lignes `FROM`** : nouveau contrôle `only_from_lines_changed(diff)` dans le cœur, qui refuse toute autre
   ligne. `Dockerfile` reste interdit à l'IA. Le contrôleur pose l'étiquette `security` quand `image-gate` constate des failles retirées.
5. **Script 1, Day-0, `--verify`** : image du scanner épinglée, base de vulnérabilités en cache sur un volume (comme le cache de Renovate),
   contrôle de son âge.
6. **Kit de recette** : un projet `demo-old-base` construit sur un ancien digest de `node:20.12.2-bookworm-slim` : PR Renovate de digest,
   « N failles système corrigées », production.

**Contrôle automatique et mise en service (P3).** `--verify` : scanner présent, base de vulnérabilités fraîche, dernier scan de chaque image
de production réussi. Un scan impossible donne « inconnu », jamais « aucune faille » (même principe qu'OSV, B11).

**Tests.** Lecture des rapports d'analyse d'image (rapports de démonstration) ; porte progressive sur les failles d'image (ajoutée refusée,
retirée listée) ; contrôle « lignes `FROM` seulement » (rouge sans le code : une PR Renovate qui change une ligne `RUN` est refusée) ; ordre
des étapes du pipeline généré ; scan du digest de production avec doubles ; configuration Renovate générée (`dockerfile`, `pinDigests`).
Preuve réelle : nouveau scénario de recette « image de base vulnérable → PR Renovate → production au nouveau digest ».

**Documents.** `ARCHITECTURE_ET_DECISIONS.md` (§2.3 politique de décision, §4.1 « pas de scan de l'image », §5 limite levée),
`MANUEL_DEVELOPPEUR.md` §3.2 et §5 bis, `MANUEL_ADMINISTRATEUR.md` §5.6, `USER_ACCEPTANCE_TEST_PLAN.md`.

**Points à arbitrer avant de commencer.**
- *Outil* : osv-scanner (déjà présent, même base que pour les dépendances) ou Trivy (couverture des systèmes plus large, un composant de plus).
  Recommandation : osv-scanner si l'essai hors cluster est concluant.
- *Ce qui bloque* : recommandation : pour toutes les PR, ne bloquer qu'une faille d'image **ajoutée** qui a un correctif, quelle que soit sa
  gravité ; les failles déjà présentes dans l'image de production sont suivies dans la dette, pas bloquantes ; jamais de blocage sur une
  faille sans correctif. C'est plus souple que la porte OSV absolue des PR humaines, parce qu'un développeur n'est pas responsable des failles
  de l'image de base.
- *Ouvrir `Dockerfile` à Renovate* (lignes `FROM` seulement) : c'est un changement de règle de sécurité (chemin aujourd'hui interdit). Le risque
  est borné par le contrôle « `FROM` seulement », le digest et une liste de registres de confiance.

**Effort et risques.** ≈ 8 à 12 jours. Ressources à mesurer : disque de la base de vulnérabilités, durée ajoutée à chaque pipeline. Risque :
le bruit de failles système sans correctif (Debian « will not fix ») ; d'où la règle « ne bloque que si un correctif existe ».

### 5.3 Rang 3 — Priorisation par le risque et délais cibles (RF-1)

**Objectif.** Traiter d'abord les failles **activement exploitées** et critiques ; donner à chaque faille un délai cible jusqu'à la production ;
signaler tout retard.

**Aujourd'hui** [Vérifié]. Une faille est décrite par `{id, ids, package, version, fixed}`, sans gravité (`mca_core.py:960-976`). La
préproduction unique est attribuée au premier pipeline qui la demande (`mca_controller.py:882-883`) ; la file des réparations suit l'ordre
de la réconciliation (`queued-fix`, l. 1085 et 2664). Une seule règle de délai existe, affichée sans plus : correctif disponible depuis plus de
24 h (`overdue_fixable`, l. 1661). Aucune occurrence de `cvss`, `epss` ni `kev` dans le code.

**Ce qui changera.**
- *Développeurs* : la PR dit sa priorité et pourquoi (« P0 : faille activement exploitée », « P1 : critique, correctif disponible »). Quand
  plusieurs PR attendent, une P0 passe avant les autres. Les règles de blocage ne changent pas.
- *Administrateur* : l'issue de dette est triée par priorité, avec le délai cible et le retard éventuel. `--verify` signale tout délai
  dépassé. Une faille du catalogue KEV porte la mention « faille activement exploitée : évaluer l'obligation de déclaration (CRA, alerte
  précoce sous 24 h) ». MCA signale, il ne décide pas de l'obligation juridique.
- *Applications* : quand plusieurs correctifs attendent, les plus dangereux arrivent plus vite en production. Rien ne change quand la file est
  vide.

**Travaux** (*détails techniques pour l'agent*).
1. **Enrichissement** (`mca_core.py`) : `osv_findings` garde la gravité (vecteurs CVSS de `severity[]`, gravité GHSA de
   `database_specific`) et l'identifiant CVE (dans `aliases`). Nouvelle fonction `priority_of(finding, kev, epss)` qui rend P0 à P3 et la
   raison.
2. **Sources externes** (contrôleur) : catalogue KEV de la CISA (fichier JSON) et scores EPSS de FIRST (API par CVE), mis en cache une fois
   par jour. Une source injoignable donne « inconnu », jamais « non exploité », et `--verify` le dit.
3. **Files d'attente** : `/api/preview` mémorise les demandes en attente (`preview_waiting` : tâche, priorité, depuis quand). Quand la
   préproduction se libère, seule la plus prioritaire (puis la plus ancienne) est admise ; les autres reçoivent `202`. Même ordre pour les
   réparations en attente. La priorité d'une PR de sécurité est celle de la plus grave des failles qu'elle retire (déjà connues de
   `security-gate`).
4. **Renovate** : `prPriority` sur les règles de sécurité ; vérifier par l'essai à blanc (`--renovate-preflight`) que `prConcurrentLimit: 2`
   (`mca-init-day0-kiac_mca.sh:1532`) ne retarde pas une PR de sécurité.
5. **Délais cibles** : variables `SLA_P0` à `SLA_P3` (`mca.env`) ; `overdue_fixable` généralisée par priorité ; issue de dette triée, avec
   « dépassé de N h » ; mention KEV et CRA.
6. **Restitution** : commentaire de PR (`render_summary`), `/api/state`, `./acceptance_mca.sh status`.

**Contrôle automatique et mise en service (P3).** `--verify` : âge des caches KEV et EPSS, délais dépassés, failles P0 en production.

**Tests.** Lecture des vecteurs CVSS, recherche KEV et EPSS avec doubles, table de classement P0 à P3, ordre d'admission en préproduction
(trois candidats de priorités différentes), ordre de la file des réparations, calcul et affichage des retards, sources injoignables. Preuve
réelle : deux PR en même temps, dont une rendue P0 par une liste KEV de recette injectable (comme les pannes du kit) : la P0 passe la
première.

**Documents.** `ARCHITECTURE_ET_DECISIONS.md` (R1, R7 : RF-1 réalisée ; registre), `MANUEL_ADMINISTRATEUR.md` (règles de gestion, §5.6),
`MANUEL_DEVELOPPEUR.md` §5, `USER_ACCEPTANCE_TEST_PLAN.md`.

**Points à arbitrer avant de commencer.**
- *Classes et délais cibles* : c'est une règle de gestion, à inscrire en R1. Proposition à discuter : P0 (exploitée ou malveillante) 24 h,
  P1 (critique ou élevée avec correctif) 7 jours, P2 30 jours, P3 90 jours.
- *EPSS* : recommandation : KEV et gravité d'abord (simples à expliquer), EPSS seulement pour départager.
- *Une P0 interrompt-elle une préproduction en cours ?* Recommandation : non, elle passe seulement en tête de file.

**Effort et risques.** ≈ 6 à 8 jours. Risque : une famine des PR de faible priorité si les P0 se succèdent ; à éviter par un vieillissement
(la priorité monte avec l'attente).

### 5.4 Rang 4 — Chaîne d'approvisionnement

**Objectif.** Empêcher qu'une version piégée, fraîchement publiée, arrive en production en quelques minutes par la chaîne elle-même ;
bloquer toujours un paquet malveillant connu ; fournir pour chaque version en production une nomenclature (SBOM) et une signature
vérifiable.

**Aujourd'hui** [Vérifié]. Pas de délai de maturité (configuration Renovate, `mca-init-day0-kiac_mca.sh:1518-1534`). Aucune
distinction des avis `MAL-`. Conséquence lue dans le code : un paquet malveillant **déjà présent** sur `main` serait une faille « restante »,
pas « ajoutée » ; une PR de sécurité qui le garde mais retire une autre faille passerait la porte progressive en mode dégradé
(`evaluate_osv_progressive`, `mca_core.py:1022-1030`), et une exception (`allowed_vulnerabilities`) pourrait même le couvrir. À confirmer
par un test. Pas de SBOM ni de signature (aucune occurrence dans le code). Point fort déjà acquis : aucun script d'installation n'est exécuté.

**Ce qui changera.**
- *Développeurs* : les montées de version **de maintenance** arrivent quelques jours après leur publication. Une dépendance malveillante bloque
  toujours la PR, sans exception possible.
- *Administrateur* : alerte immédiate, en priorité P0, si un paquet malveillant est découvert en production. Pour chaque version en production,
  une nomenclature consultable et une signature vérifiable. Une clé de signature à garder et à renouveler.
- *Applications* : aucune version publiée depuis moins de N jours n'atteint la production par la maintenance. Les images de production sont
  signées. En option, le cluster refuse une image non signée en production.

**Travaux** (*détails techniques pour l'agent*).
1. **Délai de maturité** : `minimumReleaseAge` de Renovate dans `packageRules`, une valeur pour la maintenance, une pour la sécurité (selon la
   décision), avec `internalChecksFilter: "strict"` pour que la PR n'existe qu'une fois le délai atteint (comportement à valider par l'essai à
   blanc). En défense en profondeur, `candidate_policy` refuse pour une PR de robot toute version plus récente que le seuil : date de
   publication lue dans le registre (champ `time` de npm ; équivalent par écosystème, à voir avec 5.1). Le refus dit à quelle date la version
   deviendra admissible et n'est pas une escalade.
2. **Paquets malveillants** : identifiants `MAL-` traités à part dans le cœur. Jamais acceptés par la porte progressive, même « restants » ;
   jamais couverts par une exception ; priorité P0. Dans le scan de production : alerte immédiate (5.5) et section « Paquet malveillant en
   production » de l'issue de dette.
3. **SBOM** : une étape `sbom` après `regression` produit une nomenclature CycloneDX des dépendances (`npm sbom --sbom-format cyclonedx`,
   disponible avec le npm 10.5.0 de la CI [Hypothèse]) ; celle de l'image vient du scanner de 5.2. Elle part dans le paquet de preuves
   (`publish-evidence`). Pour une version en production, elle est conservée tant que la version tourne (et non 14 jours,
   `ARTIFACT_RETENTION_DAYS`) et référencée dans le commit de promotion d'`apps-gitops`.
4. **Signature** : après « validé », le digest est signé (cosign, clé dans un Secret) et la nomenclature attachée en attestation. Avant la
   promotion, le contrôleur vérifie signature et attestation. En option, un contrôle d'admission (Kyverno ou le « policy-controller » de
   Sigstore) dans les namespaces de production refuse toute image non signée.

**Contrôle automatique et mise en service (P3).** `--verify` : délai de maturité actif dans la configuration de Renovate, nomenclature et
signature présentes pour chaque digest en production, aucun paquet malveillant connu en production.

**Tests.** Configuration Renovate générée (règles de délai) ; contrôle d'âge avec doubles du registre (version récente refusée avec sa date
d'admissibilité, ancienne acceptée, règle de sécurité selon la décision) ; classe `MAL-` (rouge sans le code : un `MAL-` restant est refusé,
une exception est ignorée) ; étape `sbom` et conservation des preuves ; signature et vérification avec doubles (aucune vraie clé dans les
tests). Preuve réelle : « version trop récente » (seuil de recette injectable) et « paquet malveillant » (avis de recette injectable).

**Documents.** `ARCHITECTURE_ET_DECISIONS.md` (R1, R8, §2.5, registre), `MANUEL_ADMINISTRATEUR.md` (règles de gestion 1 et 8, clé de
signature, §2.2), `MANUEL_DEVELOPPEUR.md` §5 bis, `USER_ACCEPTANCE_TEST_PLAN.md`.

**Points à arbitrer avant de commencer.**
- *Délais de maturité, face à R1 (« patcher le plus vite possible »)* : c'est le point le plus délicat. GitLab attend 7 jours, même pour une
  version corrigée. Recommandation : aucun délai pour une PR de sécurité qui retire une faille P0 ou critique ; 1 jour pour les autres PR de
  sécurité ; 3 à 7 jours pour la maintenance.
- *Paquet malveillant découvert en production* : alerte seule, arrêt des promotions du projet, ou retour au dernier digest qui ne le contient
  pas ? Recommandation : alerte, arrêt des promotions, retour arrière proposé, décision humaine.
- *Contrôle d'admission dans le cluster* : un composant de plus (mémoire à mesurer) ; recommandation : vérification par le contrôleur
  d'abord, contrôle d'admission ensuite si un autre acteur que le contrôleur peut écrire dans `apps-gitops`.
- *Garde de la clé de signature* : emplacement, renouvellement, procédure en cas de perte.

**Effort et risques.** Délai de maturité et paquets malveillants : 3 à 4 jours. SBOM : 2 à 3 jours. Signature et vérification : 3 à 5 jours
(plus 3 à 5 jours avec le contrôle d'admission). Risque : un délai trop long contredit R1 ; d'où la règle différente pour les PR de sécurité.

### 5.5 Rang 5 — Notification de l'équipe (RF-2)

**Objectif.** Prévenir les bonnes personnes, sans qu'elles aient à surveiller Forgejo ou `--verify`, chaque fois que la chaîne a besoin d'un
humain ou qu'un risque de production apparaît.

**Aujourd'hui** [Vérifié]. « Aucune notification externe pour l'instant » (R6, `ARCHITECTURE_ET_DECISIONS.md` §3). L'information existe
mais reste dans Forgejo : commentaire de PR, étiquettes, issue de dette, rappels toutes les 6 h.

**Ce qui changera.**
- *Développeurs* : un courriel ou un message quand leur PR est escaladée ou déployée en mode dégradé, avec le lien et la marche à suivre.
- *Administrateur* : les alertes d'exploitation lui parviennent sans qu'il lance `--verify` : Renovate arrêté, projet arrêté après un retour
  arrière, délai dépassé, faille P0 ou paquet malveillant en production. Il dispose d'une commande d'envoi de test et règle les destinataires
  par projet.
- *Applications* : rien ne change dans ce qui est déployé ; le temps de réaction humaine aux exceptions baisse.

**Travaux** (*détails techniques pour l'agent*).
1. **Contrôleur** : fonction `notify(kind, project, level, title, body, links, dedup_key)` ; boîte d'envoi persistée dans `state.json`, avec
   reprises espacées ; dédoublonnage (un même sujet au plus une fois par `SECURITY_REMINDER_SECONDS`, comme les rappels). Un échec d'envoi ne
   bloque jamais la chaîne : il est visible dans `/healthz`, `/api/state` et `--verify`.
2. **Branchements** : escalade, déploiement dégradé, retour arrière et projet arrêté (`finish_promotion`), témoin de Renovate
   (`renovate_watch`), retards et failles P0 (5.3), paquet malveillant (5.4).
3. **Canaux** : SMTP (courriel) ; webhook JSON générique signé HMAC-SHA256 (format « Standard Webhooks », comme GitLab 19.0) ; formats de
   messagerie (Slack, Teams, Mattermost, Matrix) par webhook entrant.
4. **Routage** : bloc `notifications` du contrat (développeurs, sécurité, administrateurs : destinataires par type d'évènement), valeurs par
   défaut dans `mca.env`. Mot de passe SMTP et adresses de webhook dans `mca.secrets.env`, puis un Secret. NetworkPolicy de sortie du
   contrôleur vers les seuls hôtes déclarés.
5. **Forgejo** : configurer son serveur de courriel au Day-0 (si un SMTP est fourni), pour que ses notifications natives (mentions, relectures,
   dépôts suivis) partent aussi, sans code nouveau.
6. **Commande `--notify-test`** : un message de test par canal, verdict go/no-go.

**Contrôle automatique et mise en service (P3).** `./mca-init-day0-kiac_mca.sh --notify-test` avant activation ; `--verify` : dernier envoi
réussi par canal, boîte d'envoi non bloquée.

**Tests.** Doubles SMTP et webhook (aucun réseau) ; routage selon le contrat ; dédoublonnage ; reprise après échec ; signature HMAC sur un
vecteur connu ; aucun secret dans un message (contrôle par `scan_secrets`) ; Secret, NetworkPolicy et configuration du courriel de Forgejo
générés. Preuve réelle : `./acceptance_mca.sh fault renovate on`, message reçu en moins de 2 minutes en tempo rapide ; escalade d'une
dépendance vulnérable (CI-4), message reçu.

**Documents.** `ARCHITECTURE_ET_DECISIONS.md` (R6 réécrite, R7 : RF-2 réalisée, registre), `MANUEL_ADMINISTRATEUR.md` (règles de gestion 6
et 7, configuration, §9), `MANUEL_DEVELOPPEUR.md` (ce que l'on reçoit), `AIDE_MEMOIRE_COMMANDES.md` (`--notify-test`).

**Points à arbitrer avant de commencer.**
- *Quels évènements, pour qui* : proposition en point 2 des travaux.
- *Canaux* : recommandation : courriel et webhook générique d'abord, formats de messagerie à la demande.
- *Confidentialité* : un message vers une messagerie en ligne fait sortir de l'information de la machine, à l'encontre du principe de
  souveraineté. Recommandation : titre, priorité et lien seulement, jamais le détail des failles ni d'extrait de code ; le détail reste dans
  Forgejo.
- *Heures de silence* : recommandation : aucune pour un incident de production ou une P0 ; un résumé quotidien pour le reste.

**Effort et risques.** ≈ 4 à 6 jours (courriel et webhook générique), plus 1 à 2 jours par format de messagerie. Risque : la lassitude devant
trop de messages ; d'où le dédoublonnage et le résumé quotidien.

---

## 6. Ordre de réalisation conseillé (recommandation, pas une décision)

| Étape | Chantier | Pourquoi à ce moment | Durée indicative |
|---|---|---|---|
| 1 | 5.5 Notifications | Petit ; rend utiles les alertes de tous les chantiers suivants | ≈ 1 semaine |
| 2 | 5.4, volets 1 et 2 : délai de maturité et paquets malveillants | Ferme en quelques jours le trou le plus dangereux d'une chaîne qui déploie seule | 3 à 4 jours |
| 3 | 5.3 Priorisation et délais (RF-1) | Ses données (gravité, KEV) servent ensuite aux images et à la chaîne d'approvisionnement | ≈ 1,5 semaine |
| 4 | 5.2 Images de conteneur | S'appuie sur la priorisation pour trier les failles système | ≈ 2 semaines |
| 5 | 5.1 Plusieurs langages (Python d'abord) | Le plus gros chantier ; il hérite de portes déjà écrites indépendamment du langage | ≈ 2 à 3 semaines, puis ≈ 1 semaine par langage |
| 6 | 5.4, volets 3 et 4 : SBOM et signature | À terminer bien avant décembre 2027 (CRA) | 1 à 2 semaines |

Total indicatif : **2 à 3 mois** de travail d'agent pour le top 5 avec un seul langage supplémentaire. Si l'objectif immédiat est d'ouvrir
MCA à des équipes qui ne font pas de Node, le chantier 5.1 passe en tête : l'ordre change, pas le contenu. Deux prérequis d'exploitation
avant tout cycle long, déjà connus : au moins 100 Go libres sur le Mac (`AGENTS.md` §5) et `--trim-nodes` en fin de cycle.

---

## 7. Limites de cette étude

- **GitLab n'a pas été essayé** : ses fonctionnalités sont décrites d'après ses notes de version et sa documentation au 21/10/2026. Plusieurs
  sont en bêta ou en expérience et peuvent changer ; la plupart exigent l'édition Ultimate et, pour la partie IA, des crédits dont le coût
  n'est pas chiffré ici.
- **MCA n'a pas été rejoué** pour cette étude : ses capacités sont lues dans le code et les documents au commit `dc25565` ; les preuves en
  conditions réelles sont celles de `readme_mca.md` §8.3.
- **Les efforts sont des ordres de grandeur** (travail d'agent, petits tests, documentation, une campagne réelle), sans la recette de
  l'utilisateur ni les contraintes de la machine. Ressources à mesurer avant chaque chantier : disque des nouvelles images, durée ajoutée aux
  pipelines, mémoire d'un éventuel contrôle d'admission.
- **Hypothèses à vérifier en premier** : avis `MAL-` déjà bloqués par la porte absolue (5.4) ; analyse d'image par osv-scanner et archive
  Kaniko (5.2) ; `npm sbom` dans l'image de CI (5.4) ; comportement exact de `minimumReleaseAge` avec `internalChecksFilter` (5.4).
- **Non comparé** : haute disponibilité, tenue en charge, support, prix de licence, portabilité d'MCA hors d'un Mac.

---

## 8. Sources

**Notes de version de GitLab** :
[19.5](https://docs.gitlab.com/releases/19/gitlab-19-5-released/) (15/10/2026) ·
[19.4](https://docs.gitlab.com/releases/19/gitlab-19-4-released/) (17/09/2026) ·
[19.3](https://docs.gitlab.com/releases/19/gitlab-19-3-released/) (20/08/2026) ·
[19.2](https://docs.gitlab.com/releases/19/gitlab-19-2-released/) (16/07/2026) ·
[19.1](https://docs.gitlab.com/releases/19/gitlab-19-1-released/) (18/06/2026) ·
[19.0](https://docs.gitlab.com/releases/19/gitlab-19-0-released/) (21/05/2026) ·
[18.10](https://docs.gitlab.com/releases/18/gitlab-18-10-released/) ·
[18.8](https://docs.gitlab.com/releases/18/gitlab-18-8-released/) (15/01/2026).

**Documentation de GitLab** :
[auto-remédiation des dépendances](https://docs.gitlab.com/user/application_security/remediate/dependency_scanning_auto_remediation/) ·
[résolution agentique des changements cassants](https://docs.gitlab.com/user/application_security/dependency_scanning/agentic-breaking-change-resolution/) ·
[Fix CI/CD Pipeline Flow](https://docs.gitlab.com/ci/pipelines/fix_pipeline/) ·
[rescan continu](https://docs.gitlab.com/user/application_security/continuous_vulnerability_scanning/) ·
[données de risque (EPSS, KEV, atteignabilité)](https://docs.gitlab.com/user/application_security/vulnerabilities/risk_assessment_data/) ·
[politiques de gestion des vulnérabilités](https://docs.gitlab.com/user/application_security/policies/vulnerability_management_policy/) ·
[analyse des images en service](https://docs.gitlab.com/user/clusters/agent/vulnerabilities/) ·
[environnements et Auto Rollback](https://docs.gitlab.com/ci/environments/).

**Blog et communiqués de GitLab** :
[communiqué 19.2](https://about.gitlab.com/press/releases/2026-07-16-gitlab-19-2-brings-governed-agentic-automation/) ·
[auto-remédiation des dépendances (article en français)](https://about.gitlab.com/fr-fr/blog/dependency-scanning-auto-remediation/) ·
[résolution agentique des failles SAST](https://about.gitlab.com/blog/automate-remediation-with-ready-to-merge-ai-code-fixes/) ·
[disponibilité générale de Duo Agent Platform](https://about.gitlab.com/press/releases/2026-01-15-gitlab-announces-duo-agent-platform-general-availability/) ·
[Agent Platform auto-hébergée et modèles apportés par le client](https://about.gitlab.com/blog/agentic-ai-enterprise-control-self-hosted-duo-agent-platform-and-byom/) ·
[nouveaux modèles auto-hébergés (19.0)](https://about.gitlab.com/blog/more-ai-models-for-duo-agent-platform-self-hosted/).

**Contexte** :
[CRA, obligations de déclaration au 11/09/2026](https://www.mccannfitzgerald.com/knowledge/data-privacy-and-cyber-risk/cyber-resilience-act-reporting-obligations-apply-from-11-september-2026) ·
[CRA, page du NCSC irlandais](https://ncsc.gov.ie/cra/) ·
[texte du règlement (UE) 2024/2847](https://eur-lex.europa.eu/eli/reg/2024/2847/oj) ·
[paquets malveillants publiés dans OSV (OpenSSF)](https://openssf.org/?p=11003) ·
[ver « Shai-Hulud 2.0 » et délai de maturité en défense (Elastic)](https://www.elastic.co/blog/shai-hulud-worm-2-0-updated-response) ·
[nouvelle vague « Shai-Hulud » (InfoWorld)](https://www.infoworld.com/article/4095604/new-shai-hulud-worm-spreading-through-npm-github-2.html).
