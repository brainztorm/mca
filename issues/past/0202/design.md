# Console MCA — un Quick Start UAT qui explique, chapitre par chapitre

> **État au 29/10/2026** : réalisé (T76, première version prouvée en réel le 23/10/2026) ; **D21 modifiée le 28/10/2026** : la retenue de démonstration **n'a plus de limite de temps** (T86) — tout passage de ce document qui parle d'une levée d'office après 30 min ne vaut plus.
>
> **Noms de commandes (note du 29/10/2026, T90)** : ce document a été écrit avant le renommage en anglais du 28/10 (T83, D23 : l'ancien nom n'existe plus). Correspondance : `remise-a-zero` → `reset`, `quitter` → `quit`, `projet ajouter|retirer` → `project add|remove`, `etat` → `status`, `panne` → `fault`, `retenue` → `hold`, `accelerer` → `fast`, `tempo off` → `./pace_mca.sh off`, `recette_mca.sh` → `acceptance_mca.sh`, `remise_a_zero_mca.sh` → `reset_mca.sh` (niveaux `acceptance`, `platform`, `all`). Les identifiants internes du catalogue de la console (`remise-a-zero-recette`, `recette-quitter`…) n'ont pas changé. Référence à jour : `ALL_COMMANDS.md`.

> **Statut (23/10/2026)** : D21 **tranchée : option C** (« option C. réalise moi ça », registre `ARCHITECTURE_ET_DECISIONS.md` §4.2) ;
> réalisation en cours, tâche **T76** de `PLAN_AND_REVIEW.md` (branche `console-pas-a-pas`, fusionnée dans `main` le 29/10/2026). Ce document reste l'étude de référence ; ce
> qui a été réellement livré, et ce qui diffère du plan, est noté au journal de T76.
> Documents liés : `CLI_PLAN.md`, `CLI_PLAN_REALISATION.md` (§4.4, §5.2ter), `USER_ACCEPTANCE_TEST_PLAN.md` (Quick Start UAT),
> `mca/console/scenarios/quick_start.toml`, fiche D18 de `PLAN_AND_REVIEW.md` §5.

---

## 1. Ce que vous demandez

La console n'est pas un lanceur de scripts. C'est un **support d'explication** : on s'en sert pour comprendre comment fonctionne la
plateforme, **d'abord du point de vue fonctionnel, puis technique**, en l'observant travailler. Elle doit être plus agréable et plus
pédagogique qu'un script lancé dans un terminal.

Concrètement, pour le Quick Start UAT :

1. **Le découpage suit le sens, pas les scripts.** Chaque étape est une idée que l'utilisateur doit comprendre (« la plateforme repart
   d'un état propre », « une alerte de sécurité arrive »…). Les commandes lancées ne sont que la conséquence technique de cette idée.
2. **Chaque étape se lit en trois niveaux, dans cet ordre** : ce qui se passe **fonctionnellement** (« la plateforme vient de recevoir
   une alerte de sécurité »), puis la **conséquence technique** (« la bibliothèque marked de demo-break est touchée ; Renovate ouvre une
   PR »), et enfin, sur demande seulement, la sortie brute des commandes.
3. **Entre deux étapes, l'utilisateur a le temps.** La console s'arrête, montre ce qu'il faut regarder et où, puis demande « Prêt pour
   l'étape suivante ? ». **Pendant ce temps, la plateforme est suspendue** : rien n'avance avant sa réponse.
4. **Jamais d'écran qui semble bloqué.** À tout moment l'écran dit ce que fait la plateforme, depuis combien de temps, combien de temps
   cela prend d'habitude, et ce que l'utilisateur a à faire (souvent : rien, regarder).
5. **Seulement l'information utile, au moment où elle sert.** Les identifiants servent à la préparation et pas ailleurs. Pas de
   remplissage, pas de rappels hors de propos.

Le premier écran, celui de la préparation, est le bon modèle : l'utilisateur ouvre ses trois onglets (ou plus) et s'y connecte une fois
pour toutes. Le bouton « Mettre en place le test » lance la remise à zéro. À partir de là, il faut **montrer la remise à zéro en train
de se faire**.

---

## 2. Ce qui ne va pas aujourd'hui (preuves)

Séance de l'utilisateur du 23/10/2026 à 16:18. Elle est enregistrée dans `/tmp/mca-console/20261023-161830-quick-start/`
(`deroule.log`, `sorties/remise-a-zero.log`).

