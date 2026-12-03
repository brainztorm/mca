# Qui garde le cluster de test du Mac Studio après la preuve d'MCA-313

## 1. Situation actuelle
- Un seul cluster `mca-cluster` existe sur ce Mac (`kiac get clusters`, 01/11/2026 07:20) : celui que la preuve d'MCA-313 a créé le 31/10 vers 23:30 depuis le clone `mca_test/mca`.
- Le dossier de travail habituel, `[ancien dossier]`, garde un état noté « en pause » depuis le 29/10/2026 21:17 (`.local/state/mca-etat.json`), ses propres mots de passe (`.local/secrets/`) et son cache d'images (`.local/offline-images/`, 5,6 Go) : il décrit une plateforme qui n'existe plus.
- Le contexte `kubectl` (`mca-cluster-context`), les lignes `forgejo.local`, `woodpecker.local`, `sonarqube.local` de `/etc/hosts` et le fichier de clé `~/.omlx/api_key` sont communs aux deux dossiers : ils appartiennent au Mac, pas au dossier.
- `AGENTS.md` §2 dit à tout agent d'agir sur le cluster de test par `mca-cluster-context` : depuis `[ancien dossier]`, il atteint donc la plateforme de la preuve, avec des mots de passe qui ne sont pas les siens. Les mots de passe de la preuve sont dans `mca_test/mca`, qu'un autre agent ne doit jamais utiliser (MCA-324).
- Le plan d'MCA-313 (§9) laisse la plateforme de la preuve installée dans `mca_test/mca`, en Pause, « sauf si l'utilisateur demande de la désinstaller ».
- Le contexte périmé qui a provoqué le défaut D3 de la preuve vient très probablement de l'ancienne plateforme d'`[ancien dossier]` (non prouvé).

## 2. Question, et pourquoi c'est à l'utilisateur
Après la preuve d'MCA-313, quel dossier garde le cluster de test du Mac Studio ? C'est une décision d'exploitation : elle dit où travaillent les prochains agents, ce qui est effacé, et combien de temps machine et de gestes humains elle coûte.

## 3. Options

### Option 1 — La preuve se termine par une désinstallation, puis `[ancien dossier]` réinstalle sa plateforme (recommandée)
- *Ce qui se passe* : la preuve finit comme prévu (installer, désinstaller, réinstaller, verdict vert) ; puis la plateforme de la preuve est désinstallée, et `bin/setup_mca.sh` est lancé depuis `[ancien dossier]`. Le modèle d'oMLX est déjà servi et le cache d'images existe : rien de gros n'est retéléchargé ; compter de 30 à 60 min de machine.
- *Pour les développeurs* : aucun changement ; il n'y a pas de PR réelle sur le cluster de test.
- *Pour l'administrateur* : deux gestes, le mot de passe du Mac (`/etc/hosts`) et le jeton Woodpecker ; ensuite, une seule plateforme, pilotée depuis le dossier habituel, comme avant la preuve ; les agents suivent `AGENTS.md` sans exception.
- *Pour les applications de la chaîne* : aucune ; les données de la plateforme de la preuve (dépôts de démonstration) sont perdues, sans valeur.
- *Coût et réversibilité* : 30 à 60 min de machine, deux gestes ; réversible (une plateforme se réinstalle).

### Option 2 — La plateforme de la preuve devient le cluster de test
- *Ce qui se passe* : rien n'est réinstallé ; la plateforme reste dans `mca_test/mca`.
- *Pour les développeurs* : aucun changement.
- *Pour l'administrateur* : les agents qui travaillent dans `[ancien dossier]` ne peuvent pas s'en servir (mots de passe ailleurs, dossier d'un autre agent interdit) ; il faudrait soit travailler dans `mca_test/mca` (qui n'est plus un clone de preuve), soit recopier ses mots de passe dans `[ancien dossier]`, ce qu'un agent ne fait jamais (secrets).
- *Pour les applications de la chaîne* : aucune.
- *Coût et réversibilité* : aucun temps machine ; confusion durable entre les deux dossiers ; réversible par l'option 1 plus tard.

### Option 3 — Personne ne réinstalle pour l'instant : la preuve désinstalle et s'arrête là
- *Ce qui se passe* : après la preuve, plus aucune plateforme sur le Mac ; le dossier habituel est remis d'accord par son propre `status` (« aucun cluster ») et son état noté est réécrit au prochain `bin/setup_mca.sh`.
- *Pour les développeurs* : aucun changement.
- *Pour l'administrateur* : plus de mémoire ni de disque pris par une plateforme ; aucun test réel possible tant qu'on ne réinstalle pas (1 à 3 h la prochaine fois, selon ce qui reste sur le Mac).
- *Pour les applications de la chaîne* : aucune.
- *Coût et réversibilité* : aucun temps machine maintenant ; réversible par `bin/setup_mca.sh`.

## 4. Si l'utilisateur ne décide pas
La plateforme de la preuve reste installée dans `mca_test/mca`, en Pause (plan d'MCA-313, §9). Un agent qui travaille dans `[ancien dossier]` et lance un contrôle ou un test agit sur elle avec des mots de passe qui ne sont pas les siens : appels refusés, et probablement des modifications partielles de la plateforme de la preuve. Le risque dure jusqu'à la prochaine décision.

## 5. Recommandation
Option 1 : elle rend au Mac une seule plateforme, pilotée depuis le dossier où travaillent les agents, pour un coût faible (rien de gros à retélécharger) ; la preuve reste complète. Une recommandation n'est pas une décision.

## 6. Tâches bloquées et tâches qui avancent
- Bloquée : la fin du plan d'MCA-313 (§9 et lot L8), qui doit dire ce que devient la plateforme de la preuve.
- Peuvent avancer : tout le lot L7 bis et la preuve elle-même (installer, désinstaller, réinstaller), qui se jouent dans `mca_test/mca` quoi qu'il soit décidé ; en attendant, aucun agent ne touche `mca-cluster` depuis `[ancien dossier]`.

*Détails techniques pour l'agent* : option 1 = après §9 bis.6, `CONFIRM_DESTROY=mca-cluster bin/teardown_mca.sh --purge-images` dans `mca_test/mca` par l'agent de la preuve, `--update-hosts` par l'utilisateur, puis `bin/setup_mca.sh` dans `[ancien dossier]` par un agent qui y travaille (la sauvegarde de `~/.omlx/api_key` faite par l'utilisateur reste valable) ; option 3 = la même désinstallation, sans le dernier geste.
