# Écrire nos propres règles SAST (`Opengrep`) : sources, licences et récupération

> **Index des études** : [`static-analysis-market-study.md`](static-analysis-market-study.md) · **Étude SAST** : [`sast-market-study.md`](sast-market-study.md) · **Choix retenus pour MCA** : [`../tech-choices/sast.md`](../tech-choices/sast.md) · **Décisions actées** : MCA-411 (`22.1`, `25.3`, `30.1`, `32.1`, `33.1`, `34.4`)

> **Statut** : document de référence actif. `Opengrep` est retenu comme moteur SAST unique hors Go (unique exception à l'exclusion d'OCaml, MCA-411, décisions `25.3`, `30.1`, `32.1`, `33.1`) et la dépendance `CC0-1.0` (grammaire Clojure embarquée) est acceptée (`22.1`). Les règles MCA sont écrites au besoin pour chaque langage ou projet, testées unitairement via `opengrep test`, sans campagne comparative sur corpus artificiel (`34.4`).

## 1. De quoi parle-t-on ?

Quand une PR arrive, la plateforme cherche dans le code les failles graves (injection SQL, commande système, `eval`, chemin de fichier, injection HTML). Le moteur `Opengrep` ne connaît aucune faille par lui-même : il applique des **règles**, des fichiers YAML qui disent d'où vient une donnée de l'utilisateur (*source*), où elle devient dangereuse (*puits*) et ce qui la rend sûre (*nettoyeur*).

Les deux grands catalogues de règles du marché ne sont pas réutilisables (licences restrictives, §3). MCA écrit donc ses propres règles. Ce document répond à quatre questions :
1. comment écrire une règle, avec quelles bonnes pratiques ;
2. où trouver des règles libres et la description des cadriciels (Spring, Django, axum…) ;
3. comment mesurer qu'une règle trouve les failles sans bloquer le code sain ;
4. comment voir, modifier et créer les règles ensuite.

## 2. Écrire une règle

### 2.1 Documentation

