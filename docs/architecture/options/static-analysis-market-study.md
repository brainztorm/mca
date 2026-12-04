# Études de marché — Analyse de code et sécurité dans MCA (2026)

> **Point d'entrée des choix retenus pour le projet** : [`../tech-choices/README.md`](../tech-choices/README.md)

Ce document fait office de **sommaire unique** pour les études de marché d'analyse de code et de sécurité réalisées dans le cadre de `MCA-411` (retrait de SonarQube) et de la préparation multi-langages `MCA-160` (**JS/TS, Go, Rust, Java, Kotlin, Python**).

La première version de cette étude (3 décembre 2026) regroupait en un seul document la qualité, le SAST, la couverture et une piste de modules activables via la console. À la suite des essais hors ligne L0, des arbitrages utilisateur (abandon des modules console, exclusion définitive de `Bearer` et d'`Opengrep`/OCaml, refus des faux blocages sur code sain, élargissement aux **6 langages cibles**) et de recherches approfondies sur sources primaires (4 décembre 2026), l'étude a été **scindée en trois études de marché indépendantes** afin de ne pas mélanger les métiers et de faciliter leur revue critique par plusieurs modèles :

| Étude de marché | Périmètre exact (6 langages) | Fiche de choix projet associée |
|---|---|---|
| **[1. Qualité de code, bugs et linters](code-quality-market-study.md)** | Remplacement du cœur « bugs & qualité » de SonarQube, vérificateurs de types modernes (Rust/Go/K2/javac), couverture sans serveur | [`../tech-choices/code-quality.md`](../tech-choices/code-quality.md) |
| **[2. SAST pur (sécurité du code applicatif)](sast-market-study.md)** | Failles écrites dans le code source, fracture du marché 2024–2026, `Biome 2.6` plugins JS (`boa`), nouveaux moteurs Rust/Go/Kotlin (`Sighthound`, `OpenTaint`, `Nyx`, `Globstar`, `gosec` taint, `Pysa/Pyrefly`) et **archives complètes des essais hors ligne L0 / L0 bis** | [`../tech-choices/sast.md`](../tech-choices/sast.md) |
| **[3. SCA (dépendances tierces, SBOM & supply chain)](sca-market-study.md)** | `osv-scanner v2.7`, `Anchore Syft + Grype` Schema v6 vs `Trivy` (retour d'expérience `CVE-2026-33634`), `Dependency-Track v5` + `cdxgen v12`, `govulncheck`, stack Rust (`cargo-deny`/`cargo-audit`/`cargo-vet`/`cargo-auditable`), limites hors ligne Python/JVM | [`../tech-choices/sca.md`](../tech-choices/sca.md) |

---

## Rappel des critères de comparaison communs (MCA)

Toutes les études ci-dessus évaluent les outils selon la même grille factuelle :

1. **Fonctionnement 100 % hors ligne** (`--network none --no-dns`), sur `linux/arm64` et `linux/amd64` (`miniserver`), dans des conteneurs légers (idéalement binaires statiques `musl` ou outils natifs de l'image de build du langage).
2. **Rejouabilité locale dans le worker IA** (`mca-worker-repair` / `mca-worker-ui`, limite `2 Gi` partagée avec OpenHands) avec parité stricte CI / worker.
3. **Précision réelle et anti-bruit** : capacité à ne pas bloquer du code sain ni envoyer l'IA modifier du code légitime.
4. **Licences 100 % libres OSI** (`MIT`, `Apache-2.0`, `BSD`, ou copyleft `LGPL`/`GPL` avec obligations assumées) compatibles avec la livraison d'un kit autonome à un administrateur ; exclusion des licences *source-available* (`ELv2`, `Commons Clause`, `SRL v1.0`) et des outils propriétaires sur dépôts privés (`CodeQL`).
5. **Maintenabilité et dynamique de l'écosystème en 2026** : priorité aux écosystèmes actifs et accessibles (Rust, Go, compilateurs officiels), exclusion d'OCaml (`Opengrep`) et des projets gelés ou archivés.
