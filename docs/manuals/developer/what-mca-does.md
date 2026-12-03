# Ce que fait MCA pour vous

Ce que la plateforme fait automatiquement pour les applications d'un développeur.

MCA est une infrastructure de CI/CD locale et sécurisée, conçue pour exécuter des cycles complets de développement logiciel avec supervision par intelligence artificielle (LLM locaux) :
- **Surveillance automatique des dépendances** via Renovate.
- **Portes de sécurité obligatoires** : analyse statique, détection des CVEs par OSV-Scanner, interdiction d'ajout de paquets malveillants ou non audités.
- **Construction hermétique d'images conteneurs** avec Kaniko en cluster.
- **Préproductions éphémères automatiques** gérées en GitOps par Argo CD.
- **Tests end-to-end et audit visuel (sur activation dans le contrat)** : Playwright combiné à un Agent UI OpenHands pilotant un navigateur Chromium réel via le protocole MCP (*Model Context Protocol*). Un projet dont le contrat n'a pas de bloc `ui` (c'est le cas des contrats livrés de `demo-app` et `demo-break`) n'a ni étape Playwright, ni inspection IA : la préproduction doit seulement **démarrer et répondre**, puis la PR est validée sur les tests unitaires, la sécurité (OSV, Sonar) et l'intégrité.
- **Réparation autonome des régressions applicatives** : un worker OpenHands connecté à un LLM local (oMLX) produit des correctifs chirurgicaux.
- **Promotion GitOps continue** : fusion stricte en Fast-Forward sur `main` et promotion du même digest immuable en production.
