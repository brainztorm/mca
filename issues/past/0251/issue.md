---
title: La vérification de la signature Woodpecker n'est jamais testée
labels: [bug, security, duplicate]
---
## Contexte
Partie de : MCA-241.
Doublon de : MCA-334.

La vérification de la signature Woodpecker, seule authentification de la CI auprès du contrôleur, n'est jamais testée : le test est sauté parce que `cryptography` manque sur le Mac (c'est le `skipped=1`). Ses parties sans cryptographie (`_parse_sig_headers`, `verify_content_digest`) ne sont pas testées non plus

Où (relevé du point d'étape) : `test_mca_core.py:618-623` ; `mca_core.py:450-533`.

Correction proposée par le rapport : Tester les parties sans cryptographie ; jouer le test complet avec un Python qui a `cryptography` (`.venv-console` ou l'image du contrôleur).

## Attendu
- [ ] Corrigé, et le test ajouté échoue avant la correction
- [ ] `bin/check_all.sh` vert
