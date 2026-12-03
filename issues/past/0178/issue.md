---
title: Mettre à jour /etc/hosts en une commande, expliquée, sans copier-coller
labels: [enhancement]
---
## Contexte
Reprise de T60.

Mettre à jour `/etc/hosts` du Mac (les VM du cluster changent d'adresse à chaque rallumage) demandait de copier-coller une longue commande `sudo`. Besoin de l'utilisateur : *« on doit pouvoir mettre à jour beaucoup plus facilement /etc/hosts sans que l'utilisateur soit obligé de copier-coller une commande. Au pire il doit rentrer son mot de passe avec un message depuis le Terminal lui indiquant ce qu'il a besoin de savoir sur la mise à jour de /etc/hosts (contexte, pourquoi, ce qui va être fait, la commande exacte qui va être lancée…) »*.

Livré : `mca-init-day0-kiac_mca.sh --update-hosts`, une explication avant le mot de passe, rien à faire quand tout est juste, un seul code partagé par le Day-0, la reprise et la destruction, et `--verify` qui signale un `/etc/hosts` en retard. Reste l'essai réel par l'utilisateur, qui tape son mot de passe.

## Attendu
- [x] Commande `--update-hosts` livrée, expliquée, avec ses tests (sans `sudo` réel)
- [x] `./check_all.sh` vert
- [x] Essai réel par l'utilisateur après un rallumage des VM
