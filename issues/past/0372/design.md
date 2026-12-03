Ce document pose la seule décision encore ouverte autour d'MCA-372 : faut-il, une fois le ticket clos, faire passer son correctif dans le dossier `mca` avant le lot 9 d'MCA-350.

# Arbitrage d'MCA-372

## Question 1 : une fois MCA-372 clos, son correctif passe-t-il dans le dossier `mca` avant le lot 9 d'MCA-350 ?

### Situation actuelle

- Le correctif d'MCA-372 n'existe que sur sa branche, `mca-372-demarrage-inacheve` (tête `9da81f6`). Cette branche contient déjà tout `mca-350-reseau-local` (fusion `1fb45a1` du lot 1 : `git merge-base --is-ancestor banc-local/mca-350-reseau-local banc-local/mca-372-demarrage-inacheve` → vrai). En sens inverse, il manque à `mca-350-reseau-local` les commits d'MCA-372 : `git log --oneline HEAD..banc-local/mca-372-demarrage-inacheve`, lancé dans le dossier `mca`, en donne 14, dont les deux commits de code du lot 2.
- Le dossier `mca`, d'où l'on pilote `mca-cluster` et d'où partira le lot 9 d'MCA-350, est sur `mca-350-reseau-local` au commit `a367a4d` : sans le correctif.
- Le lot 9 change les adresses entre les deux Mac (câble) et passe donc par la mise à jour de `/etc/hosts`. C'est exactement la situation du 10/11/2026 : un démarrage arrêté sur le mot de passe du Mac a laissé une marque invisible, et un `--verify` a redaté la Pause 23 heures plus tard (fil d'MCA-350, entrée du 11/11/2026 à 14 h 24).
- La plateforme de test MCA GitOps de ce Mac (`test-gitops-1-mca-cluster`) n'est réutilisée que si les sources du dossier n'ont pas changé. L'empreinte compare `bin/`, `code/` (hors tests), `config/` et `docs/manuals/commands/all-commands.md` (`code/mca/acceptance/gitops.sh`, fonctions `included` et `fingerprint`). Le lot 2 d'MCA-372 change `bin/` et `all-commands.md` : la plateforme de test serait dite « incompatible », comme après la fusion d'MCA-371 (fil d'MCA-350), et la recette la recréerait.

### Pourquoi c'est à l'utilisateur de décider

Faire avancer `mca-350-reseau-local` jusqu'à la tête d'MCA-372 est une fusion, même sans conflit possible : aucune fusion sans son accord (`AGENTS.md` §1). Elle coûte aussi du temps machine (recréation de la plateforme de test) et change le point de départ du lot 9.

### Option 1.1 : oui, juste après la clôture, dans la même session

- *Ce qui se passe* : la branche d'MCA-350 avance jusqu'au commit d'MCA-372 (avance simple, aucun contenu à réconcilier), le dossier `mca` la suit, puis la recette MCA GitOps recrée la plateforme de test et rejoue ses six preuves. `mca-cluster` reste en Pause, à la même date. Le lot 9 part ensuite avec le correctif : si un démarrage s'arrête sur le mot de passe du Mac, `status` le dit et donne la commande pour le finir, et un démarrage rejoué sans raison ne change plus la date de la Pause.
- *Pour les développeurs* : rien ne change dans la façon d'ouvrir des PR. La branche d'MCA-350 porte un ticket de plus quand elle sera fusionnée dans `main`, ce qu'elle aurait porté de toute façon si MCA-372 y est fusionné.
- *Pour l'administrateur* : environ 11 minutes de recréation de la plateforme de test (`docs/manuals/commands/all-commands.md`, « Deux recettes rapides »), puis environ 5 minutes de recette (4 min 28 s et 4 min 38 s au fil d'MCA-310). Aucun geste de sa part : ni mot de passe, ni `/etc/hosts`, ni oMLX. Aucune indisponibilité : `mca-cluster` n'est pas redémarrée.
- *Pour les applications qui passent dans la chaîne* : rien. Aucune image ni aucun manifeste ne change, et seuls les scripts de pilotage du Mac évoluent.
- *Coût et réversibilité* : une session d'environ 30 minutes, sans geste humain. Le retour en arrière se ferait par des commits d'annulation sur la branche d'MCA-350, puis une nouvelle recréation de la plateforme de test. Jamais par réécriture d'historique.

### Option 1.2 : non, le correctif reste sur sa branche jusqu'aux fusions

- *Ce qui se passe* : rien ne bouge après la clôture. Le lot 9 part de `a367a4d`, sans le correctif. Si un démarrage s'y arrête sur le mot de passe du Mac, la marque reste à nouveau invisible, et une commande lancée plus tard peut redater la Pause. Le contournement connu consiste à relancer `bin/platform_mca.sh start` après chaque `--update-hosts`.
- *Pour les développeurs* : rien.
- *Pour l'administrateur* : aucune attente maintenant. Pendant le lot 9, le contournement est à appliquer à la main.
- *Pour les applications qui passent dans la chaîne* : rien.
- *Coût et réversibilité* : aucun coût. On peut choisir 1.1 plus tard, au même prix.

### Si l'utilisateur ne décide pas

C'est l'option 1.2 : la session de clôture s'arrête après le passage d'MCA-372 dans `past/`, et rien ne change dans le dossier `mca`.

### Recommandation

1.1 : le lot 9 est le prochain moment où le défaut peut se reproduire, et il est sur son chemin direct (changement d'adresses, `/etc/hosts`). Le coût est d'une demi-heure machine sans geste humain, avant un lot qui en demande plusieurs. Ce n'est qu'une recommandation, pas une décision.

### Tâches bloquées, tâches qui avancent

- Avancent sans réponse : la vérification des deux lots, le contrôle complet, la clôture d'MCA-372 (`supervision.md` §6).
- Attendent la réponse : la mise à jour du dossier `mca` et la recréation de la plateforme de test (`supervision.md` §6, complément 1.1). Le lot 9 d'MCA-350 peut partir dans les deux cas, mais sans le correctif avec 1.2.

*Détails techniques pour l'agent* : `git merge --ff-only banc-local/mca-372-demarrage-inacheve` dans le dossier `mca` (branche `mca-350-reseau-local`), puis `git push banc-local mca-350-reseau-local` (jamais `--force`) ; `bin/platform_mca.sh status --json | jq .demarrage_inacheve` → `false` ; `bin/console_mca.sh recette quick-start-gitops --fil --repondre-oui` → `Verdict : OK` ; en cas de refus de préparation, `CONFIRM_GITOPS_REMOVE=test-gitops-1-mca-cluster bin/acceptance_mca.sh gitops remove`, puis la recette une fois de plus. Pas de cycle court : aucune image ne change.
