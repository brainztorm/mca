# Corpus de qualification MCA-411

Analyser les fixtures statiquement. Les fichiers SAST servent de témoins isolés et n'ont aucun point d'entrée de déploiement.

- `demo-app/` reprend les sources JavaScript et les données de test du témoin sain. Pour l'inventaire SBOM, utiliser séparément le dépôt `code/demo-app/` avec son fichier de verrouillage.
- `ci5-nan-bug.js` et `legacy-out-of-scope.js` doivent déclencher la règle de comparaison à NaN. `ci5-nan-fixed.js` doit accepter le titre littéral `'NaN'`.
- `sast/positive/` et `sast/fixed/` associent cinq familles à leurs corrections. `sast/innocent/` contient des données ordinaires. `sast/interfile/` mesure le suivi de flux entre fichiers à titre exploratoire.
- `docker/` contient les recettes à analyser. La variante fautive déclare `USER root`.
- `k8s/` contient des objets au format YAML rendu. `invalid.yaml` ajoute un champ inconnu au témoin valide. Les objets Argo CD et Gateway API exercent les schémas locaux de leurs types personnalisés.
