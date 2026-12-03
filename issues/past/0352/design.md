# Conception — un verdict clair à la fin de `--verify`

Ce document dit quel message ajouter à la fin de `bin/mca-init-day0-kiac_mca.sh --verify` pour que l'utilisateur sache tout de
suite si la plateforme marche ; les faits sont dans `research.md`. Rien n'est réalisé sans le feu vert de l'utilisateur.

## 1. Ce qui doit marcher

À la fin de `--verify`, sans rien lire d'autre, l'utilisateur sait si tout fonctionne ou si la plateforme ne fonctionne pas
entièrement, et combien de contrôles ont échoué. C'est la dernière chose affichée, dans un terminal comme dans la console.

## 2. Le message

Après tout le reste du résumé, en mode `verify` seulement, un bloc de quatre lignes : une ligne vide, une ligne de 73 signes `=`
(comme les titres du script), le verdict, une seconde ligne de `=`.

Trois verdicts. Les nombres viennent des rubriques déjà affichées : contrôles réussis (« TESTÉ »), points en attente (« EN ATTENTE
D'AMORÇAGE »), contrôles en échec (« ÉCHECS / NON CONCLUANT ») ; le total est réussis + échecs.

| Cas | Code de sortie | Ligne de verdict (exemple) |
|---|---|---|
| aucun échec, aucun point en attente | 0 | ` ✔ VERDICT : TOUT FONCTIONNE — 24 contrôles réussis, aucun échec.` |
| aucun échec, des points en attente (Pause…) | 0 | ` ✔ VERDICT : TOUT FONCTIONNE — 24 contrôles réussis, aucun échec ; 1 point à connaître dans « EN ATTENTE D'AMORÇAGE » ci-dessus.` |
| au moins un échec | 1 | ` ✗ VERDICT : LA PLATEFORME NE FONCTIONNE PAS ENTIÈREMENT — 2 contrôles en échec sur 26, détail dans « ÉCHECS / NON CONCLUANT » ci-dessus.` |

Singulier pour 1 (« 1 contrôle réussi », « 1 point à connaître », « 1 contrôle en échec sur 25 »), pluriel au-delà. Avec des échecs,
les points en attente ne sont pas cités : le verdict dit d'abord ce qui ne marche pas.

Fin d'une vérification, plateforme en Pause, mots de passe par défaut (lignes d'avant raccourcies) :

```text
Forgejo    : http://forgejo.local     Woodpecker : http://woodpecker.local     SonarQube : http://sonarqube.local
Non testé par ce script (…) : mise à jour Renovate nominale,
régression → agent OpenHands → commit, plafond de tentatives, panne oMLX/OSV, promotion et rollback, concurrence.

⚠ Mots de passe administrateur PAR DÉFAUT en service (Forgejo ci-admin et/ou SonarQube admin).
  Pour une installation durable : …
  puis réinstallez (…). Voir docs/manuals/administrator/operating-principles.md.

=========================================================================
 ✔ VERDICT : TOUT FONCTIONNE — 24 contrôles réussis, aucun échec ; 1 point à connaître dans « EN ATTENTE D'AMORÇAGE » ci-dessus.
=========================================================================
```

## 3. Ce qui ne change pas

- Les contrôles, leur ordre, les rubriques du résumé et leurs textes ; le code de sortie (1 dès qu'un contrôle échoue).
- Les autres modes du Day-0 (installation, `--finalize`…) : pas de verdict. L'installation en une commande a déjà le sien
  (`bin/setup_mca.sh`, étape 12).
- La console : elle affiche la sortie du script, verdict compris ; sa ligne « Terminé code … » ne change pas.

## 4. La fenêtre de la console

Le bloc ajoute 4 lignes aux 8 qui suivent déjà les points d'échec (`research.md` §3) : la rubrique « ÉCHECS / NON CONCLUANT » et
ses points restent dans les 20 dernières lignes jusqu'à 7 échecs (11 aujourd'hui). Au-delà, la console cite le verdict, qui contient
« échec » (`_MARQUE_ECHEC`) : elle dit encore qu'un contrôle a échoué, sans dire lequel. Un test le garde pour 5 échecs.

## 5. Tests

Dans `code/tests/test_day0_generation.sh`, qui charge déjà le script sans l'exécuter (`MCA_SOURCE_ONLY=1`) : les trois verdicts,
au caractère près ; aucun verdict hors du mode `verify` ; la rubrique des échecs dans les 20 dernières lignes avec 5 échecs et les
mots de passe par défaut ; preuve que les trois verdicts échouent avec l'ancien script. Détail : `plan.md` §2.1.

## 6. Essai réel

`--verify` lancé sur le cluster de test depuis le clone de l'agent d'exécution : le verdict est la dernière chose affichée et
correspond au code de sortie et aux rubriques. Jamais pendant que la plateforme est arrêtée, ni pendant le lot B d'MCA-351 :
`--verify` démarrerait la plateforme (`research.md` §4).

## 7. Choix de l'agent (à revoir si besoin)

- Verdict en mode `--verify` seulement : c'est la demande ; l'installation a son propre verdict.
- Points en attente annoncés « à connaître », sans changer le verdict : en mode `verify`, ce sont des informations, jamais des
  échecs (`research.md` §2).
- Verdict encadré en dernier, plutôt qu'avant les lignes d'information : c'est la fin que l'utilisateur lit ; la fenêtre de la
  console le permet (§4).
- Rien d'autre n'est retouché (titre « RÉSUMÉ … », nom de la rubrique « EN ATTENTE D'AMORÇAGE », avertissement des mots de passe) :
  le minimum qui répond à la demande (`AGENTS.md`, règle n° 4).
