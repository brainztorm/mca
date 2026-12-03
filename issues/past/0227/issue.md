---
title: api-textual.md, généré par un outil, garde des liens relatifs au site Textual, cassés dans le dépôt
labels: [documentation, duplicate]
---
## Contexte
Partie de : MCA-225.
Doublon de : MCA-292.

- **Preuve** : code/mca/console/api-textual.md:33 « Push a new screen … » ; même chose en :39, :50 (/guide/screens), :116, :122 (/guide/actions) et :207 (/guide/workers). Aucune de ces cibles n'existe dans le projet.
- **Impact** : Mineur : le texte a été copié de la documentation Textual. Les liens ne mènent nulle part dans le dépôt, mais le contrôle des noms Textual permis ne s'en sert pas.
- **Proposition** (rien n'est fait) : Mettre l'URL absolue https://textual.textualize.io/guide/… ou retirer le lien. Le fichier se traite comme du code (contrôle complet avant commit, cf. MCA-223).

## Attendu
- [ ] Liens remplacés par l'adresse complète du site Textual ou retirés, dans le générateur du fichier
- [ ] `bin/check_all.sh` vert (fichier lu par un test)
