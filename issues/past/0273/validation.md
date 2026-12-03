# MCA-273 — Validation réelle sur le banc original

## Accord et cible

Le 03/11/2026, après la revue de L02 et l'annonce de la preuve réelle manquante,
l'utilisateur demande : « OK orchestre si nécessaire de manière judicieuse et adaptée
d'autres agents pour terminer ce ticket ». Cet accord couvre la préparation et l'exécution
des lots restants sur le banc de test de ce dossier. Il ne vaut pas accord de fusion.
Un agent audite les commandes dans son clone temporaire ; seul le superviseur intervient
sur le cluster et le magasin d'images, en séquence.

| Élément | Valeur vérifiée le 03/11 à 23 h 36–42 |
|---|---|
| Dossier autorisé | `/Users/fire/code/projects/arm/mca` |
| Branche et source | `mca-273-reference-correctif`, `ea87813` ; code inchangé depuis `4f87d7b` |
| Cluster / contexte | `mca-cluster` / `mca-cluster-context` |
| Nœuds | `kiac-mca-cluster-control-plane`, `kiac-mca-cluster-worker-1`, Ready |
| État à rétablir | Pause, délais normaux, Renovate suspendu, planning `*/15 * * * *` |
| Projets existants à préserver | `demo-app`, `demo-break` ; aucune réparation ni préproduction active |
| Projet temporaire | `mca273-proof` ; dépôt `ci-admin/mca273-proof` absent (HTTP 404) |
| Images | Magasin Apple `container` du Mac ; builder arrêté avant intervention |
| Place | 205 Gi libres, supérieure au seuil de 100 Go |

Le contrôleur actif a exactement les empreintes de la branche :
`mca_controller.py` = `6301e218afe7ae373501610a2c5c4e7290537625cc30099316935346806be96b`,
`mca_core.py` = `0a20a2ee7cccb825afc7a3d10a43fe48f7e352c5513b1c670aef6b08b3e2f024`.
Les applications Argo CD sont toutes Synced/Healthy, sans la gouvernance ajoutée par MCA-354.
Seuls les deux conteneurs du cluster original sont actifs ; aucun build concurrent n'est
observé. Aucun dossier d'MCA-354 n'est ouvert ni modifié. Le Day-0 de cette branche est
compatible avec ce banc original ; il ne sert pas à rétrograder un banc MCA-354.

La modification préexistante de `config/projects.yaml` est conservée. Son SHA-256 initial
est `92011f36f7604bcf1a82c8e1bc80541e6223fd7f49200b64187fbe0f2609e49d`.
La recette travaille sur une copie temporaire par l'option existante `PROJECTS_CONFIG_FILE`.
Le cache `.local/offline-images/` de cette installation sera reconstruit pour rendre le
correctif effectif ; aucune suppression du cache, recréation de cluster ou installation d'outil.

## Prérequis déjà prouvés

