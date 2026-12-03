---
name: commit-and-push
description: Applique la discipline git de MCA : 1 issue = 1 branche, tickets sur main, un sujet = un commit ≤ 72 car., push immédiat, jamais de réécriture ni de fusion sans accord.
---
# Commiter et pousser

Cette procédure résume la discipline git d'`AGENTS.md` §1 et de `PROJECT_RULES.md` §4.9.

- **Un sujet réglé et vérifié = un commit `MCA-n : …` (≤ 72 caractères)**, poussé aussitôt ; le doute sur la justesse = commit « WIP » sur la branche de l'issue, et question à l'utilisateur si une décision manque. Ne supprimer aucun fichier existant sans demande. **Ce que l'agent a créé lui-même et qui ne sert plus, il le retire lui-même** (MCA-123) : clones, fichiers et sauvegardes provisoires de sa tâche, dès que le travail est publié.
- **1 issue = 1 branche (MCA-317, MCA-323)** : l'implémentation d'une issue (code, configuration, manifestes, documents de référence) va sur sa branche `mca-<n>-<sujet>`, poussée aussitôt ; **les tickets et les règles** (`issues/`, `AGENTS.md`, `PROJECT_RULES.md`, `.claude/`) **se commitent sur `main`** (MCA-341), sauf exception décidée par l'utilisateur (ex. chantier local sur branche dédiée).
- **Jamais deux agents dans le même dossier ni sur la même branche (MCA-324)** ; aucun worktree ni autre branche sans accord explicite (règle n° 6).
- **Aucune fusion (`git merge`) sans accord explicite de l'utilisateur**, et jamais `--force`, `reset --hard`, réécriture d'historique, `stash` ni `checkout` destructif sans demande.
- **Avant de reprendre une issue** (MCA-322) : `git fetch --all` puis `git branch -r | grep -E 'mca-<n>(-|$)'` et `git log --oneline main..origin/<branche>`.
- **Rendre la main = tout est commité et poussé** (hors chantier local sans remote) : y compris le non vérifié en `MCA-n : WIP, non validé : …` sur la branche de l'issue (jamais sur `main`), dit explicitement au compte rendu ; `git status --short` et `git log @{u}..` vides.
- **Mettre à jour le dossier principal** : après poussée sur `main`, enchaîner `git pull --ff-only` dans le dossier principal `MCA` s'il est propre et sur `main` (sinon dire pourquoi).
- **Ne jamais commiter** d'archive d'images (`.local/offline-images/`, `*.tar`), de dump, de clé ni de jeton (`.local/` est ignoré).
- **Contrôles** : `mca-check --all` uniquement aux étapes d'`AGENTS.md` §3 (validation avant fusion ; fin de lot compliqué). Pour documentation et suivi seuls : `mca-tools check-project-rules` (`grep -q CONFORMES`). Citer la dernière ligne dans le compte rendu si lancé, sinon écrire « tests non lancés ».

Garde-fou des 72 caractères (un sujet trop long déjà poussé ne se réécrit jamais, MCA-313) :
```bash
M="MCA-n : <résultat>"; n=$(printf '%s' "$M" | wc -m); [ "$n" -le 72 ] && git commit -m "$M" || echo "MESSAGE TROP LONG ($n)"
```
