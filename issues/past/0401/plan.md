# Réaliser la démonstration MCS + interface

Ce plan rattache chaque lot à un résultat que le présentateur peut constater dans le terminal ou le navigateur.

## Référence de réception

La fiche fixe les critères. Le tableau des onglets et les notes orales de `design.md` fixent l’expérience attendue. `technical-design.md` explique les raccords à l’existant. Une idée qui change le parcours, l’application témoin, la politique de la plateforme ou le comportement d’une autre recette revient à l’utilisateur avant de la réaliser. Un ajustement interne qui respecte les critères reste à l’exécuteur. La documentation produit est différée.

## Lots dans l’ordre de réalisation

| Lot | Livrable et fichiers concernés | Preuve qui permet de passer à la suite |
|---|---|---|
| T. Contrat de réception | Le superviseur écrit dans `code/tests/` les tests de comportement du nouveau scénario. Charger le vrai catalogue, le scénario et le déroulé avec les doubles existants de Woodpecker, Forgejo, du navigateur et des processus. Les trois groupes proposés sont Préparation, Comparaison, Production. | Sur le code antérieur, l’absence de l’entrée publique donne un échec explicite. Les tests sont collectés et les doubles fonctionnent. Les groupes suivants seront rendus verts par leurs lots respectifs. |
| 1. Préparer et montrer le correctif | L’exécuteur ajoute le projet `demo-mcs-public` à partir du témoin existant et l’entrée `quick-start-mcs-public` dans `scenario.py` et `console/scenarios/`. Adapter le pré-vol, le kit `bin/acceptance_mca.sh` et le catalogue lu par la console uniquement aux raccords nécessaires. Prévoir le retrait ciblé dès ce lot. Utiliser les textes de chapitre existants dans le terminal. | Depuis Tests, préparation puis connexions 1–3 et attente. Après reprise, dépôt, ticket de faille et proposition de sécurité en 4–6. Une PR de maintenance présente dans le relevé reste hors de ces onglets et du récit. Une préparation en échec ne donne pas le signal de départ. |
| 2. Montrer avant et après l’IA | L’exécuteur raccorde les portes déjà utilisées dans `quick_start_mcs_ui.toml`, le suivi dans `deroule.py`, le navigateur dédié de `navigateurs.py` et le rejeu local à partir de `code/mca/acceptance/`. Les options propres à la présentation sont activées seulement par le nouveau scénario. | 7–8 montrent les deux rouges sur la révision Renovate. Avant le clic du présentateur, la réparation attend. 9–11 montrent les changements de l’IA puis les mêmes contrôles verts sur la révision corrigée. La fusion attend. Une comparaison entre 8 et 11 est possible et les notes du terminal accompagnent les deux passages. |
| 3. Déployer, laisser essayer et quitter | L’exécuteur raccorde les preuves de promotion de `mcs_ui_proof.py`, le lien Argo CD du scénario rapide et le relais local vers la production. Compléter la gestion de session et la sortie ciblée dans le kit et le déroulé. | 12 montre la PR fusionnée, 13 le bon déploiement sain et synchronisé, 14 l’application servie. Une ancienne révision saine ou un relais indisponible ne déclenche pas l’ouverture finale. Après observation, Quitter libère les ressources de cette démo. Une interruption ou un rejeu préserve les autres projets. |
| 4. Réception réelle | Depuis le menu Tests, un passage du nouveau parcours sur le Mac. Le superviseur rapporte les preuves, l’exécuteur corrige les écarts dans son code. | Le premier geste Playwright est visible, l’onglet 8 conserve le doublon, le 11 en montre un seul et le 14 permet d’ajouter une tâche en production. Vérifier le nettoyage ciblé. Contrôle complet automatique à la validation du ticket. |

## Règles de réalisation

Chaque modification doit servir un résultat du tableau. Par exemple, l’onglet 6 peut reprendre le lien `pr_securite` de la recette rapide même si Renovate ouvre d’autres propositions. Le terminal explique ce que le public regarde dans « Ce qui se passe ». Le projet de recette possède son dépôt, ses images et sa production. Les contrôles aux frontières emploient les identifiants réels du projet, de la PR et des versions. La démo et ses assertions distinguent le doublon réellement observé d’une panne du navigateur.

Le nouveau scénario emploie les services de préparation et les commandes de nettoyage dont la portée est compatible avec le projet dédié. Le tempo et certaines retenues touchent des ressources partagées. Respecter le contrôle de recette déjà en cours et restaurer les réglages au départ du présentateur. Le contrôle de compatibilité porte sur les chemins communs effectivement modifiés et sur la préservation des autres projets. Les passages manuels déjà validés et non touchés gardent leur preuve.

La réalisation se fera sur la branche de l’issue après accord. Les tests du superviseur et le code de l’exécuteur y arrivent successivement. Un test rouge attendu du lot T est identifié comme tel dans le fil et dans un commit WIP. La fusion requiert un accord distinct.
