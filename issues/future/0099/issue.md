---
title: "Notifier l'équipe (courriel, messagerie, webhook) : PR de sécurité en attente, Renovate en panne, production vulnérable"
labels: [enhancement]
---
## Contexte
Reprise de RF-2.

Aujourd'hui dans MCA, l'information n'existe que dans les PR, l'issue de dette et `mca-platform day0 --verify` : personne n'est prévenu quand une PR de sécurité attend, quand Renovate est en panne ou quand une production reste vulnérable trop longtemps. Notifier l'équipe par courriel, messagerie ou webhook.

## Attendu
- [ ] Spécifié et décidé avec l'utilisateur
- [ ] Réalisé en Go et testé