| Heure | Ce que la plateforme faisait (`sorties/remise-a-zero.log`) | Ce que l'écran montrait (`deroule.log`) |
|---|---|---|
| 16:18:30 | Renovate est suspendu, puis la plateforme attend la fin de son passage en cours (`renovate-29879418`, au plus 180 s) | Un long bloc de texte (but, durée, prérequis, **identifiants**, ce qui sera effacé, dossier d'enregistrement), puis l'explication de la remise à zéro, puis **une seule ligne : `⚠ remise-a-zero — Renovate suspendu le temps du travail (réactivé à la fin, même en cas d'erreur)`** |
| 16:18 → 16:22 | demo-break est retiré : dépôt, Woodpecker n° 47, 2 projets SonarQube, GitOps, contrat, redémarrage du contrôleur. Ensuite, la place est rendue au Mac (162 Go → 260 Go libres), demo-app est recréée à neuf, les preuves (5 versions) et les pannes sont remises à zéro, puis le retour aux délais normaux | **Rien de plus dans le journal pendant 3 min 48.** Seule la petite ligne d'activité, tout en bas, défile une sortie à la fois |
| 16:22:18 | Avertissement des instantanés Time Machine | `⚠ … 1 instantané(s) Time Machine … sudo tmutil deletelocalsnapshots …` |
| 16:22:38 | Fin de la remise à zéro (4 min 08) | `✔ remise-a-zero — terminé en 4 min 08 s (51 lignes…)` |
| 16:23:31 | Fin du contrôle, **vert** | `⚠ verifier — - Renovate : dernière exécution non en échec` puis `⚠ … Mots de passe administrateur PAR DÉFAUT…` |
| 16:23:35 | Le tempo rapide est posé | `⚠ tempo-on — N'OUBLIEZ PAS : ./pace_mca.sh off…` |
| 16:23:38 → 16:24:08 | — | « Vos onglets sont-ils ouverts ? » ; « Pas encore » ; la question revient 5 s plus tard ; l'écran se ferme, « Question sans réponse » |

Ce qu'on en tire :

- **C1 — L'écran semble bloqué pendant presque 4 minutes.** Le déroulé ne montre que les lignes qu'il prend pour des erreurs
  (`fil.py:53`). Toutes les autres lignes ne passent que dans la petite ligne d'activité (`ecrans.py:898`). Les sections de la remise
  à zéro (« Retrait du projet… », « Remise à neuf de demo-app… », « Rendre au Mac l'espace… ») existent pourtant dans la sortie, mais
  ne sont pas montrées.
- **C2 — La seule ligne affichée était une fausse alerte.** « …même en cas d'**erreur** » contient le mot *erreur* : l'expression
  `ERREUR_DANS_LIGNE` (`deroule.py:56`) l'a classée comme avertissement. Même chose pour « dernière exécution non en **échec** »,
  qui est une ligne **réussie** du contrôle (`mca-init-day0-kiac_mca.sh:2019`, rubrique TESTÉ). Les vraies alertes se noient
  parmi les fausses.
- **C3 — L'attente la plus longue n'est pas expliquée.** Le passage de Renovate qu'on attend (jusqu'à 3 min) n'est annoncé par aucune
  ligne visible (`acceptance_mca.sh:444-454`). C'est le sujet de la fiche D18, tranchée le 27/10/2026 (option B : le passage est arrêté ; réalisation T77, après feu vert).
- **C4 — Trop de texte, au mauvais moment.** Les identifiants, le but, ce qui sera effacé et le dossier d'enregistrement sont répétés
  au début du journal (`deroule.py`, `_details_accueil`) alors qu'ils étaient déjà sur l'écran de préparation. Les avertissements de
  confort (Time Machine, « N'OUBLIEZ PAS », mots de passe par défaut) arrivent pendant le test, alors qu'ils n'ont rien à y faire.
- **C5 — La structure de l'écran est celle d'un journal.** Une heure à gauche, du texte qui défile, et aucune vue « où en est-on ».
  On ne voit ni les étapes déjà faites, ni l'étape en cours, ni les étapes à venir. Aucun bouton n'est disponible pendant une commande.
- **C6 — Après t0, la console ne laisse jamais le temps d'observer.** La règle actuelle l'interdit : « une fois la plateforme au
  travail (après t0), elle avance seule : la console ne peut pas la mettre en pause » (`CLI_PLAN_REALISATION.md` §5.2ter). La
  plateforme **ne sait pas** se mettre en pause : aucun interrupteur n'existe dans le contrôleur (vérifié dans `mca_controller.py` :
  le seul arrêt est l'arrêt des promotions après un échec en production, `halted`).
- **C7 — « Pas encore » fait revenir la question toutes les 5 s** (`deroule.py:36`, `PAUSE_REPOSE_S`). Le journal se remplit de la
  même question au lieu d'attendre tranquillement.
- **C8 — Fermer l'écran juste avant le lancement laisse la plateforme accélérée.** À 16:24:08, le tempo rapide était actif ; le déroulé
  l'a écrit dans son journal (« Le tempo rapide est actif… »), mais l'écran se fermait déjà. *À vérifier* : ce que l'utilisateur a vu à
  ce moment-là, et si la question de fin a manqué (T77 : fermer la console ne lance plus rien ; la fin du test est programmée à part, la Pause vient 5 min après).

---

## 3. Principes proposés (règles d'ergonomie de la console de recette)

Ces règles remplaceraient ou compléteraient `CLI_PLAN_REALISATION.md` §5.2ter pour l'écran de test.

- **E1 — Le fonctionnel d'abord, le technique ensuite, le brut sur demande.** Chaque chapitre a trois zones, toujours dans cet ordre :
  *Ce qui se passe* (mots de tous les jours, deux ou trois phrases), *Techniquement* (composants, PR, pipelines, avec leurs numéros),
  et *Journal* (sorties des commandes, masquées par défaut ; une touche les montre).
- **E2 — Un chapitre = une idée = un écran.** On ne voit que le chapitre en cours. Les chapitres faits restent consultables, ceux à
  venir sont annoncés dans une barre de progression en haut.
- **E3 — Jamais d'écran inerte.** En permanence : la sous-étape en cours, en mots simples, « depuis 1 min 40 », « d'habitude 1 à 3 min »,
  et ce que l'utilisateur a à faire. Si c'est plus long que d'habitude, l'écran le dit, avec la cause probable et ce qu'on peut faire.
- **E4 — L'information au moment où elle sert.** Les identifiants n'apparaissent qu'au chapitre de préparation, et chaque chapitre ne
  donne que **ses** liens. On ne retrouve ni le but, ni les identifiants, ni ce qui sera effacé au début du journal.
- **E5 — « Ce que vous devez constater ».** Chaque chapitre se termine par 2 à 4 constats observables, chacun avec son lien exact
  (« [1] Forgejo, PR #2 : étiquettes *renovate* et *security*, seuls package.json et package-lock.json changent »).
- **E6 — La plateforme attend l'utilisateur, et l'écran dit honnêtement quand elle ne le peut pas.** Un badge permanent l'indique :
  `⏸ La plateforme vous attend`, ou `⏵ La plateforme continue sans vous attendre (à ce moment-là, elle ne peut pas être retenue)`.
  Dans le second cas, ce qui arrive pendant la lecture est montré au chapitre suivant, rien n'est perdu.
- **E7 — Seules les vraies alertes portent ⚠.** Une alerte est ce que le script **déclare** comme telle (ses lignes `⚠` / `✖`), pas
  une ligne qui contient le mot « erreur ». Les informations de confort sont soit retirées pendant le test, soit déplacées là où elles
  servent (les mots de passe par défaut : au chapitre de préparation).
- **E8 — Toujours au moins un geste possible.** Même pendant une commande, des boutons visibles : *Journal*, *Techniquement*,
  *Interrompre*, *Quitter*. *Continuer* est grisé tant que le chapitre n'est pas fini, avec la raison (« attend la fin de la remise
  à zéro »).
- **E9 — Deux rythmes au choix, une seule histoire.** *Pas à pas* (par défaut) : arrêt à chaque fin de chapitre. *Continu* : tout
  s'enchaîne, comme aujourd'hui. À chaque arrêt, un bouton *Tout enchaîner* fait passer en continu. Les modes `--fil`, `--json` et
  `--repondre-oui` ne s'arrêtent jamais.

---

## 4. Le parcours fonctionnel proposé : 13 chapitres

Colonne « Arrêt » : **garanti** = la console seule peut tenir la plateforme (rien n'est lancé avant la réponse) ; **retenue** = possible
seulement avec la retenue de démonstration (option B de la fiche D21, §7) ; **aucun** = la plateforme continue de toute façon (un
pipeline lancé ou l'IA au travail ne se mettent pas en pause).

| # | Chapitre (ce que comprend l'utilisateur) | Conséquence technique | Étapes du plan | Durée | Arrêt en fin de chapitre |
|---|---|---|---|---|---|
| 0 | **Préparer votre poste** : vous allez regarder la plateforme dans votre navigateur | 3 onglets ouverts et connectés : Forgejo, Woodpecker, SonarQube | Étape 0, 2 | à votre rythme | garanti (rien n'a commencé) |
| 1 | **Repartir d'une plateforme propre** : rien d'un test précédent ne doit fausser ce que vous allez voir | Remise à zéro de la recette : projets de démonstration retirés, demo-app à neuf, preuves, comptes, pannes et délais remis à zéro | « Remettre à zéro » | 10 s à 6 min (4 min 08 mesurées le 23/10) | garanti |
| 2 | **Vérifier que la plateforme est en bonne santé** : un test sur une plateforme abîmée ne prouverait rien | `--verify` en lecture seule : registre, isolation des agents d'IA, IA locale, accès à la base des failles, production de demo-app | Étape 1 | ≈ 1 min (53 s mesurées) | garanti |
| 3 | **Accélérer le temps** : voir en 20 minutes ce qui prendrait des heures | Tempo rapide : Renovate toutes les minutes, contrôleur toutes les 5 s, scan de la production toutes les 2 min | Étape 0 | ≈ 5 s | garanti |
| 4 | **Une application vulnérable arrive sur la plateforme** : elle constate seule ses deux failles, sans encore rien corriger | demo-break créé et enregistré (protections, pipelines, Renovate) ; pipeline de référence vert ; issue « dette de sécurité » ouverte (2 failles de marked 3.0.8) ; **t0** | Étape 3, 5.1 | 30 s à 2 min | garanti (rien n'est encore parti) ; ensuite, **retenue** pour garder Renovate à l'arrêt |
| 5 | **Une alerte de sécurité : la plateforme propose le correctif**, comme le ferait un développeur | Renovate ouvre la PR de sécurité (marked 3.0.8 → 4.0.10, étiquettes *renovate*, *security*), plus une PR de maintenance qui reste bloquée tant que la faille est là (normal) | 5.2, 5.3 | ≈ 1 à 3 min | **aucun** : le pipeline de la PR démarre de lui-même |
| 6 | **Le correctif casse l'application** : une mise à jour de sécurité n'est pas toujours compatible | Le pipeline de la PR échoue sur « regression » (3 tests sur 6 : `marked is not a function`) ; les étapes suivantes sont sautées | 5.4 | ≈ 1 min | **retenue** : le contrôleur ne lance pas la réparation avant « Continuer » |
| 7 | **L'IA locale répare le code**, sans humain | Le contrôleur classe l'échec comme un défaut de code et lance l'agent de réparation ; l'IA corrige `lib.js` et rejoue les tests dans son conteneur isolé ; le contrôleur vérifie les fichiers touchés et publie le commit « fix(mca)… » | 5.5, 5.6 | 1 à 3 min (jusqu'à 3 tentatives) | **aucun** : le nouveau commit relance le pipeline tout seul |
| 8 | **La chaîne revérifie tout, puis met en production** | Pipeline complet (tests, failles, SonarQube, image, préproduction démarrée pour de vrai) ; le contrôleur fusionne (lui seul en a le droit), déclare la nouvelle image dans GitOps, Argo CD l'applique | 5.7 | ≈ 3 à 6 min | **retenue**, en deux temps : avant la fusion (préproduction prête, tout est vert) et après la mise en production (avant le scan) |
| 9 | **La faille est soldée** : les failles corrigées par la PR quittent la dette (d'autres, dans des librairies indirectes, sont corrigées au chapitre suivant ; T86 (b)) | Dette recalculée → l'issue de dette est réécrite, et fermée si plus rien ne reste | 5.7c | ≤ 2 min | **retenue** : Renovate reste à l'arrêt avant la suite |
| 10 | **La vie normale reprend** : les mises à jour ordinaires passent seules | PR mineure (marked 4.3.0) contrôlée puis fusionnée sans réparation ; PR de maintenance refaite et fusionnée (elle solde les failles indirectes s'il en reste) ; dette à 0, issue fermée ; plus rien en cours | 5.8, 5.9, 5.7b, 5.10 | ≈ 5 à 10 min | garanti (fin du suivi) |
| 11 | **Lire les rapports**, comme un administrateur le lendemain matin | Commentaires MCA des PR, commit de l'IA, historique de l'issue de dette, SonarQube (couverture ≈ 97 %), production qui répond `{"status":"ok"}` | Étapes 6, 7 | à votre rythme | garanti |
| 12 | **Remettre la plateforme en état** | Remise à zéro, puis contrôle final (délais normaux, plus aucune panne ; **la plateforme passe en Pause** : fin du test, T77) | Étape 8 | 2 à 3 min | garanti (fin) |

Sans la retenue de démonstration (option A de D21), les chapitres 4 à 10 s'enchaînent comme aujourd'hui. Ils restent quand même
présentés un par un, au rythme de l'utilisateur (voir §7).

### 4.1 Contenu de chaque chapitre (premier jet, à valider sur la plateforme réelle)

Chaque chapitre a la même forme : **Ce qui se passe** (fonctionnel), **Ce que fait la plateforme** (sous-étapes en direct),
**Techniquement** (dépliable), **Où regarder**, **Ce que vous devez constater**. Les textes techniques existent déjà presque tous dans
`quick_start.toml` (`explication`) : on les reprend et on les raccourcit. Les textes fonctionnels et les constats sont nouveaux.

**Chapitre 0 — Préparer votre poste**
- *Ce qui se passe* : rien encore sur la plateforme. Vous ouvrez les pages où vous verrez le test se dérouler, et vous vous y connectez
  une fois pour toutes, pour ne plus avoir à le faire en plein test.
- *Où regarder* : [1] Forgejo (ci-admin), [2] Woodpecker (bouton « Login », via Forgejo), [3] SonarQube (admin), avec les mots de
  passe (masqués, touche `v` pour les voir). C'est **le seul** endroit où ils apparaissent.
- *À savoir* : si les mots de passe par défaut sont encore en service, c'est dit ici, une fois (et non plus en ⚠ pendant le contrôle).
- *Choix du rythme* : pas à pas (recommandé la première fois) ou continu.
- *Bouton* : « Mettre en place le test » (il vaut confirmation de la remise à zéro, comme aujourd'hui, D17).

**Chapitre 1 — Repartir d'une plateforme propre**
- *Ce qui se passe* : la plateforme efface tout ce que les tests précédents ont laissé, pour que ce que vous allez voir ne dépende que
  de ce test. L'installation et la production de demo-app ne sont pas touchées.
- *Ce que fait la plateforme* (une ligne par sous-étape ; ✔ fait, … en cours avec le temps écoulé, ○ à venir, – sans objet) :
  1. le robot des mises à jour (Renovate) est mis en pause, pour qu'il ne travaille pas sur des dépôts en cours de suppression ;
  2. le passage de Renovate en cours est arrêté pour démarrer tout de suite (D18 = B, réalisé le 27/10/2026 : l'attente de la fin du passage a été remplacée par son arrêt, ≈ 30 s au plus) ;
  3. l'ancienne application de démonstration (demo-break) est retirée : dépôt, PR, pipelines, analyses, production ;
  4. la place libérée dans les machines virtuelles est rendue au Mac (« 162 Go → 260 Go libres ») ;
  5. demo-app est recréée à neuf : même code, aucune PR, aucune issue, aucun pipeline ;
  6. les traces des tests précédents sont effacées (preuves des pipelines, comptes de test) ;
  7. les pannes simulées et les délais accélérés sont annulés, Renovate reprend.
- *Où regarder* : [1] Forgejo, liste des dépôts de ci-admin ; [2] Woodpecker, liste des dépôts.
- *Ce que vous devez constater* : demo-break n'existe plus dans Forgejo ; demo-app a 0 PR et 0 issue ; dans Woodpecker, demo-app n'a
  aucun pipeline.

**Chapitre 2 — Vérifier que la plateforme est en bonne santé**
- *Ce qui se passe* : la plateforme se contrôle elle-même, sans rien modifier. Si un point est en défaut, le test s'arrête là, avec
  la cause et le remède : un test sur une plateforme abîmée ne prouverait rien.
- *Ce que fait la plateforme* : les grandes rubriques du contrôle, une par ligne (registre d'images, isolation des agents d'IA, IA
  locale, accès à la base des failles, Renovate, production de demo-app), cochées au fil de l'eau.
- *Ce que vous devez constater* : rien à aller voir ; le verdict « plateforme saine » s'affiche à l'écran.

**Chapitre 3 — Accélérer le temps**
- *Ce qui se passe* : en exploitation, la plateforme vérifie les mises à jour toutes les 15 minutes et la production toutes les 6
  heures. Pour le test, elle passe en « tempo rapide » : vous verrez tout en une vingtaine de minutes. La logique ne change pas,
  seulement les délais.
- *Techniquement* : le tableau des délais (Renovate 15 min → 1 min, contrôleur 60 s → 5 s, scan 6 h → 2 min…), déjà dans
  `quick_start.toml`.
- *Ce que vous devez constater* : rien à aller voir. Le bandeau du haut passe à « tempo rapide ». Le rappel « N'OUBLIEZ PAS » du
  script n'est pas affiché : la console remettra elle-même les délais normaux au chapitre 12.

**Chapitre 4 — Une application vulnérable arrive sur la plateforme** (t0)
- *Ce qui se passe* : une équipe confie une nouvelle application à la plateforme. Elle utilise, sans le savoir, une bibliothèque qui a
  deux failles connues. Dès l'enregistrement, la plateforme les détecte et les note dans un registre de dette de sécurité. Elle ne met
  **rien** en production : une application vulnérable n'y va jamais par le chemin ordinaire.
- *Ce que fait la plateforme* : dépôt créé ; branche main protégée (seul MCA peut fusionner) ; pipelines activés ; surveillance par
  Renovate ; contrôle de référence de main.
- *Où regarder* : [1] Forgejo, demo-break → Issues ; [2] Woodpecker, pipelines de demo-break (le numéro exact du dépôt est donné ici).
- *Ce que vous devez constater* : l'issue « MCA — dette de sécurité » est ouverte, avec 2 failles (marked 3.0.8, corrigée en
  4.0.10) ; le pipeline de référence de main est vert ; aucune PR ; aucune production.

**Chapitre 5 — Une alerte de sécurité : la plateforme propose le correctif**
- *Ce qui se passe* : le robot des mises à jour consulte la base publique des failles et voit qu'une version corrigée existe. Il
  propose la montée de version comme le ferait un développeur, sous forme de demande de fusion (PR). Personne n'a encore touché au code.
- *Ce que vous devez constater* : PR « update dependency marked to v4 [security] », avec les étiquettes *renovate* et *security* ;
  seuls package.json et package-lock.json changent. Une seconde PR de maintenance apparaît et reste **bloquée, et c'est normal**
  (elle ne corrige pas la faille) : elle repartira seule au chapitre 10.
- *Badge* : ⏵ la plateforme continue sans vous attendre. Le pipeline de la PR démarre de lui-même ; vous verrez son résultat au
  chapitre suivant.

**Chapitre 6 — Le correctif casse l'application**
- *Ce qui se passe* : la chaîne teste la PR. En version 4, la bibliothèque ne s'utilise plus de la même façon : les tests de
  non-régression de l'application échouent. C'est voulu, demo-break a été conçu pour ça. Sans MCA, un développeur devrait corriger
  à la main.
- *Ce que vous devez constater* : [2] Woodpecker, pipeline #n rouge sur l'étape « regression » (`TypeError: marked is not a function`,
  3 tests sur 6) ; les étapes suivantes sont sautées.
- *Badge* : ⏸ la plateforme vous attend (option B) : l'IA ne sera appelée qu'après « Continuer ».

**Chapitre 7 — L'IA locale répare le code**
- *Ce qui se passe* : la plateforme comprend qu'il s'agit d'un défaut de code et non d'une panne. Elle confie la correction à une IA
  qui tourne **sur ce Mac** : aucun code ne sort. L'IA corrige, rejoue elle-même les tests, et la plateforme vérifie qu'elle n'a
  touché ni aux tests ni aux dépendances avant de publier sa correction.
- *Ce que fait la plateforme* : réparation lancée (tentative 1/3) → l'IA travaille (« depuis 1 min 10, d'habitude 1 à 3 min ») →
  correction publiée.
- *Ce que vous devez constater* : [1] PR #n, commentaire « réparation par l'IA locale lancée », puis « correction de l'IA publiée » ;
  onglet Commits : « fix(mca): correction automatique », une seule ligne de `lib.js` modifiée.
- *Badge* : ⏵ la plateforme continue. Le nouveau commit relance le pipeline tout seul.

**Chapitre 8 — La chaîne revérifie tout, puis met en production**
- *Ce qui se passe* : la correction est contrôlée comme n'importe quel changement : tests, failles, qualité du code, construction, et
  démarrage réel dans une préproduction. Tout est vert : la plateforme fusionne et déploie en production **exactement** l'image testée.
- *Arrêt 8a* (option B), avant la fusion : « tout est vert, la préproduction tourne ; la plateforme attend votre feu vert pour
  fusionner ». *Constats* : [2] pipeline vert de bout en bout ; [3] SonarQube, analyse de la PR.
- *Arrêt 8b*, après la mise en production : *Constats* : [1] PR #n fusionnée par MCA, branche de Renovate supprimée ; production :
  1 pod prêt (bandeau du haut).

**Chapitre 9 — La faille est soldée**
- *Ce qui se passe* : la plateforme rescanne ce qui tourne en production. Plus aucune faille connue : le registre de dette est mis à
  jour et fermé. C'est le cœur du Quick Start : faille corrigée et mise en production **sans intervention humaine**.
- *Ce que vous devez constater* : [1] issue de dette fermée, « 0 faille(s) » ; la mention « modifié » de l'issue montre son historique,
  avec les 2 failles d'origine.

**Chapitre 10 — La vie normale reprend**
- *Ce qui se passe* : maintenant que l'application est saine, les mises à jour ordinaires reprennent et passent seules, sans IA, parce
  que le code corrigé reste compatible. La PR de maintenance bloquée au chapitre 5 repart d'elle-même.
- *Ce que vous devez constater* : PR « marked v4.3.0 » fusionnée ; PR de maintenance refaite puis fusionnée (un pipeline rouge ou gris
  « killed » entre-temps est normal) ; plus aucun pipeline en cours.

**Chapitre 11 — Lire les rapports** : reprise guidée de l'étape 7 du plan de recette, un lien par rapport (commentaires MCA,
commit de l'IA, historique de l'issue, SonarQube), plus le verdict de la console (OK / KO / NON CONCLUANT). Joué seulement après un
test réussi : après un KO ou un NON CONCLUANT (T86 (c), décision D26), le chapitre en cours est marqué « interrompu », sans les constats
d'un test réussi, et la console raconte à la place **« Ce qui s'est passé »** en mots simples : où le test s'est arrêté et pourquoi, ce qui
devait arriver et n'est pas arrivé (titres, jamais d'identifiants), où en sont la PR de sécurité, la production et la dette, les chapitres
non joués, et le remède (« Quitter le test », puis relancer). Une commande de retenue refusée par la plateforme arrête le test et le dit.

**Chapitre 12 — Remettre la plateforme en état** : même présentation que le chapitre 1 (sous-étapes en direct), puis le contrôle
final. *Constat* : bandeau « tempo normal · aucune panne ».

---

## 5. À quoi ressemblerait l'écran (maquettes)

**Écran de test, chapitre en cours** (pendant la remise à zéro) :
```
 Quick Start UAT — demo-break                                   avant t0 · 00:01:42 · pas à pas
 ✔ Préparer ─ ▶ Remise à zéro ─ ○ Contrôle ─ ○ Tempo ─ ○ Le test (7 chapitres) ─ ○ Rapports ─ ○ Remise en état
 ─────────────────────────────────────────────────────────────────────────────────────────────────
 Chapitre 1 — Repartir d'une plateforme propre                    en cours · habituellement 2 à 6 min

 Ce qui se passe
   La plateforme efface tout ce que les tests précédents ont laissé, pour que ce que vous allez voir
   ne dépende que de ce test. L'installation et la production de demo-app ne sont pas touchées.

 Ce que fait la plateforme
   ✔ Le robot des mises à jour (Renovate) est mis en pause                                0:02
   … Le passage de Renovate en cours est arrêté pour démarrer tout de suite   depuis 0:20 · d'habitude < 1 min
   ○ L'ancienne application de démonstration (demo-break) est retirée
   ○ La place libérée dans les machines virtuelles est rendue au Mac
   ○ demo-app est recréée à neuf (même code, aucun historique)
   ○ Les traces des tests précédents sont effacées
   ○ Pannes simulées et délais accélérés annulés, Renovate reprend

 Où regarder    [1] Forgejo — dépôts de ci-admin     [2] Woodpecker — dépôts
 ─────────────────────────────────────────────────────────────────────────────────────────────────
 ⏸ Rien à faire : la console attend la fin de la remise à zéro.
 [ Continuer (grisé) ]  [ t Techniquement ]  [ j Journal ]  [ Ctrl+C Interrompre ]        q Quitter
```

**Fin de chapitre, la plateforme attend** :
```
 Chapitre 1 — Repartir d'une plateforme propre                         ✔ terminé en 4 min 08
   ✔ … (les 7 sous-étapes)

 Ce que vous devez constater
   → [1] Forgejo : demo-break n'existe plus ; demo-app : 0 PR, 0 issue
   → [2] Woodpecker : demo-app n'a aucun pipeline
 ─────────────────────────────────────────────────────────────────────────────────────────────────
 ⏸ La plateforme vous attend. Prenez le temps de regarder.
 [ J'ai vu — chapitre suivant : vérifier la santé de la plateforme ]   [ Tout enchaîner ]
```

**Après t0, segment qu'on ne peut pas retenir** :
```
 Chapitre 7 — L'IA locale répare le code                     ⏵ la plateforme continue sans vous attendre
   ✔ Défaut de code reconnu : réparation lancée (tentative 1/3)                       t0 + 04:12
   … L'IA corrige et rejoue les tests dans son conteneur        depuis 1 min 10 · d'habitude 1 à 3 min
   ○ La plateforme vérifie et publie la correction
```

Le **journal actuel** reste disponible en entier (touche `j`, ou un panneau qui se déplie). Rien n'est perdu, l'enregistrement de la
séance ne change pas. Il devient simplement secondaire.

---

## 6. Mécanismes (la technique, conséquence du fonctionnel)

### 6.1 Montrer la progression des commandes : des jalons émis par les scripts
- **Problème** : la console devine aujourd'hui l'état d'une commande d'après ses lignes de sortie. C'est fragile, et ça fausse les
  alertes (C2).
- **Proposition** : quand la console les lance (variable `MCA_JALONS=1`), les scripts émettent des lignes de jalon stables et
  lisibles par la machine, par exemple `::jalon:: retrait-projet demo-break` ou `::attente:: renovate-passage 40/180`. Lancés à la
  main dans un terminal, ils n'affichent rien de nouveau (aucun changement pour l'exploitation).
- **Où** : `acceptance_mca.sh` (`remise_a_zero`, `projet_retirer`, `demo_app_a_neuf`, `projet_ajouter`, `renovate_arreter_passage`,
  `wait_for`), `pace_mca.sh`, les grandes rubriques de `--verify`, `trim_nodes`.
- **Côté console** : le scénario associe chaque jalon à sa phrase fonctionnelle (§6.4). Un jalon inconnu est ignoré, pas d'erreur. Le
  temps écoulé est compté par la console elle-même, ce qui suffit déjà à ce que l'écran ne paraisse jamais figé, même sans ligne
  `::attente::`.
- **Tests** : `test_recette_helpers.sh` (jalons présents et dans l'ordre, avec les faux `kubectl`/`curl` existants) ; tests du noyau
  (jalon → sous-étape) ; tests d'écran (sous-étape cochée, temps écoulé qui avance).

### 6.2 Séparer les vraies alertes des simples informations
- Ne plus classer une ligne d'après des mots (`ERREUR_DANS_LIGNE`). Une alerte = une ligne que le script marque lui-même `⚠` ou `✖`
  (les fonctions `warn` et `die` le font déjà). Plus un code de sortie non nul.
- Une liste de lignes de confort masquées pendant le test, tenue dans le scénario : « N'OUBLIEZ PAS… » (`acceptance_mca.sh:181`), les
  instantanés Time Machine (`mca-init-day0-kiac_mca.sh:613` ; ils restent visibles dans le journal). Les mots de passe par défaut
  (`:2441`) passent au chapitre 0, une seule fois.
- Test : rejouer la sortie réelle du 23/10 (copiée en donnée de test, sans secret). Il doit en sortir **0** alerte pour la remise à zéro,
  le contrôle et le tempo, au lieu de 5.

### 6.3 Arrêts avant t0 : la console suffit
Avant t0, c'est la console qui lance chaque commande : il suffit de ne pas lancer la suivante avant « Continuer ». Le déroulé sait déjà
le faire (les questions y sont bloquantes). Il faut seulement une question « chapitre suivant ? » à la fin de chaque chapitre en mode
pas à pas, et un « Pas encore » qui **attend** au lieu de reposer la question toutes les 5 s (C7). **Aucune modification de la
plateforme.**

Une précaution : la plateforme passe en tempo rapide au chapitre 3, mais demo-break n'existe qu'au chapitre 4. Entre les deux, une
longue pause ne fait passer Renovate (toutes les minutes) que sur demo-app, sans effet sur le test.

### 6.4 Le modèle « chapitre » dans le scénario
Ajout à `quick_start.toml` d'une section `[[chapitre]]`, des données seulement, comme le reste du fichier :
```toml
[[chapitre]]
id = "remise-a-zero"
titre = "Repartir d'une plateforme propre"
fonctionnel = """La plateforme efface tout ce que les tests précédents ont laissé…"""
technique = """Remise à zéro de la recette (./reset_mca.sh acceptance) : …"""
actions = ["remise-a-zero"]                # ou etapes = ["5.2", "5.3"] après t0
sous_etapes = [ { jalon = "renovate-pause", texte = "Le robot des mises à jour (Renovate) est mis en pause" }, … ]
constater = [ { texte = "demo-break n'existe plus ; demo-app : 0 PR, 0 issue", lien = "forgejo_depots" }, … ]
duree = { habituelle = "2 à 6 min" }
arret = "garanti"                          # garanti | retenue | aucun
```
- `scenario.valider` vérifie que chaque action et chaque étape appartient à **un seul** chapitre, et que chaque chapitre a son texte
  fonctionnel et au moins un constat. Le moteur et les conditions des étapes ne changent pas : un chapitre ne fait que **regrouper**.
- Le déroulé émet de nouveaux évènements : `chapitre_debut`, `sous_etape`, `chapitre_fin`, `attente_utilisateur`. `--fil` et `--json`
  les montrent sans jamais s'arrêter.

### 6.5 Arrêts après t0 : il faut une capacité nouvelle de la plateforme → décision D21 (§7)

### 6.6 Ce qui ne change pas
Les commandes lancées et leur ordre, la confirmation unique de la remise à zéro (D17), l'enregistrement de la séance, le rejeu hors
cluster, les conditions de fin et le verdict, les modes `--fil`, `--json` et `--repondre-oui`, la question de fin (« Quitter le test » / « Rester pour regarder », T77) à
tout arrêt dès que le tempo est posé.

---

## 7. Décision à prendre

### D21 (proposée) — Quick Start pas à pas : la plateforme doit-elle vraiment s'arrêter entre deux chapitres après t0 ?

- **Situation actuelle [Vérifié]** : après l'enregistrement de demo-break (t0), la plateforme enchaîne seule : Renovate passe toutes les
  minutes, le pipeline démarre à chaque PR ou commit, le contrôleur réagit toutes les 5 s (réparation, fusion, mise en production,
  scan). La console ne peut rien suspendre : le contrôleur n'a aucun interrupteur (`mca_controller.py`, `reconcile_once` ; seul
  `halted` existe, après un échec en production). La règle écrite le confirme : « après t0, … la console ne peut pas la mettre en pause »
  (`CLI_PLAN_REALISATION.md` §5.2ter). Du chapitre 4 au chapitre 10, tout se déroule en ≈ 17 à 18 min sans arrêt.
- **Question** : vous voulez que la plateforme soit suspendue entre deux chapitres, pour avoir le temps de regarder. Avant t0, c'est
  faisable sans toucher à la plateforme (§6.3). Après t0, il faut choisir **jusqu'où** la plateforme sait attendre. C'est à vous de
  décider : cela ajoute au contrôleur un mode d'attente qui n'existe pas (architecture). Il faut aussi garantir que ce mode ne retardera
  jamais un correctif réel (règle R1, « patcher le plus vite possible »).

- **Option A — Lecture à votre rythme, sans arrêter la plateforme.**
  - *Ce qui se passe* : la plateforme avance comme aujourd'hui. La console enregistre tout, puis présente les chapitres l'un après
    l'autre, quand vous le décidez. Si la plateforme a pris de l'avance, l'écran le dit (« la plateforme en est déjà au chapitre 8 ;
    vous le verrez dans l'ordre »). Les liens montrent l'objet exact de chaque chapitre (PR #2, pipeline #5…), mais la page du
    navigateur montre son état **du moment** (par exemple une PR déjà réparée).
  - *Pour vous, qui jouez la recette* : vous lisez à votre rythme, mais vous n'observez pas toujours la plateforme « en direct ».
  - *Pour les développeurs* : rien ne change.
  - *Pour l'administrateur* : rien ne change sur la plateforme, aucun risque d'exploitation.
  - *Pour les applications dans la chaîne* : rien ne change.
  - *Coût* : faible, la console seule (≈ 0,5 jour en plus du reste du plan, estimation). *Réversible* : oui, sans trace.
- **Option B — Retenue de démonstration, sur les projets de recette seulement (recommandée).**
  - *Ce qui se passe* : à chaque arrêt marqué « retenue » au §4, la plateforme attend vraiment votre « Continuer ». Elle peut retenir
    **les gestes dont elle est l'auteur** : le passage de Renovate (après le chapitre 4 et après le chapitre 9), le lancement de la
    réparation par l'IA (après le chapitre 6), la fusion (avant la mise en production), le scan de la production (après la mise en
    production). Elle ne peut **pas** retenir ce qui démarre tout seul : un pipeline lancé par une PR ou un commit (≈ 1 à 2 min), l'IA
    déjà au travail (1 à 3 min), le déploiement par Argo CD (≈ 1 min). Ces moments-là sont montrés en direct, avec le badge
    « ⏵ continue sans vous attendre ». La retenue n'existe qu'en tempo rapide et pour les projets du kit de recette (jamais demo-app,
    jamais un vrai projet). Elle se lève toute seule au bout de 15 min (l'écran le dit), ainsi qu'à toute sortie de la console, à
    toute interruption et à toute remise à zéro.
  - *Pour vous* : vous observez chaque état dans le navigateur au moment où il est vrai (PR rouge avant réparation, préproduction
    verte avant fusion, production à jour avant le scan). Un test pas à pas dure ce que vous voulez (≈ 25 min sans pause, 45 à 60 min
    en lisant tout). Le mode continu reste identique à aujourd'hui.
  - *Pour les développeurs* : rien ne change. Leurs projets ne peuvent pas être retenus.
  - *Pour l'administrateur* : un nouveau réglage, refusé hors tempo rapide ou hors projet de recette. `--verify` signale une retenue
    restée active (un oubli se voit) ; la remise à zéro la lève. Il faut ajuster deux surveillances existantes, pour ne pas les
    tromper : le témoin « Renovate ne passe plus » alerterait au bout de 2 min de retenue en tempo rapide, et une préproduction de plus
    de 10 min serait retirée. Pendant une retenue, ces deux surveillances doivent ignorer le projet retenu. Mise en service par le
    cycle court du contrôleur (quelques minutes).
  - *Pour les applications dans la chaîne* : aucune en production. demo-break n'est qu'un projet de démonstration ; la retenue ne peut
    jamais retarder le correctif d'une vraie application (R1).
  - *Coût* : ≈ 1,5 à 2 jours d'agent (contrôleur, tests unitaires, console, cycle court, deux passages réels pour la preuve ;
    estimation à partir de T25 et T66, non mesurée). *Réversible* : oui. Sans retenue posée, le contrôleur se comporte exactement comme
    aujourd'hui ; on peut retirer la fonction plus tard.
- **Option C — B, plus la retenue des pipelines eux-mêmes.**
  - *Ce qui se passe* : comme B, mais un pipeline ne démarre plus de lui-même. Il attend dans Woodpecker « en attente d'approbation »,
    jusqu'à votre « Continuer ». On peut alors séparer « la PR arrive » de « les tests cassent », et « l'IA publie » de « la chaîne
    revérifie ». *Hypothèse à vérifier* : réglage d'approbation des pipelines de la version installée de Woodpecker.
  - *Pour vous* : un arrêt à chaque chapitre, sans exception.
  - *Pour les développeurs* : rien (projets de recette seulement).
  - *Pour l'administrateur* : on modifie la configuration Woodpecker des projets de recette pendant le test, puis on la rétablit
    (remise à zéro). C'est un risque de plus : une approbation oubliée bloque le projet, et la surveillance « PR sans pipeline »
    (`PIPELINE_MISSING_SECONDS`) doit l'ignorer.
  - *Pour les applications* : aucune en production.
  - *Coût* : B plus ≈ 1 jour (estimation). *Réversible* : oui, avec la même précaution.
- **Si vous ne décidez pas** : on réalise tout ce qui ne dépend pas de cette décision (§8, lots U1 à U5). Avant t0, les arrêts sont
  garantis. Après t0, les chapitres s'affichent un par un **à votre rythme, sans arrêter la plateforme** (c'est l'option A, faute de
  mieux). Le badge « ⏵ continue sans vous attendre » reste affiché en permanence après t0.
- **Recommandation : B.** Elle répond à votre demande (« que le système soit suspendu ») partout où la plateforme peut l'être sans
  tricher. Les seuls moments non retenus sont courts (1 à 3 min) et montrés en direct. C ajoute de la complexité et un risque
  d'oubli pour gagner deux arrêts ; on pourra l'ajouter plus tard si B ne suffit pas.
- **Tâches bloquées** : le lot U6 (§8). **Peuvent avancer** : U1 à U5, U7 (textes avant t0), U8.
- *Détails techniques pour l'agent* : retenue par projet dans l'état du contrôleur (`S.data["demo_hold"][projet] = {portes, posée_à,
  expire_à}`) ; API `/api/admin/demo-hold` (poser, lever) refusée si `ACCELERATED` est faux ou si le projet n'est pas un projet de
  recette ; portes testées avant `start_repair`, la fusion de `reconcile_merges`, `scan_production_due` (par projet) ; Renovate retenu
  par la suspension du CronJob (déjà utilisée), avec exemption du témoin `renovate_watch` et de `cleanup_previews` pendant la retenue ;
  levée par `forget-project` et `remise_a_zero` ; contrôle `--verify` « retenue de démonstration active » ; console : un appel à
  `acceptance_mca.sh demo-hold on|off` (nouvelle sous-commande, à ajouter au catalogue et à `ALL_COMMANDS.md`) ; règle
  `CLI_PLAN_REALISATION.md` §5.2ter à réécrire ; registre `ARCHITECTURE_ET_DECISIONS.md` §4.

**Lien avec D18 (tranchée le 27/10/2026 : option B, réalisation T77 après feu vert)** : D18 décide si la remise à zéro **attend** la fin du passage de Renovate en cours (aujourd'hui, au
plus 3 min ; 1 min 40 environ le 23/10 à 16:18, d'après la sortie) ou l'**arrête net** (quelques secondes). Avec ce plan, l'attente sera
au moins **visible et expliquée** (sous-étape 2 du chapitre 1). Choisir l'option B de D18 la ferait presque disparaître.

---

## 8. Plan de transformation (lots)

Les estimations sont des temps d'agent, non mesurés. Chaque lot se termine par `./check_all.sh` vert, puis un commit et une poussée
(un lot = un sujet).

| Lot | Contenu | Dépend de | Plateforme touchée ? | Estimation |
|---|---|---|---|---|
| **U1** | **Nettoyage immédiat** : identifiants et but retirés du journal (chapitre 0 seulement, E4) ; alertes décidées par le script et non plus par des mots (§6.2), lignes de confort masquées ; « Pas encore » qui attend au lieu de reposer la question (C7) ; vérification et correction de C8 (fermeture de l'écran avec tempo actif) | — | non | 0,5 j |
| **U2** | **Jalons dans les scripts** (§6.1) : remise à zéro, retrait de projet, demo-app à neuf, ajout de projet, attente de Renovate, tempo, rubriques de `--verify` ; muets hors console | — | scripts du kit de recette (comportement inchangé hors console) | 0,5 à 1 j |
| **U3** | **Modèle « chapitre »** dans le scénario et le noyau (§6.4) : validation, évènements, rejeu ; textes premier jet du §4.1 | U2 | non | 1 j |
| **U4** | **Nouvel écran de test** (§5) : barre des chapitres, carte du chapitre, sous-étapes avec temps écoulé et durée habituelle, constats avec liens, badge ⏸ / ⏵, boutons permanents ; journal actuel en panneau secondaire (`j`) | U3 | non | 1,5 à 2 j |
| **U5** | **Arrêts avant t0 et rythmes** (§6.3, E9) : « J'ai vu — chapitre suivant », « Tout enchaîner », choix du rythme au chapitre 0 ; après t0, présentation à votre rythme (option A par défaut) | U4 | non | 0,5 j |
| **U6** | **Retenue de démonstration après t0** (selon D21 ; option B) : contrôleur, kit de recette, `--verify`, console ; cycle court | D21, U5 | **oui** (contrôleur, recette seulement) | 1,5 à 2 j |
| **U7** | **Validation sur la plateforme réelle** : un passage en continu, un passage pas à pas ; mesure de la durée de chaque sous-étape ; textes et constats corrigés d'après ce qu'on voit vraiment dans le navigateur | U5 (puis U6) | non (recette normale) | 0,5 à 1 j, dont 2 passages de 30 à 60 min |
| **U8** | **Documents** : `CLI_PLAN_REALISATION.md` (§4.4, §5.2, §5.2ter), `USER_ACCEPTANCE_TEST_PLAN.md` (Quick Start : la console guide chapitre par chapitre), `ALL_COMMANDS.md` (touches, rythme, variable `MCA_JALONS`, sous-commande de retenue), manuels si U6 | chaque lot | non | au fil des lots |

Critères d'acceptation communs (vérifiés en U7) :
- à aucun moment l'écran ne reste plus de 5 s sans qu'un compteur ou une sous-étape bouge ;
- pendant la remise à zéro, chaque sous-étape apparaît cochée à son tour, avec son temps ;
- la séance du 23/10 rejouée ne produit plus de fausse alerte ⚠ : 0 au lieu de 5 ;
- les identifiants n'apparaissent qu'au chapitre 0 ;
- en pas à pas, avant t0, aucune commande n'est lancée avant « Continuer » ; avec U6, aucun geste retenu n'est fait avant « Continuer » ;
- en mode continu, et avec `--fil`, `--json` et `--repondre-oui`, la durée et le verdict sont les mêmes qu'aujourd'hui ;
- chaque constat du §4.1 a été vu tel quel dans le navigateur lors d'un passage réel (sinon, le texte est corrigé).

Ordre conseillé : U1 (gain immédiat sur ce que vous avez vu), puis U2 → U3 → U4 → U5, puis U7 sur la partie avant t0. U6 vient après
la décision D21, puis U7 en entier.

---

## 9. Points ouverts et pistes à mesurer

- **Place rendue au Mac pendant la remise à zéro** : en cas de retrait d'un projet, la remise à zéro rend au Mac la place libérée dans
  les VM (le 23/10 : 162 Go → 260 Go libres). Sa durée n'est pas connue, car la sortie n'est pas horodatée ligne par ligne. Les jalons
  d'U2 la mesureront. Si elle pèse, on pourra proposer de ne la faire que lorsque la place libre sur le Mac passe sous 100 Go. Cela
  demanderait votre accord : c'est une règle d'exploitation (`AGENTS.md` §5).
- **Résidu `demo-app2` dans Woodpecker** (signalé précédemment) : sujet séparé, hors de ce plan.
- **Durées habituelles affichées** : celles du §4 viennent des mesures de L4.8 et de la séance du 23/10. Elles seront remplacées par les
  mesures d'U7.
- **Chapitre 11 (rapports)** : faut-il que la console montre elle-même le texte des commentaires MCA ? Proposition : non, des liens
  seulement. La plateforme a des pages pour ça, et le but est d'apprendre à les lire.

---

## 10. Ce qui a été vérifié pour écrire ce plan

- Lus : `mca/console/scenarios/quick_start.toml`, `mca/console/deroule.py`, `mca/console/ui/ecrans.py` (écrans Présentation
  et Test), `mca/console/fil.py` (filtre des lignes), `reset_mca.sh`, `acceptance_mca.sh` (`remise_a_zero`,
  `projet_retirer`, `demo_app_a_neuf`, `renovate_pause`, `renovate_arreter_passage`), `mca_controller.py` (`reconcile_once`,
  `halted`), `USER_ACCEPTANCE_TEST_PLAN.md` (étapes 6 à 8), `CLI_PLAN_REALISATION.md` §5.2ter, `ARCHITECTURE_ET_DECISIONS.md` §3,
  fiche D18.
- Séance réelle du 23/10/2026 16:18 : `deroule.log` et `sorties/remise-a-zero.log` (durées et lignes citées au §2).
- **Non vérifié** : le cluster (aucune commande lancée) ; le réglage d'approbation des pipelines de Woodpecker (option C) ; ce que
  l'utilisateur a vu à la fermeture de l'écran à 16:24 (C8).
