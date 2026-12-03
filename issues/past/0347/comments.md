## 2026-11-02 09:58 — utilisateur
Message du 02/11/2026, écrit dans la conversation d'MCA-310, cité mot pour mot, ligne par ligne. Il commence par citer la réponse de l'agent, entre guillemets droits.

« "Vous avez raison sur le principe, et j’avais mélangé deux choses. Après vérification dans le code, il reste un seul point réel, que je vous expose avec les faits. »

« Ce que j’avais mélangé »

« Relancer le Day-0, le cycle court du contrôleur et réinstaller sont nos outils pour développer MCA. Je les avais pris pour la façon dont le produit se met à jour. En production, c’est bien comme vous le dites : une installation, puis un administrateur qui met la plateforme à jour par le dépôt d’infra. Il n’existe d’ailleurs pas encore de procédure de mise à jour d’une plateforme en production." »

« C'est important que tu le notes là où c'est pertinent et adapté pour l'issue mais aussi pour le projet au global. Tu ne dois plus te retromper sur cela. De plus il y a aussi une nuance qui est importante à fixer en plus, c'est que pour l'instant le projet ne part pas en production il est toujours à l'état de preuve de concept. Il faut tenir compte pour avancer plus vite, ce qui veut dire que le perfectionnement doit être proposé pour des tickets à l'avenir dans futur. Pas pour le présent. Pour le présent il faut que ça marche mais pour démontrer le concept. Je pense notamment aux règles de sécurité comme les clés, les mots de passe etc ... pour l'instant on utilise ce par défaut pour prouver le concept. Le système et la plate-forme ne partent pas en production pour l'instant. »

« Cela se fera plus tard. »

« Note bien ça ou cette pertinent est adaptée pour ne plus revenir sur ce sujet et que ces nuances soient bien comprises par chaque agent qui travaille sur ce projet. »

« Je te laisse mettre à jour tes questions car elles vont peut-être être modifiées avec ce que j'ai écris ci-dessus. »

## 2026-11-02 09:58 — Claude (Opus 5.5)
Règle n° 4 ajoutée à `AGENTS.md` §1, en résumé (sous 15 Ko, `PROJECT_RULES.md` §8 ; la citation complète est ci-dessus). Elle tient en quatre points. MCA est une preuve de concept : le présent vise ce qui marche et démontre le concept, avec les valeurs par défaut (clés, mots de passe). Tout perfectionnement se propose dans une issue de `future/`, ni dans le travail en cours, ni dans les options d'un arbitrage du présent. Le produit visé est une installation, puis un administrateur qui administre la plateforme, mises à jour comprises, par le dépôt d'infra GitOps. Relancer le Day-0, le cycle court et réinstaller sont nos outils de développement sur les plateformes d'essai, jamais le produit.

Skills alignées : `user-arbitration` (aucune option de perfectionnement dans un arbitrage du présent ; une option ne décrit jamais le produit d'après nos outils de développement) et `controller-short-cycle` (outil de développement). Commit sur `main`, parce que c'est une règle du projet (exception d'MCA-323).

La suite se fait par MCA-310, sur sa branche `mca-310-spec`, qui rejoindra `main` à sa fusion : la référence (`docs/vision.md`, « Stade du projet » ; règle de gestion R12) et la conception d'MCA-310 (questions reprises). La procédure de mise à jour d'une plateforme en service est proposée pour plus tard dans MCA-348.

Documentation seule : aucun test de code. Contrôle des règles du projet (`python3 code/mca/tools/check_project_rules.py`) : « RÈGLES DU PROJET : CONFORMES », code 0.
