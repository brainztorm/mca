Ce document conserve les preuves de la réunion des cinq livraisons, sans intégration d’MCA-354.

## Sources

Base main : 71d955e. Parents à intégrer : MCA-253 0e796dc, MCA-273 724e015, MCA-287 26fa5c1, MCA-288 b65a72c et MCA-358 9b48767. Les fichiers propres à chaque livraison ont été comparés octet par octet à leur version de branche : tous identiques ; seuls le lanceur et les documents communs ont été combinés. Aucun fichier de code supplémentaire écrit pour contourner un test.

## Vérifications

- Contrôle des règles avant la campagne : CONFORMES.
- git diff --check et git diff --cached --check : aucune erreur après résolution.
- Contrôle complet : EXIT=0, journal /tmp/mca360-check.YqP8Qt, MCA_CHECK_PROCESSUS=4 ; 1 277 tests Python en 126,897 s, un saut, puis 292 tests d’écran en 330,120 s, OK. Toutes les suites shell et les contrôles statiques sont verts. Dernière ligne : TOUS LES CONTRÔLES SONT VERTS.
- main et MCA-354 restent à leurs têtes initiales 71d955e et 6c82d9c ; aucune commande de publication ou de fusion ne cible MCA-354.

## Fichiers intégrés et raison

Les déplacements de suivi proviennent des commits déjà publiés des cinq tickets ; ils ne constituent pas une réécriture de leurs dossiers archivés.

| Chemin | État | Raison |
|---|---|---|
| `README.md` | M | Prérequis du test YAML réel, repris d’MCA-288. |
| `bin/check_all.sh` | M | Union des contrôles ajoutés par MCA-273, MCA-287 et MCA-288 ; résolution du conflit de liste sans perte de module. |
| `code/mca/workers/mca_worker_common.py` | M | Référence initiale du correctif IA, reprise d’MCA-273. |
| `code/mca/workers/run_repair.py` | M | Collecte du correctif IA depuis son commit initial, reprise d’MCA-273. |
| `code/tests/gitops_yaml_suite.py` | A | Cas internes exécutés avec le vrai PyYAML, repris d’MCA-288. |
| `code/tests/test_mca_controller.py` | M | Preuves de la décision de production, reprises d’MCA-253. |
| `code/tests/test_gitops_yaml.py` | A | Relais et prérequis du test YAML réel, repris d’MCA-288. |
| `code/tests/test_lancer_controles.py` | M | Détection des modules Python oubliés, reprise d’MCA-358. |
| `code/tests/test_repair_prompt.py` | M | Contrat du correctif IA, repris d’MCA-273. |
| `code/tests/test_run_repair.py` | A | Tests de collecte du correctif IA, repris d’MCA-273. |
| `code/tests/test_shell_inventory.py` | A | Inventaire des scripts soumis aux contrôles, repris d’MCA-287. |
| `docs/architecture/inventory.md` | M | Inventaire combiné des mécanismes et nouveaux tests. |
| `docs/manuals/commands/all-commands.md` | M | Commande et prérequis du test YAML réel, repris d’MCA-288. |
| `docs/manuals/developer/ai-repair.md` | M | Description du correctif IA fidèle à MCA-273. |
| `docs/testing/strategy.md` | M | Réunion des garanties et limites des cinq livraisons. |
| `issues/future/0253/comments.md` | D | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/future/0253/issue.md` | D | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/future/0273/comments.md` | D | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/future/0273/issue.md` | D | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/future/0287/comments.md` | D | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/future/0287/issue.md` | D | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/future/0288/comments.md` | D | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/future/0288/issue.md` | D | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0253/comments.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0253/design.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0253/issue.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0253/plan.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0253/research.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0253/supervision.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0253/validation.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0273/comments.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0273/design.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0273/issue.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0273/plan.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0273/research.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0273/supervision.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0273/validation.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0287/comments.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0287/design.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0287/issue.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0287/plan.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0287/research.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0287/supervision.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0287/validation.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0288/comments.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0288/design.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0288/issue.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0288/plan.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0288/research.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0288/supervision.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0288/validation.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0358/comments.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0358/design.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0358/issue.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0358/plan.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0358/research.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0358/supervision.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |
| `issues/past/0358/validation.md` | A | Suivi et preuves de la livraison d’origine, repris avec son historique ; ancien emplacement quitté lors du classement dans past. |

Les fichiers du présent dossier décrivent uniquement cette intégration : issue.md (contrat), plan.md (ordre), supervision.md (contrôles au premier plan), design.md (incertitude MCA-325), comments.md (accord et résultats), validation.md (preuves et inventaire).
