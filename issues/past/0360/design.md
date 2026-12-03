Ce document consigne l'incertitude de nettoyage sur la branche MCA-325 déjà fusionnée.

## 1. Situation actuelle

mca-325-console-sortie-rapide à c8248bc est un ancêtre de main 71d955e : aucun commit de cette branche ne manque à main. Pourtant MCA-325 reste dans future sur main et MCA-354, avec ses critères ouverts et l'étiquette question. La branche contient la recherche et la revue, pas une correction clôturée. Les autres branches fusionnées examinées sont soit liées à des tickets fermés, soit des références historiques entièrement incluses dans main.

## 2. Question 1 et responsabilité

L'utilisateur a demandé de supprimer les branches inutiles et de lui demander en cas d'incertitude. Faut-il garder le nom mca-325-console-sortie-rapide tant que le suivi du ticket reste ouvert, ou le supprimer puisqu'il ne contient aucun commit propre ? La décision concerne uniquement la conservation d'une branche de travail.

## 3. Options

### 1.1 Conserver, recommandation

La branche reste disponible pour une reprise explicite d'MCA-325. Pour les développeurs, aucun changement ; pour l'administrateur, une référence Git supplémentaire sans service à exploiter ; pour les applications, aucun effet. Coût négligeable, suppression ultérieure possible sans modifier le code.

### 1.2 Supprimer

Le nom de branche disparaît ; le ticket et tous les commits restent dans main. Pour reprendre, le développeur recrée la branche depuis main ou le commit conservé. Pour l'administrateur et les applications, aucun effet d'exploitation ou de déploiement. Coût négligeable, recréation possible à partir de c8248bc.

## 4. Sans réponse

La branche est conservée. Cela ne bloque ni l'intégration des cinq travaux ni les tests.

## 5. Recommandation

Conserver la branche tant que l'utilisateur n'a pas clarifié ce suivi encore ouvert ; aucune suppression supplémentaire n'est déduite du seul état Git.

## 6. Travaux concernés

Seule cette suppression est en attente. La publication des six branches récentes sur Studio 2, les six suppressions non ambiguës et l'intégration des cinq travaux restent autorisées et avancent indépendamment.
