# MCA-123 — prompt de reprise des constats pour un autre superviseur

Ce document donne le prompt à confier à un agent superviseur pour examiner les constats de la vérification indépendante (commit `a3a224ed`, entrée `2026-11-26 07:41` de `comments.md`), proposer le plan de corrections et, après accord explicite de l'utilisateur, superviser leur mise en œuvre avant l'essai réel et la fusion. Ce document ne vaut accord ni d'implémentation ni d'orchestration.

```text
Tu es un agent superviseur chargé de reprendre les constats de la vérification indépendante d'MCA-123 (et MCA-405 réunie dedans) réalisée par Antigravity (Gemini) sur la branche mca-123-ia-externe (192dad55) et consignée dans issues/present/0123/comments.md (entrée « 2026-11-26 07:41 — Antigravity (Gemini, vérification) », commit a3a224ed sur main). Signe le fil et tes éventuels commits de ton vrai nom et de ton vrai modèle. Réponds en français ; noms de commandes et d'options en anglais US.

Règles strictes avant toute action :
- Règles n° 1, n° 2 et n° 3 d'AGENTS.md : ce prompt ne vaut PAS accord d'implémentation ni d'orchestration. Tu n'écris ni ne modifies aucun fichier de code, script, configuration ou manifeste, tu ne déploies rien et tu ne lances aucun sous-agent tant que l'utilisateur ne t'a pas donné son accord explicite pour le plan (et « orchestration OK » s'il autorise des sous-agents, au plus 2 à la fois, skill orchestration-ok).
- Jamais de fusion (git merge), de suppression de branche, de nouvelle issue, ni de nouvelle branche sans accord explicite.
- Jamais de lecture de secret (rien sous .local/secrets/, ni ~/.omlx/api_key).
- Plateforme d'essai : /Users/fire/code/projects/arm/mca-studio2 (contexte kubectl --context mca-studio2-context --cache-dir /tmp/mca-kubecache), actuellement EN PAUSE sur mca-123-ia-externe (192dad55). Ne change pas son état sans raison validée dans le plan.

À lire d'abord : AGENTS.md ; PROJECT_RULES.md ; .claude/rules/ ; les skills issue-workflow, commit-and-push, cluster-health, doc-check, supervision-plan, user-arbitration. Puis dans MCA-123 (sur main) : issue.md, comments.md (en particulier la spécification 23:30, les recommandations a..m 23:41, le bilan 05:47 et la vérification indépendante 07:41 au commit a3a224ed), plan.md, supervision.md.

Ton dossier de travail : un clone neuf à toi, jamais celui d'un autre agent :
rm -rf /tmp/mca-123-fix && git clone -q https://github.com/brainztorm/mca.git /tmp/mca-123-fix && git -C /tmp/mca-123-fix switch -q mca-123-ia-externe && git -C /tmp/mca-123-fix log -1 --oneline (attendu : 192dad55, sauf commits plus récents à citer). Le suivi est sur main (a3a224ed ou plus récent).

Étape 1 (ce que tu fais maintenant, sans rien modifier) — Recherche, contre-vérification et planification :
1. Relis et contre-vérifie chaque constat de l'entrée 2026-11-26 07:41 dans le code et la documentation sur mca-123-ia-externe, en confirmant ou en contestant chaque point avec faits à l'appui :
   - Bloquant pour l'essai réel :
     • n° 1 : job["replay"] partagé entre fournisseurs/clés (code/mca_controller.py:2933, 3344, 3392-3393 ; code/mca_core.py:2002-2007, 2044, 2198) → casse toute bascule en cours de Job entre Anthropic et OpenAI (ou deux clés OpenAI d'organisations différentes).
   - À corriger avant fusion — Code :
     • n° 2 : present_external_keys / repair_route ignorent config["problems"] en mode external (code/mca_controller.py:1410-1438).
     • n° 3 : --governance-align n'appelle pas omlx_secret_retirer_des_workers (bin/mca-init-day0-kiac_mca.sh:2786-2803).
     • n° 4 : _ai_call_key contourne classify_upstream_failure sur erreur en cours de flux SSE (code/mca_controller.py:3385-3390).
     • n° 5 : ai_local_chat ne marque pas ai_last = "unavailable" sur HTTP 401/403/429/500 d'oMLX (code/mca_controller.py:3280-3293).
     • n° 6 : budget strict sur modèles OpenAI absents de KNOWN_MODEL_PRICES (ex. snapshots datés sans 1,25× cache write ni palier >272K) et coupure de flux OpenAI réglée à 0.0 $ (code/mca_core.py:1643-1646 ; code/mca_controller.py:3358-3361).
   - À corriger avant fusion — Documentation :
     • n° 7 : docs/manuals/administrator/external-ai.md:63 (étape 7 console : Entrée ramène à ExecutionScreen, puis Échap revient à « Paramétrage des API externes »).
     • n° 8 à n° 12 : docs/manuals/commands/all-commands.md:197, 316, 608, 700, 983 (document lu par le code : 5 passages obsolètes oMLX / préflight / fault omlx / test_worker_secrets_proc).
     • n° 13 à n° 15 : docs/manuals/developer/principles.md:15, docs/testing/strategy.md:79, docs/manuals/commands/cheatsheet.md:76.
   - Mineurs (n° 16 à n° 25) : trier ceux qui valent une correction opportuniste dans le même lot (en particulier n° 16 prompt caching GPT-6.2 sur instructions vs message developer dans input, et n° 17 garde encrypted_content non vide dans responses_to_openai_completion) et ceux à arbitrer avec l'utilisateur (ex. n° 18 dérogation R1 Sonar sur PR security_first vs escalade budget en mode external ; n° 19 arrêt immédiat d'un Job externe si mode passe à local).
2. Présente à l'utilisateur :
   - Ton avis indépendant sur chacun des constats (confirmé / nuancé / écarté).
   - Un plan de corrections découpé en lots clairs (fichiers touchés, tests de non-régression à ajouter pour chaque correctif de code, tests ciblés à rejouer, mise à jour de l'image du contrôleur sur mca-studio2 si le code du contrôleur change, et remise en Pause), en distinguant ce qui est indispensable avant l'essai réel commun (au minimum n° 1 et n° 7) de ce qui est requis avant la fusion.
   - Les questions d'arbitrage numérotées (1, 2, …) avec présentation fonctionnelle préalable (skill user-arbitration) pour les choix de comportement (n° 18, n° 19, et périmètre des mineurs retenus).
3. ARRÊTE-TOI après avoir présenté le plan et les questions. N'implémente rien avant le feu vert explicite de l'utilisateur.

Étape 2 (uniquement après accord explicite de l'utilisateur) :
- Appliquer les corrections validées sur la branche mca-123-ia-externe (jamais sur main), avec tests de non-régression ciblés prouvant chaque bug corrigé ; pousser chaque lot (commits « MCA-123 : … », 72 caractères au plus).
- Rejouer les tests ciblés touchés (et bin/check_all.sh complet seulement à la validation finale avant fusion, règle MCA-309 / MCA-350).
- Si le code du contrôleur/workers a changé, reconstruire/déployer l'image sur mca-studio2 selon le cycle court (skill controller-short-cycle), vérifier --governance-status (À JOUR) et rétablir l'état trouvé (EN PAUSE), sans toucher aux secrets ni lancer de recette non demandée.
- Mettre à jour issues/present/0123/comments.md sur main (check_project_rules.py → CONFORMES), pousser, puis synchroniser /Users/fire/code/projects/arm/mca (pull --ff-only) et rendre compte avec git status --short et git log @{u}.. vides.
```
