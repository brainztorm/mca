# Conception et arbitrage — MCA-391 (bandeau d'accueil relevé uniquement au démarrage)

> **Objet** : consigner la présentation fonctionnelle, les options d'arbitrage soumises à l'utilisateur et la décision retenue (option 1.3) pour le rafraîchissement du bandeau de l'écran d'accueil de la console MCA.

## 1. Présentation fonctionnelle

### 1.1 De quoi parle-t-on fonctionnellement ?
De l'écran d'accueil de la console MCA (`bin/console_mca.sh`), et en particulier du bandeau en haut de l'écran qui affiche l'état de la plateforme locale (en pause, en production, arrêtée…) ainsi que l'état des autres Mac détectés sur le réseau local, et qui active ou grise les actions du menu.

### 1.2 Quels problèmes observe-t-on et dans quels cas précis arrivent-ils ?
- **Ce qui fonctionne déjà aujourd'hui** : au démarrage de la console, le relevé du bandeau affiche l'état local et celui des autres Mac joignables sans bloquer l'affichage.
- **Ce que voit concrètement l'utilisateur** : dès qu'il quitte un sous-écran pour revenir au menu d'accueil, le bandeau s'efface pour afficher *« état de la plateforme en cours de relevé… »*, les actions du menu se regrisent, et il faut attendre jusqu'à 20 secondes le temps que les autres Mac soient de nouveau interrogés.
- **Dans quels cas précis cela arrive** : à chaque retour sur le menu d'accueil (après avoir consulté *Tickets*, *Tests*, *Toutes les commandes*, *Choisir le master*, ou après avoir annulé un panneau par *Échap* ou *Non*). Cela n'arrive pas tant qu'on reste dans un sous-écran.

### 1.3 Quel problème veut-on résoudre ?
Rendre la navigation dans la console instantanée : le relevé automatique du bandeau ne doit se faire qu'une seule fois au démarrage de la console, plus jamais lors d'un retour sur l'accueil.

### 1.4 Réponses fonctionnelles proposées
- **Option 1.1** : relevé automatique uniquement au démarrage, plus une entrée « Rafraîchir » dans le menu d'accueil pour relancer le relevé à la demande ; aucun rafraîchissement automatique au retour.
- **Option 1.2** : relevé automatique au démarrage + entrée « Rafraîchir » dans le menu + rafraîchissement automatique uniquement après un geste qui modifie réellement la plateforme, jamais au retour d'une consultation ou d'une annulation.
- **Option 1.3 (retenue par l'utilisateur)** : relevé automatique uniquement au démarrage de la console, sans entrée « Rafraîchir » dans le menu ; pour actualiser le bandeau, il faut quitter puis relancer la console.

## 2. Arbitrage détaillé et décision

- **Situation actuelle** : à chaque retour sur l'accueil, la console remet l'état à néant, grise le menu et relance l'interrogation complète (plateforme locale + sondes réseau des autres Mac introduites dans MCA-381).
- **Question 1** : comment rafraîchir le bandeau de l'accueil après le démarrage de la console ?
  - **1.1** : au démarrage + entrée « Rafraîchir » dans le menu (coût très faible, réversible).
  - **1.2** : au démarrage + entrée « Rafraîchir » + rafraîchissement automatique après un geste exécuté (coût faible, réversible).
  - **1.3 (décision retenue : « 1. 3 »)** : au démarrage uniquement, sans entrée « Rafraîchir » ; tout retour sur l'accueil est instantané et conserve le bandeau relevé au démarrage ; une actualisation passe par la fermeture puis la relance de la console (coût minimal, totalement réversible ; une entrée de menu pourra être ajoutée ultérieurement si besoin).
  - **Impacts de l'option 1.3** :
    - *Pour les développeurs* : aucun changement (ne touche ni les PR ni la CI).
    - *Pour l'administrateur* : retour instantané au menu d'accueil dans tous les cas, sans jamais subir d'attente réseau de 20 s ; s'il veut revoir un état mis à jour dans le bandeau, il quitte (`q`) puis relance la console.
    - *Pour les applications dans la chaîne* : aucun impact sur les déploiements ni sur la sécurité.
- **Question 2** : autoriser la création d'une nouvelle issue dédiée (MCA-381 étant terminée dans `issues/past/`, elle ne se réécrit pas).
  - **2.1 (décision retenue : « 2. 1 donne le numero qd c fait »)** : création d'MCA-391 et préparation de `plan.md` et `supervision.md`.

## 3. Détails techniques pour l'agent

- `code/mca/console/ui/ecrans.py` : `AccueilScreen.on_screen_resume()` (L262–L269) remet aujourd'hui `self.etat = None`, appelle `self.maj_menu()` puis `self.releve_en_fond()` à chaque reprise de l'écran d'accueil.
- `code/mca/console/console.py` (L248–L249) relie `app.releve_plateforme` à `plateforme.relever_entete_lan`, qui lance `bin/platform_mca.sh status --json` (`DELAI_RELEVE_S = 20.0`, incluant `governance_releve_lan`) puis `adapter.observe()` si un autre Mac répond `JOIGNABLE`.
- Avec l'option 1.3 :
  - `AccueilScreen` ne déclenche `self.releve_en_fond()` qu'une seule fois au premier affichage (au démarrage de la console), gardé par un attribut d'état dédié (par exemple `self.releve_lance = False` passé à `True` dès le premier déclenchement).
  - Lors des retours ultérieurs (`on_screen_resume()` quand `self.releve_lance` est déjà `True`), `self.etat` n'est pas réinitialisé et `self.releve_en_fond()` n'est pas rappelé ; `self.maj_menu()` met simplement à jour l'affichage en mémoire (notamment `chapitre_suivi()` si un test est en cours dans la console) sans relancer aucun relevé externe et sans déplacer le curseur tant que son entrée reste active.
  - Si l'utilisateur ouvre un sous-écran pendant que le tout premier relevé du démarrage est encore en cours puis revient à l'accueil, `self.releve_lance` étant déjà `True`, aucun second relevé n'est lancé et le premier résultat met à jour l'écran normalement via `etat_recu()`.
  - Les attributs `self.deja_releve`, `self.cle_curseur` et la méthode `etat_recu()` restent compatibles avec les tests existants (dont `TestFinitionsAccueilMca325.test_curseur_services_arretes_et_priorites_conservees`).
  - Aucune entrée n'est ajoutée à `plateforme.GESTES` ni `plateforme.TOUJOURS`.
