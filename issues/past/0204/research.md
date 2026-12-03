# SPACE_BUG — le disque du Mac se remplit à cause de la VM `worker-1` du cluster de test

Constats du 25 au 27/10/2026. Rien n'est décidé ni corrigé ici : c'est un état des lieux, avec ce qui est prouvé et ce qui ne l'est pas.

## Mise à jour du 27/10 (fin de matinée) : l'écrivain est trouvé, c'est le passage de Renovate
Mesures faites **sans aucun pod** ni modification du cluster : compteurs d'écriture par groupe de processus (cgroup) que le kubelet
publie déjà (`kubectl get --raw /api/v1/nodes/kiac-mca-cluster-worker-1/proxy/metrics/cadvisor`, métrique
`container_blkio_device_usage_total{device="/dev/vdb",operation="Write"}`), et occupation des volumes du pod
(`…/proxy/stats/summary`). Script de relevé : `/tmp/renov_poll.py` (hors projet, jetable).

| Mesure | Résultat |
|---|---|
| Écrit sur `vdb` depuis le démarrage de la VM, tous processus (`id="/"`) | 2 014 Go |
| … dont pods « burstable » (la classe du pod Renovate) | 1 971 Go (**98 %**) ; pods « besteffort » 1,9 Go ; k3s lui-même 17,8 Go |
| … dont pods **actuellement en vie** sur `worker-1` | Forgejo 1,6 Go, SonarQube 1,2 Go, Argo CD 0,3 Go, PostgreSQL 0,1 Go : **le reste vient de pods disparus** (jobs) |
| Hors passage de Renovate, 10:46:50 → 10:51:50 | **2,4 Mo en 5 min** (≈ 0,7 Go/jour) : bruit de fond négligeable |
| Passage de Renovate de 10:45 (relevé 10:44:10 → 10:46:18) | **1 772 Mo** écrits |
| Passage de Renovate de 11:00, suivi toutes les 3 s | **1 774 Mo en 35 s** ; le pod Renovate seul : 1 674 Mo ; volume `osv-work` (copie de la base OSV) : **588 Mo** |
| Fichier `worker-1` sur le Mac (`stat -f %b`) | 83,4 Gio (10:31) → 84,11 Gio (11:03) : **+0,7 Gio pour deux passages** |
| … sans passage de Renovate, 11:03:54 → 11:14:31 | **+0,8 Mio** : le fichier ne grossit pas entre deux passages |
| … pendant le seul passage de 11:15 (11:14:31 → 11:17:02) | **+1 587 Mio** ; rien n'est rendu ensuite (11:17:20 : 85,66 Gio) |
| Control-plane, pour comparaison | 72 Go écrits en tout depuis son démarrage |

**Conclusion prouvée** : chaque passage de Renovate écrit ≈ 1,77 Go sur le disque de `worker-1`, et c'est **pendant** ces passages,
et seulement pendant eux, que le fichier grossit sur le Mac. À `*/15`, cela fait 96 passages, soit **≈ 170 Go écrits par jour** ; en
mode accéléré (un passage par minute, 43 h), jusqu'à ≈ 2,5 To par jour, ce qui explique les ≈ 2 To cumulés. Selon le passage, de
0,35 à 1,55 Gio de ce qui est écrit tombe sur des zones du disque jamais touchées depuis le dernier trim : le fichier grossit sur le
Mac de **≈ 30 à 70 Gio par jour** (64 Gio repris en deux jours depuis le trim du 25/10 ; 2,26 Gio entre 10:31 et 11:17 le 27/10).
Ces écritures arrivent aussi sur le SSD du Mac (≈ 170 Go par jour d'usure, ≈ 2,5 To par jour en mode accéléré).

**D'où viennent les 1,77 Go d'un passage** (répartition déduite, à confirmer si besoin) :
- 588 Mo : `osv_db_refresh.py` (`copy_to_work`) recopie **à chaque passage** toute la base de failles gardée (`*.nedb`) dans le
  disque temporaire du pod (`osv-work`), même quand la base n'a pas changé ;
- ≈ 588 Mo : Renovate réécrit ces fichiers en les chargeant (comportement déjà noté en tête de `osv_db_refresh.py`, point 5) ;
- ≈ 600 Mo : le reste du passage (clonage des dépôts `demo-app` et `demo-break`, cache de Renovate, journaux).
Les deux tiers de l'écriture sont donc liés à la base OSV, conséquence de la tâche T73 (décision D15), en place depuis le 23/10.

**Pourquoi le Mac perd de la place alors que la VM n'en garde pas** (mécanisme connu d'ext4, non prouvé ici) : chaque passage crée
un nouveau pod, donc de nouveaux dossiers ; ext4 les place dans des zones différentes d'un disque de 513 Go presque vide. Les
blocs libérés à la fin du passage ne sont pas rendus au Mac (pas de `discard`), et le passage suivant en touche d'autres. Rien
n'arrête cette croissance avant la taille déclarée du disque (513 Go), qui dépasse l'espace libre du Mac (263 Gio).

