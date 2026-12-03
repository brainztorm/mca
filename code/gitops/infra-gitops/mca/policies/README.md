# Politiques de confiance MCA

* Chemins modifiables / interdits, exceptions OSV, limites : `config/projects.yaml` (contrat par projet).
* Un échec OSV (vulnérabilité, base indisponible, rapport invalide) n'est JAMAIS un succès :
  vulnérabilité → échec « security » (aucun correctif automatique) ; état inconnu → échec technique, aucune promotion.
* Le LLM ne produit que des diffs ; `mca-controller` vérifie, commite et pousse (aucun credential Git côté agent).
