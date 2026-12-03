# Conception : arrêt d'un groupe qui ne contient plus que des processus terminés

Ce document donne la règle retenue pour tous les arrêts de groupe du code Python, son effet site par site, la décision sur le banc et les questions ouvertes.

## 1. Fonctionnel

MCA arrête souvent une commande avec tous ses enfants : le serveur d'un test d'interface, une lecture de la console, un contrôle interrompu par Ctrl+C. Deux choses doivent être vraies.

- Une commande déjà finie n'est jamais une erreur. Sous macOS elle l'est parfois aujourd'hui : le système répond « opération non permise » (EPERM), et le programme sort avec une trace ou affiche une fausse erreur.
- Un vrai refus du système sur une commande encore vivante se voit. Trois programmes l'avalent aujourd'hui sans rien dire ; l'utilisateur a choisi de les traiter aussi.

## 2. Ce que les mesures ont montré

Banc : `macstudio3`, macOS (Darwin 25.6.0), Python 3.15.0, code de `main` à `14622432`, copies isolées, sans plateforme. Chaque EPERM vient du vrai système.

| Mesure | Résultat |
|---|---|
| EPERM, puis `poll()` aussitôt (2 000 arrêts) | 2 000 fois, `poll()` dit encore « vivant » ; le chef devient récoltable en 0,82 ms au plus |
| Même mesure, 64 boucles de calcul sur 32 cœurs (1 200 arrêts) | 1 194 fois « vivant » ; 6,18 ms au plus |
| `poll()` « vivant », puis `killpg` aussitôt, course provoquée | 71 EPERM sur 513 signaux envoyés |
| Chef fini non récolté, `killpg(SIGTERM)` (motif de `gitops_prepare.py`) | EPERM 50 fois sur 50 ; après récolte, ESRCH 50 fois sur 50 |
| `releve.py`, délai dépassé ou fermeture, chef fini et tube tenu hors du groupe | `PermissionError` dans les deux cas |
| `diagnostic_helper.py`, délai dépassé, même situation | `PermissionError` |
| Signal 0 vers un groupe vivant de root | EPERM : un vrai refus a le même code |

Trois conséquences corrigent la fiche du ticket.

1. **Le modèle de `diagnostic_helper.py` ne suffit pas.** Regarder `poll()` une seule fois après EPERM prendrait une fin normale pour un refus. Il faut laisser au chef un court délai pour devenir récoltable.
2. **`diagnostic_helper.py` a lui-même le défaut**, quand son délai expire sur une commande déjà finie.
3. **« Le chef vit » ne protège pas** `ui_quickstart.py` et `gitops_lan.py` : il peut finir entre la question et le signal. Leur innocuité n'est pas établie, ils sont corrigés.

## 3. La règle

Quand `killpg` répond EPERM, on attend que le chef du groupe finisse, au plus un court délai, en interrogeant `poll()` toutes les 5 ms.

- Le chef finit : le groupe est fini. On fait comme pour ESRCH.
- Le chef vit encore à la fin du délai : c'est un vrai refus, il reste visible.

Sous macOS, EPERM signifie qu'aucun membre du groupe n'a pu recevoir le signal : un descendant vivant du même utilisateur ferait réussir l'appel. Une fois le chef fini, il ne reste donc personne à arrêter.

Limite acceptée : un descendant vivant appartenant à un **autre** utilisateur, resté seul après la fin du chef, n'est pas distingué. MCA n'en lance pas. C'est déjà la limite de `diagnostic_helper.py`.

**Délai** : 1 s pour les programmes sans contrainte de temps, 0,2 s là où un budget est partagé ou un écran attend (`diagnostic_helper.py`, `releve.py`, `execution.py`, `lancer_controles.py`). Le pire cas mesuré est de 6,18 ms.

**Pas de module commun.** Ces fichiers sont chargés de cinq façons (image, `python3 -I`, `runpy`, voisins de la console, paquet `mca`) et les workers sont copiés un par un dans leurs images. Chaque fichier porte sa petite fonction.

