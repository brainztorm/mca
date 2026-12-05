# À quoi sert MCA ? Vue d'ensemble fonctionnelle

Ce document explique, sans détail d'outil, **ce que MCA protège, contre quels risques et comment**. Les raisons des choix de plateforme (Mac, K3s, Forgejo, IA locale…) sont dans [`../../vision.md`](../../vision.md) ; les outils retenus pour chaque contrôle sont dans [`README.md`](README.md) et ses trois fiches.

---

## 1. La promesse

**On confie une application une fois ; MCA la garde à jour et sûre, sans intervention humaine.**

Les failles apparaissent chaque semaine dans les bibliothèques qu'une application utilise. Les corriger demande, pour chaque application, de suivre les alertes, préparer la mise à jour, vérifier qu'elle ne casse rien et la déployer. MCA automatise toute cette boucle de **maintien en condition opérationnelle et de sécurité** (MCO / MCS) :

1. une mise à jour est proposée (par Renovate, un développeur ou un agent IA) ;
2. MCA la **contrôle** ;
3. si quelque chose casse, une **IA locale répare** ;
4. l'application corrigée passe en **préproduction**, puis en **production** ;
5. l'administrateur est **informé**, et n'est sollicité que lorsque la machine ne peut pas conclure seule.

Le **A** de MCA (*Maintenance Continue **Automatisée***) est une règle de conception : un contrôle qui exigerait une validation humaine systématique n'a pas sa place dans la boucle. L'humain intervient par **escalade**, quand une décision dépasse ce que la plateforme peut trancher (risque accepté, faille grave sans correctif…).

---

## 2. Les acteurs

