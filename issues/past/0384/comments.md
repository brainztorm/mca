## 2026-11-21 16:59 — Codex
Accords de l’utilisateur pour le nettoyage et la correction (« arrêté, vas-y ») et pour le ticket (« Oui, crée le ticket SonarQube »). Sur MacStudio2, le journal SonarQube montre deux requêtes de changement de mot de passe à la même seconde, avec les réponses 204 et 400. Le cluster de cet essai et son contexte ont été supprimés. La réinstallation réelle est réservée à l’utilisateur.

## 2026-11-21 17:02 — Codex
Correction poussée sur mca-384-sonarqube-day0 (b39dd1d7). Le test de disponibilité retardée échoue sur l’ancien code. Avec le correctif, test_day0_generation.sh réussit, y compris la génération unique du jeton et sa réutilisation. ShellCheck et git diff --check réussissent. Kiac confirme l’absence de cluster. Les lignes MCA de /etc/hosts restent à traiter avec le mot de passe du Mac.

## 2026-11-21 17:30 — Codex
Accord « non on met tout dans ce ticket on va pas enfaire 800000 ». La première installation depuis la console au commit b39dd1d7 a validé SonarQube. Les deux autres échecs ont été reproduits sur MacStudio2. Au commit 72c69fb0, les deux images ont été réimportées depuis les archives locales et les manifestes ARM64 vérifiés sur les deux nœuds. MacStudio1 est accessible en SSH mais le dossier configuré est absent et Forgejo ne répond pas. La sonde corrigée rend 3 dans ce cas. test_lan.sh (223 contrôles), test_day0_generation.sh, ShellCheck et git diff --check réussissent. Le cluster a ensuite été supprimé avec kiac et son contexte retiré. Kiac confirme un inventaire vide. « mca-cluster » désigne le cluster, MacStudio2 la machine. Le prochain essai depuis mca/ reprend cette identité dans .local/fast.env. La table LAN partagée reste celle de la branche, où mca-cluster ne figure pas.

## 2026-11-21 17:35 — Codex
Demande de l’utilisateur : « lis le et adapte ce ticket au 381 (table unique une fois le 381 fait) ». Comparaison du plan MCA-381 sur main (e299fcb2) avec les deux commits d’MCA-384 (b39dd1d7 et 72c69fb0). Les journaux de la sonde images et des tests ciblés confirment les preuves précédentes. Le chargeur d’identité appelé par la console et l’installateur donne mca-cluster et mca-cluster-context sur MacStudio2. Dans la branche d’essai, lan_port_args ne publie le port que pour une clé de la table. Le plan MCA-381 conserve cette condition et son exemple ne contient pas mca-cluster. Son futur relevé réseau change aussi le format des résultats et la destination des sondes. Les critères et la procédure d’intégration du plan distinguent donc l’essai local de la future preuve LAN. Aucun essai réel rejoué.

## 2026-11-21 18:05 — Codex
L’essai en console sur 72c69fb0 valide le passage SonarQube et l’alignement des images. Le contrôle final de 17:51 rend un échec sur 25. Le fichier local préparé pour mca-cluster déclarait le nom et le contexte mais omettait les deux chemins privés. Pendant l’installation, le navigateur utilisait les noms du Mac. Sur la demande « regarde et corrige. supprime les cluster kiac et je recommencerais , toujours via la console », la configuration locale a été corrigée avec .local/hosts et le chemin .local/omlx.key. L’installation remplira ce dernier à l’étape oMLX.

Au commit 4287ab29, le contrôle préalable et le contrôle final emploient la même vérification des chemins. Avant correction de l’identité, le contrôle préalable réel signale les deux écarts, auparavant découverts au bout de 14 minutes. Après correction, --platforms-check rend PLATEFORMES : GO sur mca-cluster encore installé. Les cas ciblés de test_setup.sh, test_day0_generation.sh et test_plateforme.sh passent, y compris les trois pages du guide dans le profil et le contexte du clone (navigateur simulé). ShellCheck et git diff --check passent.

Le seul cluster de cet essai, mca-cluster, et ses deux VM ont été supprimés. Kiac rend « No kiac clusters found. ». Le contexte résiduel, le reçu, l’état, les jetons de cet essai et les entrées du fichier d’hôtes privé ont été retirés. Les entrées antérieures de /etc/hosts restent sur le Mac. Après nettoyage, setup_mca.sh --check rend GO et annonce six étapes à faire. La réinstallation complète et la connexion interactive restent à jouer depuis la console.

