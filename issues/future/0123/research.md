# MCA-123 — recherche : une IA externe (API Claude) en secours de l'IA locale

Ce document réunit les faits relevés le 25/11/2026 avant toute conception : l'existant, les contraintes et les sources. Il ne propose rien de décidé. Code lu à `4822aa46`.

## 1. En bref

- La réparation passe par OpenHands et LiteLLM, qui savent appeler Claude sans changer de moteur ; la bibliothèque `anthropic` est déjà dans l'image.
- **Une clé donnée au worker de réparation reste lisible par l'agent et par le code testé**, même retirée de son environnement (mesuré). C'est déjà vrai aujourd'hui pour la clé d'oMLX et le jeton du Job.
- **Les Jobs de réparation ont déjà accès à Internet** (ports 80 et 443). La promesse « le code ne quitte jamais votre machine » n'est donc pas garantie par le réseau.
- Le préflight actuel ne fonctionnerait pas tel quel avec Claude.
- La version Python est en cours de migration vers Go (MCA-389) : le moment de réaliser est à décider.

## 2. La réparation aujourd'hui

- Le contrôleur crée un Job `mca-workers` (`worker_job`, `code/mca_controller.py`) avec `OMLX_BASE_URL`, `OMLX_MODEL`, `OMLX_API_KEY` (Secret `omlx-credentials`) et un jeton de Job (`llm_env`).
- Le worker (`code/mca/workers/run_repair.py`) fait un préflight, prend la tâche et une archive du code auprès du contrôleur, installe les dépendances, lance l'agent OpenHands (terminal et éditeur de fichiers), rejoue les tests, puis envoie un diff. Le contrôleur juge ce diff avant tout commit.
- Le modèle est nommé `openai/<modèle>` s'il n'a pas de `/`, avec `base_url` (`run_repair.py`, lignes 290 à 298).
- Réglages : `MAX_FIX_ATTEMPTS=3`, `MAX_AGENT_STEPS=40`, `AGENT_TIMEOUT_SECONDS=1800`, `MAX_CONCURRENT_FIXES=1` (`config/mca.env`).

## 3. Où brancher le secours

- Au plafond, le contrôleur escalade vers un humain : `ceiling = task["attempts"] >= MAX_FIX_ATTEMPTS` puis `escalate(...)` (`code/mca_controller.py`, vers la ligne 1383). C'est le point naturel d'une bascule « après les échecs locaux ».
- Une panne d'infrastructure ne consomme pas de tentative (règle R13, `INFRA_ERRORS`) ; la demande d'origine prévoyait la même chose pour les erreurs de l'API.
- D'autres chemins mènent à l'escalade : diff refusé, échec de sécurité ou d'intégrité (jamais confié à l'IA). L'ordre « sécurité d'abord » (R1) et le cas de la porte de qualité s'appliquent aussi.

## 4. Ce qui quitterait la machine, et le réseau

- Partiraient : la consigne (extraits des journaux d'échec, diff de la mise à jour, contrat), puis tout fichier que l'agent lit et toute sortie de commande qu'il voit. L'archive contient le dépôt entier du projet.
- Textes à revoir : `docs/vision.md`, ligne 21 (« le code, les secrets et les modèles ne quittent jamais votre machine ») et ligne 27 (« pas de fuite de code, pas de dépendance à un service externe »).
- La NetworkPolicy `repair-internet-egress` autorise déjà tout Internet en 80 et 443, hors réseaux privés, aux Jobs de réparation (`code/gitops/infra-gitops/mca/governance/templates/networkpolicies.yaml`). Une NetworkPolicy ne filtre pas par nom de domaine : n'autoriser qu'`api.anthropic.com` demande un relais.

## 5. Secrets : mesure

- `purge_secrets_from_env` (`code/mca/workers/mca_worker_common.py`) retire `OMLX_API_KEY` et `MCA_JOB_TOKEN` d'`os.environ` avant l'agent.
- Mesure : conteneur Apple `container` jetable, image `mca-repair-node:src-c40a01053835d8b1`, `uid 10001`, valeur factice. Après le retrait, un processus enfant ne voit plus la variable dans son environnement (`0`), mais la **lit dans `/proc/$PPID/environ`** (`1`).
- Limite : mesuré hors Kubernetes, pas dans un Job du cluster.
- Conséquence : aujourd'hui l'agent, les tests du projet et une dépendance malveillante peuvent lire la clé d'oMLX et le jeton du Job, avec Internet ouvert. Avec une clé Claude payante, ce serait une clé exfiltrable. Ce risque est suivi par MCA-405 (créée le 25/11/2026), qui remplace MCA-266. Sujet voisin : MCA-343, reprise dans MCA-346 (« plus de clé principale chez les workers »).
- Piste à étudier à la conception : la clé reste hors du worker, dans un relais (contrôleur ou service à part) qui l'ajoute aux requêtes, impose le modèle et les plafonds, et journalise.

## 6. Compatibilité avec Claude

- Versions de l'image (`code/images/locks/repair-node.pip.txt`) : `openhands-sdk` 1.53.0, `litellm` 1.105.0, `anthropic` 0.76.0.
- Dans l'image, LiteLLM connaît `claude-opus-5-5` et `claude-sonnet-5-5` (prix conformes au §8), **pas** `claude-haiku-5-5`.
- OpenHands a par défaut `reasoning_effort=high` et `extended_thinking_budget=200000` ; les modèles Claude actuels refusent un budget de réflexion fixe : ce que LiteLLM envoie réellement reste à vérifier.
- `code/mca/workers/llm_preflight.py` parle le protocole OpenAI et force un outil (`tool_choice`, ligne 208) : Claude Opus 5.5 et Sonnet 5.5 refusent un outil forcé. Un préflight propre à Claude serait nécessaire.
- **Non vérifié** : aucun appel réel à l'API (il faut une clé et il coûte de l'argent). Réflexion, appels d'outils et réécriture éventuelle de l'historique par OpenHands se prouvent par un essai réel.

