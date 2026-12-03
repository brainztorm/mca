# Le logiciel qui complète le mieux la forge de MCA : recherche

Ce document rassemble les faits qui servent à choisir le prochain logiciel à ajouter à la forge de MCA. Les options et la recommandation sont dans `design.md` ; le gestionnaire de dépôts d'artefacts est étudié à part, dans MCA-368.

Relevés du 07/11/2026 : documentation des projets et API de GitHub pour les licences, l'activité et les étoiles ; plateforme mesurée sur FastBookPro (`mca-cluster`, en Pause, `main` au commit `8f90363`). Ce qui n'a pas pu être vérifié est dit comme tel.

---

## 1. La méthode : partir de ce qui manque, pas des logiciels

La forge de MCA fait déjà beaucoup. Le bon complément est celui qui comble le plus de manques **fonctionnels**, pour le prix le plus bas. Les manques relevés par le bilan du 07/11/2026 et par l'étude face à GitLab (MCA-160, `research.md`) :

| N° | Manque | Ce que cela veut dire pour les gens | Référence |
|---|---|---|---|
| 1 | Personne n'est prévenu | une PR de sécurité confiée à un humain attend qu'il passe la voir ; une panne de Renovate ne se voit qu'en lisant `--verify` ou l'issue de dette | MCA-99 ; MCA-160, rang 5 |
| 2 | Les failles des images de conteneur ne sont pas vues | une faille d'un paquet système de l'image (OpenSSL, glibc…) ne déclenche rien ; le scan de la production lit les dépendances npm de `main`, pas l'image | MCA-160, rang 2 ; `README.md`, « Limites connues » |
| 3 | Pas de vue d'ensemble | aucune page ne dit, pour tous les projets et pour ce qui tourne, quelles failles sont présentes, depuis quand, et lesquelles comptent | MCA-160, rangs 1 et 12 |
| 4 | Pas de priorité selon la gravité | les correctifs passent par ordre d'arrivée | MCA-98 ; MCA-160, rang 3 |
| 5 | Rien n'est surveillé après le démarrage | une version qui démarre mais répond en erreur reste en production | MCA-160, rang 10 |
| 6 | Le cluster accepte ce qu'on lui donne | rien n'empêche une image qui ne vient pas de la chaîne d'être déployée par un autre chemin | MCA-267 ; MCA-160 |
| 7 | Secrets dans les dépôts | seuls les diffs de l'IA et les PR sont regardés | MCA-160, rang 11 |

Critères : utilité fonctionnelle (combien de manques, lesquels), légèreté (le choix de Forgejo face à GitLab), communauté, licence libre, intégration à la forge, effort, et respect des règles de gestion (R1 : patcher vite ; R6 : informer).

## 2. La forge aujourd'hui

Forgejo (code, PR, registre d'images et de preuves), Woodpecker (CI, pipeline imposé par le contrôleur), SonarQube (porte « 0 bug, 0 vulnérabilité »), Renovate (mises à jour, failles connues des dépendances directes), OSV (failles des dépendances npm), Argo CD (déploiement par GitOps), le contrôleur (décisions, dette de sécurité, issue « MCA — dette de sécurité »).

Mémoire mesurée en Pause : nœud worker à 3 541 Mio sur 16 Gio (SonarQube : 2 149 Mio) ; plan de contrôle à 1 258 Mio sur 4 Gio. En activité s'ajoutent Renovate (jusqu'à 5 Gio), un Job de réparation et la construction d'image.

## 3. Les candidats

| Logiciel | Ce qu'il est | Licence | Communauté, activité (07/11/2026) | Ressources |
|---|---|---|---|---|
| **OWASP Dependency-Track** | plateforme d'analyse des composants : elle reçoit la nomenclature (SBOM, au format CycloneDX) de chaque version de chaque projet et surveille ensuite en continu leurs failles connues, quel que soit le langage ; politiques, tableaux de bord, API ; notifications vers Slack, Teams, Mattermost, WebEx, webhook, courriel, Jira | Apache-2.0 | 4 421 étoiles, dernier push le 05/11/2026 ; projet phare de l'OWASP | serveur : minimum 2 Go et 2 cœurs, recommandé 8 Go et 4 cœurs ; interface : 128 Mo ; base PostgreSQL, MySQL ou SQL Server pour la production |
| **Trivy** | analyseur : failles, mauvaises configurations, secrets et nomenclature (SBOM), pour les images, Kubernetes et les dépôts | Apache-2.0 | 39 088 étoiles, dernier push le 06/11/2026 | un seul programme ; base de failles à télécharger (taille et mémoire à mesurer) |
| **Harbor** | registre d'images qui stocke, signe et analyse | Apache-2.0 | 29 687 étoiles, dernier push le 06/11/2026 | plusieurs services (non mesuré) ; ferait double emploi avec le registre de Forgejo |
| **ntfy** | notifications vers le téléphone ou l'ordinateur, envoyées par une simple requête HTTP | Apache-2.0 | 35 357 étoiles, dernier push le 04/11/2026 | un seul programme |
| **Uptime Kuma** | surveillance de disponibilité, avec alertes | MIT | 93 338 étoiles, dernier push le 07/11/2026 | un seul service (non mesuré) |
| **Kyverno** | règles d'admission pour Kubernetes (« Unified Policy as Code ») | Apache-2.0 | 8 322 étoiles, dernier push le 06/11/2026 | contrôleurs dans le cluster (non mesuré) |
| **Gitleaks** | détection de secrets dans les dépôts git | MIT | 30 750 étoiles, dernier push le 28/10/2026 | un seul programme |

