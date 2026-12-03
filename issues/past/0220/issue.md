---
title: Revue du Quick Start par l'utilisateur
labels: []
---
## Contexte
Revue du Quick Start joué depuis la console, écrite par l'utilisateur.

1. le menu de l'interface est tout à gauche dans un encadré étroit. A corriger. regarde des exemples sur internet si besoin pour avoir quelque chose d’accueillant et d'ergonomique
2. une fois dans le partie TEST -> UAT ... "Recette rapide / Quick Start UAT — la raison d'être du projet — demo-break". tout en haut dans la zone bleue, pas besoin de "Chapitres ✔ ✔ ✔ ✔ ✔ ○ ○ ○ ○ ○ ○ ○ ○ —". "chapitre 4/12 : Une application vulnérable arrive sur la plateforme" suffit.
3. la partie lof horodaté en dessous des explications, après la barre orange : je n'avais pas compris qu'il fallait scroller pour voir les infos/logs supplémentaires ... une solution ? de plus, met un retour a la ligne entre les entrées de chaque logs, que ça respire un peu. (ex: entre "14:34:54  ▶ Mode démonstratio ..." et "14:34:55  ✔ retenue-poser ..." puis "14:34:55  ▶ Enregistrement de demo-break dans la chaîne ... " : Mettre un retour a la ligne, idem entre chaque entrées.)
4. tu dis "Forgejo : l'issue « MCA — dette de sécurité » n° 1 est ouverte, avec 2 failles (marked 3.0.8, corrigée en 4.0.10)." ... indique plutôt "2 failles sont présentes provenant de la librairie marked 3.0.8, corrigée en 4.0.10."
5. "Il n'y a pas encore de production, car une application vulnérable n'est jamais déployée par une PR ordinaire" ?? phrase bizarre, sous-entend qu'il y a plusieurs type de PR ... des "ordinaires " et d'autres ?? non. Il n'y a qu'un type de PR ... des PR git. D'autre part, une application vulnérable n'est jamais déployée via une PR ... bah si, si on a pas vu le soucis déjà et une application peut etre déployé par une PR ... bref pas clair !
6. "À partir de la fin de la commande (t0), plus rien n'est lancé par vous : vous regardez la plateforme travailler seule." ?? a quoi ça sert cette indication ?
7. "Enregistrement de demo-break dans la chaîne — ./acceptance_mca.sh project add demo-break" ... c bizarre d'ajouter "./acceptance_mca.sh project add demo-break" . c'est une commande interne pour les tests uniquement ... l'utilisateur va croire qu'il faut obligatoirement passer par cette commande pour ajouter un projet dans Forgejo.
8.

```
14:34:56  … ajouter-demo-break — Le dépôt et son code sont créés
14:34:56  … ajouter-demo-break — Sa base de déploiement est préparée
14:34:57  … ajouter-demo-break — Son contrat est inscrit
14:34:59  … ajouter-demo-break — Il est enregistré dans la chaîne : protections, pipelines
14:35:11  … ajouter-demo-break — La plateforme contrôle main : elle doit trouver les failles connues
14:35:32  … ajouter-demo-break — Le robot des mises à jour le surveille désormais
14:35:34  ✔ ajouter-demo-break — terminé en 38 s (80 lignes, voir sorties/ajouter-demo-break.log) — d : déplier / plier
```

... "Sa base de déploiement est préparée" est-ce utile pour le user ? ça veut rien dire ... tu as fait qq chose sur le depot argo ? explique ! "Son contrat est inscrit" idem ?! "Il est enregistré dans la chaîne : protections, pipelines" ..?! détail ... on en est ou fonctionnellement. "terminé en 38 s (80 lignes," ??! on s'en fout. "— d : déplier / plier" c déja indiqué dans les commandes en bas, non nécessaire.

9. "✔ t0 — demo-break enregistré (t0) : la faille est connue de la plateforme, Renovate passe dans la minute" ... bah non, c'est Renovate qui va trouver la faille ... donc elle est pas connu de la plateforme avant que Renovate passe ! ou alors on a un soucis.
10. "✔ 5.1 — pipeline de référence n° 1 vert ; issue n° 1 « dette de sécurité » ouverte : 4 failles connues En enregistrant le projet," ... mets les titres en gras ou autre qu'on les distingue bien du texte "normal"/explicatif qui suit. De plus, ... 4 failles ? ou 2 ? pas clair !

11. Ça serait bien d'indiquer les chapitres dans la partie Logs (sous la barre orange)
12.

```
Chapitre 8/12 — La chaîne revérifie tout

⏵ En continu : tout s'enchaîne sans arrêt.
Durée habituelle : environ 3 min · en cours depuis 00:39
```

... ça sert a quoi d’avoir "⏵ En continu : tout s'enchaîne sans arrêt." la ? a rien. ça doit être tout en bas avec les autres commandes.

13. "PR n° 3 validée en MODE DÉGRADÉ : une analyse (OSV ou SonarQube) n'a pas pu être faite ; le commentaire MCA de la PR dit laquelle", "Les failles restantes et les problèmes non corrigés sont suivis dans l'issue « MCA — dette de sécurité » du dépôt.". Je ne comprends pas ? dette de sécurité ? explique moi

14.

```
15:24:09  … Fin du test programmée : dans 5 min la plateforme passera d'elle-même en Pause (à 15 h 29)
Même si vous fermez la console, la Pause viendra à l'heure dite, sauf si vous quittez le test avant.
Journal : /tmp/mca-console/20261028-143024-quick-start/fin-test.log
15:24:09  ? Test terminé (verdict KO). Quitter le test maintenant ?
Réponses possibles : [1] Quitter le test · [2] Rester pour regarder
```

?? qu'est-ce qu'il s'est passé ? il y a un soucis ???

## Attendu
- [x] Points 1 à 13 traités par MCA-218
- [x] Point 14 traité par MCA-215 et MCA-216