**Pas de condition sur macOS.** La règle est la même partout ; sous Linux, un groupe fini répond déjà ESRCH ou réussit.

## 4. Site par site

| Site | Aujourd'hui | Après, groupe fini | Après, vrai refus |
|---|---|---|---|
| `workers/mca_ui_test.py`, `stop_group` | trace, code 1 | code normal (0, 70, Playwright) | `PermissionError`, comme aujourd'hui |
| `workers/run_repair.py`, `execute_shell` | EPERM toujours avalé | inchangé | ligne de journal aussitôt, puis `PermissionError` |
| `tools/diagnostic_helper.py`, `Budget.kill` | erreur si le délai expire sur un chef fini | délai dépassé normal (124) | `PermissionError`, comme aujourd'hui |
| `tools/lancer_controles.py`, `signaler_tout` | EPERM toujours avalé | inchangé | une ligne sur la sortie d'erreur, les autres contrôles sont quand même arrêtés |
| `console/execution.py`, `_signaler` | EPERM toujours avalé | inchangé | une ligne dans la sortie de la commande et son journal |
| `console/releve.py`, `_signaler` | fausse erreur | aucune erreur de signal | erreur, comme aujourd'hui |
| `acceptance/gitops_prepare.py`, `child` (trois appels) | masque l'interruption d'origine | l'interruption d'origine remonte | `PermissionError` |
| `acceptance/ui_quickstart.py`, `processus` (deux appels) | erreur si le chef finit au même instant | fin normale | `PermissionError` |
| `acceptance/gitops_lan.py`, `worker` (deux appels) | idem | fin normale, résultat écrit | `PermissionError` |

Points particuliers :

- **`releve.py`** ne doit jamais signaler un processus récolté. Attendre le chef le récolte ; `_signaler` ne fait donc plus rien dès que `returncode` est connu. Le délai ne dépasse pas le budget de fermeture.
- **`lancer_controles.py`** agit dans un gestionnaire de signal : il ne lève pas (le SIGKILL différé ne serait plus programmé) et écrit par `os.write`, sans risque de réentrance.
- **`execution.py`** : la ligne est écrite par le fil qui lit la commande, jamais par celui de Ctrl+C. Texte : « Interruption refusée par le système (SIGINT, processus N) : la commande continue. »
- **`diagnostic_helper.py`** : corriger EPERM laisserait la seconde lecture attendre sans fin un tube tenu hors du groupe. Elle est bornée à 0,3 s.
- **`run_repair.py`** : à la sortie du bloc, Python attend la fin de la commande refusée. La ligne de journal précède cette attente. Dans `lancer_controles.py` et `execution.py`, une fausse ligne reste possible si la commande finit à l'instant exact de Ctrl+C pendant une attente bloquante ; elle est sans effet.

Hors périmètre : les arrêts écrits dans les tests, et `owned_process` de `gitops_lan.py`, qui peut refuser un chef fini entre deux relevés (autre cause, non corrigée).

## 5. Images

`run_repair.py` est copié dans **deux** images, `repair-node` et `ui-runner` ; `mca_ui_test.py` dans `ui-runner` seule. Le choix de durcir `run_repair.py` fait donc reconstruire aussi `repair-node`. L'« Attendu » de la fiche est complété.

## 6. Décisions de l'utilisateur

Réponses du 25/11/2026, mot pour mot : « 1. 2 » et « 2. 1 ».

- **1.2** : durcir aussi `run_repair.py`, `lancer_controles.py` et `console/execution.py`.
- **2.1** : aligner les images et lancer `--verify` sur MacStudio3, « si une plateforme y est installée ». Suite au §7.

## 7. Décision : le banc et l'identité de MacStudio3

