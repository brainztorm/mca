---
paths:
  - "docs/manuals/commands/all-commands.md"
  - "docs/architecture/controller.md"
---
# Documents lus par le code

Deux fichiers `.md` fournissent des données vérifiées par le code ou les tests. Lorsqu'un ticket ne modifie que de la documentation et touche l'un de ces fichiers, exécuter uniquement les contrôles ciblés correspondants et `mca-tools check-project-rules` (MCA-407). Le contrôle complet `mca-check --all` reste requis aux étapes d'`AGENTS.md` §3 uniquement si le ticket modifie aussi du code.

- **`docs/manuals/commands/all-commands.md`** (manuel lu par `mca-console` et confronté 1:1 à `code/internal/console/commands.toml`) :
  - `go -C code run ./cmd/mca-console --verify --root "$PWD"`
  - `go -C code test -race -count=1 ./internal/console`
- **`docs/architecture/controller.md`** (routes HTTP §2.4 et diagramme d'états §2.6 confrontés à `code/internal/controller`) :
  - `go -C code run ./cmd/mca-check --only controller-doc --root "$PWD"`
- **Règles du projet** (obligatoire pour les deux) :
  - `go -C code run ./cmd/mca-tools check-project-rules --root "$PWD"`

Note : `docs/manuals/administrator/diagnostics.md` est également confronté au catalogue `IDs` de `code/internal/tools/diagnostichelper` par `go -C code test -race -count=1 ./internal/tools/diagnostichelper`.
