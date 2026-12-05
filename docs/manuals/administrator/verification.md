# Vérification et contrôles de conformité

> **Navigation** : [Exploitation quotidienne](daily-operations.md) · [Diagnostics](diagnostics.md) · [Stratégie de tests](../../testing/strategy.md) · [Glossaire](../glossary.md)

Comment vérifier que la plateforme est conforme après l'installation ou avant une utilisation intensive.

### Parcours de contrôle de la plateforme

```mermaid
flowchart LR
    DIAG["1. Diagnostic rapide<br/>platform diagnose<br/>(lecture seule)"] --> VERIFY["▶ 2. Audit complet ◀<br/>day0 --verify<br/>(ce guide)"]
    VERIFY -->|"EXIT=0"| OK["Plateforme conforme<br/>(GO)"]
    VERIFY -->|"EXIT=3"| OMLX["Tout passe sauf oMLX<br/>(IA locale arrêtée)"]
    VERIFY -->|"EXIT=1"| FIX["Bloc ÉCHECS ET ACTIONS<br/>+ arbre d'incident"]
    style VERIFY fill:#1d4ed8,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
```

> **En bref — Deux commandes complémentaires**
> - `mca-platform platform diagnose` (ou `--json` pour un agent) dresse en lecture seule un bilan rapide des constats et remèdes sans rien démarrer ni réparer (elle s'affiche aussi automatiquement lorsqu'un démarrage échoue). Les avertissements restent non bloquants.
> - `mca-platform day0 --verify` réalise l'**audit complet, automatisé et non destructif** décrit ci-dessous : pods, images, protections Git, registre OCI, isolation réseau des workers IA, oMLX, Renovate et production réelle.

---

## La commande centrale de conformité (`--verify`)

```bash
mca-platform day0 --verify
```

**Ce que cette commande vérifie précisément, et pourquoi :**

