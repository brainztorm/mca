---
name: commit-and-push
description: Prépare, contrôle et publie chaque commit MCA sur origin/main, avec isolation par worktree détaché et branche d'exception sur demande explicite.
---
# Commiter et pousser

Cette procédure applique les règles Git d'`AGENTS.md` §1 et de `PROJECT_RULES.md` §4.9.

1. Pour toute modification du dépôt (après accord si implémentation), travailler dans un worktree détaché hors du dépôt. Depuis `MCA/`, exécuter `git fetch origin`, puis `git worktree add --detach /tmp/mca-agent-<id> origin/main`. Chaque agent utilise son propre dossier sous `/tmp` (MCA-324). Le dossier principal reste propre sur `main`.
2. Quand le sujet est prêt, créer un seul commit local `MCA-n : …` de 72 caractères au plus. Pour chaque coauteur, consulter la table de nomenclature de `PROJECT_RULES.md` §4.9, puis renseigner les trailers `Agent` et `Co-Authored-By`. Si un nom ou un identifiant manque dans la table, proposer la ligne à l’utilisateur et attendre son accord. Dans le worktree, synchroniser ensuite avec `git fetch origin && git rebase origin/main` avant le contrôle final.
3. Lancer les contrôles proportionnés après rebase.
   - Pour la documentation ordinaire, les règles et le suivi, exécuter uniquement `mca-tools check-project-rules`.
   - Pour les documents lus par le code, exécuter les contrôles ciblés du document et `check-project-rules` selon `.claude/rules/docs-read-by-code.md`.
   - Pour le code ou la configuration, exécuter `mca-check --all` une seule fois à la fin du ticket avant le push final. Pour les lots intermédiaires, cibler les contrôles touchés.
4. Vérifier le message final avec `git log -1 --format=%B` et comparer les trailers de chaque coauteur à la table. Dès que les contrôles sont verts, pousser le commit avec `git push origin HEAD:main`. GitHub reste à jour à chaque commit publié et `git log origin/main..HEAD` est vide après le push. Si le distant a avancé, synchroniser avant de relancer les contrôles proportionnés et de pousser.
5. Dès que le push est confirmé, exécuter `git worktree remove /tmp/mca-agent-<id>` depuis `MCA/`, puis `git pull --ff-only` si le dossier principal est propre et sur `main`. Indiquer au compte rendu toute synchronisation qui reste à faire et la sortie des contrôles exécutés.

En cas d'arrêt avant validation, conserver le chantier sur disque dans son worktree sous `/tmp` et indiquer son chemin et son état exact au compte rendu. `main` reçoit uniquement les commits vérifiés.

Une branche `mca-<n>-<sujet>` exige une demande explicite de l'utilisateur. Pousser chaque commit sur `origin` immédiatement, signaler tout WIP comme non validé et solliciter un accord explicite avant fusion. En cas de reprise, rechercher une branche distante seulement si cette exception a été demandée.

Respecter les interdits Git d'`AGENTS.md` §1. Retirer les seuls fichiers provisoires créés pour la tâche dès que le travail est publié (MCA-123). Exclure les archives d'images, dumps, clés et jetons du dépôt.

Contrôler la longueur du sujet avant le commit (MCA-313).

```bash
M="MCA-n : <résultat>"
test "$(printf '%s' "$M" | wc -m)" -le 72
```
