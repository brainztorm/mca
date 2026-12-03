# Conception — une plateforme complète pour chaque clone

Ce document pose les questions que soulève l'issue, avec leurs options et leurs effets, au format d'arbitrage (skill `user-arbitration`). Les faits et les mesures sont dans `research.md`. Contraintes de l'utilisateur et de la mission : une plateforme complète par clone (« niveau 2 », jamais « deux main » sur une seule plateforme) ; la saturation du Mac n'est pas un critère ; **la solution ne doit exiger aucune modification de `/etc/hosts` ni `sudo` pour être prouvée** (l'accès par le navigateur à une plateforme de clone peut rester une étape manuelle documentée, hors preuve) ; règle n° 4 (preuve de concept : la solution la plus simple). Les recommandations sont celles retenues pour la mission, au titre de l'accord délégué cité dans le fil.

## Question 1 — Comment un clone reçoit-il sa propre plateforme (nom, contexte, fichiers) ?

**Situation actuelle.** Un clone sans `.local/fast.env` vise `mca-cluster`, appartenant à un autre dossier : toute commande qui agit est refusée, code 2. Pour qu'un clone ait sa plateforme, quelqu'un écrit à la main un `fast.env` de quatre lignes (`research.md` §1, §2).

**Question et pourquoi c'est à l'utilisateur.** Faut-il garder cette écriture à la main, ou une commande du projet la fait-elle ? Critère : exploitation (qui doit savoir quoi pour qu'un développeur ait sa plateforme).

**Options.**
- **1.1 — Garder l'écriture à la main, la documenter.** *Ce qui se passe* : rien de nouveau dans le code. *Développeurs* : chacun choisit un nom, risque de choisir deux noms dont l'un commence par l'autre suivi d'un tiret, ou d'oublier de rendre privé le fichier de clé. *Administrateur* : aucun outil ne vérifie. *Coût* : nul ; réversible.
- **1.2 — Une commande `--init-clone` du Day-0 qui écrit l'identité du clone.** *Ce qui se passe* : `bin/mca-init-day0-kiac_mca.sh --init-clone [NOM]` écrit `.local/fast.env` (nom, contexte, fichier d'hôtes privé, **fichier de clé privé**), refuse s'il existe déjà ou si ce dossier est celui d'une plateforme déjà installée, dérive un nom sûr du dossier si aucun nom n'est donné (`clone-<dossier>-<4 signes>`, jamais le début d'un autre nom suivi d'un tiret), copie sur demande le cache d'images d'un autre dossier (`--cache-from`), puis affiche les commandes suivantes. *Développeurs* : une commande, puis l'installation. *Administrateur* : le contrôle (question 5) lit ce qu'elle a écrit. *Coût* : environ 80 lignes et leurs tests ; réversible (le fichier se supprime).
- **1.3 — Faire dériver l'identité automatiquement par toutes les commandes.** *Ce qui se passe* : sans `fast.env`, un dossier autre que le propriétaire choisirait seul un nom. *Risque* : une commande de lecture ou une faute de frappe créerait une plateforme ; contraire à la règle « rien d'implicite ». Écartée.

**Si l'utilisateur ne décide pas.** 1.1.

**Recommandation : 1.2.** Elle supprime les deux erreurs réelles (préfixe de nom, clé partagée) sans rien rendre implicite ; la création de la plateforme reste un geste explicite (installation).

**Tâches bloquées / libres.** Bloque : le contrôle (question 5) et la preuve. Libre : les manuels.

*Détails techniques pour l'agent.* Mode `init-clone` du Day-0 (dans la table `case` des options, hors garde de propriété car il ne touche aucune plateforme) ; écrit `export CLUSTER_NAME=… KUBE_CONTEXT=… MCA_MAC_HOSTS_FILE=<dossier>/.local/hosts OMLX_API_KEY_FILE=<dossier>/.local/omlx.key` avec `umask 077` ; copie la clé de `OMLX_API_KEY_FILE` du Mac par `cp -p` si ce fichier existe (jamais lue ni affichée, aucune valeur inventée), sinon laisse le fichier absent et le dit ; `--cache-from DIR` : `cp -cR DIR/.local/offline-images .local/offline-images` (clone APFS, 0 octet).

## Question 2 — Comment les noms `forgejo.local`… se résolvent-ils quand il y a plusieurs plateformes ?

**Situation actuelle.** Les noms sont des constantes. Les scripts joignent chaque plateforme par l'adresse de son Traefik (`curl --resolve`), les pods par le CoreDNS de leur cluster ; seul le navigateur lit `/etc/hosts`, qui mène aujourd'hui les quatre noms à `mca-cluster` (`research.md` §2).

**Question.** Garde-t-on les mêmes noms partout, ou donne-t-on à chaque clone ses propres noms ?

**Options.**
- **2.1 — Mêmes noms partout, résolus plateforme par plateforme ; le navigateur n'en voit qu'une à la fois.** *Ce qui se passe* : rien ne change dans le code ni dans le contenu GitOps. Pour ouvrir une plateforme de clone dans le navigateur, le développeur lance une commande qui remet `/etc/hosts` sur l'adresse de cette plateforme (`--update-hosts` existe déjà, mot de passe du Mac). *Développeurs* : une commande à lancer pour changer de plateforme dans le navigateur. *Administrateur* : aucune. *Coût* : nul ; réversible.
- **2.2 — Des noms propres à chaque clone (`forgejo-<clone>.local`).** *Ce qui se passe* : les quatre constantes deviennent des variables ; 21 fichiers hors tests, le contenu GitOps poussé (images `forgejo.local/...`, ApplicationSets, ressources), 155 fichiers de tests et la configuration des nœuds changent. *Développeurs* : plusieurs plateformes ouvertes ensemble dans le navigateur, mais chaque nom demande une ligne d'hôtes. *Coût* : élevé (plusieurs jours), risque de régression sur la plateforme existante ; réversible difficilement.
- **2.3 — Un fichier d'hôtes privé seul, aucun accès navigateur.** *Ce qui se passe* : le clone fonctionne pour les scripts et la recette ; le navigateur ne le voit pas. *Coût* : nul, mais retire l'accès humain.

**Si l'utilisateur ne décide pas.** 2.1 (c'est l'état actuel).

**Recommandation : 2.1.** Elle respecte la contrainte (aucun `/etc/hosts` ni `sudo` pour la preuve : les scripts ne s'en servent pas) et laisse l'accès navigateur en étape manuelle documentée, comme l'autorise la mission. La commande exacte est affichée par `--init-clone` et dans le manuel.

**Tâches bloquées / libres.** Aucune.

*Détails techniques pour l'agent.* Rien dans le code. La commande à documenter : `MCA_MAC_HOSTS_FILE=/etc/hosts bin/mca-init-day0-kiac_mca.sh --update-hosts` lancée depuis le clone (hors preuve).

## Question 3 — Quelles images pour quel clone ?

**Situation actuelle.** Le moteur d'images est commun au Mac ; les images construites par MCA portent l'étiquette `src-<empreinte des sources>`, plus une étiquette `v1` commune à tout le Mac. Le Day-0 refuse un cache dont les images ne correspondent pas aux sources du dossier (mesuré aujourd'hui, `research.md` §2).

**Question.** Où vit le cache d'images d'un clone ?

**Options.**
- **3.1 — Un cache par clone, copié par clone APFS d'un dossier voisin, reconstruit par le script 1 si les sources du clone diffèrent.** *Ce qui se passe* : `--init-clone --cache-from DIR` copie sans coût de disque (mesuré : 70 Gi libres avant et après 2 × 4,2 Go) ; si le clone exécute un autre code que la source du cache, le Day-0 le dit et le développeur lance le script 1 dans son clone. *Développeurs* : le cache suit leur code. *Administrateur* : ne partage rien, ne casse rien. *Coût* : faible ; réversible.
- **3.2 — Un cache commun du Mac pour tous les clones.** *Risque* : deux clones à des sources différentes se disputent les mêmes fichiers ; c'est exactement la panne du 09/11/2026. Écartée.
- **3.3 — Supprimer l'étiquette `v1`.** Hors périmètre : les tests s'en servent ; la sélection ambiguë se règle en épinglant l'image (déjà prévu).

**Si l'utilisateur ne décide pas.** 3.1 est déjà le seul comportement qui marche.

**Recommandation : 3.1.**

**Tâches bloquées / libres.** Aucune.

*Détails techniques pour l'agent.* Pas de code hors `--init-clone --cache-from` ; documentation.

## Question 4 — Comment un clone partage-t-il oMLX ?

**Situation actuelle.** `OMLX_BASE_URL` et le fichier de clé sont ceux de `config/mca.env`, donc communs ; le retrait d'une plateforme **efface** le fichier de clé qu'elle déclare (`research.md` §2, « Retrait »). L'indisponibilité d'oMLX est traitée par MCA-371.

**Question.** Le clone lit-il le fichier de clé du Mac, ou garde-t-il sa copie ?

**Options.**
- **4.1 — Une copie privée de la clé par clone, même serveur d'IA.** *Ce qui se passe* : `--init-clone` copie `~/.omlx/api_key` dans `.local/omlx.key` du clone (jamais affichée) ; le retrait du clone efface sa copie, jamais la clé du Mac. *Développeurs* : partagent oMLX sans rien faire. *Administrateur* : un changement de clé se répercute par un nouveau `--init-clone`/une copie. *Coût* : nul de plus ; réversible.
- **4.2 — Le fichier du Mac directement.** *Risque* : retirer un clone effacerait la clé de tout le Mac. Écartée.
- **4.3 — Un oMLX par clone.** Hors périmètre (le serveur est unique par décision de l'utilisateur).

**Si l'utilisateur ne décide pas.** 4.2 serait le défaut actuel : danger réel.

**Recommandation : 4.1.** Pour la preuve de la mission, aucune clé réelle n'est copiée ni lue : les clones d'essai reçoivent une clé jetable écrite par l'agent ; oMLX y est donc « refusé » ou « arrêté », ce qu'MCA-371 range en « non joué ».

**Tâches bloquées / libres.** Dépend d'MCA-371 (traité).

*Détails techniques pour l'agent.* Voir question 1.

## Question 5 — Quel contrôle dit que deux plateformes du Mac se gênent ?

**Situation actuelle.** Aucun (`research.md` §1).

**Question.** Où vit le contrôle et que contrôle-t-il ?

**Options.**
- **5.1 — Un mode `--platforms-check` du Day-0 (go/no-go) et un contrôle de plus dans `--verify`.** *Ce qui se passe* : lit les plateformes du Mac (`kiac get clusters`, contextes `kubectl`, ConfigMap `mca-installation` de chacune, adresses du Traefik) sans rien modifier, et rend `PLATEFORMES : GO` ou `PLATEFORMES : NO-GO (N écarts)` avec la liste. Cinq contrôles : (1) aucun nom de plateforme n'est le début d'un autre nom suivi d'un tiret ; (2) le contexte de cette plateforme existe, est unique et vise un de ses nœuds ; (3) deux plateformes en marche n'ont pas la même adresse de Traefik ; (4) un dossier ne porte qu'une plateforme (deux ConfigMaps `mca-installation` ne citent pas le même dossier) ; (5) les fichiers privés (`hosts`, clé) de ce dossier ne sont pas ceux d'un autre. Les noms résolus par `/etc/hosts` sont indiqués (information : quelle plateforme voit le navigateur). *Développeurs* : un verdict clair avant d'installer un clone. *Administrateur* : le même verdict dans `--verify`. *Coût* : environ 120 lignes et leurs tests ; réversible.
- **5.2 — Un outil à part dans `code/mca/tools/`**, comme `bench_check.sh`. *Administrateur* : à penser à lancer ; pas dans `--verify`. *Coût* : comparable.
- **5.3 — Rien.** Le conflit se découvre à l'usage.

**Si l'utilisateur ne décide pas.** 5.3.

**Recommandation : 5.1.** C'est ce que demande l'issue (« `--verify` ou essai à blanc ») et ce que la règle d'exploitation d'`AGENTS.md` §6.9 exige (« contrôle automatique et verdict go/no-go »).

**Tâches bloquées / libres.** Bloque : la preuve. 

*Détails techniques pour l'agent.* Fonction `platforms_check` du Day-0, appelée par le mode `platforms-check` (qui ne démarre aucun cluster et ne demande aucune propriété) et par `--verify` (une ligne « TESTÉ » ou « ÉCHEC »). Plateformes lues : `kiac get clusters`, contextes `kubectl config get-contexts -o name` finissant par `-context` dont le cluster est connu de kiac, `kubectl --context C -n mca-system get cm mca-installation` et `-n kiac-gateway get svc traefik`, chacun avec `--request-timeout=5s`. Une plateforme arrêtée ou injoignable est signalée (information) et ne compte pas comme écart.

## Question 6 — Comment retire-t-on un clone sans toucher aux autres ?

**Situation actuelle.** `bin/teardown_mca.sh`, lancé depuis le clone avec son `fast.env`, vise `CLUSTER_NAME` du clone et ses fichiers privés (MCA-364).

**Question.** Faut-il une commande de plus ?

**Options.**
- **6.1 — Le retrait existant (`CONFIRM_DESTROY=<nom> bin/teardown_mca.sh`), depuis le clone.** *Ce qui se passe* : le cluster du clone et ses données sont supprimés, son fichier d'hôtes privé et sa clé privée effacés ; les autres plateformes ne sont pas visées. *Coût* : nul ; aucun code. La preuve réelle le montre.
- **6.2 — Une commande de retrait propre aux clones.** Aucune lacune à combler tant que 6.1 passe la preuve.

**Si l'utilisateur ne décide pas.** 6.1.

**Recommandation : 6.1.**

## Récapitulatif des choix retenus

| Question | Option retenue |
|---|---|
| 1. Identité d'un clone | 1.2 : `--init-clone` du Day-0 |
| 2. Résolution des noms | 2.1 : mêmes noms, résolus par plateforme ; navigateur : une plateforme à la fois, commande manuelle documentée |
| 3. Images | 3.1 : un cache par clone, copie APFS, script 1 si les sources diffèrent |
| 4. oMLX | 4.1 : même serveur, copie privée de la clé par clone (aucune clé réelle lue pour la preuve) |
| 5. Contrôle go/no-go | 5.1 : `--platforms-check` et une ligne dans `--verify` |
| 6. Retrait | 6.1 : le retrait existant depuis le clone, aucune commande de plus |
