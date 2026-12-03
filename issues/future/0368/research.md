# Gestionnaire de dépôts d'artefacts pour MCA : recherche

Ce document rassemble les faits qui servent à décider si MCA doit accueillir un gestionnaire de dépôts d'artefacts, du type de Nexus, et lequel. Les options et la recommandation sont dans `design.md`.

Relevés du 07/11/2026 : documentation des projets et API de GitHub pour les licences, l'activité et les étoiles ; plateforme mesurée sur FastBookPro (`mca-cluster`, en Pause, `main` au commit `8f90363`). Ce qui n'a pas pu être vérifié est dit comme tel.

---

## 1. Ce qu'est un gestionnaire d'artefacts, et ce qu'on en attend ici

Un gestionnaire de dépôts d'artefacts rend trois services :

- **la copie des registres publics** (proxy, ou cache « pull-through ») : la CI lui demande un paquet ; s'il ne l'a pas, il le prend sur le registre public (npm, PyPI, Maven Central, Docker Hub…), le garde et le sert ; les fois suivantes, il le sert lui-même ;
- **des dépôts hébergés**, où l'on publie ses propres paquets et images ;
- **un point de passage unique** : toutes les dépendances entrent par lui, et c'est là qu'on peut les voir, les bloquer, les retarder ou les nettoyer.

Critères donnés par l'utilisateur : open source ; connu et porté par une communauté ; plutôt léger, même s'il est moins répandu (comme Forgejo face à GitLab) ; pour tous les langages, pas seulement JavaScript.

## 2. Ce qu'MCA a aujourd'hui

| Besoin | Aujourd'hui | Preuve |
|---|---|---|
| Images construites par la chaîne | registre de Forgejo (`forgejo.local`) | `--verify` du 07/11/2026 : push puis pull réel depuis chaque nœud |
| Preuves de chaque PR | paquets génériques de Forgejo | cahier des charges §9.4 |
| Dépendances des projets | prises sur Internet par l'étape `install` de la CI (`npm ci --ignore-scripts`) | contrat de `demo-app` (`config/projects.yaml`) |
| Réparations par l'IA | les Jobs de réparation sortent vers toute adresse publique en HTTP et HTTPS, pour `npm` et `pip` | NetworkPolicy `repair-internet-egress` : `0.0.0.0/0` sauf réseaux privés, ports 80 et 443 (relevé réel) |
| CI | même ouverture vers Internet | NetworkPolicy `ci-egress` (relevé réel) |
| Mises à jour | Renovate interroge les registres publics, et ne gère que npm | `enabledManagers: ["npm"]` dans la configuration Renovate du Day-0 |
| Images de la plateforme elle-même | cache sur le Mac (script 1), injecté dans les nœuds | `.local/offline-images/`, 26 archives |
| Langages protégés | npm seulement | MCA-160, `research.md` |

**Le registre de Forgejo** héberge 23 types de paquets (Alpine, ALT, Arch, Cargo, Chef, Composer, Conan, Conda, Container, CRAN, Debian, Generic, Go, Helm, Maven, npm, NuGet, Pub, PyPI, RPM, RubyGems, Swift, Vagrant), mais sa documentation ne décrit **aucune copie des registres publics** : il ne sert que ce qu'on y dépose.

**Mémoire de la plateforme**, mesurée le 07/11/2026 en Pause (`kubectl top`) :

| Nœud | Taille | Utilisé | Réservé (demandes / limites) |
|---|---|---|---|
| worker | 16 Gio | 3 541 Mio (21 %), dont SonarQube 2 149 Mio | 2 554 Mio / 5 458 Mio |
| plan de contrôle | 4 Gio | 1 258 Mio (31 %) | — |

En activité s'y ajoutent Renovate (jusqu'à 5 Gio, `business-rules.md`, R8), un Job de réparation et la construction d'image. **Disque** : 147 Go libres sur le Mac ; les disques des machines virtuelles sont des fichiers creux qui ne rendent pas l'espace libéré (`docs/architecture/overview.md`, « Limites connues »).

## 3. Les candidats

### 3.1 Gestionnaires multi-langages

