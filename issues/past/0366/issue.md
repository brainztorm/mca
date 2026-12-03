---
title: Quitter le test MCA MCS sans redémarrer deux fois de suite le contrôleur
labels: [bug]
---
## Contexte
Contexte historique : issu du chantier 354 (hors périmètre MCA).

Le 06/11/2026 à 07:56, sur MacStudioS, « Quitter le test » a échoué à la fin du Quick Start MCA MCS. Le retrait du projet de recette `demo-break` redémarre le contrôleur deux fois de suite : une première fois dans `contrat_local_appliquer` (`bin/mca-init-day0-kiac_mca.sh:2216`), une seconde juste après (`bin/acceptance_mca.sh:619`). Quand les deux tombent dans la même seconde, `kubectl` refuse la seconde : « if restart has already been triggered within the past second ». La première est tolérée par `|| true`, pas la seconde, et le script s'arrête.

Le message affiché par la console accuse à tort les noms `*.local` (`code/mca/console/deroule.py:317`) : les adresses concordaient. Ce défaut vient d'MCA-310 (commit 44549f4), pas d'MCA-354. Il ne concerne que le retrait d'un projet de recette, donc la fin du Quick Start MCA MCS et la remise à zéro qui suit : la recette MCA GitOps ne crée pas `demo-break`. Relancer la même commande a réussi : `.local/state/mca354-l182-reset-fin.log`, FIN EXIT=0.

## Attendu
- [x] Un test échoue d'abord en reproduisant les deux redémarrages dans la même seconde
- [x] Le retrait d'un projet de recette ne redémarre le contrôleur qu'une fois
- [x] La console ne met plus en cause les noms `*.local` pour cette erreur
- [x] « Quitter le test » réussit du premier coup après un Quick Start MCA MCS réel
