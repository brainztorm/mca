---
title: "Clé oMLX de MCA : saut de ligne final dans le Secret des pods, copie de secours en clair dans /tmp, clé principale donnée aux workers"
labels: [bug, security, duplicate]
---
## Contexte
Doublon de : MCA-346.
Dette technique et de sécurité provisoire, connue et acceptée par l'utilisateur pour la durée de la construction de la plateforme de test (01/11/2026), à régler avant toute mise en production. Elle est née de la preuve d'MCA-313 : l'installation neuve échoue au préflight oMLX et il faut contourner.

Défaut technique : l'étape 6 de `bin/setup_mca.sh` recopie la clé des réglages d'oMLX dans `~/.omlx/api_key` avec `printf '%s\n'`, donc avec un saut de ligne final (33 octets contre 32 pour une clé saisie à la main). Le Day-0 (`bin/mca-init-day0-kiac_mca.sh`, création du Secret `omlx-credentials` dans les namespaces `mca-system` et `mca-workers`) la copie telle quelle avec `kubectl create secret generic --from-file`, sans retirer le saut de ligne. Les pods qui lisent la clé par `secretKeyRef` envoient alors un en-tête `Authorization: Bearer <clé>\n` invalide : Python lève `ValueError: Invalid header value`, et le préflight affiche « GET /models -> 0 ». Le script d'installation, lui, retire déjà les fins de ligne quand il lit la clé (`tr -d '\n\r'`, `rtrimstr("\n")`) : il ne voit donc jamais le défaut.

Dette de sécurité liée, constatée dans la même preuve : la clé est sauvegardée en clair dans `/tmp` (copie de secours, droits 600, vidée au redémarrage) et une seconde copie (33 octets) reste dans `~/.omlx` ; les pods workers reçoivent la clé principale d'oMLX (`auth.api_key`), qui permet aussi d'administrer oMLX (rechargement des modèles) ; la valeur de la clé est apparue une fois dans la sortie d'un agent (message d'erreur du pod de diagnostic).

Contournement en vigueur (décision de l'utilisateur, 01/11/2026 : la copie dans `/tmp` est faite exprès, parce que ce problème était attendu) : avant une désinstallation, copier `~/.omlx/api_key` dans `/tmp`, puis, après la réinstallation, si le préflight échoue, remettre cette copie dans `~/.omlx/api_key` et relancer le Day-0 sans recréer le cluster. Tant que cette issue n'est pas traitée, c'est la procédure de la plateforme de test.

Extension du 01/11/2026 (installation seule) : le défaut ne touche pas que la réinstallation. Les deux façons dont `bin/setup_mca.sh` produit la clé sur un Mac sans fichier de clé écrivent un saut de ligne final : la récupération dans les réglages d'un oMLX déjà installé (constatée en réel pendant la réinstallation) et la clé générée pour un oMLX installé par MCA (par lecture du code, `openssl rand -hex 32` rend 65 octets). Une installation neuve échoue donc à l'étape 9 (Day-0, préflight oMLX) dans les deux cas, sauf si un fichier de clé propre (sans saut de ligne) existe déjà avant l'installation (c'était le cas à la première installation de la preuve : 32 octets, d'origine non documentée, que l'installateur a trouvé accepté par oMLX et n'a donc pas réécrit). Les tests ne le voyaient pas : ils comparent la clé par `$(cat fichier)`, qui retire le saut de ligne.

Position de l'utilisateur sur l'installation seule (01/11/2026) : oMLX déjà installé, soit demander la clé à l'utilisateur au moment le plus facile pour lui (copie manuelle, collée dans le terminal), soit la récupérer sans lui ; oMLX absent, rester sur un prérequis installé à la main si l'installation automatique n'est pas prévue ; garder le même emplacement `/tmp` que pour la réinstallation. Étude et options à trancher : `research.md` §7 et `design.md`.

Tous les faits, extraits de code, mesures et pistes de correctif sont dans `research.md`. Rien n'est corrigé ni implémenté : les deux questions de `design.md` attendent la décision de l'utilisateur.

## Attendu
- [ ] Une réinstallation après désinstallation passe le préflight oMLX sans contournement : le Secret `omlx-credentials` ne contient jamais de saut de ligne final, quel que soit l'état du fichier de clé
- [ ] Un test fixe ce comportement (fichier de clé avec et sans saut de ligne final) et a été vu échouer sans le correctif ; les tests comparent la clé octet par octet, jamais par `$(cat fichier)`
- [ ] Installation seule, oMLX déjà installé : la clé est obtenue selon la décision prise (question 1 de `design.md`), au moment qui évite d'échouer après les gros téléchargements, sans jamais s'afficher
- [ ] Installation seule, oMLX absent : la question « Installer ? » annonce ce qui va être fait pour oMLX (installation automatique, ou prérequis installé à la main selon la décision), sans silence
- [ ] Installation neuve prouvée en réel sur un Mac sans fichier de clé : verdict VERT, y compris le préflight en pod (et, si possible, sur un Mac sans oMLX)
- [ ] Plus aucune copie de la clé en clair en dehors de `~/.omlx/` : la procédure de sauvegarde avant désinstallation ne passe plus par `/tmp`, ou est remplacée
- [ ] Les workers ne reçoivent plus la clé principale d'oMLX si oMLX permet une clé de moindre droit ; sinon la limite est documentée avec sa raison
- [ ] La clé ne s'affiche jamais dans une sortie d'agent ni dans un journal, y compris dans un message d'erreur de diagnostic
- [ ] Documentation à jour (installation, désinstallation, règles de sécurité) et `bin/check_all.sh` vert