1. **Santé des pods** : tous les pods de tous les namespaces sont `Running` ou `Completed` (sinon un composant est en panne).
2. **Alignement des images et du dépôt GitOps (1 bis)** : fraîcheur des sources Go et du cache `.local/offline-images/`, empreintes et manifeste ARM64, égalité entre le cache, le magasin local et les nœuds Kubernetes, référence publiée dans `infra-gitops` (`mca/services/values-published.yaml`) et image réellement servie par le pod `mca-controller`. Toute lecture manquante ou divergence est signalée en échec ; `mca-platform day0 --sync-controller-image` remet à jour les images locales.
3. **ApplicationSets Argo CD** (`apps-previews`, `apps-production`) : ces objets créent automatiquement une préproduction par PR et déploient la production ; absents, plus rien ne se déploie.
4. **Protection de la branche `main`** de chaque projet : push direct interdit, statut `mca/validated` obligatoire, branche à jour exigée. C'est ce qui garantit que seul le contrôleur MCA peut modifier `main`. Pour chaque projet et pour les deux dépôts GitOps, le contrôle relève aussi le webhook actif et le rattachement de l'enregistrement Woodpecker au dépôt Forgejo ; sans jeton Woodpecker, le webhook reste contrôlé et le rattachement est signalé non vérifiable.
5. **Pull réel du registre** : une image de test est poussée dans Forgejo puis téléchargée par chaque nœud, ce qui prouve que le registre et son authentification fonctionnent. L'image de test est ensuite supprimée du registre et des nœuds : `--verify` ne laisse aucune trace.
6. **Isolation réseau d'un worker** : un pod d'essai, placé dans les mêmes conditions qu'un agent IA, doit être bloqué vers l'API Kubernetes, Forgejo, Argo CD et Woodpecker, ne joindre que le contrôleur, et n'avoir aucun jeton Kubernetes (NetworkPolicies, [`glossary.md`](../glossary.md)).
7. **Disponibilité d'oMLX** : le LLM local répond et sait appeler des outils (sauté si `SKIP_LLM_PREFLIGHT=1`). Si oMLX est arrêté, injoignable ou refuse la clé, ce contrôle est **non joué**, jamais en échec (MCA-371, voir « Quand seul oMLX manque » ci-dessous).
8. **Accès Internet sortant** : un pod éphémère interroge `registry.npmjs.org` (nécessaire à `npm ci` et à la base de vulnérabilités OSV).
9. **SonarQube** (si activé) : disponible, porte « MCA » présente et par défaut, jeton du contrôleur valide, secret Woodpecker `sonar_token` défini.
10. **Exploitation courante** (cinq contrôles, un échec = `EXIT≠0`) :
    - **Renovate** : la **dernière** exécution (`renovate-*`) n'est pas en échec (l'historique ancien ne compte pas) ; aucune exécution encore = « en attente », pas un échec ;
    - **Contrôleur** : `/healthz` répond `ok` avec la clé de signature du pipeline et le jeton Woodpecker présents (sinon relancer `--finalize`, [`installation.md`](installation.md)) ;
    - **Projets arrêtés** : aucun projet en état `halted` ; sinon il est nommé avec sa raison (reprise : [`halted-projects.md`](halted-projects.md)) ;
    - **Préproductions** : aucune préproduction active depuis plus de `PREVIEW_MAX_AGE_SECONDS` (2 h par défaut) : une préproduction oubliée bloque les autres PR ;
    - **PR jamais rouvertes** : une PR restée sans pipeline est fermée puis rouverte par le contrôleur pour relancer son pipeline ; si Forgejo refuse la réouverture trois fois de suite, la PR est escaladée (commentaire « n'a pas pu être rouverte ») et `--verify` est en échec en la nommant tant qu'elle n'est pas rouverte. Rouvrez-la dans Forgejo (bouton « Rouvrir ») : son pipeline repart et le contrôleur lève l'escalade de lui-même (sans cela, Renovate considérerait la PR comme refusée).
11. **Témoin de Renovate et base OSV gardée** : le contrôleur surveille lui-même les passages de Renovate et la fraîcheur de sa base locale de vulnérabilités :
    - **Dernier passage et fraîcheur du témoin** : `--verify` est en échec (« `Renovate (témoin du contrôleur) : …` ») si le dernier passage a échoué ou si aucun passage n'a réussi depuis 30 min alors qu'un projet est validé (cause affichée, ex. code 137 = manque de mémoire, et âge réel du dernier succès). Le témoin est recalculé à chaque boucle du contrôleur : `--verify` ne tire aucune conclusion d'un témoin plus vieux que `2 boucles + 30 s` (il attend jusqu'à 20 s un nouveau calcul, sinon il le classe en `EXIT=1` pour éviter tout faux vert).
    - **Base de vulnérabilités illisible malgré un passage « réussi »** : si `github.com` est injoignable et empêche Renovate de télécharger `osv-offline.zip`, le témoin lit la fin du journal du dernier pod (rôle `mca-controller-renovate-logs`, `pods/log` seul) et alerte « `Renovate ne peut pas lire sa base de vulnérabilités (cause)` ».
    - **Base de failles gardée (`MCA-162`)** : chaque passage commence par l'étape préalable de la plateforme, qui journalise si la base OSV est à jour, mise à jour ou gardée (version, âge, raison). `--verify` affiche la version et l'âge, avertit quand la base est gardée faute de `github.com` (sans échec : Renovate continue avec la dernière base vérifiée sans fermer les PR de sécurité) et passe en **échec** au-delà de `OSV_DB_ALERT_HOURS` (12 h, comparé à la seconde sur la date UTC portée par le nom de version ; repris dans l'issue de dette). En Pause, une alerte déjà due reste visible. *Remède* : rétablir l'accès du cluster à `github.com` (voir « Pas d'Internet depuis les VM ») ; le passage suivant efface l'alerte.
12. **Dette de sécurité** : pour chaque projet, nombre de failles connues dans `main`, de problèmes Sonar, de PR de sécurité en attente, failles corrigeables depuis plus de 24 h, et état du dernier scan. Information (avertissement `⚠`), jamais un échec.
    - Si une correction est fusionnée sans être en production, le message distingue trois causes : retour arrière effectué (projet à reprendre après diagnostic), retour arrière encore impossible à écrire (projet arrêté, nouvel essai automatique), ou mise en production en attente (nouvel essai automatique, projet non arrêté).
    - Le numéro de la PR est indiqué et le même décalage figure dans l'issue de dette. Tant qu'il dure, les chiffres de `main` ne décrivent pas la version réellement servie ; un code 0 de `--verify` ne signifie donc pas que cette correction est déjà déployée (l'arrêt du projet reste par ailleurs un échec du contrôle d'exploitation courante).
13. **Volume d'état du contrôleur** : occupation du disque d'état (1 Gio) et taille de `state.json` ; avertissement `⚠` dès 70 %, jamais un échec. Les archives de code des réparations sont supprimées dès le rapport du Job (les orphelines et les captures d'interface après `ARTIFACT_RETENTION_DAYS` jours, purge quotidienne ; celles d'un projet retiré partent avec lui, `MCA-340`) ; seules les 2 000 fusions les plus récentes sont retenues pour `verify-main`.
14. **Plateformes du Mac (`MCA-370`)** : vérifie qu'aucune plateforme ne gêne l'autre (noms, contexte kube, adresses Traefik uniques, un dossier par plateforme, fichiers privés des clones). Le même contrôle se lance seul : `mca-platform day0 --platforms-check` (`PLATEFORMES : GO` ou `NO-GO`, lecture seule ; [`installation.md`](installation.md)).
15. **Noms du Mac après redémarrage** : `/etc/hosts` système périmé est « en attente » sans terminal et reste en échec avec un terminal. La commande proposée est `mca-platform hosts --update-hosts`, pour le navigateur habituel. Une passerelle illisible ou les hôtes privés d'une plateforme de test périmés restent en échec dans tous les cas.
16. **Production saine, pour chaque projet du contrat** (`demo-app-prod`, et l'espace de production de chaque projet ajouté, lu dans `gitops.production_namespace` / `gitops.workload`) : un pod prêt, déployé par digest OCI (image immuable, [`glossary.md`](../glossary.md)). Sur une installation neuve ou pour un projet pas encore promu, la production porte le marqueur `<projet>:unpromoted` (0 réplique) : `--verify` l'affiche en avertissement `⚠`, ce n'est pas un échec.

*Attendu : code de sortie 0, aucun symbole `⚠` autre que ceux documentés ici (production pas encore promue, mots de passe par défaut, dette de sécurité non nulle, noms système du Mac en attente hors terminal).*

### Lire la fin et les codes de sortie

- **Code `0` (succès)** : tous les contrôles joués réussissent (éventuellement avec des réserves non bloquantes).
- **Code `1` (échec)** : chaque échec figure dans le bloc « ÉCHECS ET ACTIONS », suivi de « À faire » et de la commande si elle est connue. Pour des images périmées, l'alignement prépare les images et demande confirmation si GitOps doit publier de nouvelles références.
- **Code `3` (seul oMLX manque)** : la rubrique `NON JOUÉ (oMLX indisponible)` nomme la cause (arrêté ou injoignable ; clé refusée ou absente) et la fin affiche `✔ VERDICT : LES TESTS PASSENT SAUF oMLX`. Tous les autres contrôles ont réussi ; seule l'IA locale n'a pas été prouvée. Lancez oMLX (ou corrigez sa clé avec `mca-platform setup`), puis rejouez `--verify`. Un autre échec, même avec oMLX indisponible, garde le code `1`. Si oMLX tourne sur le Mac mais pas pour les pods, c'est un échec (`1`), pas un contrôle non joué : vérifiez la NetworkPolicy et `OMLX_ALLOW_CIDR`.

---

## Diagnostic approfondi (optionnel)

`--verify` couvre tout, y compris l'accès npm et la production. En cas d'échec, inspectez à la main :
```bash
kubectl --context mca-cluster-context -n demo-app-prod get pods -o wide
kubectl --context mca-cluster-context -n demo-app-prod get deploy demo-app -o jsonpath='{.spec.template.spec.containers[0].image}'; echo
```
*Attendu : Pod `Running (1/1)` avec une image `forgejo.mca.local/ci-admin/demo-app@sha256:...`.*

---

## Trois symptômes réseau à ne pas confondre

- **Le Mac ne joint pas Kubernetes pendant la reprise**. Lancez **Vérifier** dans la console. MCA attend l'API et, si Kiac a signalé une API saine dans la VM mais inaccessible depuis le Mac, tente au besoin une nouvelle reprise. Si l'accès reste bloqué, quittez complètement l'application qui lance la console avec `Cmd+Q`, rouvrez-la et relancez **Vérifier**, ou essayez `mca-platform platform start` depuis `Terminal.app`.
- **« no route to host » vers les VM alors qu'elles répondent** (`ping` et `curl` passent mais `kubectl`, `helm` ou `crane` échouent) : ce n'est **pas** une panne de la box — le lien Mac ↔ VM passe par un pont interne (`bridge100`) — mais la restriction macOS « Réseau local » sur l'application de terminal. **Remède** : *Réglages Système → Confidentialité et sécurité → Réseau local* → autoriser l'application qui lance le terminal, puis la **quitter complètement (`Cmd+Q`) et la relancer**. Test rapide : `kubectl --context mca-cluster-context get nodes`.
- **Pas d'Internet depuis les VM** (échecs de `npm`, d'OSV, de Renovate, `--verify` : « accès Internet sortant du cluster … en échec ») : là, la box, le DNS ou le NAT du Mac peuvent être en cause. Vérifiez la connexion du Mac, puis relancez `--verify`.

---

## Changer la configuration de Renovate : l'essai à blanc (`--renovate-preflight`)

Avant d'activer une nouvelle configuration Renovate (alertes OSV, planning, mémoire), validez-la en une commande :
```bash
mca-platform day0 --renovate-preflight
```
Le Day-0 lance un Job d'**essai à blanc** (`RENOVATE_DRY_RUN=full` : aucune branche, aucune PR) avec la configuration candidate et les ressources du CronJob, mesure le **pic de mémoire**, le code de sortie, le nœud et la durée, puis :
- **go** (code 0 et pic < 3,5 Gi, variable `RENOVATE_PREFLIGHT_MAX_MI`) : la configuration et le CronJob sont activés ;
- **no-go** (code 137 = manque de mémoire, autre échec, pic trop haut) : rien n'est modifié, `EXIT≠0`, les 15 dernières lignes du journal de Renovate sont affichées.

Le Job et la configuration candidate sont toujours supprimés à la fin.

---

## Arbre de décision en cas d'incident

```mermaid
flowchart TD
    ALERT["Anomalie / Échec constaté sur une PR"] --> LOGS["1. Consulter les logs du contrôleur :<br/>kubectl -n mca-system logs deploy/mca-controller -f"]
    LOGS --> API_STATE["2. Inspecter l'état interne :<br/>GET /api/state"]

    API_STATE --> DEC{"Cause identifiée ?"}
    DEC -->|Plafond atteint (3 tentatives)| ESC["PR étiquetée 'mca-escalated'<br/>Intervention développeur requise"]
    DEC -->|oMLX injoignable| CHK_OMLX["Vérifier oMLX sur l'hôte :<br/>curl http://127.0.0.1:8000/v1/models"]
    DEC -->|Worker bloqué en réseau| CHK_NET["Auditer les NetworkPolicies :<br/>mca-platform day0 --verify"]
    DEC -->|Rollback prod déclenché| CHK_PROD["Projet en statut 'halted'<br/>Corriger la base Kustomize puis relancer"]
```
