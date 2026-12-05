# Stratégie de tests et garde-fous qualité

> **Navigation** : [Architecture](../architecture/overview.md) · [Principes d'exploitation](../manuals/administrator/operating-principles.md) · [Vérification cluster](../manuals/administrator/verification.md) · [Glossaire](../manuals/glossary.md)

Ce document décrit les niveaux de tests automatiques de MCA, le fonctionnement de `mca-check --all` et les règles d'exécution hors ligne et sur cluster.

### Les trois niveaux de validation de MCA

```mermaid
flowchart LR
    N1["▶ 1. Dépôt hors ligne ◀<br/>mca-check --all<br/>(sans cluster)"] --> N2["▶ 2. Fabrication hors ligne ◀<br/>mca-build<br/>(binaires + images OCI)"]
    N2 --> N3["▶ 3. Banc réel mca-cluster ◀<br/>--verify + test-pr<br/>(preuve bout en bout)"]
    style N1 fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style N2 fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style N3 fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — Pourquoi ces trois niveaux ?**
> Parce que `mca-controller` fusionne du code et déploie en production sans intervention humaine, une régression dans la plateforme elle-même aurait un impact direct. Les contrôles sont donc étagés du plus rapide au plus complet :
> 1. **Contrôles de dépôt (`mca-check --all`)** : vérifient le code Go, la documentation liée au code et les règles du dépôt en quelques minutes, **sans démarrer de cluster ni accéder à Internet**.
> 2. **Fabrication (`mca-build`)** : prouve que les 15 binaires et les 7 images conteneurs se compilent hors ligne et correspondent à leurs empreintes SHA-256.
> 3. **Banc réel (`mca-cluster`)** : vérifie l'isolation réseau, la conformité des services et déroule une vraie PR de régression réparée par l'IA puis promue en production.

---

## 1. Les 5 contrôles automatiques (`mca-check --all`)

Le point d'entrée unique des contrôles du dépôt est `mca-check --all` (ou `go -C code run ./cmd/mca-check --all --root "$PWD"`), exécutable entièrement **hors ligne** (`GOMODCACHE="$PWD/.local/go-cache" GOPROXY=off`) et **sans accès au cluster**.

```bash
L=$(mktemp /tmp/mca-check.XXXXXX)
GOMODCACHE="$PWD/.local/go-cache" GOPROXY=off go -C code run ./cmd/mca-check --all --root "$PWD" > "$L" 2>&1
echo "EXIT=$?"
grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC" "$L"
```

| Contrôle (`--only`) | Ce qu'il vérifie |
|---|---|
| `go-vet` | Analyse statique Go (`go vet ./...`) sur tout `code/`. |
| `go-test` | Suite complète `go test -race -count=1 ./...` avec détecteur d'accès concurrents non protégés (*data races*) et sans cache de résultats sur tous les paquets Go (`core`, `controller`, `cistep`, `worker`, `platform/*`, `console`, `check`, `tools/*`, etc.). |
| `golangci-lint` | Linter Go (`golangci-lint run ./...`) avec `code/.golangci.yml` **sans aucune exclusion de chemin** (0 avertissement toléré). |
| `check-project-rules` | Conformité du dépôt à `PROJECT_RULES.md` : racine fermée, **garde-fou 100 % Go** (zéro `.py`/`.sh`/`.rb` suivi), nommage, `issues/` (`MCA-n`, §4.6, relations, étiquettes), absence de secrets et limites d'`AGENTS.md` (< 200 lignes et < 15 000 octets). |
| `controller-doc` | Alignement exact entre `code/internal/controller/` et `docs/architecture/controller.md` (22 routes HTTP au §2.4, 16 états au §2.6). |

Options utiles : `--only <nom...>` (contrôle ciblé pendant le développement), `--sequential`, `--list`, `--root DIR`.

---

## 2. Contrôles de cohérence documentaire inclus dans `go test`

En plus de `controller-doc`, deux tests unitaires Go vérifient l'alignement 1:1 de la documentation vivante :

- **Console (`internal/console`)** : `VerifierCatalogue` confronte 1:1 les 44 commandes de `code/internal/console/commands.toml` aux 43 entrées d'index et ancres de `docs/manuals/commands/all-commands.md`, et `mca-console --verify` contrôle l'environnement de la console.
- **Diagnostic (`internal/tools/diagnostichelper`)** : `TestCatalogueMatchesDocumentationAndRenderTail` vérifie la correspondance exacte entre la table de `docs/manuals/administrator/diagnostics.md` et le catalogue `diagnostichelper.IDs`.

---

## 3. Fabrication hors ligne et vérification d'intégrité (`mca-build`)

- `go -C code run ./cmd/mca-build` : compilation croisée hors ligne (`GOPROXY=off`) des 15 binaires Go pour 3 cibles (`darwin-arm64`, `linux-arm64`, `linux-amd64`) avec génération de `.local/bin/mca/MANIFEST.sha256`. Les compilations tournent en parallèle dans un dossier de préparation ; les binaires et le manifeste trié ne sont publiés que si toutes les cibles demandées réussissent, sinon le kit antérieur reste intact. `GOMODCACHE` et `GOPATH` déjà posés dans l'environnement sont respectés (repli `.local/go-cache` et `.local/go-path`). *(La cible `linux-amd64` vérifie la compilation croisée, pas le démarrage d'une plateforme Linux AMD64.)*
- `go -C code run ./cmd/mca-build -images-only` : construction des 7 images Go `linux/arm64` (`local/mca-*`) via Apple `container`.
- `go -C code run ./cmd/mca-build -verify` : contrôle des empreintes SHA-256 et de la présence des images locales.

---

## 4. Validation sur cluster réel (`mca-cluster`)

Après les contrôles automatiques verts, la qualification sur banc réel se déroule en trois étapes distinctes :

1. **Préflight hôte et cache** : `mca-platform setup --check` (GO) et `mca-platform offline-images --check`.
2. **Conformité plateforme** : `mca-platform day0 --verify` (`EXIT=0`, incluant la sonde d'isolation réseau Go `mca-ci-step netpol-probe`, qui vérifie qu'un pod isolé ne peut joindre ni l'API Kubernetes ni les services internes) et `mca-console --verify` (`EXIT=0`).
3. **Preuve MCO/MCS de bout en bout** : `mca-platform projects test-pr demo-app --yes --json` ouvre une PR de régression contrôlée, déclenche le pipeline central `mca-ci-step`, le worker isolé `mca-worker-repair`, la reconduite complète verte, la fusion fast-forward et la promotion de la même image identifiée par son empreinte cryptographique (`digest sha256:`) en production (`demo-app-prod`). La preuve réelle des contrôles d'interface navigateur (`fixed` + `ai`) fait l'objet de `MCA-410`.

---

## 5. Règles d'exécution

- **Journal dédié** : chaque contrôle complet écrit dans son propre fichier `mktemp /tmp/mca-check.XXXXXX` (jamais un nom partagé).
- **Aucun test ne modifie l'état réel** : tous les tests Go isolent leurs fichiers dans des répertoires temporaires jetables (`t.TempDir()`) et redirigent `MCA_STATE_FILE`.
- **Tests sous Linux** : exclusivement dans Apple `container`, jamais Docker/Colima/Podman/QEMU (`AGENTS.md` §3, `MCA-389`).
- **Discipline de déclenchement** : `mca-check --all` est lancé à la validation d'un ticket avant fusion et en fin de lot compliqué ; pour une modification purement documentaire, suivre `.claude/rules/docs-read-by-code.md`.
