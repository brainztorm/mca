# Cycle de vie d'une Pull Request

Les étapes que traverse une PR, de son ouverture à la production, et ce qui se passe quand une étape échoue.

Une PR vient de vous (branche de votre projet) ou de **Renovate** (mise à jour de dépendance). Dans les deux cas elle suit la même chaîne. Le pipeline n'est **pas** dans votre dépôt : Woodpecker le demande au contrôleur MCA, qui le fabrique d'après le contrat du projet ; vous ne pouvez pas le modifier (un fichier `.woodpecker*` dans une PR est refusé). Il compte **12 étapes** (10 si SonarQube est désactivé pour le projet, 13 avec Playwright et Sonar, 14 avec l'inspection IA en plus).

## Quand tout se passe bien

```mermaid
sequenceDiagram
    autonumber
    actor Dev as Développeur ou Renovate
    participant Git as Forgejo (Git)
    participant CI as Woodpecker CI
    participant Ctrl as mca-controller
    participant Sonar as SonarQube
    participant Argo as Argo CD
    participant Agent as Agent UI (OpenHands)

    Dev->>Git: ouvre une PR vers main
    Git->>CI: évènement « pull request » : le pipeline démarre
    CI->>Ctrl: candidate-policy : fichiers modifiés, scripts, dépendances rétrogradées
    Ctrl-->>CI: accord (sinon : escalade, voir `escalation.md`)
    CI->>CI: security : scan OSV des dépendances (avant les tests)
    CI->>Ctrl: security-gate : verdict de sécurité
    CI->>CI: install (npm ci) puis regression (tests unitaires)
    opt SonarQube activé pour le projet
        CI->>Sonar: sonar-scan : analyse du code
        CI->>Ctrl: quality-gate : verdict (0 bug, 0 vulnérabilité)
    end
    CI->>CI: build-image : Kaniko construit l'image (poussée dans Forgejo)
    CI->>Ctrl: preview-request : demande d'une préproduction
    Ctrl->>Argo: commit du manifeste dans apps-gitops
    Argo->>Argo: déploie preview-demo-app-prN
    CI->>Ctrl: preview-ready : attend que la préproduction démarre et réponde
    opt Contrat avec tests d'interface
        CI->>CI: playwright-fixed : tests E2E Chromium
        opt Parcours d'inspection IA déclarés
            CI->>Ctrl: ui-agent-request : inspection des parcours
            Ctrl->>Agent: lance le Job ui-demo-app-*
            Agent-->>Ctrl: verdict et observations
        end
    end
    CI->>Ctrl: publish-evidence : archivage des preuves
    CI->>Ctrl: candidate-result : fin du pipeline
    Ctrl->>Git: statut mca/validated, puis fusion fast-forward dans main
    Ctrl->>Argo: commit de promotion (même digest) dans apps-gitops, préproduction supprimée
    Argo->>Argo: déploie en production, le contrôleur vérifie le démarrage (sinon retour arrière)
```

| Étape | Ce qu'elle vérifie | Si elle échoue |
|---|---|---|
| `candidate-policy` | Fichiers modifiés autorisés, aucun test ni script touché, aucune dépendance rétrogradée | Escalade (`escalation.md`), jamais de réparation |
| `security`, `security-gate` | Failles connues des dépendances (OSV), **avant** l'installation et les tests : bloquant pour une PR de développeur, progressif pour une PR de sécurité de Renovate (`principles.md`) | Escalade pour une faille (jamais de réparation automatique, donc sans passer par l'IA) ; relance si le scanner lui-même plante |
| `install`, `regression` | `npm ci`, puis les tests unitaires | Réparation par l'IA (`ai-repair.md`) |
| `sonar-scan`, `quality-gate` | 0 bug et 0 vulnérabilité dans le code (les points chauds sont seulement listés) | Réparation par l'IA ; déploiement dégradé possible pour une PR de sécurité (tableau de `ai-repair.md`) |
| `build-image` | L'image se construit | Réparation par l'IA si le code est en cause, sinon relance |
| `preview-request`, `preview-ready` | La préproduction démarre et répond (jusqu'à 5 min) | Relance si c'est une panne technique ; réparation si l'application plante au démarrage |
| `playwright-fixed`, `ui-agent-request` (seulement si le contrat a un bloc `ui`) | Les tests Playwright passent sur la préproduction ; l'IA inspecte les parcours déclarés et rend ses captures | Réparation par l'IA, dont le correctif doit aussi passer le rejeu local de Playwright ; déploiement dégradé possible pour une PR de sécurité (tableau de `ai-repair.md`) |
| `publish-evidence`, `candidate-result` | Preuves conservées, fin du pipeline : le contrôleur contrôle que tout est vert pour **ce** commit avant de fusionner | Relance (panne technique) |

La fusion est faite **par le contrôleur** (jamais par vous ni par Renovate), en *fast-forward* : `main` avance exactement jusqu'au commit testé. Quand `main` a avancé entre-temps (une autre PR vient d'être fusionnée), le contrôleur remet d'abord la branche à jour et le pipeline repart : on ne livre que ce qui a été testé tel quel. Après la fusion, un pipeline sur `main` vérifie que le commit vient bien d'une validation MCA.

## Quand une étape échoue

```mermaid
flowchart TD
    E["Une étape du pipeline échoue"] --> K{"Nature de l'échec"}
    K -- "panne technique : réseau, registre, délai dépassé" --> I["Le pipeline est relancé, sans toucher au code ni compter d'essai, escalade si la panne dure"]
    K -- "fichier interdit ou diff non admissible" --> ESC["Escalade : étiquette mca-escalated, décision humaine (`escalation.md`)"]
    K -- "faille de sécurité, qualité Sonar ou tests" --> R{"La branche est-elle en retard sur main ?"}
    R -- oui --> U["Le contrôleur met la branche à jour, un nouveau pipeline tranche"]
    U -- "mise à jour impossible : conflit" --> T{"Auteur de la PR"}
    T -- développeur --> ESC
    T -- Renovate --> W["Attente : Renovate doit recréer la branche (30 min au plus), sinon escalade (`renovate-updates.md`)"]
    R -- non --> S{"Faille de sécurité ?"}
    S -- oui --> ESC
    S -- non --> A["Réparation par l'IA : un commit sur la même PR (3 essais au maximum, `ai-repair.md`)"]
    A --> N["Nouveau pipeline sur la même PR"]
    A -- "3 essais sans succès" --> ESC
```

Il n'y a **jamais de nouvelle PR** : l'IA ajoute un commit à la PR existante, et le pipeline repart sur ce commit.
