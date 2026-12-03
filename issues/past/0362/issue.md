---
title: Préserver localement MCA avant la déconnexion du Mac Studio 2
labels: [documentation]
---
## Contexte
L'utilisateur demande de mettre à jour la copie locale de MCA avant de déconnecter le Mac Studio 2, à l'adresse 10.0.0.2, en conservant toutes les branches et tous les commits de la forge et du clone distant.

## Attendu
- [x] Les 31 branches de la forge existent localement avec les mêmes identifiants de commits et leur suivi origin
- [x] L'étiquette et la référence de réparation de la forge sont préservées
- [x] Toutes les références du clone distant sont préservées séparément, sans fusion
- [x] Le fichier non commité du clone distant est sauvegardé et son empreinte vérifiée
- [x] L'intégrité Git et la sauvegarde autonome sont vérifiées
