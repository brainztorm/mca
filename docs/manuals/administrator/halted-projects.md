# Reprendre un projet arrêté après un rollback

Comment reprendre un projet dont les promotions ont été arrêtées après un retour arrière en production.

Quand la nouvelle image échoue aux contrôles de démarrage en production, MCA **arrête les promotions automatiques du projet** puis rétablit le digest précédent par un commit GitOps (message « promotions automatiques arrêtées pour ce projet » dans les PR). Si ce commit ne peut pas être écrit, le projet reste arrêté et MCA retente automatiquement le retour arrière jusqu'à ce qu'il parte. Il ne reprend jamais seul les promotions du projet : c'est à vous de décider, après avoir compris la cause.

Une mise en production qui n'a pas pu être écrite après la fusion est un autre cas : la production précédente reste en place, le projet n'est pas arrêté et MCA retente seul la promotion. Le message est « fusionné mais pas encore en production » ; il n'y a pas de projet à reprendre dans ce cas (voir `verification.md`). Pour un projet effectivement arrêté :

1. Lisez la raison : `kubectl --context mca-cluster-context -n mca-system exec deploy/mca-controller -c controller -- python3 -c "import json;print(json.load(open('/var/mca-state/state.json')).get('halted'))"`.
2. Corrigez la cause (code, configuration, ressources du cluster).
3. Reprenez le projet, avec une raison obligatoire (elle est journalisée dans `admin_log`) :
```bash
mca-platform day0 --resume-project demo-app "cause corrigée : <explication>"
```
**Ce que fait la reprise** : si la PR dont la mise en production venait d'échouer était **déjà fusionnée dans `main`**, la commande **la redéploie aussitôt** (même image, mêmes contrôles de démarrage) et attend le résultat : ligne « re-promotion de la PR #N réussie : la correction est en production » dans le résumé, ou, si la cause n'était pas réglée, un échec (`EXIT≠0`), un nouveau retour arrière et le projet de nouveau arrêté. Tant que cette correction n'est pas en production, l'issue « MCA — dette de sécurité » affiche le bloc **« Correctif fusionné mais NON déployé »** et `--verify` un avertissement (les chiffres de la dette décrivent alors `main`, pas la production). Les autres PR déjà bloquées doivent être revalidées (relancez leur pipeline ou poussez un commit).
