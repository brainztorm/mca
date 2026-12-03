# T89 — Reconnaître tout de suite une PR qui corrige une faille

> **Document d'aide à la décision** (arbitrage **D29**), écrit avant la réalisation. **Réalisé et prouvé en réel le 29/10/2026** (T89, T91 : `PLAN_AND_REVIEW.md` §6).
>
> **✅ Décision de l'utilisateur (29/10/2026) : l'étiquette `security` posée par celui qui sait, la CI pour le reste.** Aucune des trois
> options du §6 n'est retenue telle quelle. (1) Toute PR créée **à cause d'une faille** porte `security` dès sa création : Renovate le
> fait déjà ; la plateforme le fera pour la mise à jour du fichier de verrouillage qu'elle fait ouvrir (T91), qui est une PR de sécurité,
> pas une maintenance. (2) Un **développeur** qui pose `security` a une PR prioritaire comme les autres : c'est **déjà le cas** dans le code
> (voir la correction de l'histoire C). (3) Quand **personne ne sait** qu'une PR corrige une faille, c'est la CI qui le découvre, et la
> plateforme lui pose alors l'étiquette. (4) Aucune étiquette `security` n'est retirée par la plateforme. (5) Précisé le même jour :
> dans la CI, la recherche de failles passe **juste après l'admission, avant l'installation et les tests** (l'option 3 du §6, en plus
> tôt encore) : *« Il est logique de tester d'abord si il y a des failles de sécurité en premier »*. Pourquoi ce contrôleur existe et
> ce que les outils du marché ne font pas : `CONTROLEUR_MCA.md` §1.1 bis. Registre :
> `ARCHITECTURE_ET_DECISIONS.md` §4.2 (D29) ; réalisation : T89 et complément de T91 (`PLAN_AND_REVIEW.md` §6), sur accord.
> Il explique tout le circuit d'une faille dans MCA : qui la cherche, à quel moment, comment la plateforme décide qui passe en premier.
> Il décrit ensuite le trou trouvé par l'audit du 28/10/2026 et les manières de le boucher.
> Les détails techniques (fichiers, fonctions) sont regroupés à la fin (§9) : la décision se prend sans eux.

---

## 0. En une page

**Votre règle** (R1, décision D24 du 28/10/2026) : une PR qui corrige une faille passe **avant toutes les autres PR du projet**. Tant
qu'elle n'est pas fusionnée, les autres attendent, même si elle a été confiée à un humain. Cette règle évite un accident vu en réel le
28/10/2026 : une autre PR fusionnée avant le correctif met le correctif en conflit, et un correctif en conflit, déjà réparé par l'IA,
part chez un humain. La faille reste alors en production bien plus longtemps.

**Le trou** : pour faire attendre les autres, la plateforme doit **savoir** qu'une PR est un correctif. Aujourd'hui, elle le sait :
- **tout de suite** pour les PR de sécurité de Renovate, grâce à leur étiquette `security` (le cas du Quick Start : aucun problème) ;
- **seulement plusieurs minutes plus tard**, pour les autres correctifs : la PR de maintenance du fichier de verrouillage (qui corrige
  les failles des librairies indirectes) ou une montée de version qui corrige une faille sans porter l'étiquette. La plateforme ne le
  sait que lorsque l'étape « recherche de failles » de leur pipeline a tourné. **Or cette étape passe après les tests** : si les tests
  cassent, elle ne tourne pas du tout tant que l'IA n'a pas réparé. Pendant tout ce temps, ce correctif ne retient personne ;
- **jamais**, pour une PR de développeur qui corrige une faille **sans porter l'étiquette** (par exemple un développeur qui monte lui-même
  une librairie). *Correction du 29/10/2026 : si le développeur pose l'étiquette `security`, sa PR est reconnue tout de suite (§4, histoire C).*

**La question** : comment la plateforme doit-elle reconnaître un correctif **dès l'ouverture de la PR**, quel qu'en soit l'auteur ?

