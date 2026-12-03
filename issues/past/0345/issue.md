---
title: L'essai à blanc de l'installation ne vérifie ni la mémoire ni les cœurs du Mac
labels: [enhancement, wontfix]
---
## Contexte
Constaté le 01/11/2026 en dressant, pour l'utilisateur, les prérequis d'une installation sur un autre Mac (MCA-313) : aucun contrôle ni aucun document ne dit de quelle mémoire et de combien de cœurs la plateforme a besoin.

Ce que la plateforme réserve : le Day-0 crée le cluster avec `kiac create cluster … --workers 1 --memory 16G --cp-memory 4G --cpus 8` (`bin/mca-init-day0-kiac_mca.sh:655`), soit deux machines virtuelles de 16 Go et 4 Go, 8 cœurs chacune (`container ls` le 01/11/2026 : 16384 Mo et 4096 Mo) ; oMLX charge en plus le modèle d'IA de la plateforme (Qwen3.5-9B en 4 bits, ≈ 5,7 Go sur disque) dans la mémoire du Mac.

Ce que l'installation vérifie : `bin/setup_mca.sh --check` (`mac_bloquants`) contrôle la puce, la place libre (100 Go), les droits d'administrateur, l'accès à Internet et les outils d'Apple, rien sur la mémoire ni sur les cœurs ; `docs/manuals/administrator/installation.md` n'en parle pas.

Les preuves réelles ont été faites sur un Mac Studio de 512 Go de mémoire (`sysctl hw.memsize`) et sur le MacBook Pro de référence (mémoire non relevée ici). Sur un Mac de 16 ou 24 Go, on ne sait pas ce qui se passe (refus de `kiac` ou de `container`, échec tardif au Day-0, lenteur extrême de l'IA) : à mesurer avant de fixer un minimum.

## Attendu
- [ ] La mémoire et le nombre de cœurs minimaux de la plateforme et de son modèle d'IA sont établis, avec leur source ou leur mesure (comment mesurer, sur quel Mac)
- [ ] `bin/setup_mca.sh --check` affiche la mémoire et les cœurs du Mac et réagit sous le minimum, avant tout téléchargement (bloquant ou simple avertissement : à faire trancher par l'utilisateur)
- [ ] `docs/manuals/administrator/installation.md` donne ce minimum
- [ ] Test vu échouer avant le correctif, puis vert
- [ ] `bin/check_all.sh` vert
