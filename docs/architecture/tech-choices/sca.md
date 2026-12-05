# Choix technologiques — Catégorie 3 : SCA (dépendances tierces et SBOM)

> **Vue fonctionnelle** : [`functional-overview.md`](functional-overview.md) · **Sommaire des choix** : [`README.md`](README.md) · **Vocabulaire** : [`README.md#3-vocabulaire-commun`](README.md#3-vocabulaire-commun) · **Glossaire MCA** : [`../../manuals/glossary.md`](../../manuals/glossary.md) · **Étude de marché détaillée** : [`../options/sca-market-study.md`](../options/sca-market-study.md) · **Gestion des exceptions** : [`../../manuals/administrator/vulnerability-exceptions.md`](../../manuals/administrator/vulnerability-exceptions.md)

Cette fiche fixe les choix technologiques de MCA pour le **SCA** (*Software Composition Analysis*) : l'analyse des **bibliothèques tierces** utilisées par une application afin de détecter les vulnérabilités publiques connues (**CVE**), produire l'inventaire logiciel (**SBOM**), vérifier les licences et évaluer l'**atteignabilité** sur les **6 langages cibles**, en fonctionnement **100 % hors ligne**.

Elle ne couvre **ni** la qualité du code ([`code-quality.md`](code-quality.md)) **ni** les failles SAST écrites dans le code applicatif ([`sast.md`](sast.md)).

### Où se situe ce contrôle dans la chaîne MCA ?

```mermaid
flowchart LR
    PR["Pull Request<br/>Renovate · Dev · IA"] --> SCA["▶ 3. SCA & SBOM ◀<br/>(cette fiche — avant build)"]
    SCA --> QUAL["1. Qualité & bugs"]
    QUAL --> SAST["2. SAST applicatif"]
    SAST --> BUILD["Tests & Image"]
    BUILD --> PROD["Préprod → Prod"]
    style SCA fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — De quoi parle-t-on et à quoi ça sert dans MCA ?**
> - **SCA (*Software Composition Analysis*)** : contrôle automatisé des bibliothèques externes embarquées par un projet, à partir de ses **fichiers de verrouillage (*lockfiles*)** qui listent toutes les versions exactes (dépendances directes et dépendances indirectes/transitives). Dans MCA, ce contrôle passe **avant** l'installation et les tests pour arrêter une dépendance vulnérable au plus tôt.
> - **CVE / GHSA** : identifiants normalisés de vulnérabilités publiées dans les bases publiques (CVE : registre universel ; GHSA : avis de sécurité GitHub).
> - **SBOM (*Software Bill of Materials*)** : « liste des ingrédients » normalisée (formats **CycloneDX** ou **SPDX**) de tous les composants contenus dans une application ou une image conteneur. **À quoi ça sert dans MCA** : archiver le SBOM d'une version déployée permet de la réanalyser plus tard face à une nouvelle faille publiée, sans avoir à tout reconstruire.
> - **Atteignabilité (*reachability*)** : vérification qu'une fonction vulnérable d'une bibliothèque tierce est réellement appelée par le code de l'application (évite les fausses alertes).
> - **Priorisation (`EPSS`, `CISA KEV`, `OpenVEX`)** : indicateurs permettant de distinguer une faille théorique d'une faille activement exploitée (`EPSS` : probabilité d'exploitation ; `CISA KEV` : catalogue de failles exploitées en conditions réelles ; `OpenVEX` : attestation de non-exploitabilité).

---

## 1. Architecture SCA retenue dans MCA

MCA repose sur un modèle **en ligne de commande (CLI) sans serveur permanent, synchronisable hors ligne et rejouable localement par le worker IA** :

1. **Socle transversal unique déjà acquis — `osv-scanner` (`v2.7+`, Go, Apache-2.0)** :
   - Couvre nativement les fichiers de verrouillage (*lockfiles*) des **6 langages cibles** (`package-lock.json`/`pnpm-lock.yaml`/`yarn.lock`, `go.mod`, `Cargo.lock`, `uv.lock`/`poetry.lock`/`requirements.txt`, `pom.xml`, `gradle.lockfile`) via `OSV-SCALIBR`, et produit des rapports JSON, **SARIF** (format standard des constats d'analyse) et **CycloneDX 1.7** (format SBOM).
   - Fonctionne hors ligne avec des archives par écosystème (`<Ecosystem>/all.zip`) rafraîchies par le mécanisme de mise à jour OSV existant (`code/internal/osvrefresh/`).
   - **Point de vigilance vérifié (issue `#3319`)** : en mode `--offline`, l'analyse d'appels Go activée par défaut peut tenter une requête sortante si le cache modules/toolchain est froid. En environnement strictement coupé du réseau, passer explicitement `--no-call-analysis=go` (ou pré-remplir le cache local).
2. **Inventaire SBOM et option d'enrichissement — `Trivy` (en cours dans `MCA-411`) vs `Anchore Syft + Grype`** :
   - Dans `MCA-411`, `Trivy 0.77.0` est retenu pour `trivy config` (analyse statique des fichiers d'infrastructure **IaC** : `Dockerfile`, manifestes Kubernetes rendus par `Helm` et `kustomize`, avec courte liste critique bloquante `14.1` vérifiée sur les vrais rendus MCA lors de l'intégration, `34.4`) et la génération de SBOM CycloneDX du dépôt (sans embarquer `trivy-db`).
   - Pour le futur scan d'images (`MCA-413`) ou pour bénéficier hors ligne d'un score enrichi **EPSS + CISA KEV + OpenVEX** sur SBOM, **`Anchore Syft` (`v1.57+`) + `Grype` (`v0.121+`, base SQLite Schema v6 ~65 Mo)** constitue la meilleure alternative ou complément, notamment depuis l'incident de chaîne d'approvisionnement `CVE-2026-33634` ayant touché Trivy.
3. **Compléments spécialisés par écosystème lorsque l'atteignabilité ou la chaîne d'approvisionnement l'exige** :
   - **Go** : `govulncheck` avec `vulndb.zip` hors ligne (`-db file://...`) pour l'atteignabilité par graphe d'appels et l'audit de binaires compilés (`-mode=binary`), **en complément** (jamais en remplacement seul) d'`osv-scanner`.
   - **Rust** : `cargo-deny --frozen` (contrôle des licences, paquets bannis, sources et avis — `cargo-audit` est retiré car redondant avec les avis de `cargo-deny`, et `cargo-auditable` est renvoyé à `MCA-413` pour l'analyse d'images) **avant** l'exécution de `cargo build` (car les scripts `build.rs` exécutent déjà du code tiers).

---

## 2. Choix retenus par langage (6 langages cibles)

| Langage | Scanner SCA principal (hors ligne) | Complément spécialisé recommandé (`MCA-160`) | Fichiers d'entrée obligatoires hors ligne | Limites connues à garder en tête |
|---|---|---|---|---|
| **JS / TS** | **`osv-scanner --offline`** | `Syft` (SBOM) si besoin d'inventaire image | `package-lock.json`, `pnpm-lock.yaml` ou `yarn.lock` | `npm audit` / `pnpm audit` exigent le réseau → exclus de la porte CI. |
| **Go** | **`osv-scanner --offline`** | **`govulncheck -db file://.../vulndb`** (atteignabilité par graphe d'appels + mode binaire) | `go.mod` + `go.sum` (+ `vendor/` ou proxy local pour `govulncheck`) | `vuln.go.dev` présente un délai médian d'environ 10,7 jours face à la base GHSA et **~85 % d'entrées `UNREVIEWED`** (sans détail des fonctions vulnérables, ce qui ramène l'analyse au niveau module) → garder `osv-scanner` en parallèle. |
| **Rust** | **`osv-scanner --offline`** | **`cargo-deny --frozen`** (≥ 0.19.1, licences/bans/avis ; `cargo-audit` retiré en doublon, `cargo-auditable` renvoyé à `MCA-413`) | `Cargo.lock` + miroir `RustSec/advisory-db` | Toujours exécuter le SCA **avant** `cargo build` (`build.rs` et les *proc-macros* exécutent du code arbitraire). Ne pas activer `osv-scanner --call-analysis=rust` sur du code non fiable. |
| **Python** | **`osv-scanner --offline`** | `Syft + Grype` si priorisation EPSS/KEV souhaitée | `uv.lock`, `poetry.lock` ou `requirements.txt` épinglé (avec transitives) | **`pip-audit` n'a pas de mode base hors ligne natif** (`pypa/pip-audit#698`) → exclu hors ligne. Un `requirements.txt` sans dépendances transitives épinglées est incomplet hors ligne (pas d'appel réseau `deps.dev`). |
| **Java** | **`osv-scanner --offline`** (résolution depuis miroir Maven local avant build) | Plugin **CycloneDX Maven** informatif après build (et `Grype` en option) | `pom.xml` + miroir Maven local (à concevoir en `MCA-160`) | **Piège classique hors ligne** : lire un simple `pom.xml` sans résolution locale manque les dépendances transitives → résoudre avant build sur un miroir Maven local et compléter par le SBOM CycloneDX Maven après build. |
| **Kotlin** | **`osv-scanner --offline`** avant build | Plugin **CycloneDX Gradle** informatif après build | Verrous Gradle exigés à l'inscription (`gradle.lockfile`, `buildscript-gradle.lockfile`) | Exiger le verrouillage Gradle complet à l'inscription garantit une résolution déterministe hors ligne avant toute exécution de build. |

