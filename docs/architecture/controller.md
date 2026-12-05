# Le contrôleur MCA (`mca-controller`)

> **Navigation** : [Vue fonctionnelle](tech-choices/functional-overview.md) · [Architecture](overview.md) · [Workers IA](workers.md) · [Glossaire](../manuals/glossary.md)

Document de référence du composant central de la plateforme. **Partie 1** : ce qu'il fait et ce que chacun en voit, sans vocabulaire
interne. **Partie 2** : comment il est construit (déploiement, routes, données, états, séquences, sécurité, exploitation).
Les règles de gestion qu'il applique sont dans `docs/manuals/administrator/business-rules.md` (R1 à R19) : ce document
y renvoie sans les recopier. Chaque affirmation technique renvoie à une fonction de `code/internal/controller/` ou de `code/internal/core/`.

Sommaire
- Partie 1 — fonctionnelle : [1.1 En une page](#11-en-une-page) · [1.1 bis Pourquoi un contrôleur fait pour MCA](#11-bis-pourquoi-un-contrôleur-fait-pour-mca--ce-que-les-outils-existants-ne-font-pas) · [1.2 Ce qu'il décide, ce qu'il ne fait jamais](#12-ce-quil-décide-ce-quil-ne-fait-jamais) ·
  [1.3 Ses responsabilités](#13-ses-responsabilités) · [1.4 Ce que voient le développeur et l'administrateur](#14-ce-que-voient-le-développeur-et-ladministrateur) ·
  [1.5 Scénarios racontés](#15-scénarios-racontés) · [1.6 Deux mécanismes en détail : archives de code, conflit avec `main`](#16-deux-mécanismes-en-détail--archives-de-code-conflit-avec-main)
- Partie 2 — technique : [2.1 Nature et déploiement](#21-nature-et-déploiement) · [2.2 Architecture](#22-schéma-darchitecture) ·
  [2.3 Interactions et authentification](#23-interactions-et-authentification) · [2.4 Catalogue des routes](#24-catalogue-des-routes) ·
  [2.5 Modèle de données](#25-modèle-de-données) · [2.6 États d'une tâche](#26-états-dune-tâche) · [2.7 Schémas de séquence](#27-schémas-de-séquence) ·
  [2.8 Boucle de réconciliation](#28-la-boucle-de-réconciliation) · [2.9 Classement des échecs et politique](#29-classement-des-échecs-et-politique) ·
  [2.10 Sécurité](#210-sécurité) · [2.11 Exploitation](#211-exploitation) · [2.12 Contrôleur, cœur et workers](#212-contrôleur-cœur-et-workers) ·
  [2.13 Points d'attention ouverts](#213-points-dattention-ouverts) · [Annexe : vérification de ce document](#annexe--vérification-de-ce-document)

---

# Partie 1 — Fonctionnelle

## 1.1 En une page

Le contrôleur est **le seul composant de la plateforme à qui l'on fait confiance pour décider**. Tous les autres exécutent :
Renovate propose des mises à jour, Woodpecker exécute un pipeline, l'IA locale propose des corrections, Argo CD applique ce qui est
écrit dans le dépôt des déploiements. Aucun d'eux ne peut fusionner une PR ni mettre quelque chose en production.

```mermaid
flowchart LR
    subgraph sources["Propositions (sans droit de fusion)"]
        dev["Développeur ou Renovate<br/>ouvre une PR sur Forgejo"]
    end
    subgraph exec["Exécutants"]
        ci["Woodpecker (CI)<br/>exécute les étapes"]
        ia["Job IA isolé + oMLX<br/>propose un diff"]
        argo["Argo CD<br/>déploie apps-gitops"]
    end
    ctrl["mca-controller<br/>seule autorité de décision"]
    prod["Préproduction puis Production<br/>+ dette de sécurité"]

    dev -- "1. PR ouverte" --> ci
    ctrl -- "2. dicte le pipeline" --> ci
    ci -- "3. soumet résultats<br/>(fichiers, OSV, Sonar)" --> ctrl
    ctrl -. "4. échec code/qualité :<br/>confie puis vérifie le diff" .-> ia
    ia -. "4. rend un diff<br/>publié sur la PR" .-> ctrl
    ctrl -- "5. crée la préproduction<br/>et vérifie le démarrage" --> argo
    ctrl -- "6. fusionne, promeut<br/>ou revient en arrière" --> argo
    argo --> prod
    ctrl -. "7. surveille la prod (6 h)<br/>et tient l'issue de dette" .-> prod
```

**Légende du schéma fonctionnel (`1` à `7`) :**

1. **Ouverture d'une PR** : un développeur ou Renovate ouvre une PR dans Forgejo ; aucun des deux ne peut fusionner ni choisir son propre pipeline ([§1.2](#12-ce-quil-décide-ce-quil-ne-fait-jamais)).
2. **Pipeline dicté** : Woodpecker demande au contrôleur quel pipeline exécuter ; le contrôleur impose le pipeline central et ignore tout fichier de pipeline présent dans la PR ([§1.3](#13-ses-responsabilités), [§2.7.1](#271-validation-nominale-scénario-a)).
3. **Contrôles et verdicts** : les étapes de CI appellent le contrôleur qui juge les fichiers modifiés, les failles connues (OSV) et la qualité (SonarQube) ([§1.3](#13-ses-responsabilités), [§1.5 — A, C, D](#15-scénarios-racontés)).
4. **Réparation IA encadrée (si échec code ou qualité)** : le contrôleur prépare une copie du code, lance un Job d'IA sans accès Git ni Kubernetes, vérifie chaque ligne du diff rendu puis publie lui-même le commit, ce qui relance le pipeline complet ([§1.5 — B](#15-scénarios-racontés), [§2.7.2](#272-échec-classé-puis-réparation-par-lia-scénario-b)).
5. **Préproduction et preuves** : le contrôleur écrit l'image exacte (digest) dans `apps-gitops`, confirme qu'Argo CD et les pods démarrent sains, puis archive les preuves dans Forgejo ([§2.7.1](#271-validation-nominale-scénario-a)).
6. **Fusion, production et retour arrière** : si toutes les conditions sont réunies pour ce commit précis, le contrôleur fusionne en `fast-forward`, écrit le même digest en production, vérifie le démarrage réel et revient automatiquement à l'ancienne image sinon ([§1.5 — A, F](#15-scénarios-racontés), [§2.7.5](#275-fusion-mise-en-production-vérification-et-retour-arrière-scénarios-a-et-f)).
7. **Surveillance continue et gouvernance** : toutes les 6 h, le contrôleur scanne les dépendances en production contre OSV, déclenche un rafraîchissement du fichier de verrouillage pour les failles indirectes atteignables, met à jour l'issue de dette et obéit aux gestes d'administration (Pause, reprise, oubli, retenue ; [§1.5 — G](#15-scénarios-racontés), [§2.2](#22-schéma-darchitecture), [§2.8](#28-la-boucle-de-réconciliation)).

En résumé, le contrôleur :

- **dicte le pipeline** que Woodpecker exécute pour chaque PR (le fichier de pipeline éventuellement présent dans la PR est ignoré) ;
- **juge** chaque étape qui compte : les fichiers modifiés sont-ils permis, la PR ajoute-t-elle une faille, le code passe-t-il la
  porte de qualité, l'application démarre-t-elle en préproduction ;
- **fait réparer** par l'IA locale un test cassé ou un défaut de qualité, puis **contrôle lui-même** la correction avant de la publier ;
- **fusionne** la PR, **met en production** exactement l'image qui a été testée, **vérifie** qu'elle démarre, et **revient en arrière**
  sinon ;
- **informe** : commentaires sur les PR, étiquettes, issue « MCA — dette de sécurité » de chaque dépôt, état lu par `--verify` ;
- **surveille** : la production contre les failles publiées (toutes les 6 h), Renovate (s'il cesse de passer, c'est signalé) ;
- **obéit aux gestes de l'administrateur** : Pause de la plateforme, reprise d'un projet arrêté, oubli d'un projet retiré, retenue
  de démonstration de la console.

**Ce qu'il est, concrètement** : un service web compilé en **Go** (`mca-controller`), un seul processus, qui tourne dans le cluster
(namespace `mca-system`). Il répond aux appels du pipeline et des Jobs d'IA, et toutes les 60 secondes il fait le tour de ce qui est en
cours pour relancer ce qui attend et nettoyer ce qui est fini. Il garde sa mémoire dans un fichier (`state.json`) sur un petit disque (1 Gio) qui
survit à ses redémarrages. Ce n'est **pas un « opérateur » Kubernetes** : il ne définit aucune ressource personnalisée (CRD)
à lui ; il pilote Kubernetes (Jobs d'IA, lecture des pods et des applications Argo CD) comme un client ordinaire.

**Pourquoi un seul composant de confiance** : si Renovate pouvait fusionner, une mise à jour passerait sans tests ; si l'IA pouvait
pousser du code, elle pourrait désactiver un test pour « réussir » ; si le pipeline était celui de la PR, une PR pourrait retirer ses
propres contrôles. En concentrant les décisions dans un programme déterministe (aucune décision n'est prise par une IA), on peut les
lire, les tester et les auditer.

## 1.1 bis Pourquoi un contrôleur fait pour MCA : ce que les outils existants ne font pas

> Cette section explique pourquoi le projet a son propre contrôleur au lieu d'un produit du marché. Elle s'appuie sur la documentation
> des outils, relue le 29/10/2026 (sources en fin de section). Principe du projet : **ne pas réinventer la roue**. Chaque fois qu'un
> outil standard fait une partie du travail, on l'utilise. Le contrôleur ne fait que ce qu'aucun d'eux ne fait.

**Le besoin (règle R1)** : qu'une faille connue soit corrigée et **mise en production le plus vite possible**, sans intervention humaine
quand c'est possible. Concrètement : la mise à jour est proposée, les tests cassés sont réparés par l'IA, l'application n'est déployée que
si ses tests passent et si elle démarre, et un correctif de sécurité passe **avant** toute autre modification du projet. Tout cela sur la
machine de l'utilisateur, avec une forge hébergée chez lui (Forgejo) : le code ne part pas chez un tiers.

**Ce que font les outils standards, et où ils s'arrêtent**

| Outil | Ce qu'il fait (et que nous utilisons) | Ce qu'il ne fait pas |
|---|---|---|
| **Renovate** (robot de mises à jour) | surveille les librairies de chaque dépôt et ouvre les PR de mise à jour ; pour une faille d'une librairie **directe**, il ouvre aussitôt une PR étiquetée `security` | sur une forge hébergée chez soi, il ne voit les failles que des librairies **directes** (*« You will only get OSV-based vulnerability alerts for direct dependencies »*) ; ses alertes complètes (librairies indirectes comprises) ne fonctionnent **que sur GitHub** (`vulnerabilityAlerts` : *« supported only on GitHub »*) ; il ne teste rien, ne répare rien, ne déploie rien ; il ne doit pas fusionner (R5) |
| **Dependabot** (robot de GitHub) | corrige aussi les failles des librairies **indirectes** npm depuis 2022, en montant si besoin la librairie parente | n'existe **que sur GitHub** : inutilisable avec Forgejo |
| **Woodpecker** (CI) | exécute un pipeline pour chaque PR | ne juge pas les résultats, ne range pas les PR par priorité, ne fusionne pas, ne déploie pas |
| **OSV-Scanner** (Google) | trouve les failles connues de toutes les librairies d'un fichier de verrouillage, directes et indirectes | ne fait que constater ; sa fonction de correction (`osv-scanner fix`) est **expérimentale** et n'ouvre pas de PR |
| **`npm audit fix`** | remplace dans le fichier de verrouillage les versions en faille par des versions corrigées compatibles | n'ouvre pas de PR, ne teste rien |
| **SonarQube** | analyse la qualité et la sécurité du code lui-même | ne décide rien de la suite |
| **Argo CD** | déploie ce qui est écrit dans le dépôt des déploiements | ne vérifie pas que ce qui est déployé a été testé, ne revient pas en arrière tout seul |
| **Files de fusion avec priorités** (Mergify, file de fusion de GitHub, « merge trains » de GitLab) | font passer certaines PR avant d'autres | services liés à GitHub ou GitLab ; passer devant la file y est réservé à un geste d'administrateur ou expérimental |
| **IA de réparation** (OpenHands + modèle local) | propose une correction d'un test cassé | n'a aucun droit : sans contrôle, elle pourrait désactiver un test pour « réussir » |

**Le trou que rien ne comble** : aucun produit ne relie ces briques en une chaîne qui, **sur une forge hébergée chez soi** :
- repère **toutes** les failles en production, y compris celles des librairies indirectes que Renovate n'y voit pas ;
- fait passer un correctif de sécurité **avant** toutes les autres PR du projet ;
- fait réparer les tests par une IA **sans lui faire confiance**, en contrôlant chaque ligne qu'elle rend ;
- ne déploie **que** l'image exacte qui a été testée, vérifie qu'elle démarre et revient en arrière sinon ;
- dit tout ce qu'elle fait (commentaires, étiquettes, issue de dette).

Le cas des librairies indirectes est classique, et il est résolu sur GitHub par Dependabot. Le manque vient du choix d'une forge hébergée
chez soi, pas d'un mauvais choix de Renovate. C'est ce qui justifie le contrôleur : il **assemble** les briques standards (Renovate,
Woodpecker, OSV-Scanner, SonarQube, Argo CD, IA locale) et n'ajoute que ce qui manque : décider, ordonner, contrôler l'IA, vérifier la
production, et surveiller les librairies indirectes.

### Le circuit d'une faille : surveiller, vérifier, décider

Trois rôles différents, tenus par des acteurs différents :

| Rôle | Qui | Quand |
|---|---|---|
| **Surveiller** les nouvelles failles et **proposer** une correction | Renovate (librairies directes) et le contrôleur, par le scan de la production (toutes les librairies) | en continu, sans qu'aucun code ne change |
| **Vérifier** une PR | la CI (pipeline Woodpecker dicté par le contrôleur) | à chaque PR |
| **Décider** (attendre, réparer, fusionner, mettre en production, revenir en arrière) | le contrôleur | à chaque étape |

**Pourquoi un surveillant permanent, en plus de la CI** : une librairie saine hier peut être déclarée en faille aujourd'hui, sans
qu'aucun code n'ait changé. La CI ne le voit pas, puisqu'aucune PR n'est ouverte. Renovate surveille, mais seulement les librairies
directes sur notre forge. Le contrôleur comble ce manque. Il analyse `main` (ce qui tourne en production) à l'enregistrement d'un projet,
à chaque fusion et toutes les 6 heures, avec la base publique OSV : c'est en quelque sorte un « Renovate bis » pour les librairies
indirectes. Il **constate** la faille dans l'issue « MCA — dette de sécurité » et, avec **MCA-231** (réalisé), fait ouvrir **tout de
suite** la mise à jour du fichier de verrouillage qui la corrige, étiquetée `security` (MCA-217, MCA-232), au lieu d'attendre la maintenance
nocturne de Renovate (jusqu'à 24 h). À chaque tour de réconciliation, il classe les failles de `main` qui ont un correctif publié :
- **directe** : Renovate ouvre lui-même sa PR de sécurité, le contrôleur n'intervient pas ;
- **indirecte atteignable** : la plus petite version corrigée est permise par toutes les fourchettes des librairies qui l'embarquent, donc
  régénérer le fichier de verrouillage la corrige ;
- **indirecte à monter à la main** : fourchette trop étroite ou illisible, version forcée (`overrides`), librairie introuvable. Dans le
  doute, toujours « à la main » : une PR de sécurité qui ne corrigerait rien ferait attendre toutes les autres PR du projet (R1).

S'il reste une faille atteignable et qu'aucune PR `renovate/lock-file-maintenance` n'est ouverte, il crée un Job Renovate copié du CronJob
`renovate`, pour ce seul dépôt : maintenance du fichier de verrouillage permise à tout moment et traitée en premier ; calendrier des autres
mises à jour, limites et configuration inchangés. Une nouvelle demande au plus toutes les `LOCK_REFRESH_RETRY_SECONDS` (par défaut 30 min,
deux passages de Renovate) ; une PR de maintenance en attente de recréation (conflit avec `main`) déclenche aussi un passage. Rien n'est
demandé en Pause (le calcul continue pour l'issue de dette), sans correctif publié, pour une librairie directe, quand le CronJob est
suspendu (retenue de démonstration, retrait de projet) ou qu'un passage est en cours. L'issue de dette montre une section « Bibliothèques
indirectes » : PR de sécurité ouverte, ou demandée à telle heure, ou en attente (Pause, Renovate suspendu, refus de Kubernetes), et chaque
faille « À monter à la main » avec sa raison. *Limites connues* : la maintenance compte dans la limite de PR ouvertes de Renovate
(`prConcurrentLimit` à 2), contrairement aux PR d'alerte ; `prPriority` posé dans `lockFileMaintenance` fonctionne mais Renovate affiche un
avertissement de validation dans le journal de ce passage ; la régénération rafraîchit aussi les autres librairies indirectes. Un correctif
plus ciblé, fabriqué avec un outil standard (`npm audit fix`, `osv-scanner fix`), reste une amélioration possible (MCA-235).

**Dans la CI, la recherche de failles vérifie la PR elle-même** : la PR ajoute-t-elle une faille (refus) ou en retire-t-elle une (c'est
un correctif, qui passe en priorité) ? Elle ne lit que le fichier de verrouillage (OSV-Scanner) et n'a besoin ni de l'installation ni
des tests.

**Comment un correctif est reconnu, pour passer en premier (décision MCA-232, 29/10/2026)** : par l'étiquette `security`, posée par celui
qui sait qu'il corrige une faille.
- **Renovate** la pose sur ses PR de sécurité.
- **La plateforme** la pose sur la mise à jour du fichier de verrouillage qu'elle fait ouvrir (MCA-231, réalisé) : c'est le contrôleur qui l'ajoute, dès la première étape du pipeline et à chaque tour de réconciliation, car Renovate ne retouche plus les étiquettes d'une PR dès qu'un autre compte les a modifiées : elle n'est donc jamais retirée. Une maintenance de routine, sans faille indirecte, n'est pas étiquetée.
- **Un développeur** la pose sur sa PR : c'est déjà pris en compte.
- Quand **personne ne sait** qu'une PR corrige une faille (maintenance de routine, montée d'une librairie qui en entraîne une autre),
  c'est la recherche de failles de la CI qui le découvre (MCA-229, réalisé) : à l'étape `security-gate`, si la PR retire au moins une faille de
  `main` (calculé dans les deux modes de la porte, absolue comme progressive, sans changer le verdict), la plateforme lui pose l'étiquette
  (visible dans Forgejo, R6) et la PR passe aussitôt avant les autres PR du projet.
- La plateforme ne retire jamais une étiquette `security`.

Le contrôleur lit l'étiquette à la première étape du pipeline (`candidate-policy`), puis la **relit dans Forgejo au moment de décider**
(`refresh_security_labels`, appelée par `security_blocker` avant chaque décision : réparation, fusion, reprise après attente). Une étiquette
posée ou retirée après l'ouverture compte donc tout de suite, sans nouveau pipeline ; une PR étiquetée dont le pipeline n'a pas encore
commencé est suivie dès maintenant et passe d'abord. Forgejo muet : rien ne change.

**Ordre des étapes de la CI** (MCA-229, réalisé) : admission (`candidate-policy`) → recherche de failles (`security`, `security-gate`) →
installation → tests → qualité (SonarQube) → image → préproduction. **Décidé le 29/10/2026** : la recherche de failles passe juste après
l'admission, avant l'installation. Le pipeline de référence (enregistrement d'un projet) et la vérification de `main` ne changent pas.
*« Il est logique de tester d'abord si il y a des failles de sécurité en premier »* (utilisateur). Ainsi un
correctif est reconnu en moins d'une minute, même quand ses tests cassent, une PR qui ajoute une faille est arrêtée sans réparation
inutile par l'IA, et une librairie connue comme malveillante est refusée avant même d'être téléchargée (l'installation, faite sans
scripts `npm ci --ignore-scripts`, n'exécutait déjà aucun code des librairies).

Pour aller plus loin : document de décision MCA-229, `design.md` (circuit complet, schémas), `legacy/ARCHITECTURE_ET_DECISIONS.md` (R1, MCA-213, MCA-217, MCA-232).

*Sources (relues le 29/10/2026)* : [documentation Renovate, options `osvVulnerabilityAlerts` et `vulnerabilityAlerts`](https://docs.renovatebot.com/configuration-options/) ;
[GitHub, « Unlocking security updates for transitive dependencies with npm » (2022)](https://github.blog/security/supply-chain-security/unlocking-security-updates-for-transitive-dependencies-with-npm/) ;
[OSV-Scanner, correction guidée (expérimentale)](https://google.github.io/osv-scanner/experimental/guided-remediation/) ;
files de fusion : compte rendu de l'état de l'art du 29/10/2026 au journal de `legacy/PLAN_AND_REVIEW.md` (§8.2).

## 1.2 Ce qu'il décide, ce qu'il ne fait jamais

| Il décide | Sur quelle base |
|---|---|
| qu'une PR est **admissible** (fichiers, scripts de build, rétrogradations de dépendances) | le contrat du projet (`config/projects.yaml` : chemins modifiables et interdits) et l'auteur de la PR (développeur, Renovate, IA) |
| qu'une PR **n'ajoute pas de faille** connue | le rapport du scanner OSV, comparé aux failles déjà présentes dans `main` pour une mise à jour de sécurité de Renovate (règle « progressive ») |
| que le **code est de qualité suffisante** | le verdict de SonarQube, qu'il lit lui-même avec son propre jeton |
| qu'un **échec** doit être confié à l'IA, réessayé (panne technique) ou remonté à un humain | le classement de l'échec (§2.9) |
| qu'une **correction de l'IA** est publiable | ses propres contrôles du diff (chemins, tests neutralisés, dépendances ajoutées ou rétrogradées, secrets, scripts) |
| que la **préproduction est saine** | Argo CD synchronisé et en bonne santé, pods prêts **avec la bonne image** |
| qu'une PR est **validée**, donc fusionnable | toutes les conditions réunies pour le commit exact (§2.7.1) |
| que la **production est saine** ou doit être **annulée** | démarrage réel et réponse de l'application dans le délai du contrat |

| Il ne fait jamais | Pourquoi |
|---|---|
| laisser Renovate ou l'IA fusionner | R5 : une seule autorité de fusion |
| exécuter le fichier de pipeline d'une PR | une PR pourrait retirer ses propres contrôles |
| confier une faille de sécurité ou un diff interdit à l'IA | ce n'est pas un bug à corriger mais une décision humaine (R2) |
| déployer avec des tests unitaires cassés | R2, non configurable |
| laisser en production une application qui ne démarre pas | R3 : retour arrière automatique, non configurable |
| forcer une poussée Git (`--force`) | une branche modifiée entre-temps fait échouer la publication : rien n'est écrasé |
| donner à l'IA un accès à Git ou à Kubernetes | l'IA reçoit une copie du code et rend un diff ; c'est le contrôleur qui publie |
| décider sur un résultat inconnu | « inconnu » n'est jamais un succès : réessais, puis escalade (ou déploiement « non analysé » pour une mise à jour de sécurité, R1) |

## 1.3 Ses responsabilités

| Responsabilité | En une phrase |
|---|---|
| Imposer le pipeline | Woodpecker lui demande, à chaque évènement, quel pipeline exécuter ; il répond avec le pipeline central (PR), la vérification de `main` (push sur `main`), le pipeline de référence (lancement manuel) ou un pipeline vide (autre branche). |
| Juger une PR | Il contrôle les fichiers touchés, les failles (OSV), la qualité (SonarQube) et le démarrage en préproduction, chacun appelé par une étape du pipeline. |
| Demander une préproduction | Il écrit dans le dépôt des déploiements (`apps-gitops`) l'environnement de la PR avec l'image exacte construite ; Argo CD le crée ; une seule préproduction à la fois. |
| Faire réparer par l'IA | Il prépare une copie du code au commit exact, lance un Job éphémère d'IA, reçoit son diff, le contrôle et le publie sur la branche de la PR (3 tentatives au plus). |
| Fusionner et mettre en production | Fusion « fast-forward » uniquement, sur une branche à jour ; puis écriture de l'empreinte de l'image (digest) dans la production du projet ; Argo CD déploie. |
| Vérifier la production, revenir en arrière | Il attend le démarrage réel ; sinon il réécrit l'ancienne image dans le dépôt des déploiements et arrête les promotions du projet. |
| Tenir la dette de sécurité | Une issue par dépôt : failles connues en production, défauts de qualité non corrigés, PR de sécurité en attente d'un humain, alerte Renovate ; rappel toutes les 6 h sur les PR en attente. |
| Faire corriger les failles indirectes (MCA-231) | Quand `main` a une faille d'une librairie indirecte dont le correctif est atteignable, il demande tout de suite à Renovate un passage dédié au dépôt et étiquette `security` la PR de mise à jour du fichier de verrouillage ; les autres failles indirectes sont listées « à monter à la main ». |
| Surveiller la production | Toutes les 6 h, il interroge la base OSV avec les dépendances de `main` ; une faille avec correctif disponible depuis plus de 24 h est signalée comme prioritaire. |
| Surveiller Renovate | Il signale un passage en échec, une absence de passage depuis plus de deux intervalles, une base de failles illisible ou trop vieille. |
| Geler la plateforme (Pause) | Les pipelines attendent une approbation et les nouveaux travaux automatiques sont suspendus. La démonstration publique peut faire avancer sa seule PR de présentation (§2.7.8). |
| Se rétablir seul | Après un redémarrage, il reprend ce qui était en cours (fusion faite mais non notée, promotion commencée, Job perdu) sans rien refaire deux fois. |

## 1.4 Ce que voient le développeur et l'administrateur

| Moment | Le développeur voit (dans Forgejo) | L'administrateur voit |
|---|---|---|
| PR ouverte | le pipeline MCA démarre ; le statut `mca/validated` est en attente | — |
| Un test casse | commentaire « réparation lancée (tentative n/3) » avec l'extrait de l'erreur ; étiquette `stop-updating` sur une PR de Renovate | — |
| L'IA a corrigé | commentaire « correctif publié » avec les fichiers changés ; un commit signé « MCA Publisher » sur la branche ; le pipeline repart | — |
| Validée | commentaire récapitulatif par niveau (intégrité, sécurité, qualité, tests, démarrage) ; statut `mca/validated` vert ; fusion puis mise en production | `--verify` : production à jour |
| Validée en mode dégradé (mise à jour de sécurité seulement) | même commentaire avec les failles restantes ou les défauts de qualité ; étiquette `mca-degraded` | issue « dette de sécurité » mise à jour |
| Escaladée | commentaire « intervention humaine requise » avec la raison ; étiquette `mca-escalated` ; aucune fusion | issue « dette de sécurité » (si PR de sécurité) ; rappel toutes les 6 h ; `--verify` |
| En conflit avec `main` (PR de Renovate) | commentaire « Renovate va la recréer sous 30 min » ; escalade si rien ne se passe | — |
| Retour arrière en production | commentaire « la promotion a échoué, rollback committé » | projet arrêté (`--verify`, issue de dette « correctif fusionné mais non déployé ») ; reprise par `mca-platform day0 --resume-project NOM "raison"` |
| Commit poussé sur `main` sans passer par une PR validée | le pipeline de `main` échoue : rien n'est construit ni déployé | violation enregistrée dans l'état (`/api/state`, `violations`) |
| Plateforme en Pause | une fois par PR : « plateforme en pause depuis … » ; le pipeline attend | `mca-platform platform status` = « EN PAUSE » ; `/healthz` : `paused` |

## 1.5 Scénarios racontés

Chaque scénario a son schéma de séquence technique au §2.7.

**A — Une PR ordinaire jusqu'en production** ([séquence §2.7.1](#271-validation-nominale-scénario-a) et [§2.7.5](#275-fusion-mise-en-production-vérification-et-retour-arrière-scénarios-a-et-f)). Un développeur ouvre une PR. Woodpecker demande au contrôleur quel pipeline exécuter et
reçoit le pipeline central. Première étape : le contrôleur vérifie que la PR ne touche que des fichiers permis. Puis le scan des failles
(verdict rendu par le contrôleur, avant l'installation et les tests), les tests unitaires, l'analyse SonarQube si elle est activée (verdict rendu par le contrôleur),
la construction de l'image. Le contrôleur crée la préproduction avec cette image exacte et confirme qu'elle démarre. Les preuves
(journaux, rapports) sont archivées dans Forgejo. À la dernière étape, le contrôleur revérifie tout pour ce commit précis, publie
le statut vert, fusionne, écrit l'image dans la production et attend qu'elle démarre et réponde. La préproduction est supprimée.

**B — Un test cassé, réparé par l'IA** ([séquence §2.7.2](#272-échec-classé-puis-réparation-par-lia-scénario-b)). Même début, mais les tests unitaires échouent. Le contrôleur lit le journal de l'étape, classe
l'échec « code », libère la préproduction, fait une copie du code au commit exact et lance un Job d'IA isolé (sans accès à Git, ni à
Kubernetes). L'IA modifie le code, relance elle-même les tests, et rend son diff. Le contrôleur contrôle le diff (pas de test désactivé,
pas de dépendance ajoutée, pas de fichier interdit, pas de secret), le publie comme un commit normal sur la branche et commente la PR.
Le nouveau commit relance le pipeline complet. Au bout de 3 tentatives sans succès : escalade.

**C — Mise à jour de sécurité de Renovate en mode « sécurité d'abord »** ([séquence §2.7.3](#273-sécurité-dabord-et-déploiement-dégradé-scénario-c)). Renovate ouvre une PR qui retire une faille. La règle des failles
est « progressive » : la PR passe si elle n'ajoute aucune faille et en retire au moins une, même s'il en reste. Si SonarQube trouve un
défaut, l'IA tente de le corriger (3 fois) ; si elle n'y arrive pas, la PR part **quand même** en production, marquée « mode dégradé »,
et les défauts restants vont dans l'issue de dette. Les tests unitaires, eux, ne sont jamais tolérés (R2).

**D — Une faille bloquante** ([séquence §2.7.1](#271-validation-nominale-scénario-a), étape `security-gate`, et [classement §2.9](#29-classement-des-échecs-et-politique)). Une PR de développeur ajoute une dépendance vulnérable. L'étape de sécurité, qui vient juste après l'admission
et donc avant l'installation et les tests, échoue ; le contrôleur classe l'échec « sécurité » : **pas d'IA**, escalade immédiate avec la
liste des failles. Rien n'est fusionné.

**E bis — La sécurité d'abord : une autre PR attend la PR de sécurité** ([état `awaiting-security` §2.6](#26-états-dune-tâche) et [séquence §2.7.5](#275-fusion-mise-en-production-vérification-et-retour-arrière-scénarios-a-et-f)). Renovate ouvre la PR
de sécurité n° 2 et une PR de maintenance n° 3 ; un développeur a aussi une PR ouverte. Tant que la n° 2 n'est pas fusionnée, les autres
PR du projet sont testées, mais **ni réparées par l'IA ni fusionnées** : au moment où elles le seraient, le contrôleur les met en
`awaiting-security`, rend leur préproduction et commente « en attente du correctif de sécurité #2 ». L'attente continue si la n° 2 est
confiée à un humain. Dès que la n° 2 est fusionnée (ou fermée), chaque PR en attente est remise à jour sur `main` et revérifiée en entier
par un nouveau pipeline. Ordre de priorité : d'abord les PR étiquetées `security` (par Renovate, par un développeur ou par la plateforme elle-même quand sa
recherche de failles découvre un correctif, MCA-229 : l'étiquette est lue quel que soit l'auteur, à l'étape `candidate-policy` puis relue à chaque
décision), puis les PR qui retirent au moins une
faille de `main`, puis toutes les autres ; à priorité égale, l'ordre d'arrivée (numéro de PR). Ainsi `main` n'avance jamais sous une PR de
sécurité en cours de réparation : le cas E ci-dessous ne se produit plus entre une PR de sécurité et une autre PR. Juste avant de fusionner,
le contrôleur revérifie qu'aucune PR n'est devenue prioritaire depuis la validation (MCA-229, course fermée) ; si oui, la PR passe en attente.

**E — Deux PR de Renovate en parallèle, l'une fusionnée avant l'autre** ([séquence §2.7.4](#274-conflit-avec-main-scénario-e-arbitrage-mca-213) ; ne se produit plus quand l'une des deux est une PR de sécurité : voir E bis). Renovate a deux PR ouvertes ;
la première, réparée par l'IA, est en cours de validation quand la seconde est fusionnée. `main` a avancé. À la validation de la première,
le contrôleur demande à Forgejo de remettre sa branche à jour ; Forgejo répond « conflit ». Comme c'est une PR de robot, le contrôleur ne
dérange pas d'humain : il libère la préproduction, retire l'étiquette `stop-updating` (pour que Renovate ait le droit de toucher à la
branche), commente « Renovate va la recréer sous 30 min » et attend. Si Renovate recrée la branche, le pipeline repart normalement. S'il
ne la recrée pas dans les deux passages (30 min ; 2 min en tempo rapide), escalade. Le détail est au §1.6.2.

**F — La production ne démarre pas** ([séquence §2.7.5](#275-fusion-mise-en-production-vérification-et-retour-arrière-scénarios-a-et-f)). La PR est validée et fusionnée ; la nouvelle image est écrite dans la production. Elle plante au
démarrage. Le contrôleur écrit l'ancienne image dans le dépôt des déploiements (Argo CD revient en arrière), commente la PR et **arrête
les promotions du projet** : plus rien n'est mis en production pour ce projet tant que l'administrateur ne l'a pas repris. À la reprise,
la correction fusionnée est redéployée aussitôt, avec les mêmes contrôles.

**G — Plateforme en Pause, ou retenue de démonstration** ([séquences §2.7.7](#277-pause-de-la-plateforme-et-reprise-scénario-g) et [§2.7.8](#278-retenue-de-démonstration-console-quick-start-pas-à-pas)). L'administrateur pose la Pause (`mca-platform platform pause`, ou la console).
Le contrôleur demande à Woodpecker d'exiger une approbation pour chaque pipeline de chaque projet ; un développeur peut pousser, son
pipeline attend. Les nouveaux travaux automatiques sont suspendus et le ménage continue. À la levée, le contrôleur rétablit le réglage
d'origine de chaque dépôt et approuve les pipelines en attente. La retenue de démonstration s'applique à un seul projet. La console
ouvre ses portes une à une (réparation, fusion, scan) et lève la retenue sans délai d'expiration automatique. Pendant une démonstration
publique, le présentateur autorise les essais, la réparation, la fusion et le déploiement de la seule PR présentée, pendant que la
plateforme reste en Pause (§2.7.7 et §2.7.8).

## 1.6 Deux mécanismes en détail : archives de code, conflit avec `main`

*Écrite le 28/10/2026 pour éclairer deux décisions, rendues depuis (archives : rien à décider, suppression automatique réalisée par MCA-166 ;
conflit : MCA-213, réalisée par MCA-215, puis MCA-229 et MCA-231). Gardée comme explication détaillée de ces deux mécanismes ; les dates sont au registre.*

### 1.6.1 Les archives de code du contrôleur

**Ce que c'est.** Quand l'IA doit réparer une PR, le contrôleur fait une **copie du code de la PR au commit exact** (sans l'historique Git),
la compresse (fichier `.tgz`) et la range sur son disque, dans le dossier `bundles/` de son volume d'état (`start_repair`). Le nom dit à
quoi elle sert : `ci-admin_demo-break-2-ea252db9383c.tgz` = dépôt `ci-admin/demo-break`, PR n° 2, commit `ea252db9383c`.

**Pourquoi elle existe.** Le Job d'IA n'a **aucun accès** à Forgejo (ni identifiant Git, ni réseau vers Forgejo : §2.10). C'est voulu :
l'IA ne peut ni pousser du code, ni lire un autre dépôt, ni travailler sur une autre version que celle qui a échoué. Elle reçoit donc le code
du contrôleur, une seule fois, au démarrage du Job, par la route `GET /api/worker/snapshot`, avec un jeton valable pour ce seul Job.

**Combien de temps elle vit.**
- Dès que le Job rend son rapport (correction, absence de correction, panne), l'archive est **supprimée** (`compact_job_spec`, appelée
  dans tous les cas par `worker_patch`). Même chose quand le contrôleur constate qu'un Job a disparu sans rapport.
- Quand un projet est retiré, `forget-project` efface avec lui toutes ses archives et ses captures d'interface (`forget_code_copies`, MCA-340) :
  seuls les fichiers de son dépôt, noms comparés en entier (`demo-app` ne touche ni `demo-app2` ni `demo-app-2`) ; le nombre de fichiers
  effacés est rendu dans `forgotten.files` et noté au journal d'administration.
- Filet de sécurité : une fois par jour, toute archive de plus de **14 jours** (`ARTIFACT_RETENTION_DAYS`) est supprimée
  (`purge_state_volume`). Cette purge tourne au démarrage du contrôleur, puis toutes les 24 h tant qu'il ne redémarre pas.
- Une archive demandée après sa suppression répond « archive supprimée » (410) : le Job s'arrête sans rapport, ce qui est traité comme
  une panne technique (aucune tentative consommée, nouvelle tentative ; escalade après 2 pannes).

**Ce qu'elle pèse.** 12 à 16 Ko pour les projets de démonstration ; pour un vrai projet, le poids des sources compressées (sans
`node_modules`, sans `.git`). Le disque d'état est déclaré à 1 Gio ; `--verify` affiche son occupation et avertit dès 70 % (le disque
du nœud n'impose pas cette limite : c'est le contrôleur qui la mesure, `state_volume_usage`).

**Supprimer les archives à la main ?** Supprimer manuellement le contenu de `bundles/` ne
change rien au travail en cours **s'il n'y a pas de réparation active** ; pendant une réparation, supprimer son archive fait échouer
le Job (panne technique, relancée ensuite). En fonctionnement normal, aucune purge manuelle n'est nécessaire : la suppression après rapport,
l'oubli par `forget-project` et la purge des 14 jours suffisent.

### 1.6.2 Conflit avec `main` : ce que font le contrôleur et Renovate (contexte de MCA-213)

**Tranché le 28/10/2026** (registre `legacy/ARCHITECTURE_ET_DECISIONS.md` MCA-213, fiche : `legacy/ARBITRAGES_2026-10-28.md`) : **la sécurité
d'abord dans l'ordre de passage**. Une PR de sécurité passe avant toutes les autres PR du projet (Renovate et développeurs), même escaladée ;
**réalisé le 28/10/2026 (MCA-215)** : scénario E bis (§1.5), `security_blocker`, `wait_for_security`, `resume_security_waits`. Ce qui suit
décrit le conflit lui-même, qui reste possible entre deux PR dont aucune n'est une PR de sécurité. Voici les mécanismes du contrôleur qui y jouent, vérifiés dans le code.

**Comment le contrôleur suit une PR.** Une PR = une « tâche », repérée par dépôt et numéro de PR (`ci-admin/demo-break#2`). Quand
Renovate recrée sa branche (même numéro de PR, nouveau commit), **c'est la même tâche** : elle garde son historique et ses compteurs.

**Ce que fait le contrôleur pendant une réparation d'une PR de Renovate** (`start_repair`) : il pose l'étiquette `stop-updating`
(Renovate est configuré pour ne plus toucher à une branche qui la porte : sinon il écraserait la correction en cours) ; il publie la correction
de l'IA comme un commit signé **« MCA Publisher <mca-publisher@example.local> »** sur la branche de Renovate
(`validate_and_publish`). Il retient l'empreinte de ce commit (`fix_shas`, `fix_signatures`) pour l'admettre ensuite dans une PR de Renovate
alors que ses fichiers sortent de ce que Renovate a le droit de modifier (`agent_files_of`).

**Ce qui se passe quand `main` avance** (`validate_candidate`, ou `rebase_if_behind` sur un échec) : le contrôleur ne fusionne qu'une branche à
jour. Si `main` a bougé, il demande à Forgejo de remettre la branche à jour (`POST …/pulls/{n}/update?style=rebase`). Si Forgejo répond
autre chose qu'un succès (conflit : 409) :
- **PR d'un développeur** : escalade immédiate ;
- **PR de Renovate** (`await_rebase`) : état « en attente de Renovate », préproduction libérée, étiquette `stop-updating` **retirée**,
  commentaire « Renovate va la recréer au prochain passage (sous 30 min) » ; à chaque tour de 60 s, si l'attente dépasse
  **deux intervalles de Renovate** (`2 × RENOVATE_INTERVAL_MINUTES`, soit 30 min, 2 min en tempo rapide), **escalade** « conflit avec main
  non résolu » (`expire_rebase_waits`). Pendant une Pause ou une retenue de démonstration, ce délai ne court pas.

**Ce que fait Renovate de son côté** (configuration générée par le Day-0) : `rebaseWhen: behind-base-branch` (il recrée lui-même une
branche en retard ou en conflit), `prConcurrentLimit: 2` et `branchConcurrentLimit: 2` (d'où deux PR en parallèle), auteur de ses commits
`Renovate Bot <renovate-bot@example.local>`. Une branche qui contient le commit d'un autre auteur est considérée comme modifiée par
quelqu'un d'autre : Renovate refuse alors de la recréer (c'est ce qu'il a écrit dans la PR le 28/10) ; c'est un comportement de Renovate,
pas du contrôleur.

**Réponse au point « à vérifier » de l'option B de MCA-213** : le compteur de tentatives de réparation est **conservé** quand Renovate recrée la
branche (même tâche ; `candidate_policy` met à jour le commit sans remettre `attempts` à zéro ; seule une nouvelle PR, donc un nouveau
numéro, repart de zéro, sauf une PR `escalated` ou `obsolete` dont le commit change : MCA-242, décision 2.1, §2.6). Exemple : une première réparation a consommé 1 tentative sur 3 ; si la branche recréée casse encore, l'IA n'a plus
que 2 tentatives. Le compteur de pannes techniques (`infra_retries`) est conservé de même. En revanche, la dérogation « qualité » d'une mise à
jour de sécurité est liée au commit (`quality_waiver`) : elle ne passe pas à la branche recréée, qui est jugée de nouveau.

**Après une escalade, la PR reste suivie.** Si un humain fait recréer la branche (case « rebase » de la PR de Renovate) ou pousse une
correction, le pipeline suivant est jugé normalement, comme celui d'une PR neuve (compteurs remis à zéro, tentatives de l'IA comprises sur un
nouveau commit : MCA-242, §2.6) ; s'il est vert, la PR est validée, fusionnée et déployée, et l'étiquette d'escalade est
retirée (`announce_validation`). Il n'y a rien à « débloquer » côté contrôleur.

**Ce que voit l'administrateur pendant ce temps** : une PR de sécurité escaladée et ouverte apparaît dans l'issue « dette de sécurité » du
dépôt (« PR de sécurité en attente d'une décision humaine »), avec un rappel sur la PR toutes les 6 h ; `--verify` la signale.

---

# Partie 2 — Technique

## 2.1 Nature et déploiement

| Élément | Valeur |
|---|---|
| Code | `code/internal/controller/` (routes, appels réseau et boucle de réconciliation) et `code/internal/core/` (logique pure et magasin d'état) |
| Cadre | Serveur HTTP Go (`net/http`, binaire `mca-controller`), un seul processus, goroutines dédiées (requêtes HTTP, boucle de réconciliation, fusion/promotion et classement d'échec) |
| Image | `docker.io/local/mca-controller:src-<empreinte des sources>`, construite par `mca-build -images-only` depuis `code/cmd/mca-controller/Dockerfile` ; la référence change avec les sources et est enregistrée dans `.local/bin/mca/controller-image.ref` ; la publication de `infra-gitops` la nomme dans le Deployment (cycle court : `mca-platform offline-images --only controller` puis `mca-platform day0 --reload-controller`, `docs/manuals/administrator/controller-short-cycle.md`) |
| Objets Kubernetes (posés par Argo CD depuis le graphique de services MCA `mca/services`, créé une fois à l’installation, puis modifié par l’administrateur sur `main` ; les Secrets restent au Day-0) | Deployment `mca-controller` (1 réplique, stratégie `Recreate` : jamais deux contrôleurs sur le même état), Service `mca-controller:8000`, ServiceAccount `mca-controller-sa`, PVC `mca-state-pvc` (1 Gi), NetworkPolicy `controller-ingress`, rôles RBAC (§2.10) |
| Volumes | `/var/mca-state` (PVC : `state.json`, `bundles/`, `ui-artifacts/`) ; `/etc/mca/projects.yaml` (ConfigMap `mca-projects`, lecture seule) ; `/etc/mca-secrets/woodpecker-public-key.pem` (Secret `woodpecker-signature-key`) ; `/tmp` (2 Gi, clones Git de travail) |
| Conteneur | utilisateur 10001, système de fichiers en lecture seule, aucune capacité ; requêtes 100m / 256Mi, limites 1 CPU / 1Gi ; sondes `GET /healthz` |
| Démarrage | lit le contrat des projets (une politique invalide est journalisée et remplacée par le mode strict, `check_project_policies`), **refuse de démarrer si une image construite sur place n'est pas nommée** (variables `MCA_IMAGE_*`, `core.require_local_images` ; jamais de valeur par défaut), ouvre `state.json`, démarre la boucle de réconciliation (`start_background`) |
| Changement du contrat | le contrat (`config/projects.yaml`) est appliqué par `infra-gitops` : Argo CD réécrit la ConfigMap et l'empreinte du contrat dans le Deployment (`checksum/projects`) redémarre le contrôleur, qui ne le lit qu'à son démarrage ; un contrat local non publié (projet de recette) est une dérogation que le Day-0 applique à la main et appliqué sur le cluster de test |

**Configuration par variables d'environnement** (défaut dans le code ; valeur réelle posée par le Day-0 depuis `config/mca.env`) :

| Variable | Défaut | Rôle |
|---|---|---|
| `MCA_STATE_DIR` | `/var/mca-state` | dossier d'état |
| `PROJECTS_CONFIG_FILE` | `/etc/mca/projects.yaml` | contrat des projets |
| `WOODPECKER_SIGNATURE_KEY_FILE` | `/etc/mca-secrets/woodpecker-public-key.pem` | clé publique Ed25519 utilisée pour vérifier `POST /extension/woodpecker` |
| `FORGEJO_API`, `FORGEJO_GIT`, `FORGEJO_PUBLIC`, `WOODPECKER_API` | services internes du cluster ; `http://forgejo.mca.local` | URLs internes Forgejo/Woodpecker et URL publique affichée dans les commentaires et statuts |
| `FORGEJO_TOKEN` | — (Secret `mca-forgejo-token`) | compte Forgejo `mca-controller` : API, clones, poussées, fusions, paquets de preuves |
| `MCA_API_TOKEN` | — (Secret `mca-api-token`) | jeton attendu des pipelines et des appels d'administration |
| `WOODPECKER_TOKEN` | — (Secret `mca-woodpecker-api`, posé par `--finalize`) | lecture des pipelines, relance, approbation (Pause) |
| `SONAR_TOKEN`, `SONAR_URL` | —, service interne | verdict de qualité, suppression des projets SonarQube éphémères |
| `MCA_IMAGE_CI_TOOLS`, `MCA_IMAGE_REPAIR_NODE`, `MCA_IMAGE_SONAR_SCANNER`, `MCA_IMAGE_UI_RUNNER` | — (obligatoires ; la dernière seulement si un projet déclare un bloc `ui`) | images construites sur place que le pipeline central et les Jobs de réparation et d'interface nomment : `docker.io/local/<nom>:src-<empreinte des sources>`, lues par le Day-0 dans `versions.lock` |
| `OMLX_API_KEY`, `OMLX_BASE_URL`, `OMLX_CODE_MODEL`, `OMLX_UI_MODEL` | — | transmis aux Jobs d'IA (la clé par référence au Secret `omlx-credentials`, jamais en clair dans le Job) |
| `MAX_FIX_ATTEMPTS` | 3 | tentatives de réparation par PR |
| `INFRA_RETRY_LIMIT` | 2 | pannes techniques tolérées avant escalade |
| `INFRA_RETRY_DELAY_SECONDS` | 60 | base du délai de relance (× n° d'essai) |
| `MAX_AGENT_STEPS`, `AGENT_TIMEOUT_SECONDS` | 40, 1800 | limites de l'agent d'IA |
| `MAX_CONCURRENT_FIXES`, `MAX_CONCURRENT_PREVIEWS` | 1, 1 | Jobs de réparation et préproductions simultanés |
| `CONTROLLER_POLL_SECONDS` | 60 | période de la boucle de réconciliation |
| `RENOVATE_INTERVAL_MINUTES` | 15 | rythme de Renovate (témoin, attente d'une PR en conflit = 2 intervalles) |
| `LOCK_REFRESH_BRANCH`, `LOCK_REFRESH_RETRY_SECONDS` | `renovate/lock-file-maintenance`, 30 min (`2 × RENOVATE_INTERVAL_MINUTES`) | branche et délai minimal entre deux demandes Renovate ciblées pour faille indirecte (`MCA-231`) |
| `OSV_API_URL` | `https://api.osv.dev` | point d'accès de la base OSV pour le scan périodique de la production |
| `PROD_SCAN_INTERVAL_SECONDS`, `PROD_PATCH_SLA_SECONDS` | 6 h, 24 h | scan de la production, seuil « correctif disponible non déployé » |
| `SECURITY_REMINDER_SECONDS` | 6 h | rappel sur une PR de sécurité escaladée |
| `PREVIEW_MAX_AGE_SECONDS`, `PREVIEW_NO_EVIDENCE_GRACE_SECONDS` | 2 h, 30 min | filets de libération d'une préproduction |
| `SONAR_CE_TIMEOUT_SECONDS`, `SONAR_POLL_SECONDS`, `SONAR_PROJECT_MAX_AGE_SECONDS` | 240 s, 3 s, 7 j | attente et intervalle de sondage de l'analyse SonarQube, durée de vie d'un projet éphémère |
| `PIPELINE_MISSING_SECONDS` | 180 | PR dont la tête n'a aucun pipeline : évènement rejoué |
| `MERGE_RETRIES` | 3 | réessais d'une fusion refusée passagèrement (405, 429, 5xx) |
| `ARTIFACT_RETENTION_DAYS` | 14 | purge des preuves, archives de code et captures |
| `STATE_VOLUME_MB` | 1024 | taille déclarée du volume d'état (mesure d'occupation) |
| `INFRA_REPO` | `ci-admin/infra-gitops` | dépôt d’infra, pipeline `infra-check` |
| `GITOPS_REPO`, `CONTROLLER_USER`, `STOP_UPDATING_LABEL`, `EVIDENCE_OWNER` | `ci-admin/apps-gitops`, `mca-controller`, `stop-updating`, compte du contrôleur | noms |

## 2.2 Schéma d'architecture

Le schéma sépare les trois familles de flux autour d'`mca-controller` : le **circuit nominal d'une PR (`1` à `8`, flèches pleines)**, le **circuit IA de réparation et d'inspection d'interface (`R1` à `R3`, flèches épaisses)** et les **flux de surveillance, gouvernance et administration (`S1` à `S4`, pointillés)**.

```mermaid
flowchart LR
    subgraph mac["Mac hôte"]
        omlx["oMLX<br/>IA locale"]
        ops["Scripts d'exploitation<br/>Day-0, platform, acceptance, console"]
    end
    subgraph cluster["Cluster mca-cluster"]
        subgraph fj["forgejo"]
            forge["Forgejo<br/>dépôts, PR, registre, preuves"]
            apps["Dépôt apps-gitops<br/>previews/ et production/"]
            infra["Dépôt infra-gitops<br/>services MCA (`mca/services`)"]
        end
        subgraph wp["woodpecker + mca-ci"]
            wps["Serveur Woodpecker"]
            wpa["Agent et étapes CI"]
        end
        subgraph sys["mca-system"]
            ctrl["mca-controller<br/>Go net/http + boucle 60 s"]
            pvc[("PVC 1 Gi<br/>state.json, bundles/, ui-artifacts/")]
            ren["Renovate<br/>CronJob 15 min"]
        end
        sonar["SonarQube"]
        argo["Argo CD"]
        subgraph wk["mca-workers"]
            job["Jobs éphémères<br/>repair / ui"]
        end
        prev["Préproductions<br/>preview-*"]
        prod["Production<br/>par projet"]
    end
    osv["api.osv.dev"]

    forge -- "1. webhook PR/push" --> wps
    wps -- "2. extension signée Ed25519" --> ctrl
    wpa -- "3. étapes : policy, gates,<br/>preview, ui, evidence, result" --> ctrl
    ctrl -- "4. verdict & ménage" --> sonar
    ctrl -- "5. API, clone/push,<br/>statuts, preuves, fusion" --> forge
    ctrl -- "6. commit digest" --> apps
    apps -- "7. source applicative" --> argo
    argo -- "8. applique" --> prev
    argo -- "8. applique" --> prod

    ctrl ==>|"R1. crée le Job<br/>(jeton unique)"| job
    job ==>|"R2. inférence"| omlx
    job ==>|"R3. task, snapshot,<br/>patch / ui-report"| ctrl

    ren -. "S1. ouvre PR" .-> forge
    ctrl -. "S1. témoin &<br/>lock-refresh" .-> ren
    ctrl -. "S2. scan prod 6 h" .-> osv
    infra -. "S3. gouvernance" .-> argo
    ctrl -. "S3. refresh Argo &<br/>approbation Woodpecker" .-> argo
    ctrl -. "S3. Pause / relance" .-> wps
    ops -. "S4. kubectl exec<br/>/api/admin/*, /api/state" .-> ctrl

    ctrl --- pvc
```

**Légende des flux du schéma d'architecture :**

- **Circuit nominal d'une PR (`1` à `8`)** :
  1. **Webhook Forgejo → Woodpecker** : une ouverture ou mise à jour de PR déclenche Woodpecker ([§2.7.1](#271-validation-nominale-scénario-a)).
  2. **Extension signée Ed25519** : le serveur Woodpecker interroge `POST /extension/woodpecker` pour recevoir le pipeline imposé ([§2.3](#23-interactions-et-authentification), [§2.4 route 1](#24-catalogue-des-routes)).
  3. **Appels des étapes CI** : l'image `mca-ci-tools` appelle les portes et points de décision du contrôleur avec `MCA_API_TOKEN` ([§2.4 routes 3 à 11, 15, 16](#24-catalogue-des-routes)).
  4. **Qualité SonarQube** : le contrôleur lit lui-même la porte de qualité avec son propre jeton et nettoie les projets éphémères ([§2.8](#28-la-boucle-de-réconciliation)).
  5. **Actions Forgejo** : le contrôleur relit la PR, dépose les preuves, publie commentaires/statuts et exécute la fusion `fast-forward` ([§2.3](#23-interactions-et-authentification), [§2.7.5](#275-fusion-mise-en-production-vérification-et-retour-arrière-scénarios-a-et-f)).
  6. **Écriture GitOps applicative** : **seul le contrôleur** commite les digests dans `apps-gitops` (`previews/` puis `production/` ; [§2.5](#25-modèle-de-données)).
  7. **Synchronisation Argo CD (`apps-gitops`)** : Argo CD suit `apps-gitops` ; le contrôleur force le rafraîchissement et vérifie la santé.
  8. **Déploiement** : Argo CD applique les manifests dans `preview-*` puis dans le namespace de production du projet ([§2.7.5](#275-fusion-mise-en-production-vérification-et-retour-arrière-scénarios-a-et-f)).
- **Circuit IA de réparation et d'inspection d'interface (`R1` à `R3`)** :
  - **R1** : le contrôleur crée un Job éphémère isolé dans `mca-workers` avec un jeton à usage unique et sans jeton Kubernetes ([§2.10](#210-sécurité), [`workers.md`](workers.md)).
  - **R2** : le Job appelle `oMLX` sur le Mac hôte pour l'inférence locale (et Internet HTTP/HTTPS hors plages privées pour `npm` sur un Job `repair`, ou `preview-*:3000` sur un Job `ui`).
  - **R3** : le Job récupère l'énoncé et l'archive de code puis renvoie son diff ou son rapport d'interface au contrôleur, qui vérifie et publie ([§2.4 routes 12 à 14, 17, 18](#24-catalogue-des-routes), [§2.7.2](#272-échec-classé-puis-réparation-par-lia-scénario-b)).
- **Surveillance, gouvernance et administration (`S1` à `S4`)** :
  - **S1** : Renovate ouvre les PR de mise à jour ; le contrôleur surveille son témoin et déclenche un Job Renovate ciblé sur faille indirecte atteignable ([§2.8 étapes 2 et 10](#28-la-boucle-de-réconciliation)).
  - **S2** : toutes les 6 h, le contrôleur interroge `api.osv.dev` pour les dépendances de `main` ([§2.8 étape 9](#28-la-boucle-de-réconciliation)).
  - **S3** : Argo CD applique aussi `infra-gitops` (services MCA (`mca/services`) : contrôleur, RBAC, NetworkPolicies, quotas ; [`gitops.md`](gitops.md)) ; le contrôleur pilote les rafraîchissements Argo CD et les approbations/Pause Woodpecker ([§2.7.7](#277-pause-de-la-plateforme-et-reprise-scénario-g)).
  - **S4** : les scripts d'exploitation et la console appellent `/api/admin/*` et `/api/state` **depuis l'intérieur du pod** (`kubectl exec … http://127.0.0.1:8000`), exigeant donc les droits Kubernetes de l'administrateur ([§2.10](#210-sécurité), [§2.11](#211-exploitation)).

Points clés : **personne n'écrit dans `apps-gitops` à part le contrôleur** ; Argo CD applique `apps-gitops` (déploiements applicatifs) et `infra-gitops` (services de la plateforme (`mca/services`)) ; le contrôleur n'est joignable en réseau que depuis le pipeline, les Jobs et le serveur Woodpecker (NetworkPolicy `controller-ingress`), et stocke son état durable (`state.json`, `bundles/`, `ui-artifacts/`) sur son PVC de 1 Gi.

## 2.3 Interactions et authentification

| Qui appelle le contrôleur | Comment il prouve qui il est | Routes |
|---|---|---|
| Serveur Woodpecker | signature HTTP Ed25519 de la requête, vérifiée avec la clé publique du Secret `woodpecker-signature-key` ; horodatage à ± 300 s ; empreinte du corps (`core.verify_woodpecker_signature`) | `POST /extension/woodpecker` |
| Étapes du pipeline central (image `mca-ci-tools`) | jeton d'API (`Authorization: Bearer`, secret Woodpecker `mca_api_token`, comparé en temps constant, `auth_ok`) ; les étapes qui exécutent le code de la PR (`install`, `regression`, `build-image`) ne reçoivent pas ce jeton | `/api/candidate/*`, `/api/preview*`, `/api/evidence`, `/api/candidate-result`, `/api/main/verify`, `/api/reference/security`, `/api/ui-agent*` |
| Job de réparation | **jeton de Job** propre à ce Job (créé par `new_worker`, seule son empreinte SHA-256 est gardée), valable pour ce type de Job, expirant (durée du Job + 5 min), rapport accepté **une seule fois** (`worker_for`, `consumed`) | `/api/worker/task`, `/api/worker/snapshot`, `/api/worker/patch` |
| Job d'inspection d'interface (projet doté d'un bloc `ui`) | jeton de Job de type `ui` | `/api/worker/ui-artifact`, `/api/worker/ui-report` |
| Scripts de l'administrateur, console, kit de test | jeton d'API lu dans l'environnement du pod, appel depuis le pod (`kubectl exec`) : il faut les droits Kubernetes du cluster | `/api/admin/*`, `/api/state` |
| Sondes Kubernetes, scripts | aucune | `/healthz` |

| Ce que le contrôleur appelle | Avec quoi | Pour quoi |
|---|---|---|
| API Forgejo | jeton du compte `mca-controller` | PR, fichiers, statuts, commentaires, étiquettes, fusion, mise à jour de branche, issues de dette, paquets de preuves |
| Git (Forgejo) | même jeton en en-tête HTTP, identité « MCA Publisher » | clone pour l'archive de code, poussée des corrections de l'IA, commits dans `apps-gitops` (sans `--force`) |
| API Woodpecker | jeton Woodpecker | détail et journaux d'un pipeline, relance, approbation, réglage `require_approval` (Pause) |
| API SonarQube | jeton du contrôleur | verdict de la porte, mesures, problèmes ; suppression des projets `<projet>-pr<N>` |
| API Kubernetes | ServiceAccount `mca-controller-sa` (RBAC §2.10) | création des Jobs d'IA et, depuis MCA-231, d'un Job Renovate copié du CronJob `renovate`, lecture des pods, du CronJob et des Jobs Renovate et de leurs journaux, lecture et rafraîchissement des applications Argo CD |
| API OSV publique | aucune | scan de la production (`/v1/querybatch`, `/v1/vulns`) |
| Application en production | aucune | test de démarrage (`health_path` du contrat) |

## 2.4 Catalogue des routes

22 routes HTTP déclarées dans `code/internal/controller/`. Le tableau indique les réponses métier. Toutes les routes à jeton renvoient
aussi `401` si le jeton manque ou est invalide. Pour les routes qui déclarent un corps JSON obligatoire, le serveur HTTP Go peut renvoyer `400` ou `422`
si ce corps est absent ou invalide. Les modes d'authentification sont détaillés au §2.3.

| # | Méthode et chemin | Appelant | Auth. | Rôle | Effet sur l'état | Réponses |
|---|---|---|---|---|---|---|
| 1 | `POST /extension/woodpecker` | serveur Woodpecker | signature Ed25519 | rend le pipeline imposé : `candidate` (PR), `main-verify` (push sur la branche principale), `reference` (manuel), `noop` (autre push), `apps-gitops` (dépôt des déploiements), `infra-check` (dépôt d’infra : rendu Helm des deux graphiques, push et PR) | aucun | 200 ; 403 signature refusée ou dépôt inconnu |
| 2 | `GET /healthz` | sondes, scripts | aucune | santé : clé de signature chargée, jeton Woodpecker présent, Pause, occupation du volume | aucun | 200 |
| 3 | `POST /api/candidate/policy` | étape `candidate-policy` | jeton | PR ouverte au bon commit ; auteur ; chemins permis ; `scripts` inchangés et aucune rétrogradation (PR de Renovate ou de l'IA) | crée ou met à jour la tâche ; → `validating` | 200 ; 403 dépôt ou PR inconnu, ou diff non admissible ; 409 candidat obsolète |
| 4 | `POST /api/candidate/security-gate` | étape `security-gate` | jeton | verdict OSV, absolu ou progressif selon la politique de l'auteur ; calcule aussi les failles de `main` que la PR retire et, s'il y en a, pose l'étiquette `security` (MCA-229) | `results.security`, `security_label` | 200 pass/degraded ; 403 dépôt ou PR inconnu ; 409 fail ; 422 unknown |
| 5 | `POST /api/reference/security` | pipeline manuel de référence | jeton | prouve que le scanner voit les failles connues de la baseline ; pose la référence de la porte progressive | `reference`, `vuln_baseline` | 200 ; 403 dépôt inconnu ; 409 failles attendues non vues |
| 6 | `POST /api/candidate/quality-gate` | étape `quality-gate` | jeton | lit SonarQube avec son jeton lorsque l'analyse est activée | `results.quality` après analyse | 200 pass/degraded/unanalyzed ou skipped si SonarQube est désactivé ; 403 dépôt ou PR inconnu ; 409 fail ou candidat obsolète ; 422 unknown |
| 7 | `POST /api/preview` | étape `preview-request` | jeton | écrit `previews/<id>` dans `apps-gitops` (image par digest), en remplaçant la précédente de la PR | `preview` | 200 ; 202 en file (plafond atteint ou création déjà en cours pour cette PR) ; 400 digest invalide ; 403 dépôt ou PR inconnu ; 409 obsolète |
| 8 | `GET /api/preview/{pid}/status?digest=` | étape `preview-ready` | jeton | Argo CD synchronisé et sain à la bonne révision, pods prêts au bon digest | `results.preview`, `last_preview_failure` | 200 prêt ; 202 pas encore ; 404 préproduction inconnue ; 409 plantage, digest différent ou PR sans objet |
| 9 | `POST /api/evidence` | étape `publish-evidence` | jeton + en-têtes `X-Mca-*` | dépose l'archive de preuves (≤ 200 Mio) dans le registre de paquets Forgejo, relue à l'identique | `evidence[pipeline]` | 200 ; 400 archive vide ou trop grosse ; 403 dépôt inconnu ; 502 échec de conservation |
| 10 | `POST /api/candidate-result` | étape `candidate-result` | jeton | point de décision : une seule fois par pipeline ; échec → classement en fil de fond ; succès → validation, mise à jour de branche ou fusion | nombreux (§2.6) | 200 ; 403 dépôt ou PR inconnu ; 409 validation incomplète, conflit, projet arrêté ; 500 erreur interne (escalade) |
| 11 | `POST /api/main/verify` | pipeline de `main` | jeton | le commit de `main` vient-il d'une fusion MCA ou de la baseline ? | `violations` sinon | 200 ; 403 dépôt inconnu ; 409 commit non validé |
| 12 | `GET /api/worker/task` | Job de réparation | jeton de Job | énoncé : échec (étape, classe, journal filtré), diff de la mise à jour, contrat (commandes, chemins) | aucun | 200 |
| 13 | `GET /api/worker/snapshot` | Job de réparation | jeton de Job | archive du code au commit exact | aucun | 200 (gzip) ; 410 archive supprimée |
| 14 | `POST /api/worker/patch` | Job de réparation | jeton de Job | rapport `patch` / `no_patch` / `infra` ; contrôle puis publication du diff | `attempts`, `fix_shas`, état ; archive supprimée et fiche du Job allégée | 200 ; 409 rapport déjà reçu ou réparation d'interface obsolète ; 422 diff rejeté |
| 15 | `POST /api/ui-agent` | étape `ui-agent-request` (projet doté d'un bloc `ui`) | jeton | lance le Job d'inspection d'interface | `ui_job` | 200 inspection ignorée ; 202 Job lancé ; 403 dépôt ou PR inconnu ; 409 candidat et préproduction incohérents |
| 16 | `GET /api/ui-agent/{job}` | étape `ui-agent-request` | jeton | verdict de l'inspection | aucun | 200 succès, inspection ignorée ou échec technique d'une inspection facultative ; 202 en cours ; 404 Job inconnu ; 409 échec du parcours ; 422 inspection obligatoire non concluante ou en panne |
| 17 | `POST /api/worker/ui-artifact` | Job d'interface | jeton de Job | dépose une capture (≤ 20 Mio) dans `ui-artifacts/` | fichier | 200 ; 409 Job obsolète ou rapport déjà reçu ; 413 capture trop grosse |
| 18 | `POST /api/worker/ui-report` | Job d'interface | jeton de Job | évalue le rapport, archive les preuves | `results.ui_ai` | 200 verdict ou inspection désactivée ; 409 rapport déjà reçu ou Job obsolète |
| 19 | `POST /api/admin/resume-project` | `--resume-project NOM "raison"` | jeton (depuis le pod) | lève l'arrêt d'un projet ; redéploie la correction fusionnée mais annulée | `halted`, `admin_log` | 200 ; 400 raison absente ; 404 projet non arrêté |
| 20 | `POST /api/admin/forget-project` | `mca-platform projects remove-declared` / `reset` | jeton (depuis le pod) | oublie les tâches et mémoires d'un projet (arrêt, référence, dette, scans, issue) **et les copies de son code** : archives et captures d'interface, nombre rendu dans `forgotten.files` (§1.6.1, MCA-340) ; un scan de la production en cours à ce moment, ou un échec de scan dans les 10 min qui suivent (dépôt supprimé ou pas encore recréé), n'écrit rien : le projet recréé sous le même nom n'hérite d'aucun « Dernier scan en échec » (MCA-236) | `tasks`, mémoires du projet, `admin_log` | 200 ; 400 |
| 21 | `POST /api/admin/platform-pause` | `mca-platform platform`, Day-0 | jeton (depuis le pod) | `poser` / `lever` la Pause | `platform_pause` | 200 ; 400 ; 502 rien n'a changé |
| 22 | `GET /api/state` | `mca-platform day0 --verify`, `mca-platform platform status`, `mca-console` | jeton (depuis le pod) | vue de l'état (sans les jetons de Job ni le détail des Jobs) et dette par projet (nombre de failles et, depuis MCA-216, librairies en cause : `packages`, nom, version, nombre ; depuis MCA-231, `lock_refresh` : dernier calcul des failles indirectes, voir §2.5) | aucun | 200 |

## 2.5 Modèle de données

Toute la mémoire du contrôleur tient dans **`state.json`** (`core.Store`), réécrit en entier, de façon atomique (fichier temporaire,
`fsync`, renommage) à chaque changement, sous un verrou unique (`S.lock`). Ordre de grandeur : quelques centaines de Ko pour une quinzaine de tâches.

| Clé | Contenu |
|---|---|
| `tasks` | une fiche par PR, clé `dépôt#numéro` (ci-dessous) |
| `baselines` | commit de `main` à l'enregistrement du projet (admis par `main/verify` sans validation) |
| `merged_shas` | commits fusionnés par le contrôleur (2 000 derniers), lus par `main/verify` |
| `pipelines_seen` | pipelines déjà traités par `candidate-result` (2 000 derniers) : idempotence |
| `violations` | commits trouvés sur `main` sans validation |
| `reference` | résultat du pipeline de référence par projet (le scanner voit-il les failles connues ?) |
| `vuln_baseline`, `vuln_excepted`, `vuln_first_seen`, `security_scan` | failles connues de `main`, failles sous exception, date de première observation, dernier scan de la production |
| `lock_refresh` (par projet, MCA-231) | dernier calcul des failles indirectes de `main` : `main` et `keys` (empreinte du calcul), `reachable` (corrigées par la mise à jour du fichier de verrouillage, avec la version cible), `manual` (à monter à la main, avec la raison `why`), `pr` (PR de maintenance ouverte), `requested` (heure de la dernière demande), `job` (passage de Renovate créé), `blocked` (raison d'une demande en attente) ; effacé quand plus aucune faille n'a de correctif, oublié au retrait du projet |
| `quality_debt` | défauts SonarQube laissés par une PR déployée en mode dégradé |
| `debt_issue` | numéro et empreinte de l'issue de dette par dépôt (mise à jour seulement si le texte change) |
| `halted` | projets dont les promotions sont arrêtées après un retour arrière, avec la raison |
| `admin_log` | 100 derniers gestes d'administration (reprise, oubli, retenue, Pause) |
| `renovate` | témoin de Renovate (dernier passage, alerte, base de failles) |
| `demo_hold` | retenues de démonstration par projet, sans limite de temps. Pour la démonstration publique lancée en Pause, `public_en_pause` mémorise ce contexte et `public_pr` identifie la PR retenue pour la présentation. |
| `platform_pause`, `platform_pause_levee` | Pause en cours (pose, auteur, réglage d'approbation d'avant par dépôt, PR averties), dernière levée |

**Fiche d'une tâche** (champs principaux) : `state` ; `actor` (`human`, `renovate`, `agent`) ; `head_sha`, `base_sha`, `branch`, `pipeline` ;
`attempts` (réparations lancées) et `infra_retries` (pannes techniques) ; `results` (`security`, `quality`, `preview`, `ui_ai`, `ui_waiver`) ;
`preview` (identifiant, namespace, révision, digest, état) ; `digest` ; `evidence` (preuves par pipeline) ; `workers` (empreinte du jeton,
type, expiration, rapport reçu) et `jobs_spec` (énoncé de chaque Job ; allégé dès le rapport) ; `fix_shas` et `fix_signatures` (commits
de l'IA) ; `pending_failure`, `last_failure` ; `rebase_wait` ; `retry_at` ; `quality_waiver` ; `validated_sha` ; `merge` (commit, ancien `main`) ;
`promotion` (révision, digest, digest précédent, étape `committing` → `waiting` → `done` ou `rolled-back`) ; `stop_reason` ; `history` (200
derniers évènements datés) ; `sonar_project` ; `pr_closed`.

**Hors de `state.json`** :
- `PREVIEW_RESERVED` : clés de tâches dont la préproduction est en cours de création, réservées sous verrou en mémoire seulement ;
  le plafond compte l'union des clés actives et réservées. Un remplacement occupe une seule place et les créations d'une même PR
  sont sérialisées ; la réservation est rendue même si l'écriture GitOps échoue.
- `bundles/` : archives de code des réparations (§1.6.1) ; `ui-artifacts/` : captures des inspections d'interface.
- **Paquets de preuves** dans Forgejo (registre générique du compte `mca-controller`, paquet `mca-evidence-<projet>`, version
  `pr<N>-p<pipeline>-<commit>`), supprimés après 14 jours (`purge_evidence`).
- **Dépôt `apps-gitops`** : `previews/<id>/` (une préproduction) et `production/<projet>/kustomization.yaml` (digest de production). Chaque
  préproduction, promotion et retour arrière est un commit : l'historique des déploiements est l'historique de ce dépôt.
- **Forgejo** : statut `mca/validated`, commentaires, étiquettes, issue de dette — ce que voient les humains.

## 2.6 États d'une tâche

```mermaid
stateDiagram-v2
    state "new" as new
    state "validating" as validating
    state "awaiting-ci" as awaiting_ci
    state "retrying" as retrying
    state "fixing" as fixing
    state "queued-fix" as queued_fix
    state "retry-fix" as retry_fix
    state "rebased" as rebased
    state "awaiting-rebase" as awaiting_rebase
    state "awaiting-security" as awaiting_security
    state "validated" as validated
    state "merged" as merged
    state "promoted" as promoted
    state "rolled-back" as rolled_back
    state "escalated" as escalated
    state "obsolete" as obsolete

    [*] --> new
    new --> validating: contrôle des fichiers
    validating --> validated: pipeline vert, conditions réunies
    validating --> rebased: main a avancé, branche remise à jour
    validating --> retrying: panne technique
    validating --> fixing: échec code ou qualité, Job lancé
    validating --> queued_fix: autre réparation en cours, Pause ou retenue
    validating --> retry_fix: Renovate en cours de passage
    validating --> escalated: sécurité, diff interdit, plafond
    retrying --> awaiting_ci: délai écoulé, pipeline relancé
    awaiting_ci --> retrying: relance refusée, nouveau délai (MCA-244)
    awaiting_ci --> validating: nouveau pipeline
    queued_fix --> fixing: place libre, porte ouverte
    retry_fix --> fixing: délai écoulé
    fixing --> awaiting_ci: correction publiée ou dérogation qualité
    fixing --> retry_fix: pas de correction ou panne, tentatives restantes
    fixing --> escalated: plafond ou diff rejeté
    fixing --> obsolete: branche modifiée entre-temps
    rebased --> validated: nouveau pipeline vert
    rebased --> awaiting_rebase: conflit, PR de Renovate
    rebased --> escalated: conflit, PR humaine
    awaiting_rebase --> validating: Renovate a recréé la branche
    validating --> awaiting_security: une PR de sécurité passe d'abord (avant réparation ou fusion)
    awaiting_security --> rebased: PR de sécurité fusionnée, branche remise à jour
    awaiting_security --> awaiting_rebase: remise à jour en conflit, PR de Renovate
    awaiting_security --> escalated: remise à jour en conflit, PR humaine
    awaiting_security --> validating: nouveau commit pendant l'attente
    awaiting_security --> fixing: PR de sécurité fermée sans fusion, réparation lancée
    awaiting_rebase --> escalated: 2 passages de Renovate sans recréation
    validated --> merged: fusion fast-forward
    validated --> obsolete: rien à fusionner, PR fermée
    validated --> escalated: fusion refusée
    merged --> promoted: production démarrée
    merged --> rolled_back: production en échec, projet arrêté
    merged --> merged: écriture impossible, nouvel essai (MCA-242)
    rolled_back --> merged: reprise par l'administrateur
    escalated --> validated: nouveau pipeline vert
    escalated --> awaiting_ci: PR rouverte à la main
    obsolete --> validating: PR ouverte, nouveau pipeline (MCA-245)
    promoted --> [*]
    obsolete --> [*]
```

Précisions qui ne tiennent pas dans le schéma :
- **`rebased` reste affiché pendant le pipeline suivant** : le contrôle des fichiers ne fait passer en `validating` que depuis `new`,
  `awaiting-ci`, `retrying`, `awaiting-rebase`, `awaiting-security` et `obsolete` (PR encore ouverte, MCA-245) (`candidate_policy`).
- **`awaiting-security`** (MCA-215, MCA-213) : la PR attend la fusion d'une PR de sécurité du même projet (`security_wait` : PR bloquante, phase
  « reparation » ou « fusion », pipeline) ; atteint aussi depuis `queued-fix`, `retry-fix`, `rebased` et `validated` (reprise après un
  redémarrage) ; et, depuis MCA-229, juste avant la fusion (`merge_and_promote`) si une PR est devenue prioritaire depuis la validation ; PR de sécurité fermée sans fusion, en phase « fusion » : pipeline relancé (`awaiting-ci`). Les transitions qui partent de `validating` partent donc aussi de
  `rebased` (et de `escalated` pour une PR corrigée par un humain).
- **`obsolete`** est aussi atteint depuis tout état actif quand la PR est fermée en dehors du contrôleur (nettoyage de la préproduction).
- **PR corrigée à la main après une escalade** (MCA-242, MCA-245, décision 2.1) : `candidate_policy` revérifie une PR `escalated` dont le commit a
  changé, ou dont l'étiquette `mca-escalated` a été retirée avant la relance du pipeline (même commit), et une PR `obsolete` encore ouverte
  (→ `validating`). Elle reste affichée `escalated` pendant la revérification (MCA-332) : `revalidating_sha` laisse seulement l'étape
  `preview-ready` passer pour ce commit (sinon `409` « sans objet », MCA-152) ; il est retiré à la validation ou à une nouvelle escalade. Les
  compteurs repartent à zéro (pannes techniques, dernier échec de préproduction) et, sur un nouveau commit seulement, les tentatives de l'IA
  (évènement `escalation-revalidated`) : si les tests cassent encore, l'IA a de nouveau ses 3 tentatives.
- **Après une fusion acceptée, aucune escalade** (MCA-242, décision 1.1) : une erreur de lecture de `main`, d'écriture dans `apps-gitops` ou de
  vérification du démarrage laisse la tâche `validated` (marque `merge_accepted` : commit fusionné, `main` d'avant, heure) ou `merged`, et la
  mise en production est rejouée par la boucle (`promotion_retry` : numéro, étape, échéance) après 1, 2, 3… min puis toutes les 10 min, sans
  limite ; le décalage est signalé dès le premier échec (commentaire de la PR, issue de dette). Un retour arrière impossible à écrire arrête
  d'abord le projet (`promotion.state` = `rolling-back`, R3), puis il est retenté, même projet arrêté. Une correction plus ancienne ne
  remplace jamais une version plus récente déjà en production : elle est marquée couverte (`promotion.state` = `covered`, évènement
  `promotion-covered`).
- **Relance de pipeline refusée** (MCA-244) : retour en `retrying` avec un nouveau délai, puis escalade au plafond technique
  (`restart-failed`). Un résultat tardif n'écrase jamais le candidat ou le pipeline qui a pris la suite, y compris après une attente
  de correctif de sécurité.
- **Classement d'un échec interrompu** (MCA-243) : `failure_retry` conserve le contexte et la photographie du candidat (état, SHA,
  pipeline). Le traitement est rejoué après environ 1 puis 2 minutes tant que cette photographie et la PR correspondent ; au troisième
  échec, escalade sans texte brut d'erreur. Un Job de réparation déjà enregistré reste suivi par sa réconciliation, sans deuxième Job.
- Un résultat de pipeline sur un commit dépassé est ignoré (`result-ignored`) : l'état ne change pas.
- La Pause et la retenue de démonstration s'appliquent indépendamment de l'état de la tâche. La Pause retient notamment
  `queued-fix → fixing`, `validated → merged`, `retrying → awaiting-ci` et la mise en production. Les portes de la retenue
  pilotent la réparation, la fusion et le scan. La PR de présentation bénéficie de l'ouverture ciblée des portes de réparation
  et de fusion, cette dernière autorisant aussi sa mise en production (§2.7.7 et §2.7.8).
- Toute transition est notée dans `history` (évènements `policy`, `security`, `quality`, `preview-requested`, `ci-failed`, `repair-job`,
  `fix-published`, `fix-rejected`, `rebased`, `awaiting-rebase`, `security-wait`, `security-wait-end`, `validated`, `merged`, `promoted-commit`, `promoted`, `rolled-back`,
  `promotion-retry`, `promotion-covered`, `rolling-back`, `escalation-revalidated`, `escalated`, …) : c'est le journal d'une PR, lisible par `/api/state`.

## 2.7 Schémas de séquence

### 2.7.1 Validation nominale (scénario A)

Comparé au déroulé réel d’un Quick Start MCS continu : pipelines réussis et promotions de la PR de sécurité réparée, de la PR mineure et de la PR de maintenance remise à jour (MCA-214).

```mermaid
sequenceDiagram
    autonumber
    participant F as Forgejo
    participant W as Woodpecker
    participant C as Contrôleur
    participant G as apps-gitops
    participant A as Argo CD
    participant S as SonarQube
    F->>W: webhook pull_request
    W->>C: POST /extension/woodpecker (signé)
    C-->>W: pipeline candidate
    W->>C: POST /api/candidate/policy
    C->>F: lit la PR, ses fichiers, package.json avant et après
    C-->>W: 200 diff admissible
    Note over W: security (scanner OSV)
    W->>C: POST /api/candidate/security-gate (rapport OSV)
    C-->>W: 200 pass
    Note over W: install puis regression (tests unitaires)
    Note over W: sonar-scan (si activé)
    W->>C: POST /api/candidate/quality-gate
    C->>S: tâche d'analyse, porte, mesures, problèmes
    C-->>W: 200 pass
    Note over W: build-image, image poussée, digest
    W->>C: POST /api/preview (digest)
    C->>G: commit previews/id
    C-->>W: 200 url, révision
    loop toutes les 5 s jusqu'au délai du contrat
        W->>C: GET /api/preview/id/status
        C->>A: application synchronisée et saine ?
        C->>C: pods prêts au bon digest ?
    end
    C-->>W: 200 prêt
    W->>C: POST /api/evidence (archive de preuves)
    C->>F: paquet de preuves, relu à l'identique
    W->>C: POST /api/candidate-result (success)
    C->>W: étapes du pipeline toutes réussies ?
    C->>F: main a-t-il avancé ?
    C->>F: commentaire récapitulatif, statut mca/validated vert
    C-->>W: 200 validé
    C->>F: fusion fast-forward-only au commit validé
    C->>G: commit production/projet (même digest)
    loop jusqu'au délai du contrat
        C->>A: production synchronisée et saine ?
        C->>C: pods prêts, test de démarrage HTTP 200 ?
    end
    C->>G: suppression de previews/id
```

Conditions vérifiées avant le statut vert (`validated_conditions`) : commit identique à celui noté ; verdict de sécurité réussi **pour ce
commit** ; verdict SonarQube conclu pour ce commit (si activé) ; préproduction confirmée au bon digest et au bon pipeline ; preuves
archivées ; toutes les étapes attendues du pipeline réussies selon Woodpecker. Une seule manque : statut rouge et escalade.

### 2.7.2 Échec classé puis réparation par l'IA (scénario B)

Comparé au déroulé réel d’un Quick Start MCS continu : échec de régression, report pendant un passage de Renovate, réparation par l’IA, publication du correctif puis nouveau pipeline complet (MCA-214).

```mermaid
sequenceDiagram
    autonumber
    participant W as Woodpecker
    participant C as Contrôleur
    participant F as Forgejo
    participant K as Kubernetes
    participant J as Job de réparation
    participant L as oMLX
    W->>C: POST /api/candidate-result (failure)
    C-->>W: 200 échec pris en charge
    C->>W: étape en échec et son journal
    C->>C: classement : code
    C->>C: branche en retard sur main ? sinon on continue
    C->>F: étiquette stop-updating
    C->>K: un passage de Renovate tourne ? (si oui, report au tour suivant)
    C->>F: la tête de la PR est-elle toujours ce commit ?
    C->>F: git clone puis checkout du commit
    C->>C: archive bundles/...tgz, sans .git
    C->>K: crée le Job (jeton de Job, sans jeton Kubernetes)
    C->>F: commentaire réparation lancée, tentative n sur 3
    Note over J: netpol-gate attend que l'isolation réseau soit active
    J->>L: préflight du modèle
    J->>C: GET /api/worker/task
    J->>C: GET /api/worker/snapshot
    J->>J: npm ci, agent OpenHands, npm test
    J->>L: inférence
    J->>C: POST /api/worker/patch (diff)
    C->>C: contrôles : taille, chemins, tests neutralisés, secrets
    C->>F: la tête est-elle toujours ce commit ?
    C->>C: git apply, scripts, rétrogradations, dépendances ajoutées
    C->>F: commit MCA Publisher puis push sans force
    C->>C: suppression de l'archive, fiche du Job allégée
    C->>F: commentaire correctif publié
    F->>W: webhook : nouveau commit, nouveau pipeline complet
```

Issues possibles du rapport : `infra` (aucune tentative consommée, relance après un délai, escalade au-delà de 2) ; `no_patch` (relance tant
qu'il reste des tentatives) ; diff rejeté par les contrôles (escalade, sauf dérogation qualité d'une mise à jour de sécurité) ; branche
modifiée entre-temps (tâche `obsolete`, rien n'est publié) ; Job disparu sans rapport (traité comme `infra`).

### 2.7.3 Sécurité d'abord et déploiement dégradé (scénario C)

Non comparé à un déroulé réel (écrit d’après le code) : le Quick Start MCS continu retire toutes les failles sans défaut SonarQube et ne déclenche pas le mode dégradé (MCA-214).

```mermaid
sequenceDiagram
    autonumber
    participant W as Woodpecker
    participant C as Contrôleur
    participant S as SonarQube
    participant F as Forgejo
    W->>C: POST /api/candidate/security-gate (PR de Renovate)
    C->>C: politique security-first pour renovate : règle progressive
    C-->>W: 200 degraded (1 faille retirée, d'autres restent, aucune ajoutée)
    W->>C: POST /api/candidate/quality-gate
    C->>S: porte ERROR
    alt tentatives de l'IA restantes
        C-->>W: 409 fail
        Note over C: classement quality, réparation comme en 2.7.2
    else plafond atteint ou dérogation sur ce commit
        C-->>W: 200 degraded
    end
    W->>C: POST /api/candidate-result (success)
    C->>F: commentaire MODE DÉGRADÉ, étiquette mca-degraded
    C->>C: fusion, promotion (2.7.5)
    C->>C: référence des failles = celles du candidat, défauts Sonar notés en dette
    C->>F: issue MCA dette de sécurité mise à jour
```

Si l'IA ne rend pas de correction pour un défaut de qualité d'une mise à jour de sécurité, le contrôleur pose une **dérogation** sur ce
commit (`repair_failed` → `quality_waiver`) et relance le pipeline, dont la porte rend alors `degraded`. SonarQube injoignable : relances
techniques puis `unanalyzed` (déployé, signalé). Jamais toléré : tests unitaires, intégrité, faille ajoutée, démarrage.

### 2.7.4 Conflit avec `main` (scénario E, arbitrage MCA-213)

Non comparé à un déroulé réel (écrit d’après le code) : le Quick Start MCS continu montre une remise à jour nominale de la PR de maintenance, sans conflit HTTP 409 ni état `awaiting-rebase` (MCA-214).

```mermaid
sequenceDiagram
    autonumber
    participant R as Renovate
    participant F as Forgejo
    participant W as Woodpecker
    participant C as Contrôleur
    Note over F: PR 2 (sécurité) réparée par l'IA, en validation
    Note over F: PR 3 (maintenance) fusionnée : main avance
    W->>C: POST /api/candidate-result (PR 2, success)
    C->>F: main a avancé : POST pulls/2/update style=rebase
    F-->>C: 409 conflit
    C->>C: état awaiting-rebase, depuis = maintenant
    C->>F: retire stop-updating, supprime la préproduction, commentaire
    C-->>W: 409 attente de la recréation par Renovate
    R->>F: passage suivant
    alt Renovate recrée la branche
        F->>W: webhook : nouveau commit (sans celui de l'IA)
        W->>C: POST /api/candidate/policy : awaiting-rebase vers validating
        Note over C: pipeline complet, réparation de nouveau si besoin
    else Renovate refuse (commit d'un autre auteur sur sa branche)
        R->>F: commentaire Edited/Blocked
        loop toutes les 60 s
            C->>C: attente supérieure à 2 intervalles de Renovate ?
        end
        C->>F: escalade : conflit avec main non résolu
    end
```

### 2.7.5 Fusion, mise en production, vérification et retour arrière (scénarios A et F)

Branche nominale comparée au déroulé réel d’un Quick Start MCS continu : `merged` avec promotion `waiting`, puis `promoted` avec promotion `done`, pour les trois PR. Branche de retour arrière (`rolling-back` / `rolled-back`) et reprise sur échec d’écriture (`promotion-retry`) non comparées à un déroulé réel (écrites d’après le code). Les refus de fusion transitoires et la reprise par `repromote` ne sont pas couverts par ce passage (MCA-214).

```mermaid
sequenceDiagram
    autonumber
    participant C as Contrôleur
    participant F as Forgejo
    participant G as apps-gitops
    participant A as Argo CD
    participant P as Production
    C->>C: une PR de sécurité est-elle devenue prioritaire depuis la validation ? si oui, awaiting-security (MCA-229)
    C->>C: merged_shas reçoit le commit avant la fusion
    C->>F: POST pulls/n/merge fast-forward-only, commit imposé
    alt 405, 429 ou 5xx
        C->>F: jusqu'à 3 essais espacés
    end
    C->>F: main vaut-il le commit validé ?
    C->>C: état merged, référence des failles, dette Sonar
    C->>C: promotion committing (digest précédent noté)
    C->>G: commit production/projet avec le nouveau digest
    alt écriture impossible
        C->>C: promotion-retry, nouvel essai dans 1, 2, 3… min (10 min au plus), décalage signalé
    end
    C->>C: promotion waiting
    loop jusqu'au délai de démarrage du contrat
        C->>A: rafraîchissement, Synced et Healthy à notre révision ?
        C->>P: pods prêts au nouveau digest ? GET health_path = 200 ?
    end
    alt production saine
        C->>C: état promoted, préproduction supprimée
    else plantage, mauvais digest ou délai dépassé
        C->>C: projet ajouté à halted, promotion rolling-back (R3)
        C->>G: commit rollback : ancien digest (ou 0 réplique s'il n'y en avait pas)
        C->>C: état rolled-back
        C->>F: commentaire la promotion a échoué
    end
```

Reprise : `mca-platform day0 --resume-project NOM "raison"` → `POST /api/admin/resume-project` → arrêt levé, puis
`repromote` remet la tâche en `merged` et rejoue la promotion avec le même digest et les mêmes contrôles.

### 2.7.6 Reprise après un redémarrage du contrôleur

Non comparé à un déroulé réel (écrit d’après le code) : les redémarrages de préparation et de nettoyage du Quick Start MCS continu ne démontrent pas la reprise d’une tâche en cours (MCA-214).

```mermaid
sequenceDiagram
    autonumber
    participant K as Kubernetes
    participant C as Contrôleur
    participant F as Forgejo
    K->>C: démarrage du pod (stratégie Recreate)
    C->>C: lit state.json, IN_FLIGHT vide
    loop chaque tour de 60 s
        C->>C: tâche validated ou merged sans fil actif ?
        alt validated, marque merge_accepted ou main vaut déjà le commit validé
            C->>C: fusion faite mais non notée : record_merge puis promotion
        else validated
            C->>F: fusion puis promotion
        else merged, promotion absente ou committing
            C->>C: promotion (digest précédent repris de la fiche)
        else merged, promotion waiting
            C->>C: attente de la production seulement
        else merged, promotion rolling-back
            C->>C: retour arrière retenté, même projet arrêté
        end
        C->>K: Job de réparation terminé ou disparu sans rapport, lancé il y a plus de 2 min ?
        C->>C: si oui : panne technique, nouvelle tentative ou escalade
    end
```

Garanties : une tâche n'est jamais traitée par deux fils (`claim_flight`) ; un pipeline n'est jamais jugé deux fois (`pipelines_seen`) ;
une fusion est notée avant d'être faite (`merged_shas`, retiré si elle échoue) pour que le pipeline de `main`, qui peut arriver avant la fin,
la reconnaisse ; un rapport de Job n'est accepté qu'une fois.

### 2.7.7 Pause de la plateforme et reprise (scénario G)

Levée de la Pause au début et repose en fin de Quick Start MCS continu comparées au déroulé réel. La boucle de notification d’une PR bloquée pendant la Pause n’est pas déclenchée par ce passage : non comparée à un déroulé réel (écrite d’après le code). Le décalage d’une attente `awaiting-rebase` et les erreurs de pose ou de levée ne sont pas couverts par ce passage (MCA-214).

```mermaid
sequenceDiagram
    autonumber
    participant O as mca-platform platform
    participant C as Contrôleur
    participant W as Woodpecker
    participant F as Forgejo
    O->>C: POST /api/admin/platform-pause poser
    loop chaque projet actif
        C->>W: réglage require_approval actuel du dépôt
        C->>W: require_approval = all_events
    end
    C->>C: platform_pause (réglages d'avant mémorisés)
    Note over C: plus de réparation, fusion, promotion, scan, relance, rappel
    loop chaque tour de 60 s
        C->>W: pipelines bloqués ?
        C->>F: une fois par PR : plateforme en pause depuis ...
    end
    O->>C: POST /api/admin/platform-pause lever
    loop chaque dépôt mémorisé
        C->>W: réglage d'avant rétabli, pipelines bloqués approuvés
    end
    C->>C: délais d'attente de Renovate décalés de la durée de la Pause
    C->>C: fenêtre du témoin Renovate réarmée
```

Continuent pendant la Pause : nettoyage des préproductions terminées et des projets SonarQube, oubli des escalades fermées, purge des
preuves, texte de l'issue de dette (sans rappel), suites d'un pipeline déjà parti (mise à jour de branche, classement d'un échec),
vérification d'une promotion déjà commitée. Un échec de Woodpecker pendant la pose défait ce qui a été changé (502, « rien n'a changé ») ; la
levée réussit toujours (erreurs listées dépôt par dépôt).


## 2.8 La boucle de réconciliation

Les reprises de classement (`failure_retry`) conservent leur échéance numérique dans l'état durable, même pendant leur exécution :
elles repartent après un redémarrage. `FAILURE_REPLAYING` réserve chaque reprise à son fil en mémoire seulement ; un échec de lancement
libère cette réservation et conserve l'échéance pour le tour suivant. Un ancien traitement ne peut ni effacer ni remplacer une reprise
plus récente.

Un fil de fond (`reconcile_loop`) appelle `reconcile_once` toutes les `CONTROLLER_POLL_SECONDS` (60 s). Chaque étape est protégée : une
erreur est journalisée et n'arrête jamais la boucle.

1. **Baselines** : enregistre le commit de `main` d'un projet nouvellement connu (`register_baselines`).
2. **Témoin Renovate** (`renovate_watch`), en tête pour ne jamais être périmé : dernier passage, échec, base de failles illisible ou trop vieille ;
   pas d'alerte pendant une Pause ou une retenue voulues, sauf échec réel.
3. **Pour chaque tâche** (copie de la liste prise sous le verrou `tasks_snapshot()`, parcourue hors verrou), dans cet ordre exact :
   - reprise d'un redémarrage de pipeline après dérogation d'interface (`resume_ui_restart`, si `ui_repair_waiver.dispatch` vaut `pending` ou `sent`) ;
   - Job de réparation fini ou disparu sans rapport (> 2 min) → panne technique (`retry-fix` ou escalade) ;
   - `retry-fix` échu → réparation (`start_repair`) ;
   - `retrying` échu → relance du pipeline (`restart_pipeline`, ou `restart_failed` en cas d'erreur) si la Pause ne retient pas la réparation de cette tâche (§2.7.8) ;
   - `queued-fix` → réparation si une place est libre et la porte ouverte ;
   - reprise de classement d'échec interrompu (`failure_retry` échu, réservé dans `FAILURE_REPLAYING` et rejoué par `handle_failure_safely`) ;
   - `validated` / `merged` sans fil actif → reprise de la fusion ou de la promotion (`reconcile_merges`) ; une mise en production en attente d'un nouvel essai (`promotion_retry`) n'est reprise qu'à son échéance (`MCA-242`), un retour arrière à écrire (`rolling-back`) l'est même projet arrêté.
4. **Reprise des PR en attente d'un correctif de sécurité** dont la voie est libre (`resume_security_waits`, MCA-215). En Pause,
   seule la PR présentée peut bénéficier d'une reprise si la porte de la phase correspondante est ouverte.
5. **Préproductions** (`cleanup_previews`) : supprimées quand la tâche est terminée et ses preuves archivées ; sans preuves, après 30 min ;
   PR fermée en dehors du contrôleur ; filet absolu de 2 h.
6. **Projets SonarQube éphémères** (`cleanup_sonar_projects`) supprimés quand la PR est terminée ou fermée, ou après 7 jours.
7. **Escalades fermées** (`drop_closed_escalations`) : une PR escaladée puis fermée ou supprimée sort des décisions en attente.
8. **Attentes de Renovate expirées** → escalade (`expire_rebase_waits`).
9. **Scan de la production** (`scan_production_due`) de chaque projet dû (6 h) contre OSV ; une panne d'OSV ne « solde » jamais une dette. Un scan commencé avant
   l'oubli d'un projet, ou en échec dans les 10 min qui suivent, n'écrit rien (MCA-236).
10. **Failles indirectes** (`lock_refresh_due`, MCA-231) : pour chaque projet, classe les failles de `main` qui ont un correctif publié
    (`core.lock_refresh_plan`), étiquette `security` la PR `renovate/lock-file-maintenance` ouverte et, s'il n'y en a pas (ou si elle attend sa
    recréation), crée un Job Renovate pour ce seul dépôt, au plus une fois par `LOCK_REFRESH_RETRY_SECONDS` ; rien pendant une Pause, CronJob
    suspendu ou passage en cours. Un projet en erreur n'arrête pas les autres.
11. **Issue de dette** (`sync_debt_issue`) de chaque projet actif : créée, mise à jour si son texte change, fermée si vide ; rappels toutes les 6 h (sauf Pause).
12. **Pipelines perdus** (`relaunch_lost_pipelines`) : une PR ouverte dont la tête n'a eu aucun pipeline depuis 3 min est fermée puis rouverte (Forgejo renvoie
    l'évènement), une fois par tête ; réouverture impossible après 3 essais → escalade.
13. **Message de Pause** sur les PR retenues (`pause_notify_prs`).

Les étapes suivent l'ordre du code (`reconcile_once`).

**Une fois par 24 h de fonctionnement continu** (et au premier tour après un démarrage) : purge des paquets de preuves de plus de 14 jours
dans Forgejo (`purge_evidence`, toutes les pages lues avant toute suppression) et des archives et captures de plus de 14 jours sur le volume
d'état (`purge_state_volume`).

**Concurrence.** Un verrou global (`S.lock`) protège l'état ; **aucun appel réseau n'est fait sous ce verrou** (Git, Forgejo, Kubernetes
se font entre deux prises du verrou), pour que l'API reste réactive. Un verrou séparé sérialise les écritures dans `apps-gitops`
(`GITOPS_LOCK` ; conflit de poussée : nouveau clone et 3 essais) et un autre les gestes de Pause (`PLATFORM_PAUSE_LOCK`).

## 2.9 Classement des échecs et politique

**Classement** (`core.classify_failure`), à partir de l'étape en échec, de son code de sortie et de son journal :

| Étape | Classe par défaut | Ce que fait le contrôleur |
|---|---|---|
| `candidate-policy` | `policy` | escalade avec la liste des fichiers refusés |
| `install`, `regression`, `build-image`, `playwright-fixed` | `code` | réparation par l'IA (≤ 3) puis décision selon R4 pour l'interface |
| `security-gate` | `security` si code 1, sinon `infra` | escalade avec le détail des failles ; jamais l'IA |
| `quality-gate` | `quality` si code 1, sinon `infra` | réparation par l'IA, puis escalade (strict) ou dégradé (sécurité d'abord) |
| `security`, `sonar-scan`, `preview-request`, `publish-evidence`, `candidate-result` | `infra` | relance du pipeline (2 fois, délai croissant), puis escalade |
| `preview-ready` | `preview` | `code` si l'application a planté, sinon `infra` |
| `ui-agent-request` | `ui-ai` | réparation si l'inspection dit « échec », escalade si elle n'est pas concluante |

Un code de sortie 70, 127, 137 ou 143 (outil absent, mémoire, délai) ou un motif réseau ou registre dans le journal (`ENOTFOUND`,
`ImagePullBackOff`, …) transforme un échec `code` en `infra`. Avant de réparer ou d'escalader un échec `code`, `quality` ou `security`, le
contrôleur vérifie que la branche n'est pas en retard sur `main` : sinon il la remet à jour et laisse le pipeline suivant juger
(`rebase_if_behind`).

**Politique** (`core.policy_for`, bloc `policy` du contrat) : mode `strict` par défaut ; mode `security-first` seulement pour les auteurs
listés (Renovate par défaut) **et** seulement si la PR retire au moins une faille (`security_first`). Une politique mal écrite est
remplacée par le mode strict, jamais par plus laxiste. Les seules étapes tolérables sont celles de l'interface (`playwright-fixed`, `ui-agent-request`) ; la validation
du contrat refuse toute autre étape. Tableau des effets : `docs/architecture/overview.md`.

**PR qui retire une faille mais en ajoute une autre** (audit du 28/10, constat controleur-3 ; tranché par R1) : la `security-gate` la refuse
(faille ajoutée) et elle est escaladée, mais elle retire une faille de `main` : elle porte l'étiquette `security` (MCA-229) et garde sa priorité.
Les autres PR du projet l'attendent, avec le commentaire « en attente du correctif de sécurité #N », jusqu'à ce qu'un humain la ferme ou la
corrige (R1 : la sécurité d'abord, même escaladée). C'est voulu : la faille qu'elle corrige doit être traitée avant que `main` n'avance.

**Contrôles du diff de l'IA** (`validate_and_publish`) : taille ≤ 200 Ko ; diff non vide ; chemins dans `agent_modifiable` et hors des chemins
interdits et protégés ; pas de test ni de contrôle neutralisé (`it.only`, `describe.skip`, `test.todo`, `xit(`, `|| true`, `process.exit(0)`, `--passWithNoTests`, …) ; pas de secret (motifs et valeurs des jetons du
contrôleur) ; branche inchangée depuis l'analyse ; diff applicable ; section `scripts` de `package.json` inchangée ; aucune rétrogradation ni
ajout de dépendance (dans tous les fichiers de verrouillage). Le contrôle des fichiers d'une PR de Renovate admet les fichiers des commits
publiés par le contrôleur, jugés avec les règles de l'IA (`agent_files_of`).

Un Job de réparation d'un projet avec `ui.fixed` utilise l'image navigateur. Son contrat lui donne la commande `build.start` (par défaut `npm start`), le chemin de santé, la configuration et le délai de Playwright. Le réglage `ui.fixed.local_replay: ui-steps` réserve le rejeu local de Playwright aux réparations d'une étape d'interface. Trois rapports `no_patch` du même candidat sur la même étape tolérée autorisent une relance selon R4. L'intention et le pipeline source sont persistés. Si la réponse du redémarrage se perd, le contrôleur recherche l'enfant Woodpecker par son parent et son SHA. Une demande envoyée dont l'acceptation reste inconnue est signalée après cinq minutes. Un rapport d'inspection ne peut fournir que les captures de son propre Job. Le contrôleur signale une capture citée mais non reçue. La préproduction et les preuves doivent appartenir au pipeline relancé.

## 2.10 Sécurité

**Ce qu'il croit** : sa propre mémoire (`state.json`) ; le contrat des projets (ConfigMap posée par l'administrateur) ; Forgejo,
Woodpecker, SonarQube, Argo CD et Kubernetes interrogés avec ses propres identifiants. **Ce qu'il vérifie au lieu de croire** : le corps
des requêtes du pipeline (il relit la PR, la tête de branche, les fichiers et l'état réel des pods lui-même) ; le verdict de SonarQube (lu
par lui, pas rapporté par le pipeline) ; les étapes du pipeline (relues dans Woodpecker avant la validation) ; le diff de l'IA ; les preuves
(relues à l'identique après dépôt) ; la production (pods et test HTTP).

**Secrets qu'il détient** (Secrets Kubernetes, jamais dans le dépôt) : jeton Forgejo du compte `mca-controller`, jeton d'API, jeton
Woodpecker, jeton SonarQube, clé d'oMLX. Ils sont retirés des messages d'erreur Git et recherchés dans les diffs de l'IA.

**Droits Kubernetes** (`mca-controller-sa`, posés par le graphique de services MCA `code/gitops/infra-gitops/mca/services/templates/rbac.yaml` appliqué par Argo CD) :

| Portée | Rôle | Droits |
|---|---|---|
| namespace `mca-workers` | `mca-controller-workers` | Jobs : créer, lire, lister, surveiller, supprimer ; pods et journaux : lire |
| namespace `mca-system` | `mca-controller-self`, `mca-controller-renovate-logs` | Jobs : lire, lister (témoin Renovate), créer (MCA-231 : passage de Renovate dédié à un dépôt) ; CronJob : lire (modèle de ce passage) ; journaux des pods : lire |
| namespace `argocd` | `mca-controller-argocd` | applications Argo CD : lire, lister, modifier (annotation de rafraîchissement) |
| tout le cluster | `mca-controller-read-pods` | pods : lire, lister (état des préproductions et de la production) |

**Isolation des Jobs d'IA** (`worker_job`) : aucun jeton Kubernetes monté ; utilisateur non root, aucune capacité, système de fichiers en
lecture seule, disque temporaire de 2 Gi ; réseau fermé (DNS, contrôleur, oMLX ; HTTP/HTTPS vers Internet hors adresses privées pour la seule
réparation) ; un conteneur préalable (`netpol-gate`) attend que l'API Kubernetes soit **injoignable** avant de lancer l'agent (l'isolation
réseau du cluster s'applique quelques secondes après le démarrage d'un pod) et fait échouer le Job au bout de 90 s sinon ; durée bornée,
aucune relance par Kubernetes.

**Points à connaître** :
- Un seul jeton d'API sert aux étapes du pipeline et aux routes d'administration. Les étapes qui exécutent le code d'une PR ne le
  reçoivent pas ; les routes d'administration ne sont appelées que depuis le pod (droits Kubernetes nécessaires), mais le jeton seul
  suffirait à les appeler depuis le namespace du pipeline.
- `/healthz` est sans authentification et ne renvoie que des indicateurs (pas de donnée de projet).

## 2.11 Exploitation

**Où lire**
- Résumé : `mca-platform day0 --verify` (santé, dette, volume d'état, témoin Renovate, production de chaque projet) ;
  `mca-platform platform status` ; `mca-platform projects status` pour un projet de test.
- Journal du contrôleur :
  ```bash
  kubectl --context mca-cluster-context -n mca-system logs deploy/mca-controller -c controller --since=1h
  ```
- Santé :
  ```bash
  kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n mca-system exec deploy/mca-controller -c controller -- /usr/local/bin/mca-controller pod healthz
  ```
- Historique d'une PR (remplacer `ci-admin/demo-app#3`) :
  ```bash
  kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache -n mca-system exec deploy/mca-controller -c controller -- /usr/local/bin/mca-controller pod state
  ```
- Dans Forgejo : les commentaires de la PR et l'issue « MCA — dette de sécurité » du dépôt.

**Diagnostics courants**

| Symptôme | Cause habituelle | Que faire |
|---|---|---|
| PR escaladée « plafond de 3 tentatives » | l'IA n'a pas su faire repasser les tests | corriger à la main et pousser sur la branche : le pipeline suivant est jugé normalement ; si les tests cassent encore, l'IA a de nouveau 3 tentatives |
| PR de Renovate escaladée « conflit avec main non résolu » | Renovate n'a pas recréé la branche (voir §1.6.2) | cocher la case « rebase » dans la description de la PR de Renovate, ou fermer la PR |
| Projet arrêté après un retour arrière | la production n'a pas démarré | régler la cause, puis `mca-platform day0 --resume-project NOM "raison"` |
| Issue de dette : « fusionné mais pas encore en production » | écriture dans `apps-gitops` impossible (Forgejo indisponible) ou vérification du démarrage interrompue | rien : nouvel essai automatique ; si cela dure, vérifier Forgejo |
| Pipeline qui ne démarre pas | Pause ou évènement perdu | `mca-platform platform status` ; sinon le contrôleur rejoue l'évènement au bout de 3 min |
| « validation incomplète : preuves non conservées » | dépôt des preuves dans Forgejo en échec | vérifier Forgejo ; relancer le pipeline |
| `--verify` : volume d'état au-delà de 70 % | archives ou état anormalement gros | regarder `bundles/` et la taille de `state.json` (`/healthz`, `state_volume`) |
| `/healthz` : `woodpecker_token` faux | `--finalize` non fait | `mca-platform day0 --finalize` |

**Ne jamais éditer `state.json` à la main.** Les gestes prévus sont : reprise d'un projet (`--resume-project`), oubli d'un projet de test
(`mca-platform projects remove-declared`), Pause et levée (`mca-platform platform`), et côté Forgejo fermer, rouvrir, pousser sur une PR. Un redémarrage du pod
(`kubectl -n mca-system rollout restart deployment/mca-controller`) est sans risque : l'état est durable et la reprise est prévue
(§2.7.6).

**Tester** : la logique pure se teste sans cluster (`code/internal/core/*_test.go`) ; les routes et la boucle avec des doublures de Forgejo,
Woodpecker et Kubernetes (`code/internal/controller/*_test.go`) ; le tout par `mca-check --all`. Un changement du contrôleur n'est en service qu'après
le cycle court (§2.1).

## 2.12 Contrôleur, cœur et workers

| Fichier | Contenu | Réseau | Tests |
|---|---|---|---|
| `code/internal/core/` | logique pure : chemins, diff (fichiers, empreinte, secrets, tests neutralisés), rétrogradations et dépendances ajoutées, classement des échecs, politique, verdicts OSV, génération des pipelines et des fichiers GitOps, signature Woodpecker, magasin d'état, textes des commentaires | aucun | `code/internal/core/*_test.go` (tests unitaires Go purs) |
| `code/internal/controller/` | routes HTTP Go, appels Forgejo, Woodpecker, SonarQube, OSV, Kubernetes, Git ; décisions d'enchaînement ; boucle | tout | `code/internal/controller/*_test.go` (doublures) |
| `code/cmd/mca-worker-repair/`, `code/internal/worker/`, `code/internal/llmpreflight/` | Job de réparation : préflight du modèle, énoncé et archive demandés au contrôleur, installation, agent OpenHands, tests de référence, diff rendu au contrôleur | contrôleur, oMLX, Internet (paquets) | tests des workers dans `mca-check --all` |
| `code/cmd/mca-worker-ui/`, `code/internal/worker/ui.go` | Job d'inspection d'interface (projet doté d'un bloc `ui`) | contrôleur, oMLX, préproduction | idem |

Les workers **proposent**, le contrôleur **décide** : un rapport de Job n'a d'effet qu'après les contrôles du §2.9.

## 2.13 Points d'attention ouverts

Points comportementaux ou de sécurité à connaître dans l'état actuel du contrôleur :

1. **Jeton d'API partagé** : un même secret (`MCA_API_TOKEN`) sert aux étapes de contrôle du pipeline (`mca-ci-tools`) et aux routes d'administration (`/api/admin/*`, `/api/state`), bien que ces dernières ne soient appelées en exploitation que par `kubectl exec` dans le pod (§2.10).
2. **État affiché pendant une revalidation** : une tâche escaladée reste en `escalated` pendant un nouveau pipeline, et une tâche remise à jour reste en `rebased` jusqu'au verdict du pipeline suivant (§2.6) ; ce comportement est conservé volontairement.

---

## Annexe : vérification de ce document

- **Sources de vérité relues** : `code/internal/controller/`, `code/internal/core/`, les manifests de services MCA `code/gitops/infra-gitops/mca/services/templates/` (Deployment, NetworkPolicies, RBAC, PVC, quotas), la configuration Renovate générée par `mca-platform day0` et les workers `code/internal/worker/`.
- **Routes et états vérifiés automatiquement** : `mca-check --only controller-doc (`code/internal/check/controllerdoc.go`)`, joué par `mca-check --all`, vérifie que les 22 routes HTTP du catalogue (§2.4) et les 16 états du diagramme (§2.6) correspondent exactement au code source. Les réponses HTTP et les conditions de transition se vérifient dans les handlers et dans `reconcile_once()`.
- **Schémas de séquence** : comparés aux déroulés réels d'un Quick Start MCS continu pour la validation nominale (§2.7.1), l'échec puis la réparation par l'IA (§2.7.2), la branche nominale de fusion/promotion (§2.7.5) et la levée/repose de la Pause (§2.7.7). Sont écrits d'après le code (branches non déclenchées par le passage continu) : sécurité et déploiement dégradé (§2.7.3), conflit HTTP 409 (§2.7.4), retour arrière et reprise sur échec d'écriture (§2.7.5), reprise après redémarrage (§2.7.6), notification d'une PR bloquée pendant la Pause (§2.7.7) .
- **Rendu des schémas Mermaid** : les **10 blocs `mermaid`** (1 schéma fonctionnel, 1 schéma d'architecture, 1 diagramme d'états, 7 schémas de séquence) doivent être vérifiés après toute modification de schéma ; Forgejo, GitHub et GitLab affichent ces blocs dans le Markdown, chacun avec sa propre version de Mermaid.
