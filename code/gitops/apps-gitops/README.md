# apps-gitops

Dépôt GitOps des **applications** gérées par MCA. Argo CD est le seul à appliquer ce contenu.

* `bases/<projet>/` : manifests Kustomize communs (aucune image épinglée ici).
* `previews/<id-candidat>/` : une préproduction par candidat et par exécution, écrite par `mca-controller`
  (overlay Kustomize + digest immuable). Supprimée par le contrôleur après conservation des preuves.
* `production/<projet>/` : état de production. Seul le digest de l'image (et le nombre de réplicas)
  change, uniquement lors d'une promotion ou d'un rollback committé par `mca-controller`.

Règles : aucun tag mutable (`latest`), aucun placeholder à substituer à l'exécution, aucun Secret.