| | Option 1 : le contrôleur regarde dès la première étape | Option 2 : toute PR de Renovate est suspecte jusqu'à preuve du contraire | Option 3 : chercher les failles avant les tests |
|---|---|---|---|
| Quand le correctif est reconnu | quelques secondes après l'ouverture | quelques secondes (de façon provisoire) | 1 à 2 minutes après l'ouverture |
| PR de développeur couvertes | oui | non | oui, une fois le calcul corrigé (inclus partout) |
| Effet sur les autres PR | aucune attente inutile | les mises à jour ordinaires de Renovate attendent pour rien, parfois longtemps | aucune attente inutile |
| Reste un petit trou | non | oui (développeurs) | oui (1 à 2 min) |
| Coût | ≈ 1 jour | ≈ ½ jour | ≈ ½ jour |

**Recommandation : option 1** (l'option 3 peut s'y ajouter plus tard, pour d'autres raisons, §6). Une recommandation n'est pas une décision.

**Sans décision** : rien ne change ; l'accident du 28/10 reste possible pour tout correctif qui n'est pas une PR de sécurité de Renovate.

---

## 1. Qui cherche les failles ? Trois détecteurs, une seule source

Toutes les failles connues viennent d'une seule base publique : **OSV** (Open Source Vulnerabilities, `osv.dev`), qui rassemble les
alertes de sécurité publiées pour les librairies (npm, Python, etc.). Trois acteurs la consultent dans MCA, chacun pour un usage différent.

| Qui | Quand | Ce qu'il regarde | Ce qu'il en fait |
|---|---|---|---|
| **Renovate** (le robot des mises à jour) | à chaque passage (toutes les 15 min en exploitation, toutes les minutes en test) | les librairies que l'application **déclare elle-même** (dépendances directes, ex. `marked`) | il ouvre une **PR de sécurité** par librairie à corriger, avec l'étiquette `security`. Il **ne voit pas** les failles des librairies indirectes (ex. `body-parser`, `qs`, embarquées par Express) ; celles-ci ne sont corrigées que par sa **PR de maintenance du fichier de verrouillage**, une PR de routine, sans étiquette |
| **Le pipeline de chaque PR** (Woodpecker, sur ordre du contrôleur) | pendant la vérification de la PR, à l'étape « security », **après les tests** | **toutes** les librairies de la PR, directes et indirectes (le fichier de verrouillage `package-lock.json`) | il envoie la liste des failles trouvées au contrôleur MCA (étape « security-gate »), qui la compare à celle de `main` |
| **Le contrôleur MCA** | à l'enregistrement d'un projet, à chaque fusion, et toutes les 6 heures (scan de la production) | toutes les librairies de `main`, donc de ce qui tourne en production | il tient la **liste des failles de `main`** (la « référence »), la publie dans l'issue « dette de sécurité » et alerte si un correctif tarde |

```mermaid
flowchart LR
    OSV[(Base publique OSV<br/>osv.dev)]
    R[Renovate<br/>dépendances directes]
    P[Pipeline d'une PR<br/>étape « security »]
    C[Contrôleur MCA<br/>référence de main,<br/>scan de la production]
    PR1[PR de sécurité<br/>étiquette « security »]
    PR2[PR de maintenance<br/>sans étiquette]
    DET[Issue « dette de sécurité »]
    OSV --> R
    OSV --> P
    OSV --> C
    R -->|faille d'une dépendance directe| PR1
    R -->|routine, une fois par nuit| PR2
    P -->|failles trouvées dans la PR| C
    C -->|failles encore dans main| DET
```

> **Ce que veut dire « comparer à la référence »** : le contrôleur garde la liste des failles de `main` (librairie, version, identifiant de
> la faille). Quand une PR arrive, la question « corrige-t-elle une faille ? » revient à : **une version en faille de `main` disparaît-elle
> dans cette PR ?** Par exemple, `main` contient `qs 6.16.0` (en faille) et la PR de maintenance passe à `qs 6.16.1` : elle corrige
> la faille de `qs`. C'est le contrôleur MCA qui fait cette comparaison, à partir de la liste fournie par l'étape « security » du pipeline.

---

## 2. Le circuit d'une PR, étape par étape

Voici ce qui se passe entre l'ouverture d'une PR et la mise en production, avec les moments où la plateforme apprend quelque chose.

```mermaid
sequenceDiagram
    autonumber
    participant Ren as Renovate (ou un développeur)
    participant Fj as Forgejo (dépôt, PR)
    participant Wp as Woodpecker (pipeline)
    participant Ctl as Contrôleur MCA
    participant Prod as Production
    Ren->>Fj: ouvre la PR
    Fj->>Wp: démarre le pipeline de la PR
    Wp->>Ctl: étape 1 « candidate-policy » (quelques secondes après l'ouverture)
    Note over Ctl: le contrôleur découvre la PR : auteur, étiquettes,<br/>fichiers modifiés ; il lit déjà le fichier de verrouillage<br/>de la PR et celui de main (contrôle des retours en arrière)<br/>⇒ il connaît TOUT DE SUITE l'étiquette « security »
    Wp->>Wp: installation, puis TESTS (« regression ») : 1 à 2 min
    alt les tests cassent
        Wp-->>Ctl: échec : réparation par l'IA (5 à 15 min, jusqu'à 3 tentatives)
        Note over Ctl: tant que l'IA répare, l'étape « security » n'a pas tourné :<br/>le contrôleur ne sait pas que la PR corrige une faille
    end
    Wp->>Wp: étape « security » : recherche des failles de la PR
    Wp->>Ctl: étape « security-gate » : liste des failles de la PR
    Note over Ctl: ICI SEULEMENT, le contrôleur sait si la PR<br/>retire une faille de main (2 à 3 min après l'ouverture,<br/>plus le temps des réparations)
    Wp->>Wp: qualité (SonarQube), image, préproduction
    Wp->>Ctl: résultat final
    Ctl->>Fj: fusionne la PR (lui seul en a le droit)
    Ctl->>Prod: met en production l'image testée
```

**Ce qu'il faut retenir** : l'étiquette `security` est connue à l'étape 3 (quelques secondes). Le fait qu'une PR **retire une faille**
n'est connu qu'à l'étape « security-gate ». Dans le meilleur cas, c'est 2 à 3 minutes après l'ouverture. Si les tests cassent, c'est
après la réparation par l'IA, donc parfois 15 à 30 minutes plus tard.

---

## 3. La règle « la sécurité d'abord » aujourd'hui (D24, réalisée par T85)

Pour décider qui attend, le contrôleur range chaque PR d'un projet dans un **rang** :

| Rang | Quelle PR | Connu quand |
|---|---|---|
| **0** | PR étiquetée `security`, quel que soit son auteur (Renovate, ou un développeur qui pose l'étiquette) | à l'étape 1, quelques secondes après l'ouverture |
| **1** | PR qui **retire une faille** de `main` sans l'étiquette (ex. PR de maintenance qui corrige `qs`) | à l'étape « security-gate », et **seulement** si la PR est jugée selon la politique « sécurité d'abord » (PR de Renovate dans un projet qui l'a activée) |
| **2** | toutes les autres | — |

Avant de **lancer une réparation par l'IA** et avant de **fusionner**, le contrôleur regarde s'il existe dans le même projet une PR de rang
plus prioritaire (rang plus petit, ou même rang mais plus ancienne) encore ouverte. Si oui, la PR attend. Elle reçoit le commentaire
« en attente du correctif de sécurité #N », et sa préproduction est rendue. Elle repart toute seule à la fusion du correctif.

**Le point faible** : une PR est classée en rang 2 tant que le contrôleur ne sait pas qu'elle retire une faille. **Une PR de rang 2 ne
retient personne.**

---

## 4. Le trou, en quatre histoires concrètes

### Histoire A — La PR de maintenance qui corrige une faille indirecte (cas réel du 28/10/2026)
1. `main` contient 4 failles : 2 dans `marked` (directe), 1 dans `body-parser` et 1 dans `qs` (indirectes, embarquées par Express).
2. Renovate ouvre la PR de sécurité de `marked` (rang 0) et la PR de maintenance qui corrige `body-parser` et `qs` (rang 2 pour l'instant).
3. Un développeur ouvre une PR ordinaire, ou Renovate une mise à jour mineure (rang 2).
4. Tant que l'étape « security » de la PR de maintenance n'a pas tourné, rien ne la distingue d'une PR ordinaire. La PR ordinaire, si elle
   est prête la première, **est fusionnée** : `main` avance.
5. La PR de maintenance est alors en conflit avec `main`. Si elle n'a pas été touchée, Renovate la refait (quelques minutes perdues).
   **Si l'IA l'avait réparée, Renovate ne la refait pas** (pour ne pas écraser la réparation) : elle **part chez un humain**.
   `body-parser` et `qs` restent en production jusqu'à ce qu'un humain s'en occupe.

### Histoire B — Les tests du correctif cassent
C'est la même histoire, en pire : si les tests de la PR de maintenance cassent, son étape « security » ne tourne pas avant la fin de la
réparation par l'IA (5 à 15 minutes, parfois plus). C'est justement pendant la réparation qu'un conflit coûte le plus cher : il jette
le travail de l'IA et envoie la PR chez un humain.

### Histoire C — Un développeur corrige lui-même une faille
Un développeur monte `qs` de 6.16.0 à 6.16.1 dans sa PR. Les PR de développeurs sont jugées de façon stricte : une faille en trop les
bloque. Mais dans ce mode, **le contrôleur ne calcule même pas** si la PR retire une faille. Ce correctif reste en rang 2 jusqu'au bout :
il ne retient personne, et n'importe quelle autre PR peut le mettre en conflit.

> **Correction du 29/10/2026 (vérifiée dans le code)** : ceci n'est vrai que si le développeur **ne pose pas** l'étiquette `security`.
> Le contrôleur lit cette étiquette quel que soit l'auteur de la PR (`candidate_policy`, `security_label`), et elle existe dans chaque
> dépôt : un développeur qui la pose a déjà le rang 0 dès l'ouverture. Limite : elle n'est lue qu'à l'étape 1 ; posée plus tard, elle
> ne compte qu'au pipeline suivant (à corriger dans T89).

### Histoire D — Une course de quelques secondes
Le contrôleur vérifie « y a-t-il un correctif prioritaire ? », puis fusionne. Si, entre ces deux instants, l'étape « security-gate »
d'une autre PR révèle qu'elle est un correctif, la fusion se fait quand même. La fenêtre est de quelques secondes : c'est rare, mais possible
quand deux pipelines tournent ensemble.

---

## 5. Ce qui sera fait quelle que soit l'option (aucune décision nécessaire : R1 le demande)
- **Calculer « retire une faille » pour toutes les PR**, y compris celles des développeurs et des projets sans politique « sécurité
  d'abord » (histoire C). Aujourd'hui, ce calcul n'existe que dans le mode « sécurité d'abord ».
- **Revérifier juste avant de fusionner** qu'aucun correctif n'est devenu prioritaire entre-temps (histoire D).
- Rien ne change dans les autres règles : une PR qui **ajoute** une faille reste refusée, les tests restent obligatoires (R2), la
  production n'accepte qu'une application qui démarre (R3).

---

## 6. Les options : quand et comment reconnaître un correctif

### Option 1 — Le contrôleur MCA reconnaît le correctif dès la première étape du pipeline
- **Ce qui se passe** : à l'étape 1 (quelques secondes après l'ouverture), le contrôleur lit déjà le fichier de verrouillage de la PR.
  Il le compare à la liste des failles de `main` qu'il tient lui-même : **une librairie en faille dans `main` change-t-elle de version
  (ou disparaît-elle) dans cette PR ?** Si oui, la PR est classée « correctif probable » (rang 1) **immédiatement**, quel que soit son
  auteur. À l'étape « security-gate », le classement est confirmé ; il est retiré si la nouvelle version a toujours la faille. Ce
  contrôle ne demande aucun téléchargement : la liste de `main` est déjà connue du contrôleur.
- *Pour les développeurs* : un développeur qui corrige une faille voit sa PR passer en priorité dès l'ouverture, comme un correctif de
  Renovate. Les autres PR attendent ce correctif, avec un commentaire qui le dit (comme aujourd'hui pour les PR de sécurité).
- *Pour l'administrateur* : rien à faire ni à surveiller de plus.
- *Pour les applications* : plus aucun correctif ne peut être mis en conflit par une PR ordinaire. Les failles, directes comme
  indirectes, partent en production sans détour par un humain.
- *Limite* : « correctif probable » se trompe dans un cas, quand la nouvelle version a encore la faille. Les autres PR attendent alors
  pour rien quelques minutes, jusqu'à l'étape « security-gate », qui retire le classement.
- *Coût* : environ 1 jour (contrôleur, tests, preuve réelle par le cycle court). *Réversibilité* : totale.

### Option 2 — Toute PR de Renovate est traitée comme un correctif possible tant que sa recherche de failles n'a pas tourné
- **Ce qui se passe** : dès l'ouverture, toute PR de Renovate (sécurité, maintenance, mise à jour ordinaire) prend un rang provisoire
  1. Elle le perd si son étape « security-gate » montre qu'elle ne corrige rien.
- *Pour les développeurs* : leurs PR attendent **chaque** PR de Renovate le temps de sa vérification (2 à 3 min). Si les tests d'une
  mise à jour ordinaire de Renovate cassent, l'attente dure **toute la réparation par l'IA** (5 à 15 min ou plus), pour une PR qui ne
  corrige peut-être rien. Leurs propres correctifs de sécurité ne sont **pas** reconnus plus tôt (histoire C non réglée à l'ouverture).
- *Pour l'administrateur* : davantage de PR « en attente » dans les commentaires, sans raison de sécurité réelle.
- *Pour les applications* : les correctifs de Renovate sont protégés, mais les mises à jour ordinaires sont ralenties.
- *Coût* : environ ½ jour. *Réversibilité* : totale.

### Option 3 — Chercher les failles avant les tests, dans le pipeline
- **Ce qui se passe** : l'étape « security » (et sa remise au contrôleur) passe juste après l'installation, **avant** les tests. Le
  contrôleur sait qu'une PR est un correctif 1 à 2 minutes après l'ouverture, que les tests cassent ou non.
- *Pour les développeurs* : l'ordre des étapes change dans Woodpecker. Une PR qui ajoute une faille est refusée avant les tests, donc
  plus vite.
- *Pour l'administrateur* : rien à faire ; le plan de recette et la documentation du pipeline sont à mettre à jour.
- *Pour les applications* : le trou passe de « jusqu'à la fin de la réparation » à environ 1 à 2 minutes. Il ne disparaît pas.
- *Coût* : environ ½ jour. *Réversibilité* : totale.

### Combinaisons
L'option 1 seule bouche le trou. L'option 3 peut s'y ajouter plus tard pour une autre raison (refuser plus tôt une PR qui ajoute une
faille), mais elle n'est pas nécessaire pour T89. L'option 2 n'a pas d'intérêt si l'option 1 est retenue.

---

## 7. Si vous ne décidez pas
Rien ne change. Les PR de sécurité de Renovate (étiquette `security`) restent protégées dès l'ouverture. Les autres correctifs (PR de
maintenance, PR de développeur, montée de version sans étiquette) peuvent encore être mis en conflit par une PR ordinaire. Ils partent
alors chez un humain, et la faille reste en production plus longtemps (histoires A, B, C). Le calcul pour toutes les PR (§5) peut être
fait de toute façon, sur votre accord.

## 8. Recommandation
**Option 1.** C'est la seule qui applique « la sécurité d'abord » à **tous** les correctifs, **dès l'ouverture** et sans ralentir les
mises à jour ordinaires. Elle s'appuie sur une information que le contrôleur possède déjà (la liste des failles de `main`) et lit déjà
au bon moment (le fichier de verrouillage de la PR, à l'étape 1). Elle va avec T91 (une PR tout de suite pour chaque faille indirecte) :
T91 crée le correctif au plus vite, T89 le protège dès sa naissance.

---

## 9. Détails techniques pour l'agent

- **Rangs et attente** : `security_rank`, `security_blocker`, `wait_for_security`, `resume_security_waits` (`mca_controller.py`,
  vers les lignes 490-560) ; `is_security_update` (vers la ligne 228) ne lit que `results.security.details.removed`.
- **Étape 1 du pipeline** : `candidate_policy` (`POST /api/candidate/policy`, vers la ligne 878). Elle lit déjà `raw_file(repo, lock_path, sha)`
  et `raw_file(repo, lock_path, merge_base)` pour `detect_downgrades_all`, et pose `security_label`. **Option 1** : à cet endroit,
  comparer les paquets du verrouillage de la PR (`core.lockfile_packages`) à `S.data["vuln_baseline"][projet]` (liste de
  `{id, ids, package, version}`). Poser par exemple `task["security_probable"] = [paquets]`. `security_rank` rend 1 si
  `security_probable` ou `is_security_update` ; `security_gate` efface `security_probable` quand son verdict ne montre aucun `removed`.
- **Mode absolu** (§5) : `security_gate` (vers la ligne 946) appelle `core.evaluate_osv` en mode `absolute`, qui ne rend jamais `removed`
  (`mca_core.py`, vers la ligne 1078). Ajouter le calcul de `removed` par rapport à `baseline`, comme dans
  `evaluate_osv_progressive` (vers la ligne 1040), sans changer le verdict du mode absolu.
- **Course avant la fusion** (§5) : `validate_candidate` / fusion (vers la ligne 2919) : rappeler `security_blocker` juste avant la
  fusion fast-forward.
- **Ordre du pipeline** (option 3) : `render_candidate_pipeline` (`mca_core.py`, vers la ligne 654) : `candidate-policy` → `install`
  → `regression` → `security` → `security-gate` → Sonar → `build-image` → préproduction → `candidate-result`.
- **Où les failles de `main` sont tenues** : `vuln_baseline`, posée par la référence (`/api/reference/security`), mise à jour à la
  fusion (`found` du candidat fusionné) et par `scan_production` (API OSV, toutes les `PROD_SCAN_INTERVAL_SECONDS`).
- **Constats de l'audit** : `AUDIT_CONCEPTION_2026-10-28.md` §1 (controleur-1, -2, -6) ; controleur-3 (une PR qui retire une faille
  mais en ajoute une autre garde la priorité, même escaladée) est couvert par D24 (« même escaladée ») : ne pas le rouvrir.
- **Documents à mettre à jour à la réalisation** : `ARCHITECTURE_ET_DECISIONS.md` (R1, §2.3), `CONTROLEUR_MCA.md` (§1, scénario E,
  §2.7.4), `MANUEL_DEVELOPPEUR.md` (une PR peut attendre un correctif de développeur), `MANUEL_ADMINISTRATEUR.md`.
- **Tests attendus** (rouges sans le changement) : PR de maintenance qui corrige une faille, avant sa security-gate → une PR validée
  n'est pas fusionnée ; PR de développeur qui corrige une faille → les autres attendent ; « correctif probable » démenti par la
  security-gate → les autres repartent ; course vérification / fusion fermée.

## Glossaire
- **PR** (pull request) : une demande de modification du code, vérifiée par la chaîne avant d'être fusionnée dans `main`.
- **`main`** : la branche principale ; ce qui y est fusionné part en production.
- **Fichier de verrouillage** (`package-lock.json`) : la liste exacte de toutes les librairies de l'application, directes et
  indirectes, avec leur version.
- **Librairie directe / indirecte** : déclarée par l'application elle-même (ex. `marked`) / embarquée par une autre librairie (ex. `qs`, utilisée par Express).
- **Pipeline** : la suite d'étapes de vérification d'une PR (Woodpecker).
- **Contrôleur MCA** : le programme qui décide (attente, réparation, fusion, mise en production) ; lui seul fusionne.
- **Référence / dette de sécurité** : la liste des failles connues de `main`, affichée dans l'issue « MCA — dette de sécurité ».
- **Conflit** : deux PR modifient le même fichier ; la seconde doit être refaite sur le nouveau `main`.