## 2026-11-21 18:45 — Codex

L’utilisateur signale que la réinstallation s’est bien passée. Sur MacStudio2, le rapport `.local/state/setup-report.txt` du 21 novembre à 18 h 41 donne « VERT : plateforme installée, vérifiée, en Pause » après 33 minutes. Le reçu `.local/state/platform-installation.json` identifie le cluster `mca-cluster`, le contexte `mca-cluster-context` et le commit `4287ab29bd86d250feceb307ee67bac464149413`. L’état enregistré dans `.local/state/mca-etat.json` est `pause`.

Le critère de réinstallation locale est coché sur cette preuve. Le dernier critère porte sur le dossier distant absent et le verdict entre Macs après intégration d’MCA-381.

## 2026-11-21 19:13 — Codex

Après le signalement de l’échec du test d’import, l’utilisateur confirme « je te dis que tout marche bien  et de fusionner ». Les trois commits de la branche `mca-384-sonarqube-day0` ont été intégrés tels quels à `main` et poussés dans le commit de fusion `c5f3c271`.

Sur MacStudio2, le contrôle automatique `bin/check_all.sh` sur l’arbre de fusion signale un échec dans `code/tests/test_governance.sh`, scénario `import`, qui simule une erreur du magasin d’images. La réinstallation réelle de `mca-cluster` conserve le verdict vert consigné à 18 h 45. Le ticket reste ouvert pour la vérification entre Macs après MCA-381.

## 2026-11-21 19:40 — Codex

Demande de l’utilisateur : « ok bah fait un correctif, re-test bien et qd fini je referais un test manuel ». Le commit `4abea3ef` sur `mca-384-sonarqube-day0` transmet le code d’erreur de l’import d’image jusqu’à la commande appelante. Le test du Day-0 simule cet échec sur un cluster neuf et sur un cluster dont le marqueur d’injection correspond déjà au manifeste.

Avant correction sur `4287ab29`, le scénario `import` de gouvernance signale « code 1 != 31 » et le nouveau cas Day-0 échoue aussi avec le code 1. Sur MacStudio2, dans un clone isolé à partir de `039529e7` avec les deux fichiers du correctif, `bin/check_all.sh` valide notamment `test_governance.sh` et `test_day0_generation.sh`. Le seul échec de cette première passe est le test d’interruption de console, dont la durée dépasse 8 secondes. Ce même test, rejoué seul, passe en 0,532 seconde. ShellCheck et `git diff --check` passent.

Seconde passe sur le même code : `MCA_CHECK_PROCESSUS=8 bin/check_all.sh` rend 0 et « TOUS LES CONTRÔLES SONT VERTS ». La suite unitaire compte 1 900 tests, dont 3 sautés, et les 379 tests d’écran passent. Aucun seuil de test n’a été modifié. Le dossier de l’essai manuel est sur `4abea3ef`. L’essai réel reste à l’utilisateur.

## 2026-11-22 08:49 — Antigravity (vérification inter-Mac, validation complète, fusion et clôture)

Après intégration d’MCA-381 sur `main` :
- **Vérification réelle inter-Mac** (MacStudio1, cluster `mca-studio` avec port LAN publié dans `/Users/fire/code/projects/arm/mca-studio`) : `mca-cluster` (`FastBookPro`, via Bonjour) → `JOIGNABLE` ; `mca-studio2` (`MacStudio2`, arrêtée) → `SILENCIEUSE` (`ssh: true`) ; cas dossier distant absent + API silencieuse → `SILENCIEUSE` (« dossier de plateforme absent sur le Mac distant ») ; cas dossier distant absent + HTTP 200 → `ÉCART` (« identité distante incohérente »). Dernier critère d’« Attendu » coché.
- **Validation complète `bin/check_all.sh`** sur l’arbre combinant `mca-387-accelerer-check-all` + `origin/mca-384-sonarqube-day0` (`4abea3ef`) : **288,6 s**, `EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS` (`Ran 1916 tests`, `OK (skipped=2)` ; `Ran 379 tests`, `OK`), y compris `code/tests/test_governance.sh` (`align import`) et `code/tests/test_day0_generation.sh`.
- **Fusion et clôture** : accord explicite de l’utilisateur (« oui »). Branche `origin/mca-384-sonarqube-day0` (`4abea3ef`) fusionnée dans `main` (`3bf4719b`), étiquette `in progress` retirée et fiche prête pour déplacement dans ``past/``.