Sources de failles de Dependency-Track, d'après sa documentation : copies d'OSV (marquée « preview » dans la version 4.13), des avis de GitHub et de la base NVD ; les composants sont reconnus par leur identifiant de paquet (PURL), donc pour tous les écosystèmes qu'OSV couvre. Sa présentation cite aussi le score EPSS, qui estime la probabilité qu'une faille soit exploitée (**non confirmé** dans la documentation actuelle).

**Écartés, avec leur raison** :
- DefectDojo : agrégateur de résultats de sécurité, lourd pour un seul flux ;
- Grafana avec Prometheus : observabilité générale, au-delà du besoin ;
- Mattermost ou Matrix : messagerie d'équipe ; une notification par courriel ou par ntfy répond au besoin d'MCA-99 ;
- Backstage : portail des développeurs, lourd ;
- OpenBao : coffre de secrets, lié à MCA-54 plutôt qu'à un manque fonctionnel ;
- le gestionnaire de dépôts d'artefacts : MCA-368.

## 4. Ce que chacun comble

| Logiciel | 1 Prévenir | 2 Images | 3 Vue d'ensemble | 4 Gravité | 5 Après le démarrage | 6 Admission | 7 Secrets |
|---|---|---|---|---|---|---|---|
| Dependency-Track | oui | si on lui donne la nomenclature des images | oui | en partie (gravité ; EPSS à confirmer) | — | — | — |
| Trivy | — | oui | — | en partie (gravité) | — | — | en partie (images et dépôts) |
| Harbor | — | oui | images seulement | en partie | — | en partie (signature) | — |
| ntfy | oui | — | — | — | — | — | — |
| Uptime Kuma | en partie (disponibilité) | — | — | — | oui | — | — |
| Kyverno | — | — | — | — | — | oui | — |
| Gitleaks | — | — | — | — | — | — | oui |

## 5. Comment chacun se brancherait sur la forge

- **Dependency-Track** : une étape de la CI produit la nomenclature de chaque candidat validé (par Trivy, Syft ou cdxgen) et l'envoie. À la mise en production, le contrôleur envoie celle de la version promue. Dependency-Track surveille ensuite en continu et prévient l'équipe. Le contrôleur garde toutes les décisions (bloquer, fusionner, promouvoir) ; Dependency-Track devient l'inventaire, le tableau de bord et l'alerte. Il faudra décider qui fait foi pour la « dette de sécurité », pour ne pas avoir deux vérités.
- **Trivy** : dans la CI, à la construction de l'image ; en production, un passage régulier sur l'image en service, comme le scan des dépendances toutes les 6 h.
- **ntfy** : le contrôleur publie un message à chaque escalade, à chaque panne de Renovate et pour chaque production vulnérable ; chaque membre de l'équipe s'abonne depuis son téléphone ou son ordinateur.
- **Kyverno** : des règles dans le dépôt d'infra (gouvernance), appliquées par Argo CD, par exemple « seules les images de la forge, par empreinte, entrent en production ».

## 6. Sources

- Dependency-Track, ressources et base de données : https://docs.dependencytrack.org/getting-started/deploy-docker/
- Dependency-Track, notifications : https://docs.dependencytrack.org/integrations/notifications/
- Dependency-Track, OSV : https://docs.dependencytrack.org/datasources/osv
- Dependency-Track, sources de failles : https://dependencytrack.github.io/docs/next/concepts/about-vulnerability-data-sources/
- Dependency-Track, activité : https://api.github.com/repos/DependencyTrack/dependency-track
- Trivy : https://api.github.com/repos/aquasecurity/trivy
- Harbor : https://api.github.com/repos/goharbor/harbor
- ntfy : https://api.github.com/repos/binwiederhier/ntfy
- Uptime Kuma : https://api.github.com/repos/louislam/uptime-kuma
- Kyverno : https://api.github.com/repos/kyverno/kyverno
- Gitleaks : https://api.github.com/repos/gitleaks/gitleaks