| Logiciel | Licence | Formats | Copie des registres publics | Ressources | Communauté, activité (07/11/2026) |
|---|---|---|---|---|---|
| **Sonatype Nexus Repository, édition Community** | EPL-1.0 (code publié dans `sonatype/nexus-public`) | la plupart des formats courants (Maven, npm, PyPI, Docker…) | oui, c'est sa fonction de base | plus petit profil officiel « XS » : 4 vCPU et 16 Gio ; base H2 intégrée par défaut, mais « Container-based deployments are not supported in H2 deployments » : **PostgreSQL obligatoire sur Kubernetes** ; garder 4 Go de disque libre | le plus répandu ; `nexus-public` : 2 701 étoiles, dernier push le 05/11/2026 |
| **Pulp 3** | GPL-2.0 | extensions : RPM, Debian, Python, images de conteneur, Ansible, Maven, fichiers… | Python : oui, mais marquée « tech preview » dans une partie de la documentation ; Maven : oui (`pulp_maven`, « pull-through cache ») ; npm : non vérifié | PostgreSQL obligatoire, Redis facultatif ; plusieurs processus (API, contenu, tâches) ; aucun chiffre de mémoire publié trouvé : **à mesurer** | projet de Red Hat, ancien et durable ; `pulpcore` : 628 étoiles, dernier push le 06/11/2026 |
| **Artipie** | MIT | Maven, Docker, RubyGems, Go, Helm, npm, NuGet, Composer, PyPI, RPM, Debian, Conda, Conan… | Maven : oui (documenté) ; autres formats : non vérifié | non publiées | 692 étoiles, 86 issues ouvertes, dernier push le 26/08/2026 : activité ralentie |
| **NORA** | MIT | 17 formats | copie et hébergement : images, Maven, npm, PyPI, Cargo ; copie seule : Go, RubyGems, Terraform, Ansible Galaxy, NuGet, Pub, Conan, CPAN ; RPM et Debian en option | un seul programme d'environ 23 Mo, environ 15 Mo de mémoire au repos selon son README (**à mesurer**) ; disque, S3 ou GCS ; chart Helm ; jetons d'accès par rôle, journal d'audit, métriques Prometheus, interface web | jeune : créé le 25/01/2026 ; 369 étoiles ; dernier push le 07/11/2026 |
| **Artifact Keeper** | MIT | « 40+ formats » selon le projet | annoncée | écrit en Rust, avec PostgreSQL ; annonce aussi une analyse de sécurité et des extensions | jeune : créé le 15/01/2026 ; 1 256 étoiles ; dernier push le 07/11/2026 |
| **Forgejo** (déjà en place) | — | 23 formats hébergés | **non** | déjà dans le cluster | déjà utilisé par MCA |
| **Éditions gratuites de JFrog** | — | JFrog Container Registry : Generic, Docker, OCI, Helm seulement (documentation de JFrog) ; l'édition libre d'Artifactory est connue pour se limiter à l'écosystème Java et aux fichiers génériques (**non vérifié**) | — | — | écartées : formats trop limités |

### 3.2 Outils spécialisés (un seul format)

Utiles en complément, pas comme réponse principale : il en faudrait un par langage, donc autant de services à faire tourner.

- **Verdaccio** : npm seulement ; écarté par la demande (« pas JS only »).
- **Reposilite** : Maven seulement.
- **devpi**, **proxpi** : PyPI seulement.
- **Athens** : modules Go seulement.
- **Harbor**, **Zot**, **Distribution** : images de conteneur seulement. Harbor (Apache-2.0, 29 687 étoiles, dernier push le 06/11/2026) « stores, signs, and scans content » : il est étudié dans MCA-369, comme complément de la forge.

## 4. Ce qu'un gestionnaire d'artefacts apporterait à MCA, au-delà de la technique

