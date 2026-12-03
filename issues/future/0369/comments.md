## 2026-11-07 11:07 — utilisateur
« Rajoute un ticket dans futur concernant une conception pour l'ajout d'un de futur logiciels dans la forge les plus pertinent et qui compléterrait bien la forge. Démarre cette conception, etudie les possibilitées, fait des propositions, regradfe la faisabiltié et les "pour et les contres" en lien avec l'ajout réél fonctionnel, l'utilité de ce que cela apporte, au de la de la technique. écrit tout dans le ticket »

## 2026-11-07 11:07 — Claude (Opus 5.5)
Issue créée sur la demande explicite ci-dessus (règle n° 5 d'`AGENTS.md`), dans `future/`, sur sa branche `mca-369-complement-forge`, partie de `main` au commit `8f90363` (règle MCA-323). Numéro 0369 : le suivant d'MCA-368, créée juste avant pour l'autre demande du même message ; même réserve sur ForgejoStudio, injoignable d'ici.

Méthode (`research.md`) : partir des manques fonctionnels relevés par le bilan et par l'étude face à GitLab (MCA-160), puis comparer les logiciels qui les comblent. Sept candidats retenus, d'après leur documentation et l'API de GitHub (licence, dernière activité, étoiles), relevés le 07/11/2026 ; six autres écartés avec leur raison. Mesure réelle de la mémoire de la plateforme sur FastBookPro : nœud worker à 3 541 Mio sur 16 Gio au repos, dont 2 149 Mio pour SonarQube.

Conception (`design.md`) : quatre options au format d'arbitrage, avec leurs effets et une recommandation. Étapes de la règle n° 3 : recherche et conception rendues ; le plan et l'exécution attendent la décision de l'utilisateur, d'où l'étiquette `question`. Rien n'est installé ni modifié sur la plateforme. Documentation seule : contrôle des règles, aucun test de code.

## 2026-11-25 16:52 — utilisateur
« ça serait pertinent https://kestra.io pour MCA ? »

## 2026-11-25 16:53 — Claude (Opus 5.5)
Avis rendu dans la conversation, rattaché ici comme candidat supplémentaire ; rien n'est décidé. Kestra n'est pas pertinent pour MCA aujourd'hui : c'est un orchestrateur de tâches généraliste, qui recouvre le contrôleur et Woodpecker sans combler les manques de `design.md` §1 (failles des images, vue d'ensemble, gravité, surveillance après démarrage). Seul manque touché : prévenir (MCA-99), que ntfy ou un appel HTTP du contrôleur couvre avec moins.

Faits relevés par recherche web (extraits de résultats, pages non lues en entier, rien d'essayé sur la plateforme) : édition libre Apache 2.0, version 2.0 du 08/09/2026 ; images arm64 publiées ; au moins 4 Gio et 2 vCPU pour un serveur autonome, plus PostgreSQL ou MySQL ; dans l'édition libre, un seul compte partagé, ni RBAC, ni SSO, ni journal d'audit, ni secrets par espace de noms ; exécuteur Kubernetes réservé à l'édition Entreprise (libre : processus local et Docker) ; CVE-2026-49869 et CVE-2026-53576, exécution de code sans authentification, corrigées en 1.0.45 et 1.3.21, la première au catalogue CISA des failles exploitées depuis le 02/09/2026. Non vérifiés : greffon Forgejo, validation des webhooks signés dans l'édition libre, mémoire réelle.

Sources : https://kestra.io/docs/oss-vs-paid ; https://kestra.io/docs/administrator-guide/requirements ; https://kestra.io/docs/task-runners/types ; https://kestra.io/blogs/release-2-0 ; https://nvd.nist.gov/vuln/detail/CVE-2026-49869 ; https://content.govdelivery.com/accounts/USDHSCISA/bulletins/4281a90

## 2026-11-27 17:22 — utilisateur
« Qu'est-ce qui serait eventuellement pertinent de rajouter a mca en terme de sécurité ? je pense a Trivy par exmeple ... ? »

## 2026-11-27 17:25 — Claude (Opus 5.5)
Avis rendu dans la conversation et rattaché ici, l'issue qui étudie déjà Trivy (règle n° 5 : aucune issue nouvelle). Rien n'est décidé ni installé. Ce sont des perfectionnements au sens de la règle n° 4. Existant relu dans le code : OSV-Scanner sur le fichier de verrouillage, juste après l'admission (`code/mca_core.py:735`) ; porte SonarQube ; Pod Security `restricted` pour les workers et `baseline` pour la CI ; NetworkPolicies de la gouvernance ; image construite par Kaniko et promue par son empreinte.

Ordre conseillé, du plus utile au moins cher :
1. Trivy dans la CI, juste après `build-image`, sur l'image désignée par son empreinte : failles des paquets système de l'image, secrets et mauvaises configurations du Dockerfile. La porte doit être progressive, comme celle d'OSV : elle refuse seulement les failles ajoutées par rapport à `main`. Sinon, les failles de l'image de base bloqueraient toutes les PR, à l'encontre de R1. On ajoute ensuite un passage toutes les 6 h sur l'image en production. Cela lève la limite connue du `README.md` (« le scan de la production lit les dépendances de `main` (pas l'image) »). La nomenclature CycloneDX produite au même passage servira plus tard à Dependency-Track (option 1).
2. Délai de maturité des nouvelles versions et blocage des paquets malveillants, MCA-160 rang 4 : 3 à 4 jours selon l'étude. MCA fusionne et déploie sans humain. Une version piégée publiée par un mainteneur compromis passe donc en production si OSV ne la connaît pas encore. Aucun `minimumReleaseAge` dans la configuration de Renovate (recherche dans `code/` et `config/`). La prise en compte des avis `MAL-` d'OSV par `security-gate` reste à vérifier. Le délai ne doit pas retarder les correctifs de sécurité (R1).
3. Règle d'admission : seules les images du registre de la forge, désignées par leur empreinte, entrent en production (manque 6, MCA-267). Plutôt que Kyverno, la `ValidatingAdmissionPolicy` native de Kubernetes, en CEL, n'ajoute aucun composant. Elle est disponible en version stable depuis Kubernetes 1.30, d'après ma connaissance, sans vérification ici. La version du cluster n'a pas pu être lue, car l'API n'a pas répondu.
4. Gitleaks seul n'apporte rien de plus si Trivy cherche déjà les secrets.

Pour l'audit avant production (MCA-334) : signature des images (cosign) vérifiée à l'admission, Dependency-Track, analyse du cluster (`trivy k8s`, kube-bench). Écartés pour la preuve de concept : Falco ou Tetragon, surveillance à l'exécution par eBPF, lourds et dépendants du noyau des machines de kiac ; Harbor, qui ferait double emploi avec le registre de Forgejo.

Point d'attention sur Trivy, relevé par recherche web (extraits de résultats, pages non lues en entier) : chaîne d'approvisionnement de Trivy compromise le 19/03/2026 (CVE-2026-33634). Une version 0.69.4 piégée par un voleur d'identifiants a été en ligne environ 3 h. Les étiquettes de `trivy-action` et `setup-trivy` (GitHub Actions, qu'MCA n'emploie pas) ont été détournées jusqu'à 12 h. Conséquence pour MCA : épingler l'image de Trivy par son empreinte, sur une version saine, dans l'esprit d'MCA-271 et MCA-272. Sa base de failles doit aussi passer par le registre local pour le hors-ligne (MCA-72). Sa taille et la mémoire prise sont à mesurer.

Sources : https://www.aquasec.com/blog/trivy-supply-chain-attack/ ; https://github.com/aquasecurity/trivy/security/advisories/GHSA-69fq-xp46-6x23 ; https://www.bleepingcomputer.com/news/security/trivy-vulnerability-scanner-breach-pushed-infostealer-via-github-actions/amp/ ; https://snyk.io/articles/trivy-github-actions-supply-chain-compromise/
