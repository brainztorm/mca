## 2026-10-30 14:50 — Claude (Opus 5.5, reprise)
Constat mineur du point d'étape (MCA-241, `report.md` §4), maintenu après contradiction ; non rejoué sur le cluster réel. Le rapport annonce 52 constats mineurs ; 51 s'y distinguent, le détail des verdicts n'étant pas dans le dépôt.

## 2026-11-07 11:28 — utilisateur
Réponse à la question 2 du bilan du projet du 07/11/2026 (fichier local `.local/BILAN.md` : regrouper les tickets qui vont ensemble ; option 2.1, un ticket par chantier, de 104 à 36 tickets), citée mot pour mot : « 2.1 oui ».

## 2026-11-07 11:28 — Claude (Opus 5.5)
Regroupement appliqué à cette issue, sur `main` (règle du 07/11/2026, MCA-341). Elle reprend MCA-227, MCA-280, MCA-281, MCA-294, MCA-295, MCA-296, MCA-297, MCA-299 et MCA-304, fermées comme doublons d'elle par trois commits (fil, déplacement seul, étiquette) ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Titre élargi au chantier : « Documentation : écarts restants entre les documents et le code ». Documentation seule : contrôle des règles, aucun test de code.

## 2026-12-03 08:47 — Codex
Le dossier principal local est `MCA/` depuis le renommage effectué par l’utilisateur. Les règles du dépôt, la procédure de publication et les guides d’installation et de démarrage ont été alignés sur cette casse. `git rev-parse --show-toplevel` confirme le chemin sur MacStudio2. `mca-tools check-project-rules` donne `RÈGLES DU PROJET : CONFORMES` avec 0 exception.

Vérification statique au commit `30bc00d`. `docs/manuals/administrator/verification.md` prescrit encore les options `--governance-check`, `--governance-prove`, `--governance-prove-protection` et `--governance-status`, absentes de la CLI Go de MCA. Aligner ce manuel sur les commandes et contrôles de la plateforme mono-machine reste à traiter dans cette issue.

## 2026-12-03 09:48 — agent d'exécution
Nettoyage documentaire effectué en application des décisions `2.1` et `4.1` arbitrées par l'utilisateur le 2026-12-03 : les 13 fichiers touchés sous `docs/` (dont `docs/architecture/controller.md`, `docs/architecture/options/k3d-vs-kiac-entry-network.drawio` et les manuels administrateur et développeur) ont été purgés de toute mention résiduelle de l'ancien nom du projet, et `docs/manuals/administrator/verification.md` a été aligné sur la CLI Go actuelle de MCA (retrait des options obsolètes `--governance-*`, de la référence à `governance-sync.md` et des anciens noms de modules Python). Contrôlé par `mca-check --all` (`EXIT=0`, `TOUS LES CONTRÔLES SONT VERTS`). L'issue reste dans `future/` tant que ses autres cases ne sont pas traitées.
