---
title: "Installation : Mac neuf de A à Z, jeton Woodpecker sans navigateur, clé de l'IA et finitions"
labels: [enhancement]
---
## Contexte
Décision de l'utilisateur du 01/11/2026, dans le fil de MCA-313 : l'installation de MCA se fait aujourd'hui sur un Mac conforme à des prérequis (manuel administrateur, `docs/manuals/administrator/installation.md`, « Prérequis du Mac » : notamment oMLX installé et en marche, avec une clé) ; installer MCA sur un Mac neuf en installant tout de A à Z est un sujet pour plus tard, hors de MCA-313.

Ce qui existe déjà en Go (`mca-platform setup`, issu de MCA-313) : `mca-platform setup` sait installer Homebrew et les outils de `config/Brewfile`, le moteur `container` et son noyau, Rosetta 2, `mca-console`, oMLX depuis son `.dmg` (avec ses réglages, sa clé et son modèle). Ces chemins sont couverts par les tests Go de `code/internal/platform/ops/` avec des outils simulés ; en réel, l'installation n'a été menée que sur un Mac Studio où Homebrew, les outils, `container` et oMLX étaient déjà présents.

Ce qui n'a jamais été fait en réel : l'installation de Homebrew, de `brew bundle`, de `container`, de Rosetta 2 et d'oMLX par la commande ; la fenêtre d'oMLX « Enable `omlx` in Terminal? » de son premier lancement, qui bloque l'ouverture de son serveur tant qu'on n'y répond pas (`omlx-cli start` échoue après 60 s ; MCA-313, `design.md` §15, question 4 : option 4.b, traiter la fenêtre puis prouver, non retenue pour l'instant) ; la fenêtre d'installation des outils de développement d'Apple. Un compte macOS neuf sur un Mac déjà équipé ne suffit pas : Homebrew (`/opt/homebrew`) et `/Applications/oMLX.app` sont communs à tous les comptes ; il faut un Mac, ou une machine virtuelle macOS, vierge.

Regroupement du 07/11/2026, décidé par l'utilisateur (« 2.1 oui », question 2 du bilan du projet) : cette issue reprend MCA-316, MCA-320 et MCA-343, fermées comme doublons d'elle ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Les cases qui précèdent sont celles de cette issue.

## Attendu
- [ ] Une commande en anglais (`mca-platform setup`) mène un Mac neuf, juste après `git clone`, jusqu'à une plateforme MCA installée, vérifiée (`mca-platform day0 --verify`) et en Pause, y compris `container`, l'application oMLX et son modèle (oMLX écoutant seulement sur le Mac et le réseau des machines virtuelles), et le jeton Woodpecker par un geste guidé raccourci (la commande ouvre elle-même les pages du navigateur, puis lit le jeton dans le presse-papier ; l'automatisme sans navigateur est MCA-316), en s'arrêtant seulement pour ce que macOS impose (mot de passe du Mac, fenêtre d'installation des outils d'Apple) et pour ce qui ne peut pas s'automatiser, avec l'URL, l'identifiant et la commande exacte à chaque arrêt
- [ ] Prouvé en réel sur un Mac (ou une machine virtuelle macOS) sans Homebrew, outils, `container` ni oMLX, jusqu'au verdict final vert, gestes de l'utilisateur relevés
- [ ] La fenêtre « Enable `omlx` in Terminal? » du premier lancement d'oMLX est traitée ou annoncée avec sa réponse, selon la décision de l'utilisateur
- [ ] Prérequis du manuel administrateur et règles de gestion mis à jour selon ce qui est prouvé
- [ ] `mca-check --all` vert
- [ ] MCA-316 : obtenir le jeton Woodpecker sans navigateur pendant l'installation
- [ ] MCA-320 : sept finitions de l'installation et de la désinstallation
- [ ] MCA-343 : clé d'oMLX sans contournement, et plus de clé principale chez les workers