| Acteur | Rôle dans la boucle |
|---|---|
| **Renovate** | Propose les mises à jour de dépendances. |
| **Développeur** | Écrit du code et ouvre des PR comme dans toute forge. |
| **Agent IA** (worker de réparation, worker d'interface) | Corrige les régressions et les défauts signalés par les contrôles ; il compile et teste lui-même son correctif avant de le proposer. |
| **Contrôleur MCA** | Gardien déterministe : impose les contrôles, lit les verdicts, décide réparation, fusion, promotion ou escalade. Aucune décision de sécurité n'est laissée à l'IA. |
| **Administrateur** | Reçoit l'information, tranche les escalades et administre la plateforme. |

Fonctionnellement, **le code de l'agent IA et celui d'un humain sont traités de la même façon** : ni l'un ni l'autre n'est présumé sûr.

---

## 3. Le parcours d'une modification et les cinq familles de risques

```mermaid
flowchart TB
    PR["PR : humain · agent IA · Renovate"]

    PR --> A["A. CODE ÉCRIT<br/>(ce qu'on a tapé)<br/>1 Qualité · 2 SAST · secrets"]
    PR --> B["B. CODE DES AUTRES<br/>(bibliothèques, frameworks)<br/>3 SCA : chaîne d'approvisionnement"]

    A --> D["D. LA CHAÎNE ELLE-MÊME<br/>installation / compilation<br/>(exécute du code tiers) → bac à sable jetable"]
    B --> D

    D --> C["C. ASSEMBLAGE<br/>tests unitaires et de non-régression (réparés par l'IA)<br/>image : recette de conteneur · couche système<br/>manifestes Kubernetes"]

    C --> PP["Préproduction : l'application démarre"]
    PP --> PROD["Production : même image, même empreinte"]
    PROD --> E["E. LE TEMPS<br/>une faille est publiée après le déploiement"]
    E -.->|nouvelle mise à jour| PR
```

Chaque famille correspond à **une origine différente du risque**. Les contrôles de MCA se rangent dans l'une d'elles ; aucun contrôle ne couvre les cinq.

### A. Le code écrit — « ce que nous avons tapé »

Le code produit par un humain ou un agent peut contenir des erreurs ou des failles.

| Risque | Exemple | Contrôle | Catégorie |
|---|---|---|---|
| Bug | comparaison toujours fausse (`x === NaN`), promesse oubliée | Analyse de qualité | **1. Qualité / bugs** |
| Faille écrite dans le code | injection SQL ou de commande, traversée de chemin, XSS, `eval` | Analyse de sécurité du code source | **2. SAST** |
| Secret en clair | jeton ou mot de passe collé dans le code | Détection de secrets | Secrets |
| Contournement | l'agent ajoute une directive qui fait taire un contrôle au lieu de corriger le code | Garde déterministe sur le diff | Transverse |

Le **contournement** est propre à une plateforme agentique : un agent qui « veut » faire passer sa PR peut être tenté de désactiver la règle plutôt que de corriger. Les directives de suppression et les configurations d'analyseur venant du dépôt ne doivent donc jamais affaiblir une règle bloquante.

### B. Le code des autres — la chaîne d'approvisionnement

L'essentiel du code d'une application vient de bibliothèques tierces. Leur risque ne se voit pas dans le code du projet.

| Risque | Exemple | Contrôle | Catégorie |
|---|---|---|---|
| Faille connue dans une dépendance | CVE publiée sur une version utilisée | Analyse des dépendances sur le fichier de verrouillage, base de vulnérabilités locale | **3. SCA** |
| Paquet malveillant | nom piégé, compte d'éditeur volé | Même analyse (entrées « paquet malveillant » des bases) | **3. SCA** |
| Licence incompatible | dépendance sous licence non libre | Inventaire des licences | **3. SCA** |

Une faille connue déclenche d'abord une **réparation** (choisir une version saine) ; si aucune version saine n'existe ou si le risque doit être accepté, l'administrateur est **sollicité par escalade** et peut déclarer une exception.

### D. La chaîne elle-même — installer et compiler, c'est déjà exécuter

Installer les dépendances ou compiler le projet **exécute du code venu du dépôt ou de ses bibliothèques** : scripts d'installation npm, scripts de construction Rust ou Gradle, processeurs d'annotations Java. Un projet malveillant peut donc agir pendant la construction, avant tout verdict.

| Risque | Réponse fonctionnelle |
|---|---|
| Code malveillant exécuté à la construction | **Bac à sable jetable** : ni accès réseau hors du miroir local de dépendances, ni secret, ni jeton, ressources bornées, détruit à la fin. Le pire cas devient un code qui tourne quelques minutes dans une boîte vide. |
| Outil de contrôle compromis | Chaque outil est figé par son empreinte et sa signature vérifiée ; un numéro de version ne suffit pas. |
| Rapport de contrôle falsifié par le code analysé | Outils et règles fournis par la plateforme en lecture seule ; les analyses qui n'exigent pas la compilation relisent les sources dans un conteneur neuf. |

Les agents IA compilent en permanence pour mettre au point leurs correctifs : la construction n'est pas un événement exceptionnel mais le cœur du travail, d'où le choix de **l'isoler** plutôt que de l'interdire ou de la soumettre à un humain.

### C. L'assemblage — le tout n'est pas la somme des parties

Assembler le code du projet, les bibliothèques et l'image d'exécution crée des problèmes qu'aucun des morceaux n'a seul.

| Risque | Exemple | Contrôle |
|---|---|---|
| Régression fonctionnelle | une mise à jour de bibliothèque change un comportement | **Tests unitaires et de non-régression**, réparés par l'IA en cas d'échec |
| Recette de conteneur dangereuse | exécution en `root`, image de base non figée | Analyse de la recette de conteneur |
| Manifeste de déploiement invalide | ressource Kubernetes mal formée | Validation des manifestes avant déploiement |
| Faille de la couche système de l'image | bibliothèque système vulnérable (OpenSSL, glibc, runtime) | Analyse de l'image construite |
| Application qui ne démarre pas | configuration manquante | **Préproduction** : l'application doit démarrer et répondre avant toute promotion |
| Faille visible seulement à l'exécution | défaut de configuration HTTP, combinaison code + bibliothèque exploitable | Test de sécurité sur l'application démarrée (DAST) |

### E. Le temps — sain aujourd'hui, vulnérable demain

Une application saine au déploiement devient vulnérable lorsqu'une faille est publiée plus tard sur l'une de ses dépendances. Deux réponses se complètent :

- **Renovate** propose les nouvelles versions, ce qui relance toute la boucle ;
- l'**inventaire des composants** (SBOM) archivé avec chaque version permet de réanalyser ce qui est en production avec une base de vulnérabilités à jour, sans tout reconstruire.

---

## 4. Couverture fonctionnelle actuelle

| Famille | En place | En cours d'étude ou de mise en place | Non couvert |
|---|---|---|---|
| **A. Code écrit** | Porte qualité SonarQube ; contrôle déterministe de chaque diff de l'IA | Remplacement de SonarQube par des analyseurs natifs par langage ; détection de secrets ; garde anti-contournement | SAST complet sur certains langages (couverture graduée selon les outils libres disponibles) |
| **B. Code des autres** | Porte de vulnérabilités sur les dépendances, avec réparation et escalade | Fonctionnement entièrement hors ligne de la base de vulnérabilités | Contrôle des licences des dépendances |
| **D. Chaîne** | Pipeline imposé et signé par le contrôleur ; workers IA enfermés par des règles réseau | Bac à sable de construction ; épinglage et vérification de signature des outils | — |
| **C. Assemblage** | Tests unitaires et de non-régression réparés par l'IA ; préproduction ; promotion de la même image | Analyse de la recette de conteneur et des manifestes ; analyse de la couche système de l'image | Test de sécurité dynamique (DAST) |
| **E. Temps** | Propositions de mise à jour par Renovate | Inventaire des composants (SBOM) archivé avec chaque version | Réanalyse périodique de ce qui est en production |

---

## 5. Les règles du jeu qui orientent les contrôles

Ces règles expliquent pourquoi MCA ne reprend pas toujours l'outil standard du marché :

1. **Tout fonctionne en local et hors ligne.** Le code, les secrets et l'IA restent sur la machine ; un contrôle qui exige un service Internet est exclu.
2. **Zéro faux blocage sur du code sain.** Dans une boucle automatique, un contrôle bruyant bloque des correctifs de sécurité valides et envoie l'IA modifier du code légitime. Seule une liste fermée de règles fiables bloque ; le reste informe.
3. **Des outils réellement libres.** Toute licence libre est acceptée, copyleft compris ; les licences de « faux open source » qui ajoutent d'autres contraintes sont refusées (règle de gestion : [`business-rules.md`](../../manuals/administrator/business-rules.md), « Licences des outils intégrés à MCA »).
4. **L'IA vérifie ce qu'on lui reproche.** Un contrôle qui déclenche une réparation doit pouvoir être rejoué par l'agent sur son correctif, avec les mêmes règles qu'en CI.
5. **La sécurité d'abord, sans laisser une application non patchée.** Un correctif de sécurité passe en production même s'il reste un petit défaut fonctionnel ; l'administrateur en est informé.