Les 69 tests ciblés passent sans saut. Le contrôle complet indépendant du même code donne
EXIT=0, 1 217 tests, un saut pour cryptography absent du Python local, et la dernière ligne
« TOUS LES CONTRÔLES SONT VERTS (tests d'écran SAUTÉS : bin/console_mca.sh --installer) ».
Les limites d'environnement sont consignées dans `comments.md` ; aucune réussite non exécutée
n'est revendiquée. Aucun nouveau code permanent n'est prévu pour L03/L04.

Le contrôle initial `bin/mca-init-day0-kiac_mca.sh --verify` donne EXIT=0, journal
`/tmp/mca273-verify-before.J485Gn` : registre sur les deux nœuds, isolation du worker,
oMLX, npm, productions et protections valides. La Pause et l'absence de passage récent
de Renovate sont signalées comme attentes, pas comme échecs.

## Commandes de mise en service

Depuis le dossier autorisé, les journaux sont uniques et restent dans `/tmp`. Toute
commande en échec arrête la séquence ; aucun `--finalize`, contournement de contrôle ou
changement de code improvisé. Les outils existants utilisent leurs identifiants sans
qu'ils soient lus, copiés ou affichés par l'agent.

```bash
bin/offline_images_download_script_kiac_mca.sh
RECREATE_CLUSTER=0 bin/mca-init-day0-kiac_mca.sh
bin/mca-init-day0-kiac_mca.sh --verify
```

Le build est incrémental, sans `--only controller` ni option inexistante pour le worker.
Avant lancement : reconfirmer builder inactif, absence de construction concurrente,
état Git inchangé pour le code et empreinte de `config/projects.yaml`. Le Day-0 conserve
l'état Pause et les projets présents. Relever les images reconstruites, leurs digests et
leurs étiquettes de source ; un tag `v1` seul n'est pas une preuve.

## Recette isolée

Créer un dossier unique par `mktemp -d /tmp/mca273-live.XXXXXX`, désigné ci-dessous par
`MCA273_RUN`. Conserver son chemin dans le fil. Copier `config/projects.yaml` vers
`$MCA273_RUN/projects.before.yaml` et `projects.yaml`. Copier la fixture
`code/mca/acceptance/demo-break` vers `$MCA273_RUN/fixtures/mca273-proof` ; changer
seulement `demo-break` en `mca273-proof` dans `contract.yaml`, `package.json` et
`package-lock.json`, et `auto_merge: true` en `auto_merge: false` dans le contrat.
Le code applicatif, ses tests et le prompt de réparation restent ceux de la fixture.

```bash
export RECETTE_DIR="$MCA273_RUN/fixtures"
export PROJECTS_CONFIG_FILE="$MCA273_RUN/projects.yaml"
export MCA_ETAT_FICHIER="$MCA273_RUN/platform-state.json"
k() { kubectl --context mca-cluster-context --cache-dir /tmp/mca-kubecache "$@"; }
bin/pace_mca.sh on
bin/acceptance_mca.sh hold mca273-proof set
bin/acceptance_mca.sh project add mca273-proof
```

La retenue suspend le CronJob global et ferme réparation/fusion/scan du seul projet de
preuve ; ses pipelines restent libres. `fast on` peut permettre un passage global entre
sa reprise et la retenue : vérifier qu'aucun Job Renovate n'est actif après la retenue,
ou attendre son terme avant la suite. Ne pas interrompre un passage appartenant à autrui.

Lancer un Job ciblé, suivant le mécanisme existant de `renovate_preflight_job` : seule sa
liste de dépôts et son volume de configuration diffèrent du CronJob. Les références aux
Secrets restent des références dans le Job ; aucun Secret n'est extrait.

```bash
k -n mca-system get configmap renovate-config -o json |
  jq -r '.data["config.json"] | fromjson |
    .repositories = ["ci-admin/mca273-proof"] | .autodiscover = false' > "$MCA273_RUN/renovate.json"
k -n mca-system create configmap mca273-proof-renovate-config \
  --from-file=config.json="$MCA273_RUN/renovate.json"
k -n mca-system create job renovate-mca273-proof --from=cronjob/renovate --dry-run=client -o json |
  jq '.spec.template.spec.volumes |= map(if .name == "config" then
    .configMap.name = "mca273-proof-renovate-config" else . end)' |
  k apply -f -
bin/acceptance_mca.sh status mca273-proof --json
```

Attendus : PR de sécurité sur marked, pipeline initial en échec sur la régression,
réparation en attente de la porte. Les autres PR de la fixture peuvent échouer à la
porte des failles ; cela ne vaut pas un échec de la réparation étudiée.

```bash
bin/acceptance_mca.sh hold mca273-proof open repair
k -n mca-workers get pods -l mca.io/worker-kind=repair
```

Dès que le pod `repair-mca273-proof-…` est en cours, relever son nom exact, puis :

```bash
k -n mca-workers get pod "$MCA273_POD" \
  -o jsonpath='{.status.containerStatuses[?(@.name=="repair")].imageID}'
k -n mca-workers exec "$MCA273_POD" -c repair -- sha256sum /opt/mca/run_repair.py
shasum -a 256 code/mca/workers/run_repair.py
bin/acceptance_mca.sh status mca273-proof --json
```

Les empreintes doivent être identiques. Suivre la vraie réparation jusqu'au commit
`fix(mca): correction automatique` sur la PR puis à un pipeline de PR vert qui contient
ce commit. Consigner numéros de PR/pipelines, commit, diff applicatif et verdict du
contrôleur. `auto_merge:false` et la porte fusion fermée empêchent une fusion de recette.
Aucune fusion de la branche MCA-273 n'est effectuée. La preuve déterministe du cas où
l'IA commite elle-même reste celle des tests Git de L01/L02 ; ne pas changer son prompt
pour obtenir artificiellement ce comportement pendant la recette.

## Retour à l'état initial

Après sauvegarde des preuves sans secrets, remettre la Pause avant de retirer la retenue
et le projet. Attendre que le Job Renovate créé soit terminé ; relever les preuves des
Jobs de réparation avant leur nettoyage. Les commandes de retrait ne portent que sur
des objets créés pour cette recette ; les projets existants restent en place.

```bash
bin/pace_mca.sh off
CONFIRM_RECETTE=1 RECETTE_TRIM_DIFFERE=1 bin/acceptance_mca.sh project remove mca273-proof
k -n mca-system delete job renovate-mca273-proof
k -n mca-system delete configmap mca273-proof-renovate-config
cmp config/projects.yaml "$MCA273_RUN/projects.before.yaml"
cmp "$MCA273_RUN/projects.yaml" "$MCA273_RUN/projects.before.yaml"
bin/platform_mca.sh status
bin/mca-init-day0-kiac_mca.sh --verify
```

`project remove` ne supprime pas les Jobs workers : après terminaison et sauvegarde des
preuves, supprimer explicitement les Jobs `repair-mca273-proof-…` créés pendant ce lot,
par leur nom exact relevé. Attendre aussi la disparition des namespaces de préproduction
du projet via Argo CD. Ne pas appeler le nettoyage global des preuves : les paquets
`mca-evidence-mca273-proof` restent disponibles selon leur rétention normale.

Vérifier aussi absence des ressources actives de `mca273-proof`, conservation des productions
existantes, Renovate suspendu et planning initial. Consigner toute annulation temporaire
dans le fil. Sur échec, conserver les preuves et expliquer le blocage ; ne pas fermer
l'issue. Sur réussite, L05 met à jour le suivi puis déplace l'issue dans un commit distinct,
sans fusionner la branche.

## Résultats exécutés — 03/11 au 04/11/2026

**Verdict : L04 validé, banc rétabli ; L05 peut clôturer.** Code source livré par `4f87d7b`,
inchangé pendant cette validation. Le dossier de preuve local est
`/tmp/mca273-live.kbiO3L` ; il contient les états JSON, les empreintes et un clone Git nu
du dépôt applicatif de recette. Les identifiants utiles sont repris ici pour que la
validation reste lisible après le nettoyage de la recette.

| Étape | Résultat observé |
|---|---|
| Build | EXIT=0, `/tmp/mca273-build.qyqKx4` ; worker reconstruit, étiquette source `bc8607e4cf8b3132` |
| Image ARM64 | `sha256:96e2d9b399f98332a8e5df012d18556575287071223bba9a616bb82f6336b0d8` |
| Day-0 sans recréation | EXIT=0, `/tmp/mca273-day0.2bYdqT` ; état Pause conservé |
| Vérification après chargement | EXIT=0, `/tmp/mca273-verify-loaded.mcTxf0` |
| Enregistrement | `mca273-proof`, contrat temporaire, `auto_merge:false`, EXIT=0, `/tmp/mca273-project-add.SOax7E` |
| PR de sécurité | `ci-admin/mca273-proof#2`, départ `00a998924c5503d4d3ed3f2802bc5e07ea6d00db` ; seuls `package.json` et `package-lock.json` modifiés |
| Échec attendu | Woodpecker dépôt 97, pipeline 2 : échec `regression` ; tâche `queued-fix` retenue, aucune tentative avant ouverture |
| Vrai worker | Job `repair-mca273-proof-2-1793746453`, terminé en 57 s, une tentative |
| Pod observé | `repair-mca273-proof-2-1793746453-r6wdb`, nœud `kiac-mca-cluster-worker-1` |
| ImageID du conteneur | `sha256:aa9757759f714a79d73b561b82a067fc7bb3405ce90948b3640814c449e804bc`, digest de configuration de l'image reconstruite |
| Fichier exécuté | SHA-256 `c30271fa27d8cf43318898ca3caa33c1ab143ae4fda56e0b24c590d4c4c53e6e` dans le pod, identique à la source |
| Commit publié | `b2618af11d5deb6423dc91605bd553f341578ff5`, auteur et committer MCA Publisher, parent égal au départ de la PR |
| CI de reprise | Pipeline push 6 vert ; pipeline **de PR 7 vert au commit exact `b2618af…`**, 127 s |
| Contrôleur | Tâche PR 2 `validated`, commentaire `candidat_valide`, une tentative, aucune fusion |
| Retour à la Pause | EXIT=0, `/tmp/mca273-pause.OZ3gAB` ; délais normaux et CronJob suspendu |
| Retrait ciblé | EXIT=0, `/tmp/mca273-project-remove.ACsakE` ; projet, préproduction, Job de réparation, Job Renovate ciblé et sa ConfigMap retirés |
| Vérification finale | **EXIT=0**, `/tmp/mca273-verify-final.Gd3akv`, le 04/11 vers 00 h 02 |

Le correctif applicatif réel ne touche qu'une ligne de `lib.js` :

```diff
-  return marked(String(text == null ? '' : text));
+  return marked.parse(String(text == null ? '' : text));
```

La CI du commit réparé valide toutes ses étapes : clone, politique des fichiers, sécurité,
porte des failles, installation, régression, Sonar, porte qualité, construction,
demande et disponibilité de la préproduction, publication des preuves et résultat du
candidat. La PR de maintenance séparée échoue à `security-gate` comme attendu tant que
main reste volontairement vulnérable ; aucune fusion de recette n'a été demandée.
Le cas « le modèle commite lui-même » reste prouvé par les tests déterministes avec
de vrais commits Git ; la recette réelle n'est pas présentée comme une observation de ce choix.

À l'activation du tempo, le Job global `renovate-29895770` a démarré avant la retenue.
Il a été laissé terminer normalement avant l'enregistrement du projet. Ensuite, seul le
Job dédié `renovate-mca273-proof` a créé les PR de recette ; son dépôt cible unique a été
vérifié. Le Job global terminé reste dans l'historique normal de Renovate ; les paquets
de preuves ne sont pas purgés globalement.

Les deux `cmp` des contrats donnent zéro. Le SHA-256 de `config/projects.yaml` reste
`92011f36f7604bcf1a82c8e1bc80541e6223fd7f49200b64187fbe0f2609e49d` ; sa modification
préexistante n'est ni effacée ni commitée. Un troisième `cmp` confirme les mêmes noms,
images par digest et nombres de réplicas pour les productions demo-app et demo-break.
La préproduction était encore Terminating au premier contrôle de nettoyage : sa suppression
par Argo CD a été attendue avant le contrôle final, sans suppression forcée.
Il ne reste aucun namespace, Application Argo CD, Job worker, Job ou ConfigMap de
`mca273-proof`. La plateforme est en Pause, tempo normal, Renovate suspendu sur
`*/15 * * * *`, aucun Job actif. Registre sur les deux nœuds, isolation réseau, oMLX,
protections et productions sont de nouveau validés par `--verify`.

La documentation fonctionnelle de L02 reste exacte (`ai-repair.md`, `inventory.md`,
références du contrôleur et des commandes relues). Cette clôture ne modifie que le suivi ;
aucun test de code supplémentaire n'est lancé pour ces fichiers Markdown.
