# Vérification de la reprise

Ce document répartit les lots de plan.md et précise leurs preuves de fin.

## Organisation

L'agent principal exécute les modifications dans ce dépôt et les scénarios sur le cluster. Les agents annexes sont autorisés pour les analyses et revues indépendantes en lecture seule ; ils ne changent ni branche, ni fichiers, ni plateforme, et ne demandent aucun geste utilisateur. Cette organisation évite les écritures concurrentes et applique l'accord courant de l'utilisateur.

| Lot | Exécution | Vérification |
|---|---|---|
| 1, plan.md | Agent principal, branche mca-10-recette-corrections | Diff limité au banc ; assertions inchangées ; module de confirmations et contre-preuves réussis ; revue indépendante |
| 2, plan.md | Agent principal, un scénario à la fois | Conditions du plan conservées ou adaptation explicitée ; PR, pipelines, commits, digests, durées et nettoyage enregistrés |
| Bilan | Agent principal sur main | Quatre documents cohérents, règles conformes, espaces conformes, push et absence de commits en attente |

## Consignes d'exécution

```text
Reprendre MCA-10 dans /Users/fire/code/projects/arm/mca. Lire AGENTS.md,
PROJECT_RULES.md, plan.md, resume.md et les dernières entrées du fil.
Accord courant : « Corrige directement », confirmé pour le travail,
les corrections, les adaptations et les tâches annexes en parallèle.
Ne pas recréer les clusters, lire les secrets, créer d'issue ni fusionner
le dépôt source. Ne pas rejouer les acquis sans besoin nouveau.
Lot 1 : isoler ifconfig dans le bac de confirmations sans élargir les
lectures admises ; tester le module et ses contre-preuves. Un commit
MCA-10 de moins de 73 caractères, poussé sur la branche dédiée.
Lot 2 : suivre le plan utilisateur et consigner toute adaptation ; une
panne à la fois, preuves durables, retour à l'état trouvé.
Toute question ou geste utilisateur reste sur l'agent principal.
```

## Contrôles

Pour le lot 1 : `PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=code/tests python3 -m unittest -v test_console_confirmations`, avec `MCA_ETAT_FICHIER` dans un dossier jetable. Attendu : toutes les méthodes et contre-preuves réussies. La revue vérifie aussi qu'un appel réseau avec arguments reste visible et refusé. Le contrôle complet reste requis à la validation avant fusion, pas à chaque commit.

Pour le bilan : `git diff --check` puis `python3 code/mca/tools/check_project_rules.py` avec verdict CONFORMES ; commit/push du suivi sur main. Pas de tests de code pour les seules écritures documentaires. MCA-10 reste ouvert tant que ses conditions et les passages utilisateur ne sont pas prouvés. Aucune fusion proposée ni exécutée dans cette reprise.

## Lot 3 — Contrôle du calcul d’âge OSV

Agent principal sur mca-10-recette-corrections : tests avant correction sur format quatorze chiffres et métadonnées historiques nulles, patch du parseur et du réemploi du cache, tests ciblés puis revue indépendante. Aucun agent annexe ne modifie les fichiers ou la plateforme. Les dates et le contenu de la base réelle restent inchangés ; aucune alerte réelle de douze heures ne se déduit de ces tests.

Complément de seuil : l’agent principal reproduit la troncature erronée avec horloge de test figée (aucun changement d’horloge réelle), puis compare les secondes en conservant le contrat d’affichage. Un agent annexe relit les frontières et la Pause sans exécuter ni modifier. Le rapport de rafraîchissement reste fonctionnellement inchangé. Aucun cycle court touchant le peer ni déploiement de ce complément.
