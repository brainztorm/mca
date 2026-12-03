## 2026-11-22 11:21 — Antigravity

Accord explicite de l'utilisateur pour créer ce ticket : « "(Souhaitez-vous aussi, après votre reprise, que je note ce bug d’interblocage --finalize / demarrage_inacheve dans un ticket ?)" oui ! ».

Incident observé sur le banc `MacStudio2` (`scutil --get LocalHostName` → `MacStudio2`), cluster `mca-studio2`, dossier `/Users/fire/code/projects/arm/mca-studio2`, aux commits `ea65d0c4` puis `e2078bef` : `.local/secrets/woodpecker-token` absent, `WOODPECKER_TOKEN` vide (longueur 0) dans `deploy/mca-controller`, 2 nœuds `Ready`, 8 applications Argo CD `Synced Healthy`, quatre services HTTP 200 et `.local/state/mca-etat.json` portant `"demarrage_inacheve": true`.

Séquence reproduite : `bin/platform_mca.sh start` échoue en fin de démarrage sur `NO-GO : contrôleur pas en pause` (log contrôleur : `POST /api/admin/platform-pause HTTP/1.1 502 Bad Gateway`) et laisse `demarrage_inacheve: true` ; ensuite `MCA_GUIDE_JETON=1 bin/mca-init-day0-kiac_mca.sh --finalize` appelle `plateforme_assurer_demarree "--finalize"` (`bin/mca-init-day0-kiac_mca.sh`, ligne 521), relance `start`, échoue à nouveau et s'arrête sur `Erreur : démarrage impossible : la commande « --finalize » n'a pas été lancée.` avant toute saisie du jeton Woodpecker.

Contournement temporaire vérifié par lecture de la ligne 491 de `bin/mca-init-day0-kiac_mca.sh` (quand le cluster tourne déjà) : `MCA_DEMARRAGE_EN_COURS=1 MCA_GUIDE_JETON=1 bin/mca-init-day0-kiac_mca.sh --finalize`.
