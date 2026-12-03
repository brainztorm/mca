---
title: Scanner les CVE système des images conteneurs produites par la CI (Trivy image)
labels: [enhancement, security]
---
## Contexte

Suite aux arbitrages de MCA-411 (décision 12.1), la chaîne CI intègre Trivy en mode statique sur les recettes de conteneur et manifestes (`trivy config`), la génération d'un SBOM CycloneDX informatif et la validation de schémas Kubernetes (`Kubeconform`), sans embarquer la base de vulnérabilités `trivy-db`.

Ce choix laisse volontairement hors périmètre de MCA-411 l'analyse des paquets OS et des runtimes embarqués dans l'image finale construite par Kaniko (par exemple `Debian`, `Alpine`, `openssl`, `glibc`, le binaire `node` ou les paquets système ajoutés par un développeur dans son `Dockerfile`). Ce ticket couvre l'ajout ultérieur de `trivy image` (option 12.2 de MCA-411), en commençant par un mode informatif non bloquant afin de ne pas gêner les itérations.

Contraintes connues à prendre en compte lors de la conception : la base `trivy-db:2` pèse environ 140 Mo compressés et 1,6 Go décompressés (BoltDB), ce qui impose un PVC de cache partagé dédié dans `mca-ci` (2 à 3 Go, rafraîchi au plus une fois par jour) pour éviter de réécrire 1,6 Go par PR dans les disques virtuels Apple `container` ; utiliser `--scanners vuln --cache-backend memory` (sans scan de secrets ni verrou `fanal.db`), épingler le binaire/l'image par digest `sha256:`, et garantir la compatibilité `linux/arm64` et `linux/amd64` (`miniserver`).

## Attendu

- [ ] Concevoir et faire arbitrer l'architecture de stockage et de rafraîchissement de `trivy-db` (PVC partagé dans `mca-ci` connecté, mode hors ligne/miroir éventuel, âge maximal et comportement en cas d'indisponibilité réseau).
- [ ] Exécuter `trivy image` (mode informatif non bloquant par défaut, `--scanners vuln --cache-backend memory`) après la construction d'image Kaniko sur `linux/arm64` et `linux/amd64`, sans impacter la RAM ni le CPU au repos.
- [ ] Restituer le résumé des CVE OS/runtime dans le commentaire de PR Forgejo et archiver le rapport complet dans les preuves de la release, sans jamais bloquer une PR si le rafraîchissement de la base échoue.
- [ ] Mesurer l'impact réel sur la durée d'une PR, le pic mémoire, la taille du PVC et l'espace disque Apple `container`, et ajouter les contrôles associés dans `day0 --verify` et `platform diagnose`.
- [ ] Mettre à jour `docs/architecture/security.md` et les manuels d'exploitation pour refléter la couverture effective de la couche OS/runtime des images construites.
