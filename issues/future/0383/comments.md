## 2026-11-21 15:32 — Codex

Incident observé sur MacStudio2, cluster `mca-cluster`, dépôt au commit `3a315fea`. Reçu `.local/state/platform-installation.json` absent. Le contexte `mca-cluster-context` est présent et la requête de lecture de la ConfigMap `mca-installation` expire. Le moteur Apple container est arrêté et `kiac get clusters` échoue, ce qui laisse l’existence des machines à confirmer. Le contrôle de propriété dans `bin/teardown_mca.sh` a lieu avant la destruction et le nettoyage.

## 2026-11-21 16:20 — Antigravity

Relevé en lecture seule sur MacStudio2 (`scutil --get LocalHostName` → `MacStudio2`), dossier `/Users/fire/code/projects/arm/mca`, cluster `mca-cluster`, constat identique au commit `3a315fea` et à `origin/main` (`f0f9a277`) : `container system status` → code 1 (`apiserver is not running`), `kiac get clusters` → code 1 (`XPC connection error`), `kubectl config get-contexts` montre `mca-cluster-context` (résiduel) et `* mca-studio2-context`, reçu absent dans `mca/` et présent dans `../mca-studio2/`, `/etc/hosts` contient `192.168.64.8` pour les quatre hôtes `.local`.

Décisions de l’utilisateur citées mot pour mot : « 1. 1 / 2. 1 / 3. 1 / enregistre tout ça et pousse ». Options retenues dans `design.md` : 1.1 (mode `destroy` vérifiant l’inventaire après démarrage du moteur `container` si besoin, nettoyage direct d’une cible absente, suppression directe d’un cluster arrêté sur reçu local concordant sans conflit, refus guidé si inventaire indisponible ou cluster présent sans reçu), 2.1 (préservation de `/etc/hosts` partagé, de la clé oMLX hors dossier et des images du moteur lors du nettoyage d’une cible absente en présence d’une autre plateforme MCA sur le Mac) et 3.1 (réalignement de `main` local de `3a315fea` vers `origin/main` `f0f9a277` sans perte, puis rédaction et poussée des spécifications d’MCA-383).

Spécifications générales (`issue.md`, `research.md`, `design.md`) et spécifications d’implémentation (`plan.md`, `supervision.md`) rédigées sur `main` sans aucune modification de code ni passage dans `present/` (en attente de l’accord explicite d’exécution).
