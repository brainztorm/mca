# Supervision du 22/10/2026 — ce qui a été planifié et codé : oublis, points non vus, problèmes

> Revue de supervision demandée par l'utilisateur (« voir si rien n'a été oublié », 10 minutes). **Aucun code, script, configuration ni
> document existant n'a été modifié** : ce fichier est le seul écrit. Chaque constat porte sa preuve (fichier:ligne ou commande → résultat).
> Les corrections proposées ne sont **pas** des feux verts (règle n° 1 d'`AGENTS.md`) : rien ne sera fait sans votre accord explicite.

## 0. Résumé en cinq lignes
1. **Rien d'oublié dans le code livré** : tout ce que les plans annoncent (phases 3 à 5 de la console, T61, T64, T66 à T69) existe, est testé et
   documenté dans `ALL_COMMANDS.md` ; dépôt git propre ; aucune archive, aucun `__pycache__`, aucun bloc de recette suivi par git.
2. **Trois incohérences de documentation** dans les documents de suivi (en-tête du plan qui dit « aucun arbitrage ouvert » alors que D15 l'est ;
   dates d'en-tête périmées ; points ouverts du plan de réalisation de la console jamais refermés).
3. **Deux oublis de documentation** : la console n'est décrite **nulle part dans l'architecture** (`ARCHITECTURE_ET_DECISIONS.md` ne la cite
   qu'au registre D16/D17) et **le plan de recette de l'agent** (`AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md`) ignore la console alors qu'un
   mode (`--repondre-oui --json`) a été conçu pour lui.
4. **Quatre tâches en attente qui ne dépendent que de vous** et qu'aucun mécanisme ne rappelle : validation de la phase 5 (T65), T10/T38
   (campagne « Mise en service »), U5 (`--trim-nodes`), relecture de `CHOIX_A_REVOIR.md`.
5. **Un point de vigilance d'exploitation** (déjà consigné en T72, rappelé ici parce qu'il touche la console) : le contrôle de conformité peut
   échouer à tort dans de rares cas juste après un redémarrage du contrôleur, et c'est un prérequis du Quick Start joué depuis la console.

## 1. Ce qui a été vérifié et qui est conforme
| Contrôle | Résultat |
|---|---|
| `git status` | propre ; dernier commit `57ae55a` (incident réseau réglé) |
| `./check_all.sh` (lancé pendant la supervision) | voir §5 (résultat recopié en fin de supervision) |
| Fichiers de test Python de la console vs `check_all.sh` | les 11 modules `test_console_*` + `test_console_lanceur.sh` sont tous enchaînés |
| Scripts shell de la racine vs `SCRIPTS=(…)` de `check_all.sh` | les 19 scripts `.sh` + `mca/recette/outils_agent.sh` y figurent |
| Options de `mca/console/console.py` (`--fil`, `--json`, `--oui`, `--rejeu`, `--repondre-oui`) et de `console_mca.sh` (`--installer [--forcer]`, `--verifier`) | toutes présentes dans `ALL_COMMANDS.md` §10 |
| Variables nouvelles de T67/T68 (`RECETTE_ATTENTE_RENOVATE_SECONDES`, `VERIFY_ATTENTE_TEMOIN_SECONDES`) | documentées dans `ALL_COMMANDS.md` et `MANUEL_ADMINISTRATEUR.md` |
| Catalogue de la console (`commandes.toml`, 47 entrées) | vérifié par `test_console_catalogue.py` contre le vrai `ALL_COMMANDS.md` (en-tête du fichier) |
| Décisions D14 à D17 | présentes au registre `ARCHITECTURE_ET_DECISIONS.md` §4.2 (lignes 172-175) |
| Variables de confirmation héritées (`CONFIRM_*`, `RECREATE_CLUSTER`) | retirées par la console (`mca/console/execution.py:32-35`), jamais `--oui` (`lancement.py:10`) |
| Suspension de Renovate pendant une remise à zéro (T67) face à la panne simulée « renovate » (T20) | cas prévu : `renovate_reprendre` laisse Renovate suspendu si la panne est active (`recette_mca.sh:453-455`) ; réactivation garantie par le gestionnaire de sortie (`:444`) |
| Environnement de la console | `.venv-console/` ignoré par git (`.gitignore:39`) ; `requirements-console.txt` épinglé versions + empreintes sha256, `--require-hashes --only-binary` |
| Hygiène | aucun `__pycache__` suivi (`git ls-files`), aucun bloc `# --- recette:` dans `mca/projects.yaml` |
| Console mentionnée dans les guides | `README.md`, `readme_mca.md` (inventaire ligne 243, recette ligne 636), `MANUEL_ADMINISTRATEUR.md`, `AIDE_MEMOIRE_COMMANDES.md`, `USER_ACCEPTANCE_TEST_PLAN.md` (lignes 50-51) : oui |

## 2. Oublis et incohérences trouvés (documentation)
| # | Constat (preuve) | Pourquoi c'est un problème | Correction proposée (sur accord) |
|---|---|---|---|
| S1 | `PLAN_AND_REVIEW.md:8` « Où en est-on (**14/10/2026**) » alors que la première puce est du 22/10 ; `:12` « **Il reste** : … (2) **aucun arbitrage ouvert** (D09 tranché…) » alors que `:222` et `:231` disent « **Un arbitrage en cours : D15** » ; `:11` « testés (270 tests) » (aujourd'hui 713 + 130) | Celui qui lit l'en-tête (c'est le point d'entrée) croit qu'il n'a rien à décider : **D15 (Renovate sans dépendance à github.com) attend votre validation du moyen** | Réécrire les puces de §0 : date, « il reste » (T10/T38, T65 à valider, D15 à trancher, U5), compteur de tests |
| S2 | `PLAN_AND_REVIEW.md:172` tableau « Reste à implémenter (**état du 21/10/2026 15:10**) » contient T70, T71 (22/10) | Date d'en-tête périmée : on ne sait pas si le tableau est à jour | Dater au 22/10 (ou retirer la date) |
| S3 | `CLI_PLAN_REALISATION.md:666-672` « **Points ouverts restants** » : 5 points dont la résolution « se tranche » en L3.1, L4.2, L4.4 — lots **livrés** depuis (phases 3 et 4 validées) ; le tableau n'a pas été refermé (clic sur un lien dans Zed, pagination des pipelines, `auto_scroll`/Ctrl+C, Python 3.15, adresse Sonar) | On ne sait pas lesquels ont été tranchés et comment ; un prochain agent (phase 6) pourrait les retravailler | Compléter chaque ligne par « tranché : … (lot, preuve) » ou « toujours ouvert » |
| S4 | `ARCHITECTURE_ET_DECISIONS.md` : « console » n'apparaît **que** dans le registre (D16 `:174`, D17 `:175`) ; aucun composant « console » dans la partie architecture | La console est un nouveau composant (lanceur, noyau Python standard, écran Textual dans `.venv-console/`, journaux `/tmp/mca-console/`, catalogue dérivé d'`ALL_COMMANDS.md`) : c'est la source de vérité de l'architecture et elle ne le connaît pas | Ajouter un paragraphe « Console interactive » dans la partie architecture (composants, dépendances, où elle écrit, ce qu'elle ne fait jamais : `--oui`, `CONFIRM_*`) |
| S5 | `AI_AGENT_ACCEPTANCE_TEST_PLAN_AND_REVIEW.md` : 0 occurrence de « console », alors que `./console_mca.sh recette quick-start --json --repondre-oui` a été conçu pour un agent (choix n° 18 de `CHOIX_A_REVOIR.md`) et qu'un passage réel est consigné dans `readme_mca.md:636` | Le prochain agent qui joue la recette ne saura pas qu'un chemin outillé et rejouable existe ; les règles du plan de l'agent (ordre, suivi, défauts) ne disent pas si la console est permise ou préférée | Ajouter au plan de l'agent un paragraphe « jouer le Quick Start depuis la console » (commande, verdicts, où sont les relevés) |
| S6 | `USER_ACCEPTANCE_TEST_PLAN.md:14` « État de ce document : **19/10/2026** » alors que la console y a été ajoutée (`:50-51`, 22/10) ; `:1728` « aucune campagne jouée au **14/10/2026** » | Deux dates différentes pour le même « état » ; contraire à votre règle « pas de dates dans les guides » (les preuves datées vont au journal) | Retirer les deux dates (ou n'en garder qu'une, à jour) |
| S7 | `MANUEL_ADMINISTRATEUR.md:57` « *État au 14/10/2026* : les tests d'interface sont mis de côté », `:210` « (constat du 15/10/2026) », `:221` « (constaté le 15/10/2026 : 24 Go…) » | Formulations de journal dans un guide (règle de l'utilisateur) ; les renvois à une **décision** datée (`:39`, `:568`, `:657`) sont en revanche acceptables | Reformuler les trois passages sans date, preuve datée au journal |
| S8 | `MANUEL_DEVELOPPEUR.md` : 0 occurrence de « console » | Probablement voulu (outil d'exploitant et de recette), mais à confirmer : un développeur qui veut jouer le Quick Start n'y trouvera pas le chemin | Décision à vous : une ligne de renvoi, ou rien |
| S9 | Le fichier de plan de la console s'appelle `CLI_PLAN :.md` (espace + deux-points dans le nom) | Fragile : liens Markdown à échapper, incompatible avec un système de fichiers Windows, piège pour tout outil en ligne de commande ; aucun défaut constaté aujourd'hui | Renommer `CLI_PLAN.md` et corriger les **55 renvois dans 11 documents** (dont 18 dans `PLAN_AND_REVIEW.md`, 13 dans `CLI_PLAN_REALISATION.md`, 10 dans `CLI_PLAN_RECO_PHASE1_ARGON.md`) — par `git mv`, sur votre accord |

## 3. Tâches ouvertes qui n'avancent que par vous (rappel, rien n'est oublié dans les documents, mais rien ne vous le rappelle non plus)
| Tâche | Depuis | Ce qui est attendu | Où c'est écrit |
|---|---|---|---|
| **T65 — valider la phase 5 de la console** | 22/10 | 1 minute : `./console_mca.sh` → Commandes → `./remise_a_zero_mca.sh recette` → la console rend le terminal, le script demande de taper `recette` | `CHOIX_A_REVOIR.md` §6.1 ; `PLAN_AND_REVIEW.md:787` |
| **Relire les 19 choix** faits en votre absence (points ⭐ en priorité) | 22/10 | Dire ceux à changer | `CHOIX_A_REVOIR.md` |
| **D15 — choisir le moyen** (Renovate sans dépendance à github.com) | 21/10 | Valider « A-1 révisé » et ses deux délais, ou autre | `PLAN_AND_REVIEW.md` §4.2 et §5 |
| **T10 / T38 — campagne « M — Mise en service »** (`plateforme`, `tout`, test à froid) | 14/10 (T10), 19/10 (T38) | Jouer la campagne du plan de recette utilisateur ; l'agent ne peut pas (destructif) | `PLAN_AND_REVIEW.md` §4.3 U1 |
| **U5 — `--trim-nodes`** | 15/10 | Rendre l'espace disque au Mac avant tout nouveau cycle long ; l'agent n'a pas l'autorisation du pod privilégié | `PLAN_AND_REVIEW.md` §4.3 U5 |
| **T44 — preuve réelle** (l'IA sans correctif n'escalade plus à la 1ʳᵉ tentative) | 19/10 | Attendue « au prochain échec réel de l'agent » : **personne ne la guette** ; proposition : la forcer avec le kit (`panne omlx on` pendant une PR cassée) lors d'une prochaine recette | `PLAN_AND_REVIEW.md:661` |
| **T14 — clôture** | 14/10 | Après T10 | `PLAN_AND_REVIEW.md:832` |

## 4. Problèmes de fond connus mais non réglés (déjà consignés ; rappelés parce qu'ils touchent ce qui vient d'être livré)
| # | Problème | Effet concret | Fiche |
|---|---|---|---|
| P1 | Le témoin Renovate n'est recalculé qu'au milieu de la boucle du contrôleur ; juste après un redémarrage (ou une boucle lente en tempo rapide), `--verify` peut conclure « témoin non rafraîchi » → **EXIT=1 à tort** | `--verify` est le **prérequis** du Quick Start joué par la console (ordre : remise à zéro → contrôle → tempo) : dans ce cas rare, le test s'arrête avant de commencer et il faut relancer ; le message le dit | T72, choix n° 4 de `CHOIX_A_REVOIR.md` |
| P2 | Pendant une remise à zéro, `--add-project demo-app` réactive Renovate 3 à 8 s avant que le kit le suspende de nouveau | Un passage de Renovate pourrait démarrer dans cette fenêtre et échouer (404) ; non observé en 21 passages | T71 (résidu de T67) |
| P3 | Après une remise à zéro, le scan de la production de demo-app signale un `package-lock.json` absent (vu une fois) | Avertissement dans `--verify`, pas d'échec ; cause non instruite | T71 |
| P4 | `etat_format.py` sur un fichier absent affiche une trace Python brute | Visible depuis la console si on lance la commande à la main | T70 |
| P5 | Tâches ARGON de priorité 1 toujours `PRÊTES` : T46 (réconciliation figée jusqu'à 5 min), T47 (PR relancée qui peut rester fermée pour toujours : **correctif de sécurité perdu en silence**), T48 (purge des preuves limitée à 50 versions) | Risques d'exploitation réels, connus depuis le 21/10, en attente de votre accord | `PLAN_AND_REVIEW.md:673-688` |

## 5. Résultat de `./check_all.sh` lancé pendant la supervision
```
./check_all.sh > /tmp/check_supervision.log 2>&1 ; echo "EXIT=$?"
→ Ran 713 tests … OK (skipped=1) ; Ran 130 tests in 263 s … OK ; TOUS LES CONTRÔLES SONT VERTS ; EXIT=0
```
Les compteurs annoncés par `AGENTS.md` §3 (713 puis 130) sont exacts. Durée totale ≈ 5 min, dont ≈ 4 min 30 pour les 130 tests d'écran
(point 5 de `CHOIX_A_REVOIR.md` §6 : à accélérer ou non, choix à faire avec vous).

## 6. Ce qui n'a pas été vérifié pendant cette supervision (10 minutes)
- Aucune commande sur le cluster (pas de `--verify`, pas de lecture d'état) : la supervision porte sur le dépôt, les plans et la documentation.
- Pas de relecture ligne à ligne du code de la console ni du contrôleur : seuls des points précis ont été contrôlés (§1).
- L'essai réel de la phase 5 (une commande qui reprend le terminal) reste à vous : l'agent ne peut pas répondre à la question `recette` du script.

## 7. Ordre proposé pour traiter ces constats (sur votre accord seulement)
1. **S1 + S2** (en-tête et tableau du plan) : 10 min, documentation seule — c'est le point d'entrée de tout agent, il dit aujourd'hui une chose fausse.
2. **S4 + S5** (console dans l'architecture et dans le plan de l'agent) : 20 min, documentation seule.
3. **S3** (points ouverts du plan de réalisation refermés) : 10 min.
4. **S6 + S7** (dates dans les guides) : 10 min.
5. **S8, S9** : à décider (renvoi dans le manuel développeur ; renommage du fichier `CLI_PLAN :.md`).
Puis, hors supervision : vos actions du §3 (T65, choix à revoir, D15, T10/T38, U5) et les tâches de priorité 1 du §4 (P5).
