# Supervision — une plateforme complète pour chaque clone

Ce document découpe `plan.md` d'MCA-370 en lots qu'un agent d'exécution fait sans se poser de question, avec le prompt de chaque lot et les contrôles que rejoue le superviseur. Le plan dit quoi faire ; ce document dit qui le fait, dans quel ordre et comment on le vérifie.

## Avant de commencer

- **Mission actuelle** : l'utilisateur n'a pas accordé l'orchestration (`AGENTS.md`, règle n° 2) : planification, exécution et vérification sont faites par le même agent, seul, au premier plan. Ce document reste écrit pour un exécutant distinct.
- Dossier de travail : un clone sous `/tmp` (jamais `mca`), branche `mca-370-plateforme-par-clone` ; rejouer : `cd /tmp/mca-371 && git status --short && git log --oneline -5`.
- Le superviseur confie, vérifie, écrit son constat au fil, rend compte ; il ne code pas, ne fusionne pas, ne lit aucun secret.

## Lots

| Lot | Objet | Gestes de l'utilisateur | Durée indicative | Façon de confier |
|---|---|---|---|---|
| A | `--init-clone` (`plan.md` §1) | aucun | 1 h | session ou sous-agent |
| B | `--platforms-check` (`plan.md` §2) | aucun | 1 h 30 | session ou sous-agent |
| C | manuels (`plan.md` §3) | aucun | 30 min | session ou sous-agent |
| D | preuve réelle, deux clones (`plan.md` §4) | aucun pour la preuve (l'accès navigateur reste manuel) | 3 à 4 h d'attente | le superviseur seul |

## Gabarit commun des prompts

```text
Tu es l'IA d'exécution d'MCA-370 (une plateforme complète pour chaque clone). Tu travailles seul, au premier plan : aucun sous-agent, aucun workflow. Tu signes le fil et les commits de ton vrai nom et de ton vrai modèle.

Dossier : /tmp/mca-371, branche mca-370-plateforme-par-clone. Tu ne lis et n'écris que dans ce dossier et dans /tmp.

À lire d'abord, en entier : AGENTS.md ; PROJECT_RULES.md §4 ; issues/future/0370/plan.md (sections du lot) ; design.md (options retenues).

Accord de l'utilisateur : « J'autorise l'exécution du lot <X> du plan d'MCA-370, avec ses tests et ses documents, et rien d'autre. »

Règles : un sujet = un commit « MCA-370 : … » de 72 caractères au plus, poussé aussitôt ; à l'arrêt comme à la fin, tout est commité et poussé (git status --short et git log @{u}.. vides, dits au compte rendu) ; pas de contrôle complet (réservé au lot D) ; aucun secret lu ; ni sudo, ni /etc/hosts ; aucune commande qui agit sur mca-cluster ; aucune fusion ; si la réalité contredit le plan, arrête-toi, écris le constat au fil et pose la question numérotée (skill user-arbitration).

Puis arrête-toi et rends un compte rendu en français : commits, vérifié ou non, chaque fichier modifié et pourquoi. Ne commence pas le lot suivant.
```

## Lot A — `--init-clone`

- **Prérequis** : branche à la tête d'MCA-371 plus les commits de ticket ; arbre propre.
- **Prompt** : gabarit commun, `<X>` = A. Travail : `plan.md` §1. Vérifiable : `bash code/tests/test_day0_generation.sh` → `TOUS LES CONTRÔLES DE GÉNÉRATION RÉUSSISSENT` ; `shellcheck bin/mca-init-day0-kiac_mca.sh` propre ; un commit « MCA-370 : --init-clone, l'identité d'un clone ».
- **Vérification du superviseur** : (1) le test ci-dessus ; (2) dans un dossier jetable, `bin/mca-init-day0-kiac_mca.sh --init-clone` écrit `.local/fast.env` en 600 et ne crée aucune plateforme ; (3) une seconde exécution est refusée (code 2) ; (4) aucune valeur de clé dans la sortie.

## Lot B — `--platforms-check`

- **Prérequis** : lot A vérifié.
- **Prompt** : gabarit commun, `<X>` = B. Travail : `plan.md` §2. Vérifiable : le test de génération ; `shellcheck` ; un commit « MCA-370 : --platforms-check, deux plateformes se gênent-elles ».
- **Vérification du superviseur** : (1) le test ; (2) `bin/mca-init-day0-kiac_mca.sh --platforms-check` depuis un clone sur ce Mac rend `PLATEFORMES : GO` ou un NO-GO expliqué, sans rien modifier.

## Lot C — manuels

- **Prérequis** : lot B vérifié.
- **Prompt** : gabarit commun, `<X>` = C. Travail : `plan.md` §3. Vérifiable : `python3 code/mca/tools/check_project_rules.py | tail -1` → `CONFORMES` ; le test qui lit `all-commands.md` ; un commit « MCA-370 : manuels, une plateforme par clone ».
- **Vérification du superviseur** : relire les quatre documents ; `grep` des options nouvelles dans les manuels.

## Lot D — preuve réelle (le superviseur seul)

Voir `plan.md` §4 : deux clones, installation complète de chacun, contrôle go/no-go, `--verify`, retrait d'un puis de l'autre, `mca-cluster` intact (`--verify` avant et après), contrôle complet. Gestes de l'utilisateur : aucun pour la preuve.

## Fin

Cases d'« Attendu » cochées avec leur preuve au fil ; `in progress` retirée ; déplacement dans `past/` seul dans son commit ; compte rendu ; fusion proposée sans être lancée.
