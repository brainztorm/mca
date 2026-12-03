## 2026-12-03 12:25 — utilisateur

> ouvre moi un ticket dans présent pour reflechior ensemble a la pertinance de sonar, ou a son remplacement par quelque chose de plus léger

## 2026-12-03 12:25 — Codex

`go -C code run ./cmd/mca-tools check-project-rules` → RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours).

## 2026-12-03 12:29 — utilisateur

> en fait l'objectif va etre plus large : qu'est-ce que l'on peut enlever ou remplacer ou modifier pour que que ce projet soit plus léger , plus rapide, plus facile pour iterer rapidement, faire/repasser des tests et faire evoluer cette platforme MCA

## 2026-12-03 12:29 — Codex

`go -C code run ./cmd/mca-tools check-project-rules` → RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours).

## 2026-12-03 12:52 — Antigravity

Étude complète réalisée sur le banc `MacStudio2` (cluster `mca-cluster`, commit `7f21cdb`, plateforme en `Pause`, 22 pods `Running`) sans aucune modification de code ni du cluster : constats et mesures consignés dans `research.md`, comparatif SonarQube, catalogue des pistes d’allègement et questions d’arbitrage consignés dans `design.md`.

Mesures réelles relevées sur le banc : RAM pods au repos = 3 564 MiB dont SonarQube + PostgreSQL = 2 897 MiB (81,3 %) et démarrage pod SonarQube = 81 s (contre 1 à 15 s pour les autres services) ; cache `.local/offline-images/` = 5,8 Go dont UI/Playwright désactivé par défaut = 2,315 Go (40 %), SonarQube = 1,115 Go (19 %) et Renovate dupliqué = 832 Mo (14 %) ; `.local/test-tmp/` = 3,6 Go (résiduel `mca-256-go-build`) ; 736 références Sonar dans 79 fichiers.

Chronométrages locaux et plateforme mesurés : `mca-check --only` (auto-ciblé, 0 modif) = 0,16 s ; `go test -race ./internal/core` = 1,93 s ; `./internal/controller` = 4,19 s ; `go-vet` = 1,46 s ; `golangci-lint` = 3,01 s ; `check-project-rules` = 1,84 s ; `mca-check --all` = 134,59 à 147,06 s et `go test -race -count=1 ./...` = 144,43 s dont `internal/platform/ops` seul = 142,75 s (118,13 s sans `-race`, 0 `t.Parallel()`, centaines de forks `/bin/sh` séquentiels) ; `offline-images --check` = 2,67 s ; `setup --check` = 2,62 s ; `platform status` = 0,15 s ; `platform diagnose` = 6,10 s ; `day0 --verify` = 70,67 s (dont `verify-isolation` 28,34 s, `verify-registre` 17,90 s, `verify-ia` 9,47 s, alignement images avec export `container image save` 8,66 s).

Étapes 1 à 4 de l’Attendu cochées ; l’étape 5 reste ouverte en attente de discussion et d’arbitrage utilisateur. Aucune implémentation engagée.

`go -C code run ./cmd/mca-tools check-project-rules` → RÈGLES DU PROJET : CONFORMES (0 exception(s) de la reprise en cours).
