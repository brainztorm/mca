# Conception du garde-fou des scripts shell

Cette conception définit un contrôle de complétude des scripts soumis à la syntaxe et à shellcheck.

## Contrat

Créer un module autonome `code/tests/test_shell_inventory.py`, inscrit dans `MODULES_PYTHON`. Il compare les chemins `.sh` vivants suivis par Git sous `bin/` et `code/` à la déclaration réelle `SCRIPTS` de `bin/check_all.sh`. Les archives `legacy/`, les fichiers ignorés, les fichiers temporaires non suivis et les répertoires ne sont pas des scripts à contrôler. Aucun nom de script vivant n'est dispensé silencieusement. Les chemins sont traités sans découpage ambigu ; une déclaration illisible doit échouer explicitement.

Le garde-fou ne source jamais `check_all.sh` et ne lance jamais les scripts inventoriés. Il lit seulement l'index Git et la déclaration inerte. Si un script suivi manque actuellement, il est ajouté à `SCRIPTS` et ses avertissements éventuels sont examinés : seules les corrections minimales nécessaires au périmètre sont autorisées, jamais une neutralisation générale de shellcheck. Un script d'image est contrôlé statiquement, pas exécuté sur le Mac.

L'inscription à `SCRIPTS` garantit syntaxe et shellcheck. Elle ne prouve pas qu'un script de tests est exécuté : la documentation doit conserver cette distinction. Ce ticket ne refond pas l'ordonnanceur ni la liste `CONTROLES`.

## Preuves

Le garde-fou est appelé sur un vrai mini-dépôt Git sous `/tmp`, avec sa vraie déclaration. Cas : dépôt conforme ; nouveau script suivi oublié ; inscription rétablit le succès ; nouveau `code/tests/test_*.sh` oublié ; script ajouté à l'index avant premier commit ; archive et fichier ignoré/non suivi exclus ; chemin invalide ou déclaration absente refusés. Le message doit nommer le script manquant. Aucune copie de l'algorithme dans les assertions.

Une preuve de sensibilité modifie uniquement une fixture ou une copie jetable : suppression d'une inscription valide ou ajout d'un script suivi sans inscription = échec du vrai garde-fou ; version corrigée = succès. Le contrôle global l'exécute via le nouveau module obligatoire.

## Documentation et indépendance

`docs/testing/strategy.md` explique portée et inscription. `docs/architecture/inventory.md` reçoit le nouveau module si l'inventaire le demande. Aucun changement de règle générale, d'interface, de cluster ou de secrets. Les ajouts au lanceur sont localisés afin de faciliter la fusion ultérieure avec MCA-288 et MCA-354 ; le garde-fou doit accepter leurs scripts dès lors qu'ils sont correctement inscrits.