**Risque** : à 30–70 Gio par jour, les 260 Gio libres du Mac seraient consommés en **4 à 8 jours** si le rythme restait
le même (il peut ralentir quand les zones déjà touchées sont réutilisées : non mesuré). `--verify` le signale au-delà de 50 Go de
fantôme, mais seulement quand on le lance.

**Pistes pour la suite (étude du matin du 27/10, dépassée : ce qui a été décidé ensuite est dans `ETUDE_MODES_PLATEFORME.md` §0 — place rendue à chaque Arrêter et à chaque remise à zéro de la recette, base de failles en mémoire ; l'estimation « deux tiers » de B est dépassée : ≈ −95 % avec 2 dépôts, §11)** :
- A. Garder le code tel quel, lancer `./mca-init-day0-kiac_mca.sh --trim-nodes` tous les 2 à 3 jours (et après toute recette en
  mode accéléré). Aucun changement ; dépend de quelqu'un qui y pense ; l'usure du SSD reste.
- B. Mettre le dossier de travail de la base OSV (`osv-work`, et éventuellement `tmp`) en mémoire (`emptyDir: {medium: Memory}`) :
  supprime la copie et la réécriture (≈ 1,2 Go sur 1,77 Go par passage, à confirmer par mesure). La mémoire du pod Renovate
  compte alors ces 588 Mo : sa limite (4 Gi, tas Node à 3 Gi) serait à relever vers 5 Gi. Réduit la croissance et l'usure
  d'environ deux tiers, ne les supprime pas.
- C. Trim automatique périodique des nœuds (tâche planifiée qui fait ce que fait `--trim-nodes`, par exemple chaque heure) :
  le fichier ne garde jamais plus d'une heure de fantôme, quel que soit l'écrivain (Renovate, constructions de la CI en recette).
  Pod privilégié sur chaque nœud, comme aujourd'hui à la main. Ne change rien à l'usure du SSD.
- D. Espacer les passages de Renovate : contraire à la règle « patch le plus vite possible » ; déconseillé.
Recommandation de l'agent : C pour la place (règle le symptôme pour tous les écrivains), puis B pour l'usure. Suite : l'utilisateur
demande Arrêter / Démarrer / Remettre à zéro depuis la console ; étude et décisions D22 dans `ETUDE_MODES_PLATEFORME.md` (disque : §3, §6 et §11).

**Constat annexe** : depuis le cluster, github.com est par moments injoignable (passage de 10:45 : « Failed to connect … 53 ms »,
dépôts abandonnés pour « External host error » ; passage de 11:00 : dépôts traités, `result: done`), alors que le Mac l'atteint
(HTTP 200). La base OSV gardée a 6 h ; le contrôleur alerte à 12 h. Explication de l'utilisateur : il travaille sur un réseau instable
(et ne veut pas télécharger beaucoup sur l'autre). Sans conséquence sur la place disque (les 170 Go par jour sont des copies locales) ;
Renovate garde sa base et réessaie au passage suivant.

**Place récupérée le 27/10 à 13 h 15** : la remise à zéro de la recette (demandée par l'utilisateur) se termine par le rendu de place
(D10) : `worker-1` 91 Go → 19 Go sur le Mac, `control-plane` 18 Go → 18 Go ; le Mac est passé de 254 à 313 Gio libres. À 17 h 26,
`worker-1` était déjà remonté à 31 Gio (1 dépôt, fonctionnement normal).

**Complément du 27/10 après-midi** : Renovate recharge et réécrit la base de failles **pour chaque dépôt** à chaque passage (`extract-update.js:156`) ; passage à 1 dépôt : 1 234 Mo écrits, +713 Mio sur le Mac. Écrit par passage ≈ 0,59 + 0,57 × dépôts + 0,07 Go. Analyse et suite : `ETUDE_MODES_PLATEFORME.md` §11.

Ce qui suit (sections d'origine) reste valable ; les points « Ce qui n'est PAS établi » et « Pour trancher » sont réglés par
cette mise à jour, sauf l'attribution exacte à l'intérieur du pod Renovate (copie, réécriture, clonage), déduite et non mesurée.

## Résumé
- Le Mac a perdu environ 60 Gio entre le 25/10 (324 Gio libres après trim) et le 27/10 (263 Gio libres).
- La cause est le fichier disque de la VM `kiac-mca-cluster-worker-1` (`~/Library/Application Support/com.apple.container/containers/kiac-mca-cluster-worker-1/rootfs.ext4`) : **83,4 Gio réels sur le Mac**, alors que la VM n'y utilise que **18,8 Gio** (`kubectl get --raw …/proxy/stats/summary`). L'écart (≈ 64 Gio) est de l'espace « fantôme » : alloué sur le Mac, déjà libre dans la VM.
- Il se reforme parce que la VM écrit énormément : le disque de données de la VM (`vdb`) a **écrit 1 935,7 Gio en 3,2 jours** (uptime 274 312 s), soit environ **600 Gio par jour**, pour 19 Gio de données.
- Le disque est monté sans `discard` : l'espace libéré dans la VM n'est rendu au Mac que par `./mca-init-day0-kiac_mca.sh --trim-nodes`.

## Preuves obtenues
| Constat | Mesure |
|---|---|
| Taille réelle de `worker-1` sur le Mac | 83,4 Gio (le 27/10, 10:31) |
| Taille réelle du `control-plane` / de `buildkit` | 18,8 Gio / 3,3 Gio |
| Occupation dans la VM | 18,8 Gio (nœud), 11,2 Gio d'images |
| Contenu de la VM | volumes persistants < 1 Gio chacun (Renovate 742 Mio, SonarQube 576 Mio, Forgejo 521 Mio, PostgreSQL 225 Mio) ; `containerd` 15,8 Gio ; `/var/log` 155 Mio |
| Écriture cumulée de `vdb` depuis le démarrage | 1 935,7 Gio, 6,3 Gio lus |
| Trim du 25/10 | 76 → 251 Go libres, puis 106 → 348 Go libres après arrêt du mode accéléré |
| Instantané Time Machine local | un instantané du 21/10 existait le 25/10 ; une analyse ultérieure n'en trouve plus |

## Cause aggravante déjà trouvée et corrigée
Le mode accéléré de recette (`mca-recette-accelere`, `pace_mca.sh on`) était resté actif pendant 43 h : Renovate tournait **toutes les minutes**. Disque tombé à 100 Gio libres le 25/10. Annulé par `./pace_mca.sh off` (Renovate revenu à `*/15`), puis trim. **Ce mode ne suffit pas à tout expliquer** : le 27/10, avec Renovate à `*/15`, le fantôme a repoussé de ≈ 64 Gio.

## Ce qui n'est PAS établi
- **Quel processus écrit.** La mesure par processus (`/proc/*/io` depuis un pod privilégié `hostPID`) a été refusée par le système d'autorisation ; je ne l'ai pas contournée. Les métriques cAdvisor du kubelet ne donnent que le total du disque (même valeur pour tous les pods), donc inutilisables pour attribuer l'écriture.
- **Le débit actuel.** Un relevé de 120 s a donné 0 Mio/s, mais la mesure portait sur une métrique cAdvisor peu fiable. Une comparaison de `/proc/diskstats` (`vdb`, champ « secteurs écrits ») sur 10 min, à cheval sur un passage de Renovate (`:00 :15 :30 :45`), a été interrompue par l'utilisateur avant d'avoir tourné.
- **Pourquoi 600 Gio/jour.** Hypothèses, non vérifiées : (a) le mode accéléré des 43 h a écrit l'essentiel (une base de failles et un clone Git par minute) et le débit actuel est bien plus faible ; (b) un écrivain permanent (PostgreSQL/Elasticsearch de SonarQube, Forgejo, Argo CD, journaux) ; (c) le passage Renovate (étape OSV `osv_db_refresh.py`, copie de la base dans `/tmp/osv-offline`, clonage des dépôts) réécrit beaucoup à chaque quart d'heure. Le téléchargement OSV lui-même est petit (≈ 80 Mo toutes les 4 h) : il n'explique pas à lui seul.
- Le chiffre de 1 935,7 Gio est cumulé depuis le démarrage de la VM (3,2 jours), donc il inclut les 43 h de mode accéléré.

## Pour trancher (sans rien modifier)
1. Relever `/proc/diskstats` (`vdb`, 10ᵉ champ × 512) avec un pod **non privilégié** (`nodeName: kiac-mca-cluster-worker-1`, `grep " vdb " /proc/diskstats`), deux fois à 10 min d'intervalle, en encadrant un passage de Renovate. Cela donne le débit actuel en Gio/h.
2. Si le débit est élevé : refaire un relevé avec Renovate suspendu (`spec.suspend`) pour isoler sa part ; décision de l'utilisateur car elle modifie le cluster.
3. Si le débit est faible : le fantôme de 64 Gio est un reliquat du mode accéléré et d'un trim incomplet ; il suffit de relancer `--trim-nodes` et de ne plus laisser le mode accéléré actif.
4. Autorisation à demander à l'utilisateur si l'attribution par processus est nécessaire (pod privilégié `hostPID`, refusé automatiquement).

## Récupérer la place maintenant
`./mca-init-day0-kiac_mca.sh --trim-nodes` : rend au Mac l'espace libre de la VM sans rien supprimer (le 25/10 : 106 → 348 Go libres). Gain attendu : environ 60 à 65 Gio. L'espace se reforme tant que la VM continue d'écrire autant ; l'outil `~/code/projects/me/MacSpace/MacSpace.sh` (mesure sans rien modifier, puis `--appliquer`) enchaîne ce trim avec d'autres nettoyages.

## À retenir pour la suite
- Après tout test en mode accéléré : `./pace_mca.sh off`, puis `--trim-nodes`.
- Le contrôle `--verify` signale déjà un disque « fantôme » (> `PHANTOM_WARN_GB`) ; il n'a pas empêché cette dérive parce qu'il faut le lancer.
- Piste (non décidée, non étudiée) : un `discard` ou un trim périodique réglerait l'effet, pas la cause (l'écriture elle-même).

## Résultat de la mesure après la base de failles en mémoire (T77, lot L2, 27/10/2026 21:20)
Cluster de test, 2 dépôts suivis (`demo-app`, `demo-break` ; ce dernier ajouté puis retiré), passage lancé par `./acceptance_mca.sh renovate run`
(Job `renovate-recette-1793132300`), base de failles **gardée** (statut `kept`, rien téléchargé), aucun pipeline ni réparation en cours.
CronJob : mémoire 5 Gi (demandes et limites), `osv-work` en `emptyDir {medium: Memory, sizeLimit: 1500Mi}`.
| Mesure | Résultat | Critère |
|---|---|---|
| Écriture du **conteneur Renovate seul** (`container_blkio_device_usage_total`, `/dev/vdb`, `Write`, dernière valeur avant sa disparition) | **212 992 octets (0,2 Mo)** | ≤ 0,2 Go (avant : 1 674 Mo) |
| Total du nœud (`id="/"`, avant → après, 50 s, tout le nœud) | +216,6 Mo (pour information : autres pods) | — |
| Plus haut `memory.current` du conteneur (lu chaque seconde, cgroup v2) | 3 477 200 896 octets = **3,24 Gio** | ≤ 4,5 Gio |
| `memory.peak` (dernière lecture) | 3 619 590 144 octets = **3,37 Gio** (compte aussi le cache récupérable) | — |
| `shmem` (dossier en mémoire) / `df -k /tmp/osv-offline` | 561 Mio utilisés ; taille affichée 1 536 000 Ko = 1500Mi | marge sous 1500Mi : 939 Mio |
| Motif de fin du conteneur | `Completed` (jamais `OOMKilled`) | — |
| Mémoire rendue | plus aucun point de montage `osv-work` sur le nœud ; `Shmem` 42 Mo ; `top node` : 7 325-7 366 Mi avant, ≈ 7 730 Mi après (écart de ≈ 370 Mi, **non attribué avec certitude** : le noyau du nœud affiche 3,7 Go de cache de pages et le volume n'existe plus) | revient au niveau de référence « à la variation normale près » |
Constats à noter : (1) pic proche du seuil de l'essai à blanc (`RENOVATE_PREFLIGHT_MAX_MI` = 3584 Mi) : 3,24 Gio = 3 316 Mi de `memory.current` seulement 8 % sous le seuil (la décision 35 le laisse à 3584 Mi : **à réexaminer avec l'utilisateur**) ;
(2) l'archive de base de failles publiée par github.com à 20 h (`1-2026102720`) a été **rejetée** par l'étape préalable (« archive inattendue (entrée `crates.io.idx.json`) ») : la base gardée a 12 h et l'alerte d'âge s'est déclenchée ; défaut distinct de T77 (fiche T79).
**Non prouvés en réel** : le chemin « sans base gardée » (Renovate télécharge lui-même) ; le message affiché quand la taille plafond est dépassée.
