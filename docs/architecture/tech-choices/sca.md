# Choix technologiques — Catégorie 3 : SCA (dépendances tierces et SBOM)

> **Sommaire général** : [`README.md`](README.md) · **Étude de marché détaillée (sources 2026)** : [`../options/sca-market-study.md`](../options/sca-market-study.md) · **Gestion des exceptions** : [`../../manuals/administrator/vulnerability-exceptions.md`](../../manuals/administrator/vulnerability-exceptions.md)

Cette fiche fixe les choix technologiques de MCA pour le **SCA** (*Software Composition Analysis*) : la détection des **vulnérabilités connues (CVE) dans les bibliothèques tierces**, la gestion de l'inventaire **SBOM**, la vérification des **licences/sources** et l'analyse d'**atteignabilité** sur les **6 langages cibles**, en fonctionnement **100 % hors ligne**.

Elle ne couvre **ni** la qualité du code ([`code-quality.md`](code-quality.md)) **ni** les failles SAST écrites dans le code applicatif ([`sast.md`](sast.md)).

---

## 1. Architecture SCA retenue dans MCA

MCA repose sur un modèle **CLI sans serveur permanent, synchronisable hors ligne et rejouable localement par le worker IA** :

1. **Socle transversal unique déjà acquis — `osv-scanner` (`v2.7+`, Go, Apache-2.0)** :
   - Couvre nativement les fichiers de verrouillage (*lockfiles*) des **6 langages cibles** (`package-lock.json`/`pnpm-lock.yaml`/`yarn.lock`, `go.mod`, `Cargo.lock`, `uv.lock`/`poetry.lock`/`requirements.txt`, `pom.xml`, `gradle.lockfile`) via `OSV-SCALIBR`, produit du JSON, du SARIF et du CycloneDX 1.7.
   - Fonctionne hors ligne avec des archives par écosystème (`<Ecosystem>/all.zip`) rafraîchies par le mécanisme de mise à jour OSV existant (`code/internal/osvrefresh/`).
   - **Point de vigilance vérifié (novembre 2026, issue `#3319`)** : en mode `--offline`, l'analyse d'appels Go activée par défaut peut tenter une requête sortante si le cache modules/toolchain est froid. En environnement strictement coupé du réseau, passer explicitement `--no-call-analysis=go` (ou pré-remplir le cache local).
2. **Inventaire SBOM et option d'enrichissement — `Trivy` (en cours dans `MCA-411`) vs `Anchore Syft + Grype`** :
   - Dans `MCA-411`, `Trivy 0.77.0` est qualifié pour `trivy config` (`Dockerfile`/IaC) et la génération de SBOM CycloneDX (sans embarquer `trivy-db`).
   - Pour le futur ticket scan d'images (`MCA-413`) ou si MCA souhaite un enrichissement hors ligne **EPSS + CISA KEV + OpenVEX** sur SBOM, **`Anchore Syft` (`v1.57+`) + `Grype` (`v0.121+`, Schema v6 SQLite ~65 Mo)** constitue la meilleure alternative/complément post-incident `CVE-2026-33634` (compromission supply-chain Trivy de mars 2026).
3. **Compléments spécialisés par écosystème lorsque l'atteignabilité ou la supply-chain l'exige** :
   - **Go** : `govulncheck` avec `vulndb.zip` hors ligne (`-db file://...`) pour l'atteignabilité par graphe d'appels et l'audit de binaires compilés (`-mode=binary`), **en complément** (jamais en remplacement seul) d'`osv-scanner`.
   - **Rust** : `cargo-deny` (`--frozen`, licences/bans/sources/advisories) + `cargo-audit --no-fetch` + `cargo-auditable` (SBOM embarqué dans les binaires compilés) **avant** l'exécution de `cargo build` (`build.rs`).

---

## 2. Choix retenus par langage (6 langages cibles)

