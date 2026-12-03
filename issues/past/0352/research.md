# Recherche — la fin de `--verify` ne donne pas de verdict

Ce document rassemble les faits relevés le 02/11/2026, en lecture seule, sur ce qu'affiche la fin de
`bin/mca-init-day0-kiac_mca.sh --verify` et sur ce qui lit cette fin. Les numéros de ligne citent `main` (`e9aea83`).

## 1. Ce qu'affiche la fin de `--verify`

- Le mode `verify` finit par `print_summary` (`bin/mca-init-day0-kiac_mca.sh:3081`), puis sort avec le code 1 s'il y a au moins
  un échec (ligne 3082). Rien n'est affiché après : le piège de sortie `cleanup` (ligne 355) n'écrit rien.
- `print_summary` (lignes 2814 à 2847) affiche, dans cet ordre :
  1. le titre « RÉSUMÉ — ne pas lire « installé » comme « validé de bout en bout » » ;
  2. les rubriques « INSTALLÉ : » et « CONFIGURÉ : » (vides en mode `verify`), puis « TESTÉ (preuve obtenue pendant cette
     exécution) : » ;
  3. s'il y en a, « EN ATTENTE D'AMORÇAGE : » puis « ÉCHECS / NON CONCLUANT : » ;
  4. une ligne vide, les adresses de Forgejo, Woodpecker et SonarQube, et deux lignes « Non testé par ce script … » ;
  5. avec les mots de passe par défaut (lignes 114 et 116) : une ligne vide et trois lignes « ⚠ Mots de passe administrateur PAR
     DÉFAUT en service … puis réinstallez … » ;
  6. si le jeton Woodpecker est en attente : neuf lignes d'aide.
- Aucun verdict : ni « tout fonctionne », ni le nombre d'échecs. Avec les mots de passe par défaut, le cas normal d'une preuve de
  concept (`AGENTS.md`, règle n° 4), les dernières lignes sont un avertissement, même quand tous les contrôles sont verts.

## 2. Les points « en attente » de `--verify` sont des informations

- En mode `verify`, `verify_operations` et le contrôle de Renovate ajoutent des points « en attente », jamais des échecs (commentaire
  de la ligne 2310 : « un avertissement, jamais un échec ») : plateforme en pause (ligne 2316), Pause du contrôleur non posée
  (2318), plateforme en test (2321), mode accéléré de recette (2308), retenue de démonstration (2328), préproductions gardées pendant
  la Pause (2355), état de la base de failles de Renovate (2232, 2244, 2279), re-promotion en cours (2122).
- Une plateforme en Pause, son état habituel, a donc toujours au moins un point « en attente » : « plateforme en pause depuis … :
  aucune mise à jour de sécurité n'est appliquée ». Le code de sortie reste 0.

## 3. Ce qui lit cette fin

- La console garde les 20 dernières lignes de la sortie d'une commande, lignes vides comprises
  (`code/mca/console/execution.py:29`, `DERNIERES_LIGNES = 20`, et ligne 293).
- `echecs_du_resume` (`code/mca/console/deroule.py:243`) y cherche la rubrique « ÉCHECS / NON CONCLUANT : » (`_RUBRIQUE_ECHECS`,
  ligne 170) et les lignes « - … » qui la suivent ; `diagnostic` (ligne 257) en fait la cause affichée quand un prérequis du Quick
  Start échoue. Si la rubrique sort de la fenêtre, la cause retombe sur les lignes qui contiennent « échec », « erreur »…
  (`_MARQUE_ECHEC`, ligne 167).
- Après les points d'échec viennent aujourd'hui 8 lignes (ligne vide, adresses, deux lignes « Non testé », ligne vide, trois lignes
  d'avertissement) : la rubrique et ses points tiennent dans la fenêtre jusqu'à 11 échecs.
- Tests qui figent la rubrique : `code/tests/test_console_deroule.py:369` et 382, `code/tests/test_console_chapitres.py:424`.
- `bin/setup_mca.sh` (étape 12, ligne 866) ne lit que le code de sortie de `--verify`.
- Le script se charge sans s'exécuter avec `MCA_SOURCE_ONLY=1` (ligne 2853) : `print_summary` se teste sans cluster, comme le
  font déjà `code/tests/test_day0_generation.sh`, `test_mac_hosts.sh` et `test_plateforme.sh`. Le mode est la variable `MODE`
  (ligne 30 ; `verify` à la ligne 37).

## 4. Autres faits utiles

- `--verify` démarre une plateforme arrêtée avant de vérifier (`plateforme_assurer_pour_mode`, ligne 320) : un essai réel ne se
  lance jamais pendant qu'une autre issue garde la plateforme arrêtée (MCA-351, lot B).
- Depuis un clone sans fichiers d'installation, l'essai du registre a besoin de l'archive
  `.local/offline-images/docker.io_library_alpine_3.19.1.tar` (ligne 2474) ; sans jeton Woodpecker, le contrôle de son secret
  SonarQube est sauté sans échec (ligne 2145) ; les mots de passe sont ceux de `.local/secrets/mca.secrets.env`, sinon ceux par
  défaut (lignes 114 et 116).
- Documentation de `--verify` : `docs/manuals/commands/all-commands.md` §2.3 (ligne 132), document lu par le code.

## 5. Non vérifié

- La sortie exacte de la vérification lancée par l'utilisateur depuis `/Users/fire/code/projects/mca_test/mca` le 02/11 : elle n'a
  pas été enregistrée dans un fichier, et ce dossier n'a pas été lu (MCA-324). La fin décrite au §1 vient du code.
