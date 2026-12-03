## 2026-10-30 14:50 — Claude (Opus 5.5, reprise)
Constat majeur n° 8 du point d'étape (MCA-241, `report.md` §3), domaine « Scripts », maintenu après contradiction ; non rejoué sur le cluster réel.

## 2026-11-07 10:59 — Claude (Opus 5.5)
Clôture décidée par l'utilisateur le 07/11/2026, en réponse au bilan du projet (fichier local `.local/BILAN.md`, non versionné), citée mot pour mot : « "16 tickets ne décrivent plus le réel. 11 sont déjà corrigés et 5 visent des archives figées. Ils pourraient être fermés sans travail (§5.2)." ok fait le ». Vérification en lecture seule sur FastBookPro, `main` au commit `8f90363` (code, historique git et, quand c'est dit, plateforme `mca-cluster`) ; documentation seule : aucun test de code.

Le défaut n'existe plus. Au 29/10/2026 (rapport d'MCA-241, commit `b4b942b`), `--destroy` enchaînait `kiac delete … || true` puis annonçait le cluster supprimé. Sur `main` (`bin/mca-init-day0-kiac_mca.sh`, lignes 3945 à 3953), la commande relit la liste des clusters après `kiac delete cluster` et s'arrête en erreur, sans rien supprimer d'autre, si la suppression a échoué ou si le cluster est encore listé. Correction faite par MCA-313, commit `28fbf55` (« désinstallation qui aboutit, même moteur arrêté »).

Case 1 (test qui reproduit le constat et échoue avant la correction) : `code/tests/test_confirmations_destruction.sh`, cas « cluster encore listé » et « suppression en échec », écrits avant le code ; le fil d'MCA-313 (entrée du 2026-10-31 17:50) note sur l'ancien code 8 KO, dont « cluster persistant » et « suppression en échec ».

Case 2 : contrôle complet vert sur le code actuel, noté dans le fil d'MCA-367 (FastBookPro : 1 445 tests dont un sauté, 311 tests d'écran, « TOUS LES CONTRÔLES SONT VERTS ») ; `bin`, `code`, `config` et `docs` sont identiques entre ce contrôle (`d62682b`) et `8f90363` (`git diff --stat` vide) ; rien à déployer, `--destroy` s'exécute sur le Mac. Cases cochées sur ces preuves ; l'issue passe dans `past/` par un commit de déplacement seul.