1. **Continuer quand Internet ou un registre public tombe.** Les constructions et les réparations par l'IA ne dépendraient plus, à chaque passage, de la disponibilité de npm ou de PyPI. C'est déjà arrivé : le 15/10/2026, `github.com` ne se résolvait plus et Renovate était muet (MCA-121, `results.md`, R11) ; MCA-162 garde déjà une copie locale de la base de failles pour cette raison.
2. **Fermer la porte d'Internet aux réparations par l'IA.** Aujourd'hui, le code d'un projet exécuté pendant une réparation peut joindre n'importe quelle adresse publique. Avec un gestionnaire, la seule sortie nécessaire devient le gestionnaire : un paquet piégé ne pourrait plus envoyer ce qu'il lit (jeton du Job, clé de l'IA : MCA-266) ni télécharger autre chose. **C'est l'apport de sécurité le plus concret.**
3. **Un point d'entrée unique, et l'inventaire de ce qui est entré.** On sait quelles versions sont entrées sur la plateforme et quand ; on retire un paquet compromis à un seul endroit. C'est la base de la chaîne d'approvisionnement (MCA-160, rang 4).
4. **Un préalable à d'autres langages.** Un projet Maven, Python ou Go aurait ses dépendances au même endroit et sous les mêmes règles (MCA-160, rang 1).
5. **Un préalable au fonctionnement hors ligne** (MCA-72), dont c'est une des briques.
6. **Des constructions plus rapides** une fois le cache rempli : gain non mesuré ici.

## 5. Ce qu'il coûterait

- **Mémoire et processeur** sur le nœud worker, partagé avec SonarQube, Forgejo, Renovate et les Jobs de réparation.
- **Disque** : le cache grandit avec chaque version téléchargée, et les disques des machines virtuelles ne rendent pas l'espace : un nettoyage est à régler.
- **Un service de plus** à installer (Day-0, cache d'images, gouvernance GitOps), surveiller (`--verify`), mettre à jour, avec ses comptes et ses jetons.
- **Un point de panne de plus** : si le gestionnaire tombe, plus aucune construction ne passe.
- **Des réglages dans la chaîne** : la CI, les réparations et Renovate doivent passer par lui (registre de npm et index de pip à rediriger, `registryUrls` de Renovate).

## 6. Ce qui existe déjà sans nouveau logiciel

- **Délai de maturité** : Renovate sait attendre qu'une version ait un certain âge avant de proposer la mise à jour (`minimumReleaseAge`). Les correctifs de sécurité passent outre, par choix des mainteneurs de Renovate (discussion 41056 du dépôt de Renovate) : c'est compatible avec la règle R1 (patcher vite). Ce réglage n'est pas fait dans MCA aujourd'hui.
- **Scripts d'installation désactivés** : `npm ci --ignore-scripts` dans le contrat des projets.
- **Images de la plateforme** : déjà couvertes par le cache du script 1.
- **Paquets internes** : Forgejo les héberge déjà (23 formats).

## 7. Sources

- Sonatype, limites de l'édition Community : https://help.sonatype.com/en/usage-center.html
- Sonatype, configuration requise (profils, H2 et conteneurs) : https://help.sonatype.com/en/sonatype-nexus-repository-system-requirements.html
- Sonatype, annonce de l'édition Community : https://www.sonatype.com/blog/sonatype-nexus-repository-community-edition
- Code publié de Nexus : https://api.github.com/repos/sonatype/nexus-public
- Pulp, copie de PyPI (pull-through) : https://pulpproject.org/pulp_python/docs/user/guides/host/
- Pulp, extension Maven : https://pypi.org/project/pulp-maven/
- Pulp, architecture (PostgreSQL, Redis facultatif) : https://pulpproject.org/under-the-hood/
- Pulp, activité : https://api.github.com/repos/pulp/pulpcore
- Artipie : https://github.com/artipie/artipie et https://api.github.com/repos/artipie/artipie
- NORA : https://github.com/getnora-io/nora et https://api.github.com/repos/getnora-io/nora
- Artifact Keeper : https://github.com/artifact-keeper et https://api.github.com/repos/artifact-keeper/artifact-keeper
- Forgejo, registre de paquets : https://forgejo.org/docs/next/user/packages/
- JFrog Container Registry, formats : https://docs.jfrog.com/artifactory/docs/container-registry-functionality.md
- Harbor : https://api.github.com/repos/goharbor/harbor
- Renovate, délai de maturité et correctifs de sécurité : https://github.com/renovatebot/renovate/discussions/41056 et https://docs.renovatebot.com/configuration-options/