| Ressource | Licence | Contenu |
|---|---|---|
| [Wiki `opengrep/opengrep`](https://github.com/opengrep/opengrep/wiki) | `LGPL-2.1` (dépôt) | Tutoriels du suivi de flux entre fonctions ([*Intrafile tainting*](https://github.com/opengrep/opengrep/wiki/Intrafile-tainting-tutorial)) et des fonctions d'ordre supérieur ([*Higher-order functions*](https://github.com/opengrep/opengrep/wiki/Higher-order-functions-tutorial)), guides par langage |
| [`docs/interfile/`](https://github.com/opengrep/opengrep/tree/main/docs/interfile) du dépôt `Opengrep` | `LGPL-2.1` | Sept notes sur le suivi entre fichiers : architecture, graphe d'appels, répartition des appels, particularités par langage, options, subtilités |
| [`opengrep/skills`](https://github.com/opengrep/skills) (`skills/opengrep/SKILL.md`) | `MIT` | Guide officiel destiné aux agents IA : structure d'une règle, opérateurs, mode `taint`, règles entre fichiers, pièges (identifiants en double), commandes de test |
| Documentation Semgrep [*Writing rules*](https://semgrep.dev/docs/writing-rules/overview) et [*Testing rules*](https://docs.semgrep.dev/writing-rules/testing-rules) | Lecture seule | Référence de la syntaxe commune (`Opengrep` est un fork du moteur de Semgrep) et des annotations de test |
| Trail of Bits : [*Testing Handbook*](https://appsec.guide/) et compétence [`semgrep-rule-creator`](https://trailofbits.com/skills/semgrep-rule-creator/) (`trailofbits/skills`) | `CC-BY-SA-4.0` | Bonnes pratiques d'un cabinet d'audit reconnu |

### 2.2 Bonnes pratiques retenues

1. **Écrire les tests avant la règle** : un fichier de code avec des lignes qui doivent alerter (`ruleid:`) et des lignes saines qui ne doivent pas alerter (`ok:`), dont des cas « nettoyés » (`dangerous(sanitize(x))`) et des constantes locales.
2. **Une règle par fichier**, avec un identifiant unique : deux règles de même identifiant s'écrasent sans prévenir.
3. **Mode `taint` pour les injections**. Un simple motif bloque le code sain qui utilise des constantes, comme l'ont montré les essais `Biome`/GritQL (4 faux blocages sur 4).
4. **Puits ciblé** : `focus-metavariable` désigne l'argument dangereux (la requête SQL, pas ses paramètres).
5. **Jamais `languages: [generic]`** pour une règle bloquante.
6. **Aucune annotation `todoruleid:` / `todook:`** dans les tests livrés : une règle bloquante est complète ou n'est pas livrée.
7. **Suivi entre fichiers seulement sur option explicite** : la règle porte `options: taint_interfile: true` **et** l'analyse est lancée avec `--enable-interfile`. Sinon la règle tourne fichier par fichier.
8. **Règles locales uniquement** : jamais `--config p/...` (catalogue téléchargé en ligne, sous licence restrictive, contraire au fonctionnement hors ligne).

Exemple de forme (Python, tiré du guide `opengrep/skills`, MIT) :

```yaml
rules:
  - id: mca-python-sql-injection
    languages: [python]
    severity: ERROR
    message: Une donnée de la requête HTTP atteint une requête SQL sans paramètre
    mode: taint
    pattern-sources:
      - pattern: request.args.get(...)
      - pattern: request.form[...]
    pattern-sinks:
      - pattern: cursor.execute($QUERY, ...)
        focus-metavariable: $QUERY
    pattern-sanitizers:
      - pattern: int(...)
```

### 2.3 Commandes utiles (`Opengrep` 2.x)

| Besoin | Commande |
|---|---|
| Vérifier la syntaxe d'une règle | `opengrep validate rule.yaml` |
| Jouer les tests d'une règle | `opengrep test --config rule.yaml test_file.py` |
| Tests d'une règle entre fichiers | `opengrep test --enable-interfile --config rule.yaml views.py util.py` |
| Essayer un motif au fil de l'écriture | `opengrep scan -e '$OBJ.execute(...)' -l python .` |
| Voir le chemin source → puits | `opengrep scan --dataflow-traces -f rule.yaml .` |
| Suivi entre fonctions d'un fichier | `opengrep scan --taint-intrafile -f rule.yaml .` |
| Suivi entre fichiers | `opengrep scan --enable-interfile -f rules.yaml .` |
| Ignorer les commentaires `nosemgrep` posés dans le code | `--disable-nosem` |
| Rapport pour la CI | `--sarif -o results.sarif` |

Langages dont le suivi entre fonctions est déclaré pleinement pris en charge (code `src/call_graph/Lang_config.ml`, fonction `supports_intrafile`, vérifié le 2026-12-05) : Go, Java, JavaScript, TypeScript, Kotlin, Python, Rust, soit les six langages de MCA.

## 3. Catalogues de règles existants

Faits relevés le 2026-12-05 (API GitHub et GitLab).

| Catalogue | Licence | Ce qui est réutilisable | Langages utiles |
|---|---|---|---|
| [`gitlab-org/security-products/sast-rules`](https://gitlab.com/gitlab-org/security-products/sast-rules) (actif, mise à jour le 02/12/2026) | **Mosaïque**, voir ci-dessous | Dossiers `java/`, `python/`, `javascript/`, `go/` (en-tête `# License: MIT (c) GitLab Inc.`, une partie en mode `taint`) ; dossier `rules/lgpl/` (`LGPL`) | Java, Python, JS, Go ; Kotlin et JS dans `rules/lgpl/` |
| [`trailofbits/semgrep-rules`](https://github.com/trailofbits/semgrep-rules) | `AGPL-3.0` (copyleft, accepté) | Tout | Go, Python, JS, un peu de Rust et de JVM |
| [`elttam/semgrep-rules`](https://github.com/elttam/semgrep-rules) | `MIT` | Tout | Surtout Java (règles d'audit), Go |
| [`0xdea/semgrep-rules`](https://github.com/0xdea/semgrep-rules) | `MIT` | Tout | Surtout C/C++ (hors matrice) |

**À exclure, et à ne pas recopier même en s'en inspirant** :

| Catalogue | Raison |
|---|---|
| `gitlab-org/security-products/sast-rules`, dossier `rules/lgpl-cc/` | `Commons Clause` (vente interdite : *source-available*) |
| `gitlab-org/security-products/sast-rules`, dossier `rules/gitlab/` | Licence GitLab Enterprise Edition (propriétaire) |
| [`opengrep/opengrep-rules`](https://github.com/opengrep/opengrep-rules) | Fork de `semgrep-rules` du 13/12/2024 sous `LGPL-2.1` + `Commons Clause` ; dépôt archivé |
| [`semgrep/semgrep-rules`](https://github.com/semgrep/semgrep-rules) | `Semgrep Rules License v1.0` (usage interne seulement) |

## 4. Décrire les cadriciels : sources et puits

Une règle ne vaut que si elle connaît les points d'entrée de l'utilisateur et les appels dangereux de chaque cadriciel. La ressource la plus complète est le jeu de **modèles de `CodeQL`** ([`github/codeql`](https://github.com/github/codeql), **`MIT`**). Ce sont des fichiers de données, pas du code : chaque ligne nomme une fonction et dit si elle est une source (`sourceModel`), un puits (`sinkModel`, avec son type : `sql-injection`, `command-injection`, `path-injection`…) ou un passage de donnée (`summaryModel`).

| Langage | Emplacement dans `github/codeql` | Fichiers | Exemples |
|---|---|---|---|
| Java (vaut aussi pour Kotlin) | `java/ql/lib/ext/` | 417 | Spring, Jakarta/Javax Servlet, JDBC, Hibernate, MyBatis |
| Python | `python/ql/lib/semmle/python/frameworks/` (modèles écrits en QL) | 111 | Django, Flask, FastAPI… |
| Go | `go/ql/lib/ext/` | 156 | Bibliothèque standard et cadriciels web |
| Rust | `rust/ql/lib/codeql/rust/frameworks/` | 28 | `axum`, `actix-web`, `poem`, `rusqlite`, `postgres`, `mysql`, `reqwest` |
| JS/TS | `javascript/ql/lib/ext/` + modèles en QL | 27 | Express… |

Exemple de ligne (`jakarta.servlet.model.json`) : `["jakarta.servlet", "ServletRequest", false, "getParameter", "(String)", "", "ReturnValue", "remote", "manual"]` se transcrit en source `Opengrep` `$REQ.getParameter(...)`.

Listes complémentaires de fonctions dangereuses :
- [`Bandit`](https://github.com/PyCQA/bandit) (`Apache-2.0`, Python) ;
- [`gosec`](https://github.com/securego/gosec) (`Apache-2.0`, Go) ;
- [`Find Security Bugs`](https://github.com/find-sec-bugs/find-sec-bugs) (`LGPL-3.0`, Java/Kotlin).

## 5. Mesurer une règle

Les corpus servent aux essais sur le poste de développement ; ils ne sont **jamais livrés** dans le kit.

| Corpus | Licence | Langages | Intérêt |
|---|---|---|---|
| Tests de sécurité de `CodeQL` (`<langage>/ql/test/query-tests/[Ss]ecurity/CWE-xxx/`) | `MIT` | Java, Python, JS, Go, **Rust** (18 dossiers CWE) | Cas vulnérables et sains, avec annotations en ligne (`// $ Source=…`, `// $ Alert[rust/sql-injection]`) et fichiers `.expected`, convertibles en `ruleid:` / `ok:` |
| [`OWASP Benchmark` Java](https://github.com/OWASP-Benchmark/BenchmarkJava) et [Python](https://github.com/OWASP-Benchmark/BenchmarkPython) | `GPL-2.0` / `GPL-3.0` | Java, Python | Cas vulnérables et sains avec résultats attendus ; score vrais/faux positifs standardisé |
| [`Juice Shop`](https://github.com/juice-shop/juice-shop) | `MIT` | JS/TS | Application volontairement vulnérable, proche d'une vraie application |
| [`PyGoat`](https://github.com/adeyosemanputra/pygoat) | `MIT` | Python (Django) | Idem |
| Corpus MCA (L0 bis) | — | JS/TS | Déjà mesuré : 5/5 failles, 5/5 corrections et 4/4 usages sains laissés passer (`sast-market-study.md` §6.1) |

Critère d'admission d'une règle bloquante (décisions `11.1` et `13.1`) : **aucun blocage sur du code sain** du corpus. Une règle qui en produit reste informative.

## 6. Récupérer ces ressources

Toute récupération se fait **sur le poste de développement, hors du dépôt MCA** (dans `/tmp`), à partir d'une **version épinglée** (SHA du commit). Rien n'est récupéré par la plateforme : le kit ne contient que les règles de MCA, et l'analyse reste 100 % hors ligne.

```bash
# Récupérer uniquement les dossiers utiles, à une version épinglée
git clone --filter=blob:none --no-checkout https://github.com/github/codeql /tmp/src-codeql
git -C /tmp/src-codeql sparse-checkout set java/ql/lib/ext rust/ql/lib/codeql/rust/frameworks rust/ql/test/query-tests/security
git -C /tmp/src-codeql checkout <sha>

# GitLab : garder seulement les fichiers sous en-tête MIT, jamais rules/lgpl-cc ni rules/gitlab
git clone --depth 1 https://gitlab.com/gitlab-org/security-products/sast-rules /tmp/src-gitlab-sast-rules
grep -rl '^# License: MIT' /tmp/src-gitlab-sast-rules/java /tmp/src-gitlab-sast-rules/python
```

Règles de reprise :
- **En-tête de provenance** sur chaque règle reprise ou adaptée : dépôt, SHA, chemin d'origine, licence d'origine. Exemple : `# Source: gitlab-org/security-products/sast-rules@<sha>:java/inject/rule-CommandInjection.yml — License: MIT (c) GitLab Inc.`
- **Obligations par licence** :

  | Licence | Obligation |
  |---|---|
  | `MIT` et `Apache-2.0` | Conserver la notice de l'auteur |
  | `LGPL` et `AGPL-3.0` | La règle reprise reste sous sa licence ; un fichier YAML étant sa propre source, la redistribution suffit à la respecter |
  | `CC-BY-SA-4.0` (guides Trail of Bits) | Citer la source si un passage est repris dans la documentation ; les règles écrites en suivant ces conseils restent celles de MCA |

- **Une règle transcrite d'un modèle `CodeQL`** est un travail de MCA : la liste de fonctions est une donnée sous `MIT`, et sa source est citée.
- **Mise à jour** : comparer le SHA épinglé au dernier, relire la différence, rejouer `opengrep test` et le corpus. Une règle n'est jamais mise à jour automatiquement.

## 7. Voir, modifier et créer les règles ensuite

- **Où vivent les règles** : chaque règle est un fichier YAML lisible, versionné dans le dépôt, avec son fichier de test à côté (`ruleid:` / `ok:`, annotations prises en charge par `Opengrep`, `src/osemgrep/cli_test/Test_annotation.mli`). L'emplacement exact dans le dépôt reste à décider lors de l'implémentation.
- **En CI** : `opengrep test` vérifie chaque règle, et une règle qui casse un test est refusée comme tout code.
- **Contournements** : `--disable-nosem` empêche de faire taire une alerte par un commentaire dans le code (cohérent avec la décision `1.1`).
- **Lisibilité d'une alerte** : la sortie SARIF et `--dataflow-traces` montrent le chemin de la donnée, de la source au puits, dans le commentaire de PR.
- **Modifier ou créer une règle** passe par une PR, revue, tracée et réversible : le mode GitOps du projet. L'agent IA peut proposer une règle, avec ses tests, dans une PR soumise à la même revue.

## 8. Limites connues

- **Coût réel** : écrire, transcrire et mesurer les règles pour Python, Rust, Java et Kotlin (MCA-160). Seul JS/TS est mesuré.
- **Qualité variable des catalogues** : les règles GitLab sont pour une bonne part des motifs simples hérités d'autres outils, à repasser en mode `taint` avant d'être bloquantes.
- **Suivi entre fichiers récent** dans `Opengrep` (v2.0.0, novembre 2026) : à mesurer langage par langage.
- **Moteur en OCaml** : MCA l'utilise sans le compiler ni le modifier (question 25).
