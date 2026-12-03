# Registre des campagnes et des écarts du Quick Start

Registre des campagnes jouées et des écarts constatés, repris tel quel du plan de recette utilisateur (archive : le registre vit désormais dans les issues de campagne).

## 9. Registre des campagnes et des écarts

### 9.1 Campagnes jouées
| Campagne | Date | Testeur | Version (`git rev-parse --short HEAD`) | Scénarios OK / KO / NON CONCLUANT / NON JOUÉ | Écarts ouverts | Suite donnée |
|---|---|---|---|---|---|---|
| Quick Start UAT (console) | 28/10/2026, 14:30–15:24 | utilisateur | (relevé de la console `/tmp/mca-console/20261028-143024-quick-start/`) | 0 / 1 / 0 / 0 | E-01, E-02 | MCA-215 (ordre « sécurité d'abord »), MCA-216 (récit honnête, retenue), MCA-218 (revue `CONSOLE_UAT_REVIEW.md`), MCA-217, MCA-219 ; Quick Start rejoué OK par l'agent le 28/10 et le 29/10 (`PLAN_AND_REVIEW.md`, MCA-215 et MCA-216) |

### 9.2 Écarts constatés (ne jamais supprimer une ligne)
| ID | Scénario | Observé | Attendu (manuel / ce plan) | Correction (commit, document) | Statut |
|---|---|---|---|---|---|
| E-01 | Quick Start, 28/10/2026 | la plateforme trouve 4 failles sur `main` et non 2 (deux failles publiées depuis l'écriture du test sur `body-parser` et `qs`) ; la PR du fichier de verrouillage est fusionnée avant la PR de sécurité de `marked`, qui tombe en conflit et est escaladée | 2 failles ; la PR de sécurité réparée par l'IA va en production | plateforme : MCA-215 (une PR de sécurité passe avant les autres), MCA-231 et MCA-229 (la mise à jour du fichier de verrouillage est une PR de sécurité) ; recette : fichier de verrouillage de `demo-break` mis à jour (MCA-216 (a)) | corrigé (prouvé en réel les 28 et 29/10) |
| E-02 | Quick Start, 28/10/2026 | la console raconte un succès alors que le test a échoué ; textes et mise en page à revoir (revue de l'utilisateur, 14 points) | un échec raconté honnêtement, avec les failles réellement trouvées | MCA-216 (b) et (c), MCA-218 ; `CONSOLE_UAT_REVIEW.md` | corrigé ; vérification à l'écran par l'utilisateur en attente (MCA-218) |

Règle : un écart sur un **manuel** est corrigé par l'agent dans le manuel ; un écart sur la **plateforme** devient une tâche `Txx` dans `PLAN_AND_REVIEW.md` §6 ; un écart sur **ce plan** (scénario impossible, attendu faux) est corrigé ici, avec la date.