## 7. Conservation des données chez Anthropic

- « Retained data is never used for model training without your express permission » ([API and data retention](https://platform.claude.com/docs/en/manage-claude/api-and-data-retention)).
- API commerciale : entrées et sorties supprimées sous 30 jours, sauf accord différent, obligation légale ou politique d'usage ; jusqu'à 2 ans si un échange est signalé ([How long do you store my organization's data?](https://privacy.claude.com/en/articles/7996866-how-long-do-you-store-my-organization-s-data), mise à jour du 01/07/2026).
- La première page dit par ailleurs que le contenu des conversations n'est pas conservé par défaut, sauf pour les modèles Fable et Mythos (30 jours) : les deux formulations diffèrent. Une conservation nulle (ZDR) se demande au service commercial.

## 8. Coût

Prix par million de jetons, relevés le 25/11/2026 ([Pricing](https://platform.claude.com/docs/en/about-claude/pricing)) :

| Modèle | Entrée | Sortie | Lecture du cache |
|---|---|---|---|
| `claude-opus-5-5` | 4 $ | 20 $ | 0,20 $ |
| `claude-sonnet-5-5` | 2 $ | 10 $ | 0,10 $ |
| `claude-haiku-5-5` (jusqu'à 100 000 jetons) | 0,10 $ | 0,50 $ | 0,01 $ |

- La consommation d'une réparation **n'est pas mesurée**. Hypothèse d'illustration seulement : 500 000 jetons d'entrée et 20 000 de sortie, sans cache, font 2,40 $ avec Opus 5.5 et 1,20 $ avec Sonnet 5.5.
- La console d'Anthropic permet un plafond mensuel par espace de travail, pas sur l'espace par défaut ([Workspaces](https://platform.claude.com/docs/en/manage-claude/workspaces)) ; relevé par une recherche, page non ouverte.

## 9. Autres contraintes

- MCA-389 migre le Python vers Go. Sa conception impose que sa propre migration ne modifie aucun fichier Python ni Bash. D'autres tickets en modifient encore, mais tout comportement ajouté maintenant serait à reproduire en Go, avec ses tests de contrat.
- Les échecs de l'IA locale ne sont pas chiffrés dans ce qui a été lu. Le fil de ce ticket dit qu'elle a réparé `demo-break` le 14/10 ; la recherche n'a pas été exhaustive.

## 10. Ce que la conception doit trancher

1. Quand bascule-t-on : après les 3 échecs locaux, après 1, ou fournisseur principal par projet ?
2. Qu'est-ce qui a le droit de partir, pour quels projets, et comment le dit-on (vision, règles de gestion, contrat du projet) ?
3. Où vit la clé et par où passent les requêtes, au vu du §5 ?
4. Quels plafonds de coût, et que se passe-t-il quand ils sont atteints ?
5. Quel modèle ?
6. Quand réaliser par rapport à MCA-389 ?
7. MCA-405 (§5) : à réaliser avant MCA-123, avec elle, ou à part ?
