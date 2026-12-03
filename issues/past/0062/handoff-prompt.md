# Reprendre la supervision d’MCA-62

## Lot D vert et lots E et F prêts, le 19 novembre à 14 h 53

Le contrôle complet est vert sur l’arbre fusionné : fusion d’essai dans main de la tête `a31010ec` corrigée par `color-test.patch`, empreinte hors du dossier des issues `7d2673e0ab8e8d7e936bb323ff89c4c599f294e686af907f37cc2498a6cc6647`. Les trois échecs du premier passage sont expliqués dans la dernière entrée de supervision de `comments.md`. Rien n’est encore publié sur la branche ni fusionné.

Il reste à donner à un exécuteur le prompt de `supervision.md` §6 : il applique la correction du test sur la branche, fusionne dans main si l’empreinte est la même, puis clôt le ticket. Le superviseur rejoue ensuite les cinq contrôles de `supervision.md` §7. La fusion et la clôture sont couvertes par l’accord du 19 novembre à 14 h. Restent sur demande explicite de l’utilisateur : la suppression de la branche, le retrait du banc clone-mca62 et la mise à jour du cache d’images de l’atelier. Le défaut de bail de MCA GitOps, hors du ticket, attend sa décision.

## Lot D du 19 novembre à 14 h 13

Sur MacStudio1, le contrôle complet au SHA MCA `a31010ec23d4c2c4006e9bba983be09f04123ed6` a rendu 1. Les six critères fonctionnels sont cochés. Les trois contrôles en échec, le test ignoré, la commande, le journal et la correction de test proposée figurent à la fin de `comments.md`. Le test SIGTERM a réussi en diagnostic isolé. Le banc reste arrêté en Pause.

Reprendre au diagnostic du lot D. La correction du test de couleur et la validation du nouveau SHA ont été soumises à l’utilisateur. La fusion et la clôture sont autorisées une fois le contrôle complet vert. Les sections suivantes conservent la passation de recette antérieure.

## Point d’arrêt après correction de UI-2, le 19 novembre à 11 h 12

MCA-62 est ouverte et en cours. Le code est publié sur `mca-62-phase2-ui` à `a31010e`. Sur MacStudio1, les contrôles renforcés ont rejeté les anciens correctifs `1337a6b4` et `da1f7374`. Le formulaire de référence a passé le pipeline 27. La PR humaine 11 a été réparée en deux tentatives, la PR indépendante 12 en une seule. Le Job `repair-demo-ui-12-5550fa636d1f` a rejoué mca-ui-test et publié `5b2f0ef0`. Les 14 étapes du pipeline 38 ont réussi. Sur le digest promu `sha256:c62a4ffc05a3137ce5186e36d1f8bccdde00dc542f249c7cbd6edfd8d204def0`, deux clics de même titre ont donné un POST chacun et deux lignes distinctes après rechargement. Les cinq inspections consécutives et UI-4 sont documentés dans les entrées précédentes de `comments.md`.

Le banc `/tmp/mca-62-banc` est conservé et arrêté en Pause. Le délai est de 1 800 secondes, le contrat temporaire retiré au main Forgejo `eb8706ac2fbd2d8749035f363b1f1f043fa6f1c9`. Le disque, les PR et les paquets de preuves sont conservés. L’arrêt demandé précède le lot D et son contrôle complet au SHA final. La fusion de la branche MCA attend un accord distinct.

## Passation antérieure, avant la reprise du pipeline 20


Ce document permet de reprendre la recette sur MacStudio1 au point de pause du 19 novembre 2026. Les preuves détaillées et les accords de l’utilisateur sont dans `comments.md`.

## Prompt à copier

> Reprends et orchestre l’exécution et la supervision d’MCA-62. Lis sur main la dernière entrée de `issues/present/0062/comments.md` et ce document. Reprends les accords consignés pour le ticket et le banc conservé `/tmp/mca-62-banc` sur MacStudio1. Les images de `7d97858` sont déployées. Le Quick Start, la gouvernance sur les deux plateformes, UI-1 et UI-3 sont prouvés. Reprends UI-2 sur la PR Forgejo ci-admin/demo-ui n° 7 depuis le dernier rapport consigné, puis complète les cinq inspections consécutives et UI-4. Préserve les historiques et les preuves. Publie le suivi sur main et tout changement de code autorisé sur mca-62-phase2-ui. Arrête-toi quand le travail précédent est prêt, avant le lot D et son `bin/check_all.sh`. Laisse le ticket ouvert. La fusion MCA requiert un accord distinct.

