---
title: "Robustesse du contrôleur : défauts relevés au point d'étape du 29/10"
labels: [bug, security]
---
## Contexte
Partie de : MCA-241.

Une erreur après une fusion réussie laisse le correctif hors de la production. Si la promotion GitOps échoue après la fusion (par exemple, poussée vers apps-gitops impossible), la PR passe « escaladée ». Personne ne rejoue la promotion, la dette affiche la faille comme corrigée, et l'alerte « fusionné non déployé » (MCA-113) ne la voit pas. La production reste vulnérable sans alerte

Où (relevé du point d'étape) : `mca_controller.py:3369-3376`, `2765`, `3270`.

Correction proposée par le rapport : Après une fusion acceptée, ne jamais escalader : laisser `merged` pour que la promotion soit rejouée, ou la compter dans l'alerte « non déployé ».

Regroupement du 07/11/2026, décidé par l'utilisateur (« 2.1 oui », question 2 du bilan du projet) : cette issue reprend MCA-243, MCA-244, MCA-245, MCA-254, MCA-255 et MCA-274, fermées comme doublons d'elle ; une case chacune à la fin d'« Attendu », le détail reste dans leur fil. Les cases qui précèdent sont celles de cette issue.

## Attendu
- [x] Corrigé, avec un test qui reproduit le constat et échoue avant la correction
- [x] `bin/check_all.sh` vert ; contrôleur déployé sur la plateforme de test, une PR de test menée jusqu'à la production, et le défaut principal reproduit en vrai : écriture vers la production bloquée puis rétablie, décalage signalé, nouvel essai automatique, correction mise en production (décision 3.2 du 12/11/2026)
- [x] MCA-243 : une erreur réseau pendant le traitement d'un échec ne fige plus la PR
- [x] MCA-244 : une relance de pipeline ratée est retentée
- [x] MCA-245 : une PR corrigée à la main après escalade repart normalement
- [x] MCA-254 : le plafond de préproductions tient avec deux demandes simultanées
- [x] MCA-255 : retirer un projet oublie aussi ses failles sous exception
- [x] MCA-274 : chaque clé du contrat a un effet, ou disparaît