---

## 3. Ce qui est volontairement écarté en SCA

- **`pip-audit`** (Python) et **`npm audit` / `pnpm audit` / `yarn audit`** (JS/TS) : exigent des appels API réseau en direct, incompatibles avec un environnement hors ligne.
- **`OWASP Dependency-Check`** : hors ligne (sans le service en ligne `OSS Index`), s'appuie principalement sur un appariement de noms souvent flou (**CPE** contre la base **NVD**), lent et générateur de nombreux faux positifs face aux scanners modernes basés sur les identifiants exacts de paquets (**PURL** / **OSV**).
- **`OWASP Dependency-Track v5`** : excellente plateforme serveur (PostgreSQL + API + interface web) pour le suivi continu d'un parc d'entreprise, mais trop lourde pour le modèle léger sans serveur permanent de MCA (uniquement envisageable si un administrateur veut agréger des dizaines de produits hors preuve de concept).

---

## 4. Garde-fous d'intégration dans MCA

- **Épinglage strict des scanners** : en tirant la leçon de la compromission de chaîne d'approvisionnement `CVE-2026-33634`, aucun scanner SCA n'est jamais installé par étiquette flottante (`:latest`, `@v0`) ; empreintes cryptographiques `SHA-256` et attestations de provenance (`Sigstore`) vérifiées systématiquement à l'import dans le kit hors ligne.
- **Fraîcheur maîtrisée des bases hors ligne** : tracer la date de rafraîchissement de la base OSV (et `vulndb.zip` / `RustSec/advisory-db` le cas échéant) afin d'alerter l'administrateur si la base devient obsolète.
- **Articulation Renovate + exceptions** : Renovate propose la montée vers une version saine (l'agent IA ne modifie jamais les dépendances ; il n'intervient que si la montée de version casse les tests applicatifs). Si aucun correctif n'existe ou si un risque doit être accepté temporairement, la PR est escaladée à l'administrateur, qui peut déclarer une exception tracée ([`../../manuals/administrator/vulnerability-exceptions.md`](../../manuals/administrator/vulnerability-exceptions.md)).