| Langage | Scanner SCA principal (hors ligne) | Complément spécialisé recommandé (`MCA-160`) | Fichiers d'entrée obligatoires hors ligne | Limites connues à garder en tête |
|---|---|---|---|---|
| **JS / TS** | **`osv-scanner --offline`** | `Syft` (SBOM) si besoin d'inventaire image | `package-lock.json`, `pnpm-lock.yaml` ou `yarn.lock` | `npm audit` / `pnpm audit` ne fonctionnent **pas** hors ligne → exclus de la porte CI. |
| **Go** | **`osv-scanner --offline`** | **`govulncheck -db file://.../vulndb`** (atteignabilité graphe d'appels + mode binaire) | `go.mod` + `go.sum` (+ `vendor/` ou proxy local pour `govulncheck`) | En 2026, `vuln.go.dev` présente ~10,7 j de délai médian vs GHSA et **84,7 % d'entrées `UNREVIEWED` sans symboles** (repli niveau module) → garder `osv-scanner` en parallèle. |
| **Rust** | **`osv-scanner --offline`** | **`cargo-deny --frozen`** (v0.20+, licences/bans/advisories) + **`cargo-audit --no-fetch`** (v0.22+) + **`cargo-auditable`** | `Cargo.lock` + miroir `RustSec/advisory-db` | Toujours exécuter le SCA **avant** `cargo build` (`build.rs` et proc-macros exécutent du code arbitraire). Ne pas activer `osv-scanner --call-analysis=rust` sur du code non fiable. |
| **Python** | **`osv-scanner --offline`** | `Syft + Grype` si priorisation EPSS/KEV souhaitée | `uv.lock`, `poetry.lock` ou `requirements.txt` épinglé (avec transitives) | **`pip-audit` n'a toujours pas de mode base hors ligne natif** (`pypa/pip-audit#698`) → exclu hors ligne. Un `requirements.txt` sans dépendances transitives épinglées est incomplet hors ligne (pas d'appel `deps.dev`). |
| **Java** | **`osv-scanner --offline`** | **`cdxgen v12`** (`--no-install-deps`, CycloneDX 1.7 + atteignabilité `atom`) + `Grype` / `osv-scanner` sur le SBOM produit | `gradle.lockfile` ou SBOM généré lors du build Maven/Gradle | **Piège classique hors ligne** : lire un simple `pom.xml` sans résolution réseau manque les dépendances transitives → générer un lockfile ou un SBOM au moment du build dans l'image Java. |
| **Kotlin** | **`osv-scanner --offline`** | Identique à Java (`cdxgen v12` + `gradle.lockfile` / SBOM au build) | `gradle.lockfile` ou SBOM de build | Même contrainte que Java sur la résolution des transitives Gradle/Maven hors ligne. |

---

## 3. Ce qui est volontairement écarté en SCA

- **`pip-audit`** (Python) et **`npm audit` / `pnpm audit` / `yarn audit`** (JS/TS) : exigent des appels API réseau en direct, incompatibles avec un environnement hors ligne.
- **`OWASP Dependency-Check`** : hors ligne (sans OSS Index), s'appuie principalement sur un appariement flou par CPE contre le NVD, lent et générateur de nombreux faux positifs face aux scanners PURL/OSV modernes.
- **`OWASP Dependency-Track v5`** : excellente plateforme serveur (PostgreSQL + API + frontend) pour le suivi continu d'un parc d'entreprise, mais trop lourde pour le modèle léger sans serveur permanent de MCA (uniquement envisageable si un administrateur veut agréger des dizaines de produits hors PoC).

---

## 4. Garde-fous d'intégration dans MCA

- **Épinglage strict des scanners** : suite à la compromission supply-chain `CVE-2026-33634` (Trivy mars 2026), aucun scanner SCA n'est jamais installé par tag flottant (`:latest`, `@v0`) ; empreintes SHA-256 et attestations Sigstore vérifiées systématiquement à l'import dans le kit hors ligne.
- **Fraîcheur maîtrisée des bases hors ligne** : tracer la date de rafraîchissement de la base OSV (et `vulndb.zip` / `RustSec/advisory-db` le cas échéant) afin d'alerter l'administrateur si la base devient obsolète.
- **Articulation Renovate + exceptions** : toute CVE bloquante suit la boucle Renovate → réparation IA → escalade ou exception temporaire tracée ([`../../manuals/administrator/vulnerability-exceptions.md`](../../manuals/administrator/vulnerability-exceptions.md)).