## Banc et reprise

- Utiliser le clone d’installation `/tmp/mca-62-banc`, le contexte `clone-mca62-context` et les hôtes privés de `.local/fast.env`. Les deux plateformes historiques de MacStudio1 restent arrêtées. Le pair éphémère a déjà été retiré. Les règles de santé et de propriété du banc restent applicables.
- Au redémarrage, relire le reçu dans `.local/state/platform-installation.json` et l’état dans `.local/state/mca-etat.json`. Relever le diagnostic, démarrer Apple Container et oMLX puis lancer `bin/platform_mca.sh start` depuis le banc. Vérifier les deux nœuds Ready, la passerelle privée et `bin/acceptance_mca.sh ui-activate-ci --check`. Lire l’état de la PR et de Woodpecker avant `bin/platform_mca.sh production` qui libère les pipelines retenus.
- Les deux images déployées sont ui-runner `src-059dcccbd89892d1` et repair-node `src-9825b390a190d80f`. Les deux manifestes ARM64 ont été vérifiés sur chacun des nœuds. Le contrat de demo-ui est actif. La PR 4 d’infra-gitops l’a activé au SHA `4c05c297fbe9f72db0fc3932b07580f6e8c9ff15`, avec application du main `03507b6e4d4e8c9247eab06c0da8e530e3fba5ca`. Conserver le SHA d’activation pour son retrait en fin de campagne. Le délai initial est de 1 800 s.
- Conserver le dépôt Forgejo de demo-ui. Un reset de recette effacerait ses données. Les opérations de cette session et les paquets relus sont aussi repérables dans `.local/state/mca62-resume-*` sur le banc. Les paquets de preuve sont dans le registre générique Forgejo, propriétaire mca-controller, paquet mca-evidence-demo-ui. Le dépôt demo-ui de Woodpecker porte le numéro 6.

## Résultats acquis

- UI-3. PR 2, même historique, candidat `3d9f885e`. Les trois Jobs du pipeline 5 ont rendu no_patch. Le pipeline 6 a pour parent le pipeline 5. La nouvelle préproduction a été promue au digest `sha256:f33a958978c8305c5d98c83ec47c0942311f9da820e10561518593365ba1fcb4`. Forgejo confirme la fusion, l’étiquette mca-degraded et le commentaire 45.
- UI-1. PR 4, pipeline 8, SHA `b64f9fad`. Les 14 étapes ont réussi. Le rapport et les trois PNG ont été relus dans Forgejo. Une réplique du digest `sha256:8f66aa078e877c6b325e55b56167e6b477cb72f95d9342c2a5f8197582b6b2da` a répondu HTTP 200 sur /health.
- UI-2. La PR 5 du pipeline 11 a échoué sur deux lignes pour un clic avec 10 tests Node verts. Le premier Job a proposé `1337a6b4` après son rejeu local. Une accolade en commentaire rend ce script invalide. Le HTML natif masque alors le défaut aux tests de comptage. Le pipeline 14 a détecté l’erreur de console à l’inspection IA et la PR 5 a fini en escalade. Une sonde Chromium jetable a confirmé le défaut. La revue automatique a refusé la publication d’un test permanent et de sa documentation faute d’accord explicite pour cet ajout. La branche MCA est restée à `7d97858`.
- Le second candidat de double soumission est sur la PR 7, SHA initial `f603db1629439e587b5e9f39e7f0b7ba6161f76b`, parent nominal `b64f9fad`. Son app.js est identique au candidat initial de la PR 5. Le pipeline 17 a reproduit 10 tests Node verts et deux lignes pour une attendue. Le premier Job est `repair-demo-ui-7-f0271b1690d8`, image UI corrigée, limite 3Gi. Son résultat au point d’arrêt figure à la fin de ce document.

## Contrôles restant à prouver

