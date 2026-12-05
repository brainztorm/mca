---
paths:
  - "code/**"
  - "config/**"
---
# Règles des tests et contrôles (`mca-check --all`)

Ces règles complètent `AGENTS.md` §3 pour toute modification sous `code/` ou `config/`.

- **🛑 Quand lancer `mca-check --all`**. Une seule fois en fin de ticket qui modifie du code ou de la configuration, avant le push final sur `main` (après rebase). En fin de lot compliqué, utiliser seulement les contrôles touchés avec `--only`.
- **🛑 RÈGLE ABSOLUE**. Tout test automatique, manuel ou essai réel déjà prouvé et non touché se rejoue uniquement pour une raison précise. En fin de ticket, le contrôle automatique complet reste obligatoire pour le code et la configuration. Les essais réels déjà validés et non touchés ne sont pas rejoués.
- **🛑 RÈGLE ABSOLUE — tests sous Linux : Apple `container` seul** (25/11/2026, MCA-389). Tout test, mesure ou essai nécessitant Linux s'exécute uniquement dans Apple `container` (`container`). Docker, Colima, Lima, OrbStack, Podman, QEMU, UTM, Multipass et tout autre moteur de conteneurs ou de VM sont exclus, sauf dérogation explicite de l'utilisateur citée mot pour mot dans le fil de l'issue.
- **Un journal à soi pour chaque contrôle complet** (MCA-326) : rediriger la sortie de `mca-check --all` vers un fichier unique créé par `L=$(mktemp /tmp/mca-check.XXXXXX)`, jamais vers un chemin fixe partagé.
- **Dépendances déclarées et mode hors ligne** (MCA-373) : les dépendances Go sont déclarées dans `code/go.mod` et mises en cache dans `.local/go-cache/` (`GOMODCACHE=$PWD/.local/go-cache GOPROXY=off`). Les outils hôtes sont déclarés dans `config/Brewfile` (incluant `go` et `golangci-lint`).
- **Zéro exclusion de lint** : ne jamais assouplir un test ni ajouter d'exclusion dans `code/.golangci.yml` pour « faire passer ».
- **Garde-fou 100 % Go** : aucun fichier `.py`, `.sh` ou `.rb` suivi dans le dépôt (`mca-tools check-project-rules` le bloque).
- **Tests écrits avant le code** : tout nouveau comportement ou correctif s'accompagne d'un test Go rouge sans le correctif, puis vert avec `go test -race -count=1 ./...`. Les tests n'écrivent que dans `t.TempDir()`, `.local/test-tmp/` ou `/tmp`.
- **Aller vite avec de petits tests** : prouver d'abord par des tests unitaires Go rapides (`go test -race ./internal/<pkg>`) avant tout cycle long (`mca-build -images-only`, `day0`, `test-pr`).

## Pièges connus du code et des tests Go

- **Fichier d'état plateforme** : aucun test ne doit écrire `.local/state/mca-state.json` ; toujours rediriger `MCA_STATE_FILE` vers `t.TempDir()`. À l'inverse, une commande réelle sur une plateforme ne redirige jamais `MCA_STATE_FILE` (MCA-372).
- **Sonar** : `sonar.scanner.metadataFilePath` doit être absolu (MCA-88).
- **Données partagées avec `httptest.NewServer`** : protéger les champs lus/écrits depuis les handlers HTTP de test par un `sync.Mutex`, car `mca-check --all` lance `go test -race -count=1 ./...`.
- **Concurrence `mca-check`**. Les tests ciblés (`go test -race ./internal/<pkg>`) tournent librement en parallèle entre worktrees. Le verrou machine `/tmp/mca-check-all.lock` sérialise automatiquement les exécutions de `mca-check --all`.
- **Options CLI** : toutes les options publiques sont en anglais US standard (`--root`, `--only`, `--all`, `--verify`, `--check`, `--json`, `--yes`).
