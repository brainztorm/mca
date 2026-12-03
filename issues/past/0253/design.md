# Conception des tests de mise en production

Ce document fixe les preuves comportementales ajoutées par MCA-253, à partir des constats de `research.md`.

## Choix retenu

Ajouter une classe `ProductionReadinessTests` à `code/tests/test_mca_controller.py`, près des tests de déploiement. Elle appelle la vraie `wait_production`, capturée à l'import, ainsi que les vraies fonctions `app_synced_at`, `revision_reached` et `readiness_timeout`. Elle utilise une copie du contrat livré avec des valeurs de test explicites pour le délai, le port et le chemin de santé.

Une extraction de la fonction par analyse du texte ne serait pas une preuve de son intégration dans le contrôleur. Un nouveau module et une refonte des doubles globaux augmenteraient les fichiers communs avec les autres tickets. Le module existant permet une livraison locale et déjà incluse dans le contrôle complet.

## Frontières simulées

- Argo CD : lecture et rafraîchissement enregistrés, objets successifs simulant les statuts réels.
- Forgejo : comparaison des révisions contrôlée, aucun accès réseau.
- Pods : double de `deployment_state`, qui enregistre namespace, workload, digest et `rolling` ; ses propres règles sont déjà éprouvées ailleurs.
- HTTP : double local de `requests`, avec une exception dédiée ; une erreur d'assertion ne doit pas être capturée comme une panne réseau.
- Temps : remplacer la référence `C.time` par une horloge locale qui avance seulement lors des attentes ; ne pas modifier le module `time` partagé avec toute la suite. Un plafond d'itérations fait échouer une boucle accidentellement infinie.

Les références modifiées sont restaurées même si le test échoue. Aucun outil de plateforme, vrai serveur, clé ou fichier d'état réel n'est utilisé.

## Cas exigés

| Situation | Verdict et effet observables |
|---|---|
| Argo synchronisé à la révision attendue, sain, pods prêts, HTTP 200 | Succès immédiat ; namespace, workload, digest, `rolling=True`, URL et délai HTTP corrects |
| Application absente, non synchronisée, sur une révision antérieure ou non saine | Échec au délai ; aucun contrôle des pods ni appel HTTP avant que le critère Argo soit satisfait |
| Argo devient prêt après une attente | Poursuite puis succès, sans retour anticipé |
| Pods en attente puis prêts | Attente puis succès ; HTTP seulement lorsque les pods sont prêts |
| Pods en attente jusqu'au délai | Échec avec le dernier diagnostic, aucun appel HTTP |
| Crash ou mauvais digest | Échec immédiat, aucun appel HTTP et aucune attente supplémentaire |
| HTTP non 200 ou exception réseau puis réponse 200 | Nouvelle tentative puis succès |
| HTTP non 200 ou exception persistante | Échec au délai avec la cause HTTP pertinente |
| Échéance atteinte | Pas d'itération supplémentaire au-delà du délai |
| `finish_promotion` avec vraie attente réussie | Tâche et promotion terminées ; aucun appel à `rollback` |
| `finish_promotion` avec vraie attente échouée | Appel unique à `rollback` avec projet, ancien digest et cause du vrai verdict |

Les deux derniers cas utilisent un état de tâche jetable. La fonction `rollback` est doublée à cette frontière : MCA-253 prouve la décision de retour arrière, ses effets GitOps sont couverts par les tests existants et les compléments d'MCA-288.

## Sensibilité aux régressions

Dans un dossier jetable, copier seulement les sources nécessaires et injecter séparément des fautes dans `wait_production` : contourner le contrôle Argo, accepter une réponse HTTP non 200, ou omettre `rolling=True`. Vérifier que les nouveaux tests échouent sur chaque faute avec une assertion pertinente et passent sur le code intact. Rejouer au moins un mutant avec le fichier historique des tests pour démontrer que la lacune initiale laissait passer cette faute. Les mutations ne sont jamais appliquées au dépôt de travail ni publiées.

Le ticket initial demandait un test échouant avant correction. Ici, le défaut est l'absence de test, sans défaut fonctionnel établi : la preuve rouge/verte porte donc sur la détection d'une régression introduite dans une copie. Aucun correctif produit artificiel n'est nécessaire pour satisfaire une formulation de suivi.

## Limites

Ce lot prouve la logique de décision avec les réponses des services maîtrisées. Il ne prouve ni la disponibilité réelle du cluster ni la compatibilité des API déployées. Aucun changement de politique, de configuration, de délai produit ou d'interface n'est prévu. Un défaut indépendant découvert sera signalé au superviseur ; il ne sera pas masqué par un assouplissement du test.
