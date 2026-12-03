# Exploitation quotidienne

Ce document résume les gestes courants d'administration de la plateforme MCA : états, surveillance, oMLX, espace disque et reprise après redémarrage du Mac.

---

## 1. États de la plateforme

| Action | Commande | Effet |
|---|---|---|
| Consulter l'état (lecture seule, ne démarre rien) | `mca-platform platform status` | Affiche `EN PAUSE`, `EN PRODUCTION` ou `ARRÊTÉE` |
| Diagnostiquer toutes les couches (lecture seule) | `mca-platform platform diagnose` | Produit le rapport complet et les solutions (`diagnostics.md`) |
| Passer en Pause | `mca-platform platform pause` | Suspend Renovate et les travaux automatiques ; services web joignables |
| Passer en Production | `mca-platform platform production` | Lève la Pause, relance Renovate et la boucle MCO/MCS |
| Arrêter proprement les VM | `mca-platform platform stop` | Libère RAM et CPU sans rien effacer (confirmation exigée) |
| Redémarrer après arrêt ou redémarrage du Mac | `mca-platform platform start` | Reprend les VM, attend les services et met à jour `/etc/hosts` |
| Arrêt brutal (cluster figé) | `mca-platform platform force-stop` | Coupe immédiatement les VM |
| Ouvrir la console interactive | `mca-console` | Interface terminal guidée (`mca-console --verify` avant) |

> Ne jamais exécuter `container system stop` ni `container system restart` tant qu'un cluster `kiac` existe (`MCA-389`).

---

## 2. Après un redémarrage du Mac ou une veille prolongée

1. Lancez l'application **oMLX** si vous souhaitez activer la réparation IA (`mca-llm-preflight` pour vérifier).
2. Démarrez la plateforme :
   ```bash
   mca-platform platform start
   ```
3. Si `/etc/hosts` n'a pas pu être mis à jour faute de terminal interactif :
   ```bash
   mca-platform hosts --update-hosts
   ```
4. Contrôlez l'état global :
   ```bash
   mca-platform day0 --verify
   ```

---

## 3. Espace disque et maintenance des nœuds

Les disques virtuels `kiac` sont des fichiers creux qui ne rendent pas automatiquement l'espace libéré au Mac. Vérifiez l'espace libre (`df -h /System/Volumes/Data`) et lancez si nécessaire :

```bash
mca-platform day0 --trim-nodes
```

---

## 4. Surveillance Renovate et dette de sécurité

- **Essai à blanc Renovate** : `mca-platform day0 --renovate-preflight`.
- **Conformité complète** : `mca-platform day0 --verify` (inclut santé du contrôleur, fraîcheur de la base OSV, témoin Renovate et dette de sécurité par projet).
- **Dans Forgejo** : chaque projet dispose d'une issue « MCA — dette de sécurité » tenue à jour automatiquement par `mca-controller`.
