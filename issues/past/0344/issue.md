---
title: Le Quick Start proposé en fin d'installation s'arrête à la remise à zéro sur une plateforme neuve
labels: [bug, wontfix]
---
## Contexte
Constaté le 01/11/2026 pendant la preuve d'MCA-313 : à la fin de `bin/setup_mca.sh`, sur une plateforme tout juste installée (verdict VERT, `--verify` EXIT=0), la réponse `o` à « Lancer le Quick Start de recette ? [o/N] » fait échouer le test à sa première étape, la remise à zéro préalable, après 8 s : « Erreur : recette interrompue (code 1, ligne 357) ». L'installation, elle, est faite et reste verte ; le Quick Start s'est terminé en échec et la plateforme est restée en Pause.

Cause relevée en lecture seule : la ligne 357 de `bin/acceptance_mca.sh` est `V="$(panne_saved "$N")"` dans `panne_etat`. `panne_saved` lit la ConfigMap `mca-recette-pannes` de `mca-system`, qui n'existe que si une panne simulée a déjà été posée. Sur une plateforme neuve elle est absente (`kubectl get configmap mca-recette-pannes` → NotFound, vérifié), la commande rend un code non nul, et le piège ERR du script transforme ce « aucune panne mémorisée » normal en interruption. Le code n'a pas changé depuis MCA-308 : le défaut ne se voit que si le Quick Start est joué avant tout scénario de panne, donc juste après une installation neuve.

Le texte de `panne_saved` dit pourtant « vide = inactive » : l'intention est qu'une ConfigMap absente veuille dire « aucune panne ».

Découvert pendant MCA-313 (installation en une commande) ; non corrigé là, hors périmètre.

## Attendu
- [ ] Un test sans cluster, vu échouer avant le correctif, joue `panne_etat` avec une ConfigMap absente et attend « aucune panne simulée en cours : tous les composants fonctionnent normalement »
- [ ] Les autres lectures de `mca-recette-pannes` de `bin/acceptance_mca.sh` tolèrent aussi son absence (inventaire dans le fil)
- [ ] Preuve en réel sur une plateforme neuve : le Quick Start proposé par `bin/setup_mca.sh` passe sa remise à zéro et va au bout de son premier chapitre
- [ ] Documentation à jour si un comportement visible change
- [ ] `bin/check_all.sh` vert
