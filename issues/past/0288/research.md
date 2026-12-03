# Recherche sur la promotion YAML

Cette recherche identifie la lacune d'MCA-288 et les moyens de la tester sans installation sur le Mac.

`code/tests/test_mca_controller.py` remplace le module `yaml` par une doublure dont `safe_load` utilise `json.loads`. Les tests de promotion fournissent des documents JSON. La vraie fonction `promote` lit pourtant le kustomization GitOps avec PyYAML, puis `rollback` relit le document promu. Le fichier livré est `code/gitops/apps-gitops/production/demo-app/kustomization.yaml`.

Le Python courant et celui de la console ne disposent pas de PyYAML. `code/images/Dockerfile.controller` épingle PyYAML 6.0.1, et l'image locale `docker.io/local/mca-controller:v1` existe. Vérification réellement effectuée : `container run --rm --cpus 1 --memory 512M --network none --no-dns --entrypoint python3 docker.io/local/mca-controller:v1 -c 'import yaml; print("PyYAML", yaml.__version__)'` donne `PyYAML 6.0.1`, code 0. Aucun logiciel installé, aucune plateforme ou donnée utilisateur montée dans ce conteneur éphémère.

MCA-253 couvre séparément la décision de disponibilité. MCA-288 doit exercer les vraies fonctions de promotion et retour arrière avec le lecteur YAML réel, sans refondre le module historique ni ses doubles globaux.

## Complément de revue

MCA-354 embarque MCA-310 et ses tags controller `src-<hash>` : le tag historique `v1` ne constitue pas un prérequis durable. Le moteur fournit les noms locaux par `container image list --quiet`, en abrégeant `docker.io/local/mca-controller:*` en `local/mca-controller:*`. La sélection explicite ou locale unique et cette normalisation sont décrites dans `design.md`. La version attendue de PyYAML vient du verrou source `code/images/locks/controller.pip.txt`, commun au build et aux tests.