Pour UI-2, corréler le verdict du premier Job de la série, le rejeu de mca-ui-test, le commit effectivement publié et son diff, les 14 étapes puis la promotion du SHA corrigé. Vérifier la syntaxe du gestionnaire réellement servi. Le passage du test de comptage seul ne suffit pas. Conserver les séries échouées dans le bilan.

Pour les cinq inspections, la campagne compte déjà trois Jobs successifs de Qwen3.5-9B-MLX-4bit dont le contrôleur a consommé le rapport. Leurs paquets contiennent chacun le rapport et les trois PNG relus par taille et SHA-256. Ces trois résultats portent sur la réception des rapports. Seule la première inspection a eu un verdict favorable du contrôleur.

| PR / pipeline | SHA du candidat | Job UI | Digest inspecté | Décision |
| --- | --- | --- | --- | --- |
| 4 / 8 | b64f9fadac4796e4ba2c4428e2163b5080155314 | ui-demo-ui-4-98e8752ab519 | sha256:8f66aa078e877c6b325e55b56167e6b477cb72f95d9342c2a5f8197582b6b2da | pass |
| 5 / 14 | 1337a6b4f4284b71029bef6b444ef42aa0244e8b | ui-demo-ui-5-10a9904ce235 | sha256:8349a2ab8479792aa390d83004ed968a257cb92f8f0ea9061bc3902d906a3125 | erreur de syntaxe et HTTP 400 dans la console |
| 6 / 15 | aa521b1ef38af2d36088a0367ab5af57c8253796 | ui-demo-ui-6-52458bd75164 | sha256:f30471a43de1549492aa282cf2af32781e56582600573ab731b2b1939a006723 | HTTP 400 sur la soumission vide, PR périodique Renovate |

Suivre les Jobs par ordre réel, compléter avec les PR humaines inspection-N si nécessaire et recouper toute mention de rapport absent avec les rapports reçus. Le contrôleur peut recevoir un rapport et en rejeter le contenu.

Pour UI-4, attendre une fenêtre sans autre travail en cours. Utiliser `ui-governance shorten`, conserver le SHA de la PR de raccourcissement et le digest de production. Ouvrir le candidat inconclusive. Vérifier Playwright vert, préflight oMLX, rapport reçu avec le délai dépassé et journeys vide, escalade, PR ouverte et digest de production maintenu. Restaurer immédiatement le délai via `ui-governance restore SHA`, même si la preuve échoue. Consigner les résultats et effectuer la remise en état prévue avant le point d’arrêt demandé.

## Point précis de reprise de la PR 7

Pendant la Pause, le premier Job a terminé. À 08:20:11 UTC son journal indique le rejeu local de mca-ui-test. À 08:20:15 le contrôleur a accepté le rapport avec HTTP 200 et a publié `da1f737466f075c2187a0d9fc73b49b3bb3559d8`, enfant direct de `f603db1629439e587b5e9f39e7f0b7ba6161f76b`. Forgejo confirme la PR ouverte à ce SHA. Le contrôleur indique awaiting-ci, attempts=1, rapport consommé et un seul fix_sha. La Pause retient les pipelines Woodpecker 19 (push) et **20 (pull_request)**.

La prochaine action est de reprendre le pipeline 20 au SHA déjà publié. Le diff touche uniquement `lib.js`. Il ignore côté serveur tout nouvel ajout dont le titre existe déjà. Le gestionnaire de double soumission dans `app.js` reste celui du candidat. Vérifier le nombre de POST après un clic et le comportement de deux ajouts volontaires de même titre. Cette déduplication peut masquer le double POST et changer le comportement des ajouts légitimes. Le rejeu local a permis la publication mais la réparation fonctionnelle, le pipeline et la promotion restent à vérifier. Conserver cette distinction même si le comptage des lignes passe.

Le dernier contrôle de clone-mca62 après arrêt donne `arretee=true`, `dernier_etat=pause`, `demarrage_inacheve=false`. Zéro Job actif avant l’arrêt. L’inventaire kiac a confirmé les trois clusters à zéro nœud actif. oMLX et le moteur Apple sont arrêtés et le contexte du Mac est rétabli à `mca-studio-context`. Les données et la PR 7 sont conservées. Le contrôle final du lot D reste réservé.
