---
title: "Arrêt des processus sous macOS : ne plus échouer quand le groupe ne contient que des processus terminés"
labels: [bug]
---
## Contexte
Défaut trouvé par MCA-389. Le correctif n'y est pas fait, parce que le code Python ne change pas dans ce ticket.

Le lanceur des tests d'interface (`mca-ui-test`, `code/mca/workers/mca_ui_test.py`, fonction `stop_group`) arrête à la fin le serveur de l'application et ses enfants. Il envoie d'abord un signal au groupe de processus, puis le sonde (`os.killpg(pid, 0)`) jusqu'à ce qu'il soit vide. Sous macOS, quand le groupe ne contient plus que des processus terminés non récoltés, le système répond « opération non permise » (EPERM) au lieu de « processus introuvable ». Le code n'intercepte que le second cas : le lanceur sort en 1 avec une trace au lieu de rendre 0, 70 ou le code de Playwright.

Le défaut est assez reproduit : il ne faut plus le constater, il faut concevoir le correctif. Sur une copie isolée de la boucle d'arrêt, il se produit 222 fois sur 300 sous macOS avec `exec sleep 30`, et 13 fois sur 100 avec le serveur HTTP du banc de contrat. Sous Linux, dans un conteneur jetable de l'image `mca-repair-node`, il ne se produit pas une fois sur 300. Il s'est montré deux fois dans le banc de contrat d'MCA-389 (C-068, code 1 au lieu de 70). Mesures : `check-tests.md` d'MCA-389, §9.1 point 6 et §9.4.

Ce qui est touché : le worker réel tourne dans le cluster, sous Linux, donc la plateforme n'est pas atteinte. Le défaut touche le code joué sur le Mac : le banc de contrat d'MCA-389, qui l'excuse aujourd'hui pour la seule cible Python, et toute exécution locale du lanceur.

Précédent : MCA-401 a corrigé le même motif dans `code/mca/workers/run_repair.py` (commit `cad55dfb`), en interceptant `PermissionError` avec `ProcessLookupError`. Le même soin existe déjà dans `code/mca/tools/diagnostic_helper.py` (EPERM accepté seulement après la sortie du chef du groupe), `code/mca/tools/lancer_controles.py` et `code/mca/console/execution.py`.

Sites encore exposés, relevés dans le code sans mesure : `code/mca/console/releve.py` (`_signaler`, joué par la console sur le Mac) et le dernier `killpg` du nettoyage de `code/mca/acceptance/gitops_prepare.py`. Les arrêts de `code/mca/acceptance/ui_quickstart.py` et `code/mca/acceptance/gitops_lan.py` ne visent le groupe que tant que son chef vit, ce qui exclut ce cas, à confirmer à la conception.

Points à trancher à la conception. Dans `stop_group`, EPERM pendant la sonde signifie que le groupe est fini : il ne doit pas être traité comme une erreur, ni compter comme un groupe encore vivant pendant les deux secondes d'attente. Un vrai refus d'autorisation sur un processus vivant doit rester visible, comme dans `diagnostic_helper.py`. Comme le défaut se produit au hasard, le test doit le reproduire de façon déterministe.

Conséquence sur la plateforme : `mca_ui_test.py` est copié dans l'image `ui-runner` (`code/images/Dockerfile.ui-runner`). La vérification de la plateforme exige que les images en service correspondent au code du dossier : après la fusion, l'image se reconstruit et la plateforme de test s'aligne (skill `controller-short-cycle`), sinon `--verify` échoue.

Lien avec MCA-389 : son banc est figé sur la référence `4bfb5b11`. Faire avancer cette référence et retirer l'excuse de ce défaut appartient à MCA-389, une fois le correctif sur `main`.

Ampleur estimée : facile, environ une demi-journée d'agent. Le correctif suit celui d'MCA-401. L'essentiel du temps va au test déterministe, à la reconstruction de l'image `ui-runner` avec l'alignement de la plateforme de test, et au contrôle complet.

## Attendu
- [x] Sous macOS, quand le groupe ne contient plus que des processus terminés, `mca-ui-test` rend le même code que sous Linux (0, 70 ou celui de Playwright), sans trace.
- [x] Chaque autre arrêt de groupe du code Python qui peut viser un groupe fini est corrigé de la même façon, ou son innocuité est prouvée et écrite au fil.
- [x] Un refus d'autorisation sur un processus encore vivant reste signalé, sans être avalé, y compris dans `run_repair.py`, `lancer_controles.py` et `console/execution.py` (réponse 1.2 de l'utilisateur).
- [x] Pour chaque site corrigé, un test automatique déterministe échoue sur l'ancien code et réussit sur le nouveau.
- [x] Les images `ui-runner` et `repair-node` sont reconstruites, et la plateforme de test les fait tourner : `bin/mca-init-day0-kiac_mca.sh --verify` rend EXIT=0.
- [x] MacStudio3, clone de MacStudio1, est un Mac distinct dans MCA : la table du réseau local lui donne sa propre plateforme, et l'entrée de MacStudio1 est inchangée (consigne de l'utilisateur du 25/11/2026).
- [x] `bin/check_all.sh` est vert.
- [x] Le fil d'MCA-389 donne le commit du correctif sur `main`, pour que la référence de son banc avance et que son excuse de ce défaut soit retirée.