Réponse du 25/11/2026, mot pour mot : « 1. 1 », puis « ATTENTION , effectivement, mais MacStudio3 est bien un ancien MacStudio1 cloné. MacStudio1 existe toujours (l'original) et doit etre conservé. MacStudio3 doit maintenat bien etre identifié comme MacStudio3 et plus comme "un MacStudio1" y compris au niveau de MCA ».

- Le banc est **MacStudio3**. MacStudio1 et MacStudio3 sont **deux Mac** ; rien de MacStudio1 ne change.
- MCA connaît **quatre** Mac. La règle R17 et MCA-381 (« il n'y a que trois Mac possible ») disaient trois : la consigne du 25/11 les remplace sur ce point.
- La seule identité d'un Mac dans MCA est la table `MCA_LAN_COMPUTERS`. Par la convention de `mca-studio2=MacStudio2`, dossier `mca-studio2` : **plateforme `mca-studio3`, Mac `MacStudio3`, dossier `/Users/fire/code/projects/arm/mca-studio3`**. `mca-studio=MacStudio1` reste inchangée.
- Le master par défaut reste `mca-cluster`. Un Mac absent de la table à un instant donné ne provoque pas de NO-GO, comme aujourd'hui.

« Finir `mca-studio` » (option 7.1 proposée) reposait sur l'idée fausse d'un renommage. Cette plateforme appartient à MacStudio1. Sur MacStudio3, on installe donc `mca-studio3`, depuis un dossier neuf. **Confirmé par l'utilisateur (§8, question 1).**

### Ce qui fait encore passer MacStudio3 pour MacStudio1

Relevé du 25/11 sur `macstudio3`, en lecture seule.

| Élément | État | Suite |
|---|---|---|
| `MCA_LAN_COMPUTERS`, `MCA_LAN_DIRS` | MacStudio3 absent | `plan.md` §6 |
| Nom du Mac | `macstudio3`, sans majuscules ; MCA compare le nom en tenant compte de la casse (`bin/mca-init-day0-kiac_mca.sh:2841` et `:2998`) | geste de l'utilisateur, `plan.md` §8 |
| Dossier `mca-studio`, `.local/fast.env` | `CLUSTER_NAME=mca-studio` : une commande lancée là se dit MacStudio1 | §8, question 2 |
| VM `kiac-mca-studio-*` (35 Go), contexte kubectl | copie de la plateforme de MacStudio1, à l'arrêt | §8, question 2 |
| Dossiers `mca` et `mca_MCA_test_gitops_1` | `mca-cluster`, plateforme d'un seul Mac, sans VM | inchangés |
| Tailscale | `macstudio1` et `macstudio3` distincts | rien à faire |
| Tunnels `mca.tunnel.*` | aucun fichier, aucun service chargé | rien à faire |
| Clé d'hôte SSH | identique à celle que `known_hosts` connaît pour `macstudio2.local` (`SHA256:9XGH…IpV4`) : SSH ne distingue pas ces deux Mac | signalé, hors MCA-403 |
| Clés SSH personnelles | copiées ; l'une a pour commentaire `fire@MacStudio1->macstudio2` | signalé, hors MCA-403 |

Les trois dossiers sont propres et entièrement poussés. Le réglage SSH entre Mac ne sert pas au banc d'MCA-403, qui n'utilise qu'un Mac.

Conflit prévisible : `mca-395-banc-studios` modifie les deux mêmes lignes de `config/mca.env` (elle limite la table à deux Studio). La fusion de l'une après l'autre demandera de garder l'entrée de MacStudio3.

## 8. Questions : la 1 tranchée, la 2 ouverte

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** De la plateforme d'essai qui tournera sur MacStudio3, et de la copie de celle de MacStudio1 qui s'y trouve.
2. **Quel problème, dans quel cas ?** Problème A : la réponse « 1. 1 » disait de finir `mca-studio` sur ce Mac, la consigne suivante dit que ce Mac n'est plus MacStudio1 ; les deux ne vont pas ensemble, car un nom de plateforme désigne un seul Mac. Problème B : tant que la copie reste en place, une commande lancée dans `mca-studio` de MacStudio3 agit sous le nom de MacStudio1. Cela n'arrive pas depuis `mca`.
3. **Que veut-on ?** Que tout ce qui tourne sur MacStudio3 porte son nom.
4. **Réponses proposées** : ci-dessous.

### Question 1, tranchée : quelle plateforme installer sur MacStudio3 ?

**Réponse du 25/11/2026, mot pour mot : « 1. 1 »**, soit l'option 1.1 : une plateforme neuve `mca-studio3`, dans un dossier neuf `mca-studio3`. L'option écartée, 1.2, finissait la copie `mca-studio` et laissait deux Mac sous le même nom de plateforme.

### Question 2, ouverte : que faire de la copie d'`mca-studio` sur MacStudio3 ?

**2.1 La retirer de MacStudio3 (recommandée).** VM et contexte kubectl supprimés, dossier gardé sous le nom `mca-studio-copie-macstudio1`.
- *Ce qui se passe* : plus rien sur ce Mac ne peut agir sous le nom de MacStudio1.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : 35 Go rendus ; MacStudio1 n'est pas touché, les commandes sont locales.
- *Pour les applications* : aucune n'y tourne.
- *Coût et réversibilité* : quelques minutes ; les VM supprimées ne se récupèrent pas, le dossier si.

**2.2 La garder à l'arrêt.**
- *Ce qui se passe* : elle reste sur le disque, sous le nom de MacStudio1.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : 35 Go occupés ; ne jamais lancer une commande depuis `mca-studio`, sinon elle démarre et prend le port 30080.
- *Pour les applications* : rien ne change.
- *Coût et réversibilité* : aucun ; la retirer reste possible plus tard.

**Sans réponse** : la copie reste à l'arrêt. **Recommandation** : 2.1. Je n'ai pas pu vérifier l'état de l'original, MacStudio1 étant hors ligne.

Dans la réponse du 25/11/2026, la ligne « 2. » ne porte pas de numéro d'option : « 2. Enregistre ces réponses et donne le prompt pour un futur superviseur ». La suppression ne se défait pas, elle n'est donc pas déduite : **la copie reste à l'arrêt** tant que l'utilisateur n'a pas écrit 2.1 ou 2.2.

**Bloqué** : seulement le retrait de la copie. **Peut avancer dès le feu vert** : lots 1 à 4, puis le lot 5 sans ce retrait. La copie à l'arrêt ne gêne pas `mca-studio3` : `--init-clone` ne refuse que le même nom ou un nom suivi d'un tiret, et `--verify` compte une plateforme arrêtée comme une information (`platforms_check`).

### Détails techniques pour l'agent

- VM créées le 24/11 à 11:21 ; `.local/state/setup-report.txt` d'`mca-studio` (24/11 13:32) nomme `MacStudio1` et s'arrête sur « jeton Woodpecker absent ». Ces fichiers viennent de l'original.
- Conteneur `alpine:3.19.1` jetable, 25/11 11:43 : 1.1.1.1:443 en échec, 192.168.1.1:80 et 192.168.64.1:53 joignables, `github.com` résolu en `64:ff9b::8c52:7903` (réponse DNS64). Mac : `curl https://github.com` → 200. Cause non prouvée : ordre des services réseau (MCA-402) ou réseau IPv6 avec DNS64/NAT64.

## 9. Question 3, tranchée : le dossier à utiliser sur MacStudio2

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** De la plateforme d'essai à installer sur MacStudio2 pour prouver le correctif : « tu fais ça ici sur MacStdui2 ».
2. **Quel problème, dans quel cas ?** Aucune plateforme ne tourne sur ce Mac et `mca-studio3` n'y existe pas. Le dossier habituel de ce Mac, `mca-studio2`, sert au travail en cours d'MCA-395 (banc de recette des deux Studio). La demande n'ouvre en écriture ni ce dossier ni un autre dossier de ce Mac.
3. **Que veut-on ?** Une plateforme `mca-studio2` installée depuis `main`, sans abîmer un autre travail, puis la dernière case prouvée.
4. **Réponses proposées** : ci-dessous.

Retenu sans question : la plateforme s'appelle `mca-studio2`, nom que le projet donne à MacStudio2 ; `mca-studio3` désigne un autre Mac. MacStudio3 reste alors sans plateforme : la réponse « 1. 1 » (§8) n'est pas réalisée, et aucune case d'« Attendu » ne l'exige.

### Situation actuelle et question

`mca-studio2` est propre, entièrement poussé, sur la branche d'MCA-395. **Depuis quel dossier installer ?** La décision revient à l'utilisateur : lui seul ouvre un dossier à un agent et sait si quelqu'un travaille dans `mca-studio2`.

### Options

**3.1 Le dossier `mca-studio2`, passé sur `main` (recommandée).**
- *Ce qui se passe* : passage sur `main`, installation de la plateforme (mot de passe du Mac et jeton Woodpecker demandés), vérification, clôture, puis retour sur la branche d'MCA-395.
- *Pour les développeurs* : le travail d'MCA-395 est intact ; personne ne doit travailler dans `mca-studio2` pendant le lot.
- *Pour l'administrateur* : la plateforme reste installée sous le nom prévu pour ce Mac. Après le retour sur la branche d'MCA-395, plus ancienne que le correctif, une vérification lancée de là signalera des images différentes tant que la branche n'a pas rejoint `main`.
- *Pour les applications* : aucune en production ; les projets de démonstration seulement.
- *Coût et réversibilité* : une installation neuve, durée non mesurée ; le changement de branche se défait.

**3.2 Un dossier neuf `/Users/fire/code/projects/arm/mca-403`.**
- *Ce qui se passe* : clone de `main`, identité `mca-studio2`, cache copié d'`mca-studio2`, puis la même installation.
- *Pour les développeurs* : le dossier d'MCA-395 n'est pas touché.
- *Pour l'administrateur* : deux dossiers se disent `mca-studio2` ; l'état de la plateforme vit dans `mca-403`, alors que le projet la cherche dans `mca-studio2`. À reprendre ou à retirer ensuite.
- *Pour les applications* : comme 3.1.
- *Coût et réversibilité* : comme 3.1, plus ce rangement.

**3.3 Revenir à MacStudio3**, depuis une session ouverte sur ce Mac.
- *Ce qui se passe* : rien sur MacStudio2 ; le plan d'origine s'applique.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : ouvrir la session sur MacStudio3.
- *Pour les applications* : rien ne change.
- *Coût et réversibilité* : aucun.

Dans 3.1 et 3.2, la construction d'images modifie le magasin d'images du Mac, partagé entre ses dossiers : un autre dossier de ce Mac peut ensuite être signalé désaligné (MCA-402).

**Sans réponse** : rien n'est installé, la dernière case reste ouverte. **Recommandation** : 3.1, le dossier prévu pour ce Mac. **Bloqué** : tout le lot 5. **Peut avancer** : rien d'autre dans ce ticket.

### Détails techniques pour l'agent

- `mca-studio2/.local/fast.env` : `CLUSTER_NAME=mca-studio2`. `config/mca.env` : `MCA_LAN_DIRS` donne ce dossier à `mca-studio2`.
- `init_clone` (`bin/mca-init-day0-kiac_mca.sh:69`) accepterait ce nom dans un dossier neuf : il ne refuse qu'un cluster existant, et il n'y en a aucun.
- Partage du magasin d'images : fil d'MCA-395, entrée « 2026-11-23 22:25 ».

**Réponse du 25/11/2026, mot pour mot : « 3. 1 »** : option 3.1. La question 3 est tranchée ; la question 2 reste ouverte.

## 10. Question 4, tranchée : débloquer l’installation sur MacStudio2

### Présentation fonctionnelle

1. **De quoi parle-t-on ?** De l'installation de la plateforme `mca-studio2` depuis `mca-studio2`.
2. **Quel problème, dans quel cas ?** Une plateforme de ce nom a été installée sur ce Mac le 21/11. Ses machines virtuelles n'existent plus, mais des traces restent : un reçu d'installation, un état « arrêtée », d'anciens jetons et une entrée dans la configuration de `kubectl`. L'essai à blanc dit GO, puis l'installation refuse et demande de démarrer ; le démarrage répond d'installer. Cela n'arrive que si les machines disparaissent sans désinstallation.
3. **Que veut-on ?** Installer, sans toucher aux autres plateformes ni aux autres travaux de ce Mac.
4. **Réponses proposées** : ci-dessous.

**Qui décide, et pourquoi ?** L'utilisateur : chaque issue modifie ou supprime quelque chose hors des gestes autorisés pour ce lot.

### Options

**4.1 Mettre de côté les traces de la plateforme disparue (recommandée).**
- *Ce qui se passe* : quatre fichiers de `mca-studio2/.local` sont renommés, sans être lus ni supprimés (reçu, état, jetons Woodpecker et SonarQube), et les trois entrées `mca-studio2` sont retirées de la configuration de `kubectl`. L'installation prévue suit.
- *Pour les développeurs* : le travail d'MCA-395 et la plateforme de test MCA GitOps ne sont pas touchés.
- *Pour l'administrateur* : mot de passe du Mac et jeton Woodpecker demandés pendant l'installation.
- *Pour les applications* : rien ; les données de l'ancienne plateforme ont disparu avec ses machines.
- *Coût et réversibilité* : quelques minutes. Les fichiers se renomment en sens inverse ; les entrées `kubectl`, qui visent un cluster détruit, ne reviennent pas.

**4.2 Désinstaller par `bin/teardown_mca.sh`, puis installer.**
- *Ce qui se passe* : le script retire les entrées `kubectl`, les jetons, la clé oMLX du dossier, les lignes `/etc/hosts`, **et la plateforme de test MCA GitOps rattachée, avec ses dossiers**.
- *Pour les développeurs* : cette plateforme de test serait à recréer.
- *Pour l'administrateur* : mot de passe du Mac ; non essayé sans cluster, il peut refuser à son tour.
- *Pour les applications* : les projets de la plateforme de test disparaissent.
- *Coût et réversibilité* : plus long ; irréversible.

**4.3 Faire le lot sur MacStudio3.**
- *Ce qui se passe* : rien sur MacStudio2 ; le plan d'origine s'applique.
- *Pour les développeurs* : rien ne change.
- *Pour l'administrateur* : ouvrir une session sur MacStudio3.
- *Pour les applications* : rien ne change.
- *Coût et réversibilité* : aucun. D'après le fil, aucune trace d'`mca-studio3` n'y existe ; non revérifié.

**Sans réponse** : rien n'est installé, la dernière case reste ouverte. **Recommandation** : 4.1, le plus petit geste, limité à la plateforme disparue ; il repose sur la lecture du code, non essayée. **Bloqué** : le lot 5. **Peut avancer** : rien d'autre dans ce ticket.

### Détails techniques pour l'agent

Gestes de 4.1, depuis `/Users/fire/code/projects/arm/mca-studio2` passé sur `main`, après vérification que `kiac get clusters` ne liste pas `mca-studio2` :

```bash
for f in state/platform-installation.json state/mca-etat.json secrets/woodpecker-token.txt secrets/sonar-token.txt; do mv -n ".local/$f" ".local/$f.disparu-20261125"; done
kubectl config delete-context mca-studio2-context
kubectl config delete-cluster kiac-mca-studio2
kubectl config delete-user kiac-mca-studio2
```

**Réponse du 25/11/2026, mot pour mot** : « "Le problème. Une plateforme de ce nom a été installée ici le 21/11" supprime la ». La question 4 est tranchée : suppression des traces, faite par l'utilisateur (« c bon »), l'outil de l'agent l'ayant refusée.
