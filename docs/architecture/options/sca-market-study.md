# Étude de marché (2026) — Catégorie 3 : SCA, dépendances tierces et SBOM (6 langages)

> **Vue fonctionnelle** : [`../tech-choices/functional-overview.md`](../tech-choices/functional-overview.md) · **Index des études** : [`static-analysis-market-study.md`](static-analysis-market-study.md) · **Choix retenus pour MCA** : [`../tech-choices/sca.md`](../tech-choices/sca.md) · **Vocabulaire** : [`../tech-choices/README.md#3-vocabulaire-commun`](../tech-choices/README.md#3-vocabulaire-commun) · **Glossaire MCA** : [`../../manuals/glossary.md`](../../manuals/glossary.md)

Cette étude analyse les **meilleurs outils open source (OSI) de SCA** (*Software Composition Analysis* : détection des vulnérabilités publiques **CVE** dans les bibliothèques tierces, génération de l'inventaire logiciel **SBOM**, priorisation des risques **EPSS/KEV/VEX**, contrôle de chaîne d'approvisionnement et atteignabilité) en décembre 2026, sous la contrainte centrale de MCA : **fonctionnement 100 % hors ligne (isolé du réseau), multi-architecture (`arm64` + `amd64`), léger et rejouable localement par un worker IA**, sur les **six langages cibles (JS/TS, Go, Rust, Python, Java, Kotlin)**.

### Où se situe cette étude dans la chaîne MCA ?

```mermaid
flowchart LR
    PR["Pull Request<br/>Renovate · Dev · IA"] --> SCA["▶ 3. SCA & SBOM ◀<br/>(cette étude — avant build)"]
    SCA --> QUAL["1. Qualité & bugs"]
    QUAL --> SAST["2. SAST applicatif"]
    SAST --> BUILD["Tests & Image"]
    BUILD --> PROD["Préprod → Prod"]
    style SCA fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — À quoi sert cette étude pour MCA ?**
> Avant d'installer ou d'exécuter du code candidat, MCA inspecte les **fichiers de verrouillage** (*lockfiles*) pour détecter les bibliothèques tierces vulnérables, et prépare l'archivage d'un **SBOM** (*Software Bill of Materials*, inventaire normalisé CycloneDX/SPDX) pour réanalyser plus tard ce qui tourne en production sans tout reconstruire. Cette étude compare les scanners utilisables **sans accès Internet** (les définitions de tous les sigles `PURL`, `CPE`, `NVD`, `EPSS`, `CISA KEV`, `OpenVEX`, `SLSA` figurent dans [`../tech-choices/README.md#3-vocabulaire-commun`](../tech-choices/README.md#3-vocabulaire-commun)).

> **Périmètre strict** : uniquement les dépendances tierces, SBOM et supply chain. Pour la qualité/bugs du code, voir [`code-quality-market-study.md`](code-quality-market-study.md) ; pour le SAST du code applicatif, voir [`sast-market-study.md`](sast-market-study.md).

---

## 1. Scanners SCA polyglottes hors ligne (les 4 grandes familles 2026)

### 1.1 Comparatif consolidé (vérifié en décembre 2026)

| Outil | Langage / Licence | Version (fin 2026) | Mode hors ligne / transport de la base | Forces clés 2026 | Limites & incidents à connaître |
|---|---|---|---|---|---|
| **[`google/osv-scanner`](https://github.com/google/osv-scanner)** | **Go** · **Apache-2.0** | **`v2.7.1`** (nov. 2026, `OSV-SCALIBR`) | **Oui** : `--offline` + `--download-offline-databases` (archives `<Ecosystem>/all.zip` par écosystème) | **Déjà en production dans MCA**, binaire Go léger, SLSA Level 3, couvre les 6 langages (lockfiles + images), sortie **JSON / SARIF / CycloneDX 1.7**, *call-analysis* Go par défaut (Rust opt-in) | **Piège vérifié (issue `#3319`, nov. 2026)** : même avec `--offline`, le *call-analysis* Go par défaut peut tenter d'appeler `GOPROXY` si le cache est froid → passer `--no-call-analysis=go` en zéro-réseau strict. Pas d'EPSS/KEV embarqué ; en mode `--offline`, pas de résolution transitive `deps.dev` sur `pom.xml`/`requirements.txt` nus. |
| **[`anchore/syft`](https://github.com/anchore/syft) + [`anchore/grype`](https://github.com/anchore/grype)** | **Go** · **Apache-2.0** | **`Syft v1.57.2`** + **`Grype v0.121–0.122`** | **Oui** : `Syft` 100 % hors ligne sans base ; `Grype` **Schema v6 SQLite ~65 Mo** (`grype db import` avec SHA-256) | **Architecture découplée SBOM-first** : `Syft` génère le SBOM une fois, `Grype` le re-scanne hors ligne. **Score de risque composite natif hors ligne (CVSS + EPSS + CISA KEV + OpenVEX)**, attestations Sigstore, faible taux de faux positifs sur backports OS | Ne fait **pas** de scan IaC (`Dockerfile`/K8s) ni de secrets (uniquement SBOM + vulnérabilités) ; 2 binaires au lieu d'un (mais légers et spécialisés). Schema v5 EOL depuis le 6 mars 2026 (`Grype ≥ v0.88` requis). |
| **[`aquasecurity/trivy`](https://github.com/aquasecurity/trivy)** | **Go** · **Apache-2.0** | `v0.77.x` | **Oui** : artefacts OCI (`trivy-db:2`, `trivy-java-db`, checks bundle) miroités via `oras cp` | **Tout-en-un** : SCA + SBOM + IaC (`Dockerfile`/K8s) + secrets + licences dans un seul binaire Go ; très pratique si un registre OCI interne existe déjà | **Incident supply chain majeur (`CVE-2026-33634`, mars 2026, CISA KEV)** : compromission **TeamPCP** ayant publié des versions malveillantes `v0.69.4`–`v0.69.6` et détourné 76 tags de `trivy-action` et 7 tags de `setup-trivy` (vol de secrets CI). Versions saines rétablies (`v0.69.2`/`0.69.3` et suivantes, dont `0.77.0` qualifié en L0), mais impose un épinglage strict par SHA-256 et a poussé de nombreuses équipes vers `Syft + Grype`. |
| **[`OWASP Dependency-Track v5`](https://dependencytrack.org/) + [`cdxgen v12`](https://github.com/CycloneDX/cdxgen)** | Java + PostgreSQL (**Apache-2.0**) + Node/CLI (**Apache-2.0**) | **DT `v5.2` (« Hyades »)** (GA juin 2026) + **`cdxgen v12.x`** | **Oui** : `cdxgen --no-install-deps` + miroir HTTP interne des flux NVD et OSV (`Maven`, `PyPI`) | **Référence entreprise pour le suivi continu de portefeuille** : re-évalue en continu les SBOM stockés dès qu'une nouvelle CVE sort ; moteur de règles CEL, EPSS, KEV, VEX ; **`cdxgen v12` ajoute l'atteignabilité statique `atom` (`evidence.callstack`)** pour Java/Kotlin/Python/JS | **Serveur lourd** (PostgreSQL obligatoire en v5 + API + frontend) : contraire à la sobriété sans serveur permanent visée par MCA en PoC. (`cdxgen` CLI seul reste en revanche exploitable dans les images de build JVM.) |
| **[`OWASP Dependency-Check`](https://owasp.org/www-project-dependency-check/)** | Java · Apache-2.0 | Mature / Legacy | Partiel (NVD + KEV miroités ; **OSS Index impossible à miroiter**) | Plugins Maven/Gradle historiques bien connus | Sans OSS Index hors ligne, repose sur un **appariement flou CPE contre NVD** → lent et notoirement bruyant face aux scanners PURL/OSV modernes. |

### 1.2 Retour d'expérience clé 2026 : la leçon de `CVE-2026-33634`

La compromission de la chaîne de publication de Trivy en mars 2026 (qui a rebondi vers d'autres outils comme Checkmarx KICS et LiteLLM) a établi un standard non négociable en DevSecOps 2026, quel que soit le scanner retenu :
- **Jamais de tag flottant** (`:latest`, `@v0`) ;
- **Épinglage systématique par digest `@sha256:`** et **vérification des empreintes `checksums.txt` / bundles Sigstore** avant import dans un kit hors ligne ;
- **Avantage naturel du modèle MCA** : exécuter les scanners dans des conteneurs `--network none --no-dns` coupe mécaniquement toute exfiltration réseau en cas de binaire compromis.

---

## 2. Analyse SCA détaillée par langage (6 langages cibles)

### 2.1 JavaScript / TypeScript
- **Meilleur choix hors ligne** : **`osv-scanner --offline`** (ou **`Syft + Grype`**) sur les lockfiles complets (`package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`).
- **Pourquoi `npm audit` / `pnpm audit` / `yarn audit` sont exclus** : ils interrogent l'API du registre npm en direct et échouent sans accès Internet.
- **Point d'attention** : `osv-scanner v2.6+` associe désormais des PURL `pkg:git` aux dépendances épinglées sur Git dans les lockfiles JS, réduisant les faux positifs.

### 2.2 Go : `osv-scanner` + `govulncheck` hors ligne
- **`govulncheck`** (officiel Go, BSD-3-Clause) construit le **graphe d'appels** de l'application pour déterminer si les fonctions vulnérables sont réellement appelées, et propose aussi un mode binaire (`govulncheck -mode=binary`).
- **Mode hors ligne officiel (2026)** : télécharger `https://vuln.go.dev/vulndb.zip`, l'extraire, et exécuter `govulncheck -db file:///chemin/vulndb ./...` (en évitant de dépendre du format interne YAML de `x/vulndb`, déconseillé par l'équipe Go). En mode source hors ligne, les dépendances doivent être présentes (`go mod vendor` ou proxy local).
- **Limites mesurées en 2026 (étude oct. 2026 sur 1 982 avis GHSA)** :
  - Bonne couverture finale (**99,1 %**), mais **délai médian de 10,7 jours** entre la publication d'un avis GitHub et son entrée dans `vuln.go.dev` (33,2 % prennent > 30 jours) ;
  - Sur 2 127 entrées publiées en 2026, **84,7 % étaient `UNREVIEWED` sans métadonnées de symboles** : `govulncheck` retombe alors au niveau module (perdant son filtrage d'atteignabilité sur ces fiches) ;
  - Pas d'EPSS ni de CISA KEV natif.
- **Conclusion Go** : utiliser **`govulncheck` en complément** d'`osv-scanner` (ou `Grype`), jamais comme unique scanner.

### 2.3 Rust : la chaîne complète `cargo-deny` + `cargo-audit` + `cargo-vet` + `cargo-auditable`
L'écosystème Rust possède en 2026 la chaîne SCA hors ligne la plus complète contre les attaques supply chain — à condition de respecter **l'ordre d'exécution avant `cargo build`** (car `build.rs` et les *proc-macros* exécutent du code arbitraire à la compilation) :

| Outil Rust (MIT / Apache-2.0) | Rôle exact | Commande hors ligne (2026) | Points de vigilance 2026 |
|---|---|---|---|
| **`cargo-audit`** (`≥ 0.22`) | CVE, crates non maintenues / *unsound* sur `Cargo.lock` ou binaire compilé | `cargo audit --no-fetch --db /opt/rustsec/advisory-db -f Cargo.lock` | Version `≥ 0.22` requise pour CVSS 4.0 ; toujours passer `-f` sur dépôts non fiables ; erreur par défaut si base > 90 jours. |
| **`cargo-deny`** (`≥ 0.20`) | Politique complète : **licences SPDX**, crates bannies, doublons, registres autorisés **et** avis RustSec | `cargo deny --frozen check` | **Correctif important 2026 (v0.20, PR `#841`)** : `--frozen` coupe désormais vraiment le réseau sur la base d'avis (en `0.18–0.19`, il fallait `--disable-fetch`). Compilable en mode `--features standalone` (sans `cargo` dans le conteneur !). |
| **`cargo-auditable`** | Embarque le SBOM compressé directement dans une section du binaire compilé | `cargo auditable build --release --frozen` | Permet de re-scanner des binaires déjà déployés hors ligne (`cargo audit bin --no-fetch`, `syft`, `trivy`) sans accès au dépôt source. |
| **`cargo-vet`** | Exige un **audit humain** (`safe-to-run`/`safe-to-deploy`) contre les crates malveillantes *zero-day* (ex. incident `arrayref` 2026) | `cargo vet --locked --frozen` | L'exécution CI est 100 % hors ligne, mais l'import des audits amont (Mozilla, Google) et la certification se font côté zone connectée avant transfert. |

- **Piège `osv-scanner --call-analysis=rust`** : il lance `cargo build` (donc `build.rs`) → **ne jamais l'activer sur un dépôt non fiable** (issue `#2753`).

### 2.4 Python
- **Meilleur choix hors ligne** : **`osv-scanner --offline`** ou **`Syft + Grype`** sur `uv.lock`, `poetry.lock` ou un `requirements.txt` **contenant toutes les dépendances transitives épinglées**.
- **Pourquoi `pip-audit` est exclu hors ligne** : vérifié en décembre 2026, `pip-audit` interroge en direct l'API PyPI ou `api.osv.dev` et **n'a toujours pas de mode base locale hors ligne natif** (`pypa/pip-audit#698` toujours ouvert). Il omet en outre les scores de sévérité, EPSS, KEV et les bibliothèques natives C/C++ embarquées dans les *wheels*.
- **Attention aux `requirements.txt` incomplets** : `osv-scanner v2.3.5+` résout les transitives de `requirements.txt` via `deps.dev` en ligne, mais en mode `--offline` cette résolution est désactivée → exiger un lockfile complet (`uv.lock` / `poetry.lock` / `pip-compile`).

### 2.5 Java et Kotlin
- **Meilleur choix hors ligne** : **`osv-scanner --offline`** ou **`Syft + Grype`** alimenté par un **lockfile résolu (`gradle.lockfile`)** ou un **SBOM CycloneDX généré au moment du build** (plugin Maven/Gradle CycloneDX ou **`cdxgen v12 --no-install-deps`**).
- **Piège majeur hors ligne sur Maven (`pom.xml`)** : scanner un `pom.xml` brut sans accès réseau ne permet pas de résoudre l'arbre des dépendances transitives (`deps.dev` indisponible en `--offline`) → **toujours scanner le graphe résolu** (lockfile ou SBOM produit par le build).
- **Atteignabilité Java/Kotlin** : `osv-scanner --call-analysis=jar` reste limité (`#1886`, désactivé par défaut). En 2026, la meilleure piste open source hors ligne pour réduire le bruit SCA sur les gros projets Java/Kotlin est **`cdxgen v12` avec le moteur `atom`** (`evidence.callstack` dans le SBOM CycloneDX 1.7).

---

## 3. Synthèse décisionnelle SCA pour MCA

1. **Conserver `osv-scanner v2.7+` comme socle SCA transversal hors ligne** : déjà intégré à MCA (`osvrefresh`), 100 % Go, Apache-2.0, couvre les 6 langages sur lockfiles, zéro serveur (en ajoutant `--no-call-analysis=go` pour garantir zéro trafic sortant).
2. **Pour le scan d'images (`MCA-413`) et la priorisation hors ligne (EPSS / CISA KEV / OpenVEX)** : comparer sérieusement **`Anchore Syft + Grype` (Schema v6 ~65 Mo)** face à `Trivy` + `trivy-db`, en appliquant dans tous les cas un épinglage strict SHA-256 + vérification Sigstore.
3. **Compléments ciblés lors de `MCA-160`** :
   - **Go** : ajouter `govulncheck` (`vulndb.zip` hors ligne) en complément d'`osv-scanner` ;
   - **Rust** : ajouter `cargo-deny --frozen` + `cargo-audit --no-fetch` avant compilation (+ `cargo-auditable` au build) ;
   - **Java / Kotlin** : imposer un lockfile Gradle ou un SBOM généré au build (`cdxgen --no-install-deps` / plugin CycloneDX) avant le scan SCA.

---

## 4. Sources vérifiées (décembre 2026)

- **OSV-Scanner** : [`google/osv-scanner`](https://github.com/google/osv-scanner) (`v2.7.1`, nov. 2026), [Documentation officielle](https://google.github.io/osv-scanner/), issues `#1886`, `#2753`, `#3319`
- **Syft, Grype et Trivy** : [`anchore/syft`](https://github.com/anchore/syft) (`v1.57.2`), [`anchore/grype`](https://github.com/anchore/grype) (`v0.121–0.122`, Schema v6), [Documentation Trivy hors ligne](https://trivy.dev/), [CISA KEV / `CVE-2026-33634`](https://www.cisa.gov/known-exploited-vulnerabilities-catalog)
- **OWASP** : [OWASP Dependency-Track v5 « Hyades »](https://dependencytrack.org/), [`CycloneDX/cdxgen` v12](https://github.com/CycloneDX/cdxgen), [OWASP Dependency-Check](https://owasp.org/www-project-dependency-check/)
- **Go** : [Go Vulnerability Database (`vulndb.zip`)](https://go.dev/security/vuln/database), [`govulncheck`](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)
- **Rust** : [`rustsec/rustsec` (`cargo-audit`)](https://github.com/rustsec/rustsec), [`EmbarkStudios/cargo-deny`](https://github.com/EmbarkStudios/cargo-deny), [`mozilla/cargo-vet`](https://github.com/mozilla/cargo-vet), [`rust-secure-code/cargo-auditable`](https://github.com/rust-secure-code/cargo-auditable)
- **Python** : [`pypa/pip-audit` (issue `#698`)](https://github.com/pypa/pip-audit/issues/698)
