# Supervision du contrôle des modules Python

Ce document transmet le lot prévu dans `plan.md` et définit la preuve indépendante attendue du superviseur.

## Accord et rôles

L'accord de l'utilisateur cité au fil autorise conception, planification et exécution jusqu'au bout pour les quatre tickets nommés, avec orchestration lorsqu'elle est pertinente et sans questions pendant son absence. Le superviseur a limité cette session initiale à la préparation ; L01 attend sa relecture interne, pas un nouveau feu vert utilisateur.

L'exécuteur travaille seulement dans `/tmp/mca-tests-night.fB3EXH/mca-358`, sur `mca-358-tests-python-oublies`, et dans ses fixtures jetables. Le superviseur examine les commits publiés dans son propre clone sous `/tmp` ; il ne lit ni ne modifie le dossier de l'exécuteur. Aucun sous-agent supplémentaire, cluster, secret, logiciel installé ou fusion.

Message de reprise du superviseur :

```text
Supervise MCA-358 selon son plan et l'accord utilisateur consigné au fil. Relis la conception, puis confie L01 à l'exécuteur de la branche mca-358-tests-python-oublies. Vérifie les preuves sur le commit publié dans ton propre clone. Les choix routiniers et les corrections dans le périmètre se traitent entre superviseur et exécuteur ; l'utilisateur a demandé l'achèvement sans questions. Aucune fusion ni extension à MCA-287.
```

## Lots

| Lot | Objet | Intervention utilisateur | Transmission |
|---|---|---|---|
| L01 | Correction et preuves, `plan.md` L01 | Aucune | Exécuteur du clone dédié |
| L02 | Revue indépendante et clôture, `plan.md` L02 | Aucune | Superviseur puis suivi confié à l'exécuteur |

Un lot à la fois pour cette issue. La durée des tests complets dépend des tests d'écran ; aucune estimation n'est présentée comme une mesure. Une preuve rouge revient à l'exécuteur pour correction dans le périmètre, sans valider prématurément le lot.

## Prompt de L01

```text
Tu es l'exécuteur d'MCA-358. Dossier exclusif : /tmp/mca-tests-night.fB3EXH/mca-358. Branche : mca-358-tests-python-oublies. Aucun sous-agent.

Lis AGENTS.md, PROJECT_RULES.md §4, research.md, design.md et plan.md L01 de cette issue. L'utilisateur a demandé : « OK alors j'aime bien le 253 le 288 le 358 et 287. Est-ce que tu peux me les faire ? » puis « tu fais la conception ensuite tu fais tu prévois l'implémentation puis tu orchestre des agents lorsque c'est adapté et pertinent (attention au travail trop paralelisé !) pour terminer le travail. » et « Sans me poser de questions. Tu les fais sur des branches séparées évidemment chacun. » Le superviseur a relu et autorisé L01 dans ce périmètre.

Implémente uniquement les fichiers prévus par plan.md L01. Les tests de régression appellent la vraie méthode du garde-fou dans un mini-dépôt temporaire : module oublié -> échec ; inscrit -> succès ; inventaire vide refusé ; écran réellement déclaré à part ; aucun autre nom dispensé. Montre le rouge avant correction et le vert après, avec la preuve que l'ancienne recherche à la racine est détectée dans une copie temporaire. Aucune mutation du clone corrigé pour cette dernière preuve.

Joue le contrôle ciblé pendant le travail, puis bin/check_all.sh complet avant le commit. Utilise un journal mktemp propre, MCA_CHECK_PROCESSUS=4, ton venv existant puis /opt/homebrew/bin en tête du PATH. Retire MCA_ETAT_FICHIER global : les fixtures disposent de leur propre état jetable, le lanceur surveille l'état du clone. Le résultat exigé est EXIT=0 et TOUS LES CONTRÔLES SONT VERTS. Ne neutralise aucune assertion ni aucun contrôle. En cas de refus du bac à sable, demande l'autorisation d'outil adaptée à la même vérification hors cluster ; ne présente pas le refus comme un défaut produit.

Mets la stratégie et le fil à jour avec les commandes et résultats réellement observés. Un commit MCA-358 de 72 caractères au plus pour la correction vérifiée, poussé aussitôt. Aucun commit de code avant le contrôle complet vert. Aucun cluster, secret, installation, autre clone, suppression de fichiers existants, fusion, réécriture d'historique. Un écart de périmètre revient au superviseur, pas à l'utilisateur absent. À la fin, donne le commit, chaque fichier et sa raison, les journaux, les preuves rouges et vertes, git status --short et git log @{u}.. vides, puis attends la revue.
```

## Vérification indépendante

Dans un clone propre du commit livré, avec les outils de tests déjà disponibles et sans installation :

```bash
env -u MCA_ETAT_FICHIER PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" PYTHONPATH=code/tests python3 -m unittest -v test_lancer_controles.PythonModuleInventoryTests test_lancer_controles.CheckAllTests
```

Attendu : code 0, tous les scénarios du tableau de conception exécutés. La preuve de mutation conserve son protocole exact et son journal dans le fil ; le superviseur la reproduit dans une copie jetable.

Le contrôle complet avant le commit de code reste obligatoire pour l'exécuteur. Si son verdict est vert pour le code effectivement publié, avec totaux, dernière ligne et preuves au fil, la supervision relit le diff et rejoue les tests ciblés ainsi qu'une preuve négative ; elle ne répète pas le contrôle complet sans changement, échec ou doute nouveau. Cette économie de répétition suit la priorité donnée ensuite par l'utilisateur au coût et à la rigueur. La commande complète ci-dessous reste disponible si un de ces motifs justifie son rejeu.

```bash
L=$(mktemp /tmp/mca358-review.XXXXXX)
env -u MCA_ETAT_FICHIER PATH="$PWD/.local/venv-console/bin:/opt/homebrew/bin:$PATH" MCA_CHECK_PROCESSUS=4 bin/check_all.sh > "$L" 2>&1
R=$?
echo "EXIT=$R"
grep -E "ÉCHEC|VERTS|CIBLÉ|EN ÉCHEC|^Ran " "$L"
```

Attendu : `EXIT=0`, dernière ligne `TOUS LES CONTRÔLES SONT VERTS`. Tout test sauté reste explicitement signalé ; une dépendance absente n'est pas prétendue vérifiée. Le superviseur écrit au fil une entrée datée contenant la tête relue, les commandes, les résultats et la décision, confiée à l'exécuteur pour commit et push.

## Clôture

Suivre `plan.md` L02. La clôture ne dépend pas d'une relecture de l'utilisateur. Aucun `git merge` n'est lancé : les branches séparées sont conservées pour le contrôle annoncé demain.
