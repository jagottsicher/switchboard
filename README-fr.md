<!-- Translated from README.md, git blob 9ae9fb7bd438785142c76b46a18dab05795f277e. Do not edit by hand; update README.md and run the update-readme skill. -->
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-2db94d.svg)](LICENSE) [![CI (Linux)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml)
[![CI (Linux ARM64)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml)
[![CI (macOS)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml)

[English](README.md) · [Español](README-es.md) · **Français** · [Deutsch](README-de.md) · [한국어](README-ko.md) · [简体中文](README-zh.md) · [日本語](README-ja.md)

<img src="docs/images/switchboard-logo.png" alt="switchboard" width="160">

# Switchboard

## *Here we go!*

![Une femme en uniforme sourit tranquillement devant un standard téléphonique plein de câbles, 1967](docs/images/operators/offutt-1967.jpg)

**Tout le monde appelle. Vous maîtrisez.**

**Voyez tous vos agents de codage dans une seule liste, répondez à celui qui attend sans ouvrir sa fenêtre, et laissez des agents d'éditeurs différents travailler en équipe.**

Claude Code dans tmux. Codex dans screen. Gemini CLI sur le serveur à la cave. Switchboard réunit tous vos
agents de codage sur un même tableau, vous montre qui a besoin de vous et les met en relation entre eux.

Une standardiste ne courait jamais d'un téléphone à l'autre. Elle voyait toutes les lignes à la fois, savait
laquelle sonnait et reliait les bonnes personnes. Ce métier est de retour. Cette fois, ce sont des agents de
codage qui appellent.

![Des câbles de couleur se branchent tout seuls sur un standard](docs/images/cords.svg)

Rien n'a besoin de déménager pour cela. Vos agents restent dans les panneaux tmux, les sessions screen et les
terminaux [herdr-core](#herdr-core) où ils sont, sur votre portable et sur vos serveurs. Il n'y a ni démon ni
compte, et les agents continuent de tourner quand Switchboard ne tourne pas.

**Essayez :**

```sh
brew install jagottsicher/switchboard/switchboard   # on macOS or Linux
switchboard hooks install                           # the agents report their status
switchboard                                         # open the overview
```

Sous Debian, Ubuntu, Fedora ou openSUSE, [utilisez les paquets signés](#installation). Les sessions de Claude Code
et de Codex déjà en cours apparaissent aussitôt.

Douze agents sur trois machines : `tab` passe au prochain qui attend, un chiffre lui répond, `m` montre ce que
les agents s'écrivent.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/demo-phone.svg">
  <img src="docs/images/demo.svg" alt="La vue d'ensemble en mouvement : un développeur avec douze agents sur trois machines répond à leurs dialogues, leur confie de nouvelles tâches, lit les messages qu'ils s'échangent et lance un nouvel agent">
</picture>

Cela vous plaît ? [Une étoile](https://github.com/jagottsicher/switchboard) aide d'autres personnes à le trouver.

## Une journée au standard

### 09:12 : L’un d’eux attend depuis votre pause café

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/potsdam-1945.jpg">
  <img src="docs/images/operators/potsdam-1945-wide.jpg" alt="Une rangée de standardistes avec des casques travaillent côte à côte en souriant">
</picture>

Cinq agents sont occupés. Le sixième a demandé une permission il y a dix-neuf minutes et patiente depuis, très poliment, dans une fenêtre que vous n'avez pas ouverte.

Sur le tableau, il est tout en haut. Vous appuyez sur son chiffre, confirmez avec `y` et reprenez ce que vous faisiez. Et si vous êtes vraiment à la machine à café, [votre téléphone vibre](#notifications).

### 11:40 : Claude ne sait pas. Codex, si.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/san-francisco-1918.jpg">
  <img src="docs/images/operators/san-francisco-1918-wide.jpg" alt="Des standardistes du central téléphonique chinois de San Francisco devant leurs tableaux, 1918">
</picture>

Ils viennent d'entreprises différentes et tournent dans des terminaux différents, peut-être sur des machines différentes. Mettez-les [dans une équipe](#agents-qui-se-parlent) : ils s'écrivent, s'envoient des fichiers et se réveillent quand la réponse est là.

C'est vous qui fixez les règles : qui voit qui, et qui peut parler à qui. Il y a un journal, il y a des limites, et il y a une pause.

### 14:05 : Anna veut regarder. Pas toucher.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-dix-1950.jpg">
  <img src="docs/images/operators/fort-dix-1950-wide.jpg" alt="Des soldats rieurs accoudés à un comptoir pendant que deux standardistes passent leur appel, vers 1950">
</picture>

Votre collègue connaît ce code mieux que vous. [Partagez avec elle cette session](#invités), et seulement celle-là. Il ne lui faut que ssh, et elle n'obtient aucun shell sur votre machine.

`view`, `send` ou `attach` : vous choisissez, pour chaque personne et chaque session. Tout ce qu'elle fait est consigné, et retirer l'accès prend effet aussitôt.

### 16:48 : Deux agents. Un fichier. Personne n’a rien vu.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-richardson-1950.jpg">
  <img src="docs/images/operators/fort-richardson-1950-wide.jpg" alt="Trois standardistes serrées devant un petit standard, leurs câbles croisés, 1950">
</picture>

Chacun travaille dans son propre clone, chacun avance bien, et tous deux viennent de modifier `checkout.ts`. Normalement, vous l'apprendriez demain, au moment du merge.

Switchboard compare les clones, même d'une machine à l'autre, et les marque en rouge tant que le problème est encore petit.

### 03:17 : Panne de courant

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/montreal-1898.jpg">
  <img src="docs/images/operators/montreal-1898-wide.jpg" alt="Les longues rangées de standardistes du central de Montréal, vers 1898">
</picture>

Le matin, vous appuyez sur `R`. Chaque agent retrouve sa place, son nom et [la conversation où il en était](#restauration-après-un-redémarrage). Cela vaut pour Claude Code et Codex, et aussi pour les agents que vous aviez lancés à la main.

*Les sessions et les heures sont inventées ; les touches et les commandes sont réelles. Les [photographies](docs/images/operators/README.md) sont dans le domaine public et montrent de vraies standardistes au travail.*

## À quoi cela ressemble

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/overview-phone.svg">
  <img src="docs/images/overview.svg" alt="La vue d'ensemble de Switchboard : les sessions avec le statut de leurs agents et l'écran en couleur de celle qui est sélectionnée">
</picture>

La liste affiche vos agents, qu'ils tournent dans tmux ou dans screen : d'abord ceux qui vous
attendent, puis ceux qui travaillent ou sont inactifs, et les sessions screen ordinaires en dernier.
Les sessions avec le préfixe `agents:` tournent sur une autre machine, et `guests: anna
(payment-gateway)` dans le titre indique qu'un invité est connecté et regarde cette session. Sous la
liste, Switchboard affiche l'écran de la session sélectionnée, avec ses couleurs. Sa ligne de titre
montre les limites d'utilisation du compte de l'agent sous forme de barres (`5h ████▏ 84%` : chaque
bloc représente 20 % ; orange à partir de 80 % et rouge à partir de 90 %) et, lorsque l'écran
contient plus que ce qui tient, l'indication que `pgup` permet de remonter.

### Chat entre utilisateurs

Vos invités et vous discutez juste à côté de l'écran d'une session, sans quitter la vue
d'ensemble : `c` ouvre le salon de la session sélectionnée et `C` un salon direct à deux. Chaque
nom a sa propre couleur, `/who` indique qui suit la conversation, et une ligne qui commence par `/`
est une commande. Rien de ce qui est écrit dans le chat n'est jamais tapé dans une session ni lu
par un agent. Voir [Chat](#chat).

![Le propriétaire et deux invités discutent à côté de l'écran d'un agent qui travaille dans une branche de fonctionnalité](docs/images/chat-demo.svg)

Vous cherchez un endroit où faire tourner des agents, avec une application pour le bureau et le téléphone ?
[herdr](#switchboard-et-herdr) le fait bien. Switchboard relie les agents là où ils tournent déjà, dans tmux, GNU
screen et herdr-core, et ses équipes décident qui peut parler à qui.

## Sommaire

- [Une journée au standard](#une-journée-au-standard)
- [À quoi cela ressemble](#à-quoi-cela-ressemble)
- [Ce que vous pouvez faire](#ce-que-vous-pouvez-faire)
- [Travailler avec tmux et screen](#travailler-avec-tmux-et-screen)
- [Switchboard et herdr](#switchboard-et-herdr)
- [Prérequis](#prérequis)
- [Installation](#installation)
- [Démarrage rapide](#démarrage-rapide)
- [Vue d'ensemble interactive](#vue-densemble-interactive)
- [Commandes](#commandes)
- [Statut des agents](#statut-des-agents)
- [Restauration après un redémarrage](#restauration-après-un-redémarrage)
- [Notifications](#notifications)
- [Plusieurs hôtes](#plusieurs-hôtes)
- [Agents qui se parlent](#agents-qui-se-parlent)
- [Invités](#invités)
- [Chat](#chat)
- [Limitations connues](#limitations-connues)
- [Structure du code](#structure-du-code)
- [Feuille de route](#feuille-de-route)
- [Sécurité](#sécurité)
- [Licence](#licence)

## Ce que vous pouvez faire

- **Voir chaque agent d'un coup d'œil.** La vue d'ensemble liste les agents de vos panneaux tmux et
  toutes vos sessions screen, et marque les agents comme `waiting`, `working` ou `idle`. Ceux qui
  vous attendent apparaissent en premier, et `tab` passe de l'un à l'autre.
- **Regarder sans s'attacher.** L'écran de la session sélectionnée s'affiche en direct sous la
  liste. `peek` fait la même chose en ligne de commande.
- **Garder un œil sur git.** Une colonne montre la branche du répertoire de chaque session, son
  avance ou son retard par rapport à la branche amont, et ce qui est modifié. Lorsque deux agents
  modifient le même fichier dans des clones différents d'un même dépôt, sur cette machine ou sur
  d'autres, les deux sont marqués en rouge avant que leur travail se rejoigne dans un merge.
- **Voir ce qui s'est passé pendant votre absence.** `h` affiche l'historique d'un agent : quand il
  a travaillé, attendu et été inactif, pendant combien de temps, quels outils il a utilisés et ce
  qu'il a demandé.
- **Saisir du texte dans une session.** Envoyez une ligne de texte, ou simplement Entrée, sans vous
  attacher. Déposez ou collez un fichier local sur une session distante, ou nommez-le dans la ligne
  que vous envoyez, et Switchboard le téléverse d'abord.
- **Surveiller les limites d'utilisation.** La vue d'ensemble montre quelle part de la limite
  d'utilisation sur cinq heures et de la limite hebdomadaire du compte de l'agent sélectionné est
  consommée, en orange à partir de 80 % et en rouge à partir de 90 %.
- **Être alerté.** Lorsqu'un agent commence à vous attendre ou termine son tour, Switchboard peut
  envoyer un message push via ntfy, afficher une notification de bureau, exécuter une commande de
  votre choix ou faire sonner la cloche dans la vue d'ensemble.
- **Répondre aux dialogues.** Lorsqu'un agent demande une autorisation ou propose des choix,
  choisissez-en un depuis la vue d'ensemble. Switchboard vous demande de confirmer le libellé et
  n'envoie rien si le dialogue a changé entre-temps. Ajoutez un texte pour dire ce que l'agent doit
  faire à la place, ou pour répondre à une question avec vos propres mots.
- **S'attacher quand c'est nécessaire.** `enter` s'attache au panneau ou à la session ; `Ctrl-b d`
  dans tmux et `Ctrl-a d` dans screen vous ramènent à la vue d'ensemble.
- **Démarrer des agents.** `n` dans la vue d'ensemble démarre un agent dans une nouvelle session
  détachée, dans le répertoire que vous saisissez, sur n'importe quel hôte, et `N` y démarre un
  simple shell ; `tab` complète le répertoire ;
  ensuite, vous choisissez la commande de l'agent, avec options et variables d'environnement, parmi
  des profils, ou vous la modifiez. Les nouvelles sessions sont nommées d'après le
  répertoire et ce qui y tourne, et reçoivent la taille de votre terminal. `switchboard new`
  démarre un agent en ligne de commande.
- **Reprendre après un redémarrage.** Les sessions ne survivent pas au redémarrage de la machine.
  Switchboard retient ce qui tournait dans vos sessions screen et quels agents tournaient dans tmux,
  et les redémarre d'une seule touche : chacune dans son ancien répertoire et sous son ancien nom,
  les agents reprenant leur conversation, les autres commandes saisies dans un nouveau shell. Cela
  fonctionne aussi pour les sessions démarrées sans Switchboard et sur d'autres hôtes.
- **Surveiller plusieurs machines.** Les sessions sur d'autres hôtes que vous atteignez par ssh
  apparaissent dans la même vue d'ensemble et s'utilisent de la même manière.
  `switchboard host install` configure un hôte en une seule étape.
- **Faire collaborer les agents.** Les agents d'une équipe se voient, échangent messages et
  fichiers, et s'attendent mutuellement ; un agent inactif est réveillé lorsqu'un message lui
  arrive, y compris entre machines, où une clé qui ne sert que le relais suffit. Des limites, un
  journal et une pause gardent le tout sous contrôle. Chaque équipe a sa propre couleur, affichée
  comme une voie à côté de ses membres dans la liste des sessions et en fond derrière son nom dans
  `switchboard team`, et ses membres restent groupés dans la liste.
  Les [instructions permanentes d'une équipe](#instructions-déquipe) parviennent à chaque membre
  dans chaque session nouvelle ou reprise.
- **Laisser entrer d'autres personnes.** Partagez des sessions avec des collègues, qui se
  connectent avec n'importe quel client ssh et ne voient que ce que vous avez partagé : pour
  regarder, pour envoyer des saisies et répondre aux dialogues, ou pour s'attacher. Tout ce qu'ils
  font est journalisé, et le retrait d'un partage s'applique immédiatement.
- **Discuter avec eux.** Vous et vos invités vous écrivez dans la vue d'ensemble : dans le salon
  d'une session, à côté de son écran, ou directement. Rien de ce qui est écrit dans le chat
  n'atteint un agent.
- **Compléter avec Tab.** Les commandes, sessions, équipes, invités, hôtes et même les choix d'un
  dialogue ouvert se complètent dans bash, zsh et fish, voir
  [Complétion avec Tab](#complétion-avec-tab).
- **Travailler avec plusieurs agents.** Claude Code, Codex, Gemini CLI, Qwen Code et GitHub
  Copilot CLI signalent leur statut via des hooks, aider via sa commande de notification, et n'importe quel script ou autre agent avec
  `switchboard notify`.

## Travailler avec tmux et screen

Switchboard fonctionne avec tmux et avec GNU screen, et les mélange. Il n'a besoin d'aucun réglage :
il utilise ce qui est installé, et l'un des deux suffit. Il suppose une certaine façon de travailler
et convient le mieux si vous la suivez :

1. **Un agent par panneau ou session.** Donnez à chaque agent sa propre fenêtre tmux ou sa propre
   session screen, en général une par projet ou clone Git. Nommez-la d'après le projet, car vous
   désignez les agents par leur nom :

   ```sh
   tmux new -s api -n api -c ~/src/api      # tmux: the name of the window counts
   screen -S api                            # screen: the name of the session counts
   ```

   Démarrez ensuite l'agent dedans. Ou faites-le en une seule étape, avec une session marquée comme
   agent dès le départ :

   ```sh
   switchboard new api --in tmux -C ~/src/api -- your-agent --resume
   switchboard new api --in screen -C ~/src/api -- your-agent --resume
   ```

2. **Se détacher, ne jamais quitter.** Sortez avec `Ctrl-b d` dans tmux et avec `Ctrl-a d` dans
   screen. L'agent continue de tourner, même si votre connexion ssh tombe, et vous pouvez y revenir
   à tout moment.
3. **Travailler depuis la machine qui exécute les agents.** Connectez-vous avec `ssh -t host` et
   lancez-y `switchboard` (ou `swb`). Pour que la vue d'ensemble elle-même survive aux déconnexions,
   lancez-la dans une fenêtre tmux ou une session screen à part.
4. **Ne s'attacher que pour le vrai travail.** Utilisez la vue d'ensemble pour voir qui a besoin de
   vous, répondre aux dialogues simples et envoyer de courtes réponses. Attachez-vous avec `enter`
   quand vous voulez parler longuement à un agent, et détachez-vous pour revenir à la vue
   d'ensemble.

### Ce qui diffère

| | tmux | GNU screen |
|---|---|---|
| Figure dans la liste | chaque panneau qui exécute un agent ; les shells et éditeurs des autres panneaux n'y sont pas | chaque session, y compris les simples shells |
| Nom | celui de la fenêtre si vous lui en avez donné un, sinon celui de son répertoire ; un deuxième agent dans la fenêtre s'appelle `NAME-2` ; un panneau que vous déplacez à côté d'autres garde son nom | celui de la session |
| Renommer ; les équipes suivent | `tmux rename-window -t api gateway` | `screen -S api -X sessionname gateway` |
| `enter` | affiche le panneau dans une vue à part | `screen -x` |
| Revenir à la vue d'ensemble | `Ctrl-b d` ; si la vue d'ensemble tourne dans le même tmux, la touche que tmux affiche quand vous vous attachez | `Ctrl-a d` ; `Ctrl-a a d` si la vue d'ensemble tourne dans screen |
| Les autres personnes attachées | gardent leur fenêtre et sa taille, sauf si elles regardent la même fenêtre | reçoivent la taille de votre terminal |
| Lignes pour remonter | 2000, ou `history-limit` | 1000 si démarrée par Switchboard, sinon 100, ou `defscrollback` |
| Souris | tmux a son propre réglage, `set -g mouse on` ou `off` | `M` dans la vue d'ensemble |
| Agent terminé | un panneau que vous avez démarré à la main reste dans la liste comme `exited` jusqu'à sa fermeture | la session reste jusqu'à la fin de son shell |
| [Restaurer après un redémarrage](#restauration-après-un-redémarrage) | les agents, chacun dans son ancienne session tmux | chaque session, y compris les simples shells |
| [Partager avec des invités](#invités) | le panneau de l'agent seul ; les partages d'avant 0.25.0 ne couvrent que screen tant que vous ne les redonnez pas | la session |
| Nécessaire | 3.2 ou plus récent ; 3.0 fonctionne, mais donne à tout le monde la taille du plus petit terminal | 4.09 ou plus récent |

Tout le reste est identique pour les deux : statut, écran en direct, historique, saisie, réponses
aux dialogues, messages, réveil, équipes, limites d'utilisation, notifications, autres hôtes et
redémarrage des agents sur place.

La liste indique où se trouve un agent dans tmux, comme `tmux work:2.1`, et le suit quand vous
déplacez son panneau. Quand le serveur tmux s'arrête, de lui-même ou avec la machine, ses agents
peuvent être restaurés, chacun dans son ancienne session tmux. Un invité qui s'attache à un agent
dans tmux ne voit que son panneau, jamais vos autres fenêtres.

### Où démarrent les nouveaux agents

`n` et `N` dans la vue d'ensemble commencent avec tmux, puis avec le dernier que vous avez utilisé
sur cet hôte ; `up` et `down` choisissent l'autre. `switchboard new` prend celui dans lequel il
tourne lui-même, sinon screen, ou tmux là où screen n'est pas installé ou est aussi ancien que celui
fourni par macOS ; `--in tmux` et `--in screen` choisissent pour un seul appel. Pour toujours
commencer par le même, définissez-le dans `~/.config/switchboard/config.toml` :

```toml
[start]
multiplexer = "tmux"
```

À vous de choisir lequel utiliser. tmux est plus répandu et affiche plusieurs panneaux côte à côte.
Avec screen, chaque session est un processus à part, donc une session qui plante n'en entraîne
aucune autre ; tmux les garde toutes dans un seul serveur.

### herdr-core

Switchboard fonctionne aussi avec [herdr-core](https://github.com/herdrdev/herdr-core), le moteur
sur lequel repose l'application Herdr. Ses agents figurent dans la même liste et peuvent faire
partie des mêmes équipes. Ce qui vaut pour tmux vaut aussi ici, à ceci près :

- **Trouver les agents.** Un agent qui communique son état à herdr-core apparaît de lui-même, comme
  celui dont Switchboard connaît les hooks ou l'écran. Regarder ne démarre jamais herdr-core.
- **Démarrer des agents.** `--in herdr-core`, `up` et `down` dans la vue d'ensemble, ou `multiplexer
  = "herdr-core"`. Cela démarre herdr-core s'il ne tourne pas.
- **Revenir à la vue d'ensemble** avec `Ctrl-\`. Les invités sortent avec `Ctrl-b d`.
- **Renommer.** herdr-core ne sait pas renommer un terminal, le nom se trouve donc dans une
  étiquette : `herdr-core label t7 switchboard.name=gateway`.
- **Attaché ou non.** herdr-core ne le dit pas, la liste ne l'indique donc pas.
- **Restaurer.** Switchboard relance les agents, dans le même terminal si herdr-core l'a conservé
  (`--keep`).
- **Partager.** Les partages antérieurs à la prise en charge de herdr-core ne le couvrent pas tant
  que vous ne les accordez pas de nouveau.
- **Pas de cloisons à l'intérieur.** Chaque agent dans herdr-core peut lire et utiliser tous ses
  terminaux avec la commande de herdr-core. Les équipes n'y changent rien.

L'ancienne application de terminal, herdr 0.9, a ses propres terminaux. Switchboard ne les affiche
pas.

### Conseils

- **Un serveur tmux à vous.** Les agents d'un autre serveur que celui par défaut (`tmux -L`, ou un
  `TMUX_TMPDIR` particulier) sont trouvés grâce à leurs hooks.
- **Les agents que vous relancez.** `tmux respawn-pane` ouvre une nouvelle session pour Switchboard
  : les messages non lus de l'ancienne sont perdus. `switchboard restart` les conserve.
- **Mode copie et panneaux synchronisés.** Switchboard refuse de saisir dans un panneau tmux en mode
  copie, où le texte serait perdu, et tant que `synchronize-panes` est actif, où il atteindrait tous
  les panneaux de la fenêtre.
- **Les fenêtres de screen.** Une session screen peut avoir plusieurs fenêtres. Les agents qui
  utilisent des hooks signalent aussi leur fenêtre ; Switchboard lit cette fenêtre et y saisit. Sans
  hooks, il utilise la fenêtre 0 : démarrez donc l'agent dans la première fenêtre ou utilisez `-w`
  avec `peek`, `type` et `answer`. Dans tmux, chaque agent a sa propre entrée, il n'y a donc rien à
  choisir.
- **La vue d'ensemble dans tmux ou screen.** Sa propre session est marquée `(here)` dans screen et
  on ne peut pas s'y attacher. Dans tmux, `enter` passe au panneau au lieu d'imbriquer un tmux dans
  un autre.
- **Défilement.** `PgUp` dans la vue d'ensemble et `peek -n 0` affichent l'historique de défilement.
  Pour plus de lignes, mettez `set -g history-limit 10000` dans `~/.tmux.conf`, ou `defscrollback
  10000` dans `~/.screenrc` ; les deux valent pour les fenêtres ouvertes après la modification.
- **Plusieurs spectateurs.** Vous pouvez vous attacher au même agent depuis plusieurs terminaux à la
  fois. Tout le monde saisit dans le même agent.
- **La largeur de votre terminal.** Dans tmux, ceux qui regardent la même fenêtre en partagent la
  taille. Dans screen, s'attacher via Switchboard adapte la fenêtre à votre terminal, même si un
  autre plus large ou plus étroit est encore attaché quelque part ; un simple `screen -x` garde
  alors l'ancienne taille. L'autre terminal reste attaché et affiche la nouvelle taille ; appuyez-y
  sur `Ctrl-a F` pour réadapter la fenêtre à celui-ci.
- **Après une mise à jour depuis une version antérieure à 0.23.0**, relancez `switchboard mcp
  install` : il transmet désormais aussi `TMUX` et `TMUX_PANE`, pour que les agents dans tmux
  puissent utiliser les outils.

## Switchboard et herdr

[herdr](https://herdr.dev) est un autre outil open source pour faire tourner de nombreux agents de
codage dans le terminal. Les deux montrent d'un coup d'œil quel agent travaille, lequel a fini et
lequel vous attend, et les deux atteignent d'autres machines via ssh. Ils reposent sur des
fondations différentes :

- **herdr est un multiplexeur de terminal à part entière**, reconstruit autour des agents. Les
  agents tournent dans ses panneaux, onglets et espaces de travail, un serveur en arrière-plan les
  maintient en marche lorsque vous vous détachez, et vous voyez plusieurs agents en direct côte à
  côte.
- **Switchboard est une salle de contrôle au-dessus de ce que vous avez :** tmux, GNU screen et [herdr-core](#herdr-core). Les agents tournent
  dans des panneaux et sessions ordinaires, y compris ceux que vous avez lancés à la main, et
  continuent de tourner sans Switchboard, qui ne fait tourner aucun démon. Vous regardez un écran à
  la fois et vous vous attachez pour le vrai travail.

| | herdr (application terminal) | Switchboard |
|---|---|---|
| Les agents tournent dans | des panneaux du serveur propre à herdr | vos panneaux tmux, sessions GNU screen et terminaux herdr-core, y compris existants, mêlés dans une seule liste |
| Quand l'outil n'est plus là | le serveur herdr les garde ; après un redémarrage complet du serveur, la disposition revient, les processus non | tmux, screen ou herdr-core les garde ; Switchboard n'a pas de serveur à perdre |
| Plusieurs agents à la fois | panneaux en mosaïque, en direct côte à côte | une liste avec statut, et l'écran en direct de l'agent sélectionné |
| Statut | le processus de l'agent et le bas de son écran, par des règles de détection pour plus de 20 agents ; certains agents signalent eux-mêmes leur état | hooks de Claude Code, Codex, Gemini CLI, Qwen Code et GitHub Copilot CLI, la commande de notification d'aider, et `switchboard notify` pour tout le reste ; lecture de l'écran en solution de repli pour Claude Code et Codex |
| Dialogues | saisir dans le panneau, ou envoyer des touches via l'API socket | lus à l'écran et répondus par le libellé d'un choix, depuis la vue d'ensemble ou la ligne de commande, vérifiés par rapport à ce que le dialogue affichait |
| Autres machines | `herdr machine add`, via SSH, avec un serveur herdr sur chaque machine | `[[host]]` dans la configuration, via votre ssh système avec `~/.ssh/config` ; rien ne tourne sur l'hôte entre deux utilisations |
| Agents qui collaborent | une API socket par laquelle les agents ouvrent des panneaux, lisent d'autres panneaux, y saisissent et s'attendent mutuellement ; sa documentation ne décrit aucun contrôle d'accès entre agents | messages et fichiers via des outils MCP ; les équipes décident qui peut voir qui et parler à qui, les agents inactifs sont réveillés, avec des limites, une pause et un journal, y compris entre hôtes ; les agents ne saisissent jamais dans les terminaux les uns des autres |
| Autres personnes | plusieurs clients peuvent s'attacher à un serveur ; l'accès invité n'est pas décrit | [invités](#invités) via le serveur SSH propre à Switchboard, avec view, send ou attach par session, et un journal d'audit |
| Notifications | dans herdr, dans le terminal ou en notifications système, avec des sons | cloche du terminal, bureau, push ntfy, ou n'importe quelle commande |
| Plateformes | Linux, macOS, Windows | Linux, macOS et les BSD, partout où tmux ou GNU screen tourne |
| Licence | Apache-2.0 | Apache-2.0 |

herdr vous convient si vous voulez un nouvel espace de travail terminal construit autour des agents,
avec des panneaux côte à côte et la détection de nombreux agents. Il s'occupe des agents de ses
propres panneaux ; selon sa documentation, il ne regarde pas dans les sessions tmux. Switchboard
vous convient si vos agents vivent dans tmux ou screen, sur votre machine ou sur des serveurs, et
doivent y rester, et si vous voulez répondre à leurs dialogues sans vous attacher, laisser entrer
d'autres personnes avec des droits limités, ou faire collaborer des agents selon des règles que vous
fixez. Le [wiki](https://github.com/jagottsicher/switchboard/wiki/switchboard-and-herdr) donne les
détails.

Les informations sur herdr proviennent de sa documentation sur herdr.dev en décembre 2026 (version
0.9.5) et décrivent son application terminal ; herdr propose aussi une application native et mobile
distincte. Elles ont pu changer depuis ; les corrections sont bienvenues sous forme d'issues.

### Ce que Switchboard apporte

Chacun de ces outils fait quelque chose mieux que Switchboard : herdr et les applications de bureau des
éditeurs ont des fenêtres côte à côte, tournent sous Windows et proposent des applications mobiles. Switchboard
s'occupe de ce qui se trouve entre eux :

- **Tous les lieux dans une liste.** tmux, GNU screen et herdr-core, sur toutes vos machines.
- **Des messages entre éditeurs.** Claude Code joint lui-même ses autres sessions. Switchboard le relie aussi à
  Codex, Gemini CLI, Qwen Code et GitHub Copilot CLI, avec des fichiers, une boîte de réception et un journal.
- **Des règles entre agents.** Les équipes décident qui voit qui et qui parle à qui.
- **D'autres personnes, dans certaines sessions seulement.** Les [invités](#invités) regardent, saisissent ou
  s'attachent, et rien de plus.
- **Des dialogues auxquels on répond par le libellé**, après avoir vérifié que le même dialogue est encore
  ouvert.
- **Un avertissement avant le merge**, quand des agents dans des clones différents modifient le même fichier.

À l'intérieur de herdr-core, chaque agent peut utiliser tous les terminaux avec la commande de herdr-core
lui-même. Les équipes de Switchboard n'y changent rien.

## Prérequis

- Linux ou un autre système de type Unix
- tmux (3.2 ou plus récent) ou GNU screen (testé avec 4.09 et 5.0) ; l'un des deux suffit
- Facultatif : [herdr-core](https://github.com/herdrdev/herdr-core), essayé avec 0.1.23
- Go 1.26 ou plus récent pour compiler depuis les sources
- Pour les autres hôtes : un accès ssh sans demande de mot de passe, par exemple avec une clé dans
  votre agent ssh

## Installation

### Gestionnaires de paquets

Debian, Ubuntu et leurs dérivées (amd64, arm64, armhf) installent Switchboard depuis son dépôt apt
signé :

```sh
curl -fsSL https://pkg.switchboard.jens-schendel.com/signing-key.asc | sudo gpg --dearmor -o /usr/share/keyrings/switchboard.gpg
echo "deb [signed-by=/usr/share/keyrings/switchboard.gpg] https://pkg.switchboard.jens-schendel.com/apt stable main" | sudo tee /etc/apt/sources.list.d/switchboard.list
sudo apt update
sudo apt install switchboard-tui
```

Fedora, RHEL et leurs dérivées utilisent le dépôt rpm :

```sh
sudo rpm --import https://pkg.switchboard.jens-schendel.com/signing-key.asc
sudo tee /etc/yum.repos.d/switchboard.repo <<'EOF'
[switchboard]
name=switchboard
baseurl=https://pkg.switchboard.jens-schendel.com/rpm/stable/$basearch
enabled=1
gpgcheck=1
gpgkey=https://pkg.switchboard.jens-schendel.com/signing-key.asc
EOF
sudo dnf install switchboard-tui
```

openSUSE utilise le même dépôt, mais a besoin de son propre fichier, car trois choses y diffèrent :
zypper lit `/etc/zypp/repos.d/`, et non `/etc/yum.repos.d/` ; son `gpgcheck=1` exigerait en plus
une signature de l'index du dépôt, que ce dépôt ne porte pas (dnf ne vérifie pas l'index par
défaut, d'où son usage dans le bloc ci-dessus) ; et openSUSE livre un paquet à lui, sans rapport,
nommé `switchboard` — l'application de réglages d'elementary OS — avec un numéro de version
bien plus élevé, et c'est `priority` qui empêche celui-ci d'être écrasé par celui-là :

```sh
sudo rpm --import https://pkg.switchboard.jens-schendel.com/signing-key.asc
sudo tee /etc/zypp/repos.d/switchboard.repo <<'EOF'
[switchboard]
name=switchboard
baseurl=https://pkg.switchboard.jens-schendel.com/rpm/stable/$basearch
enabled=1
priority=90
pkg_gpgcheck=1
repo_gpgcheck=0
gpgkey=https://pkg.switchboard.jens-schendel.com/signing-key.asc
EOF
sudo zypper refresh
sudo zypper install switchboard-tui
```

Chaque paquet reste vérifié face à la clé de signature — c'est le rôle de `pkg_gpgcheck=1` — et
`zypper update` signale alors « the following package update will NOT be installed: Switchboard »
au lieu de le remplacer par le paquet étranger.

Sur macOS et Linux, Homebrew l'installe depuis son tap :

```sh
brew install jagottsicher/switchboard/switchboard
```

Les paquets apt et dnf apportent GNU screen si ni screen ni tmux n'est présent. Ils placent `switchboard` dans `/usr/bin`
(Homebrew : son propre `bin`) et ajoutent le nom court `swb`. Les mises à jour arrivent avec les
habituels `apt upgrade`, `dnf upgrade`, `zypper update` ou `brew upgrade`. Les fichiers `.deb` et
`.rpm` sont aussi joints à chaque version publiée.

Le paquet s'appelle `switchboard-tui` et non `switchboard`, car un programme sans rapport portant
ce nom — l'application de réglages d'elementary OS — est empaqueté par beaucoup de distributions
avec un numéro de version bien plus élevé, vers lequel apt et zypper iraient à la place. Seul le nom
du paquet change : le programme reste `switchboard`, garde `swb` comme nom court et lit toujours
`~/.config/switchboard/config.toml`. Une installation sous l'un des anciens noms —
`switchboard`, ou le plus récent `switchboard-ai-tui` — est reprise d'elle-même par
`dnf upgrade` et `zypper update` ; apt demande une fois `sudo apt install switchboard-tui`, car
il n'effectue la reprise qu'au moment où le nouveau paquet est réellement installé.

### Binaires des versions publiées

Chaque [version publiée](https://github.com/jagottsicher/switchboard/releases) fournit des binaires
prêts à l'emploi pour Linux (amd64, arm64, ARMv7, ARMv6), macOS (amd64, arm64), FreeBSD (amd64,
ARMv7), OpenBSD et NetBSD (amd64, arm64). Téléchargez l'archive pour votre plateforme, vérifiez-la
et placez le binaire dans un répertoire de votre `PATH` :

```sh
sha256sum -c --ignore-missing checksums.txt
tar xzf switchboard_*_linux_amd64.tar.gz
install -m 0755 switchboard ~/.local/bin/
```

Pour mettre à jour, faites de même avec une version plus récente.

### Depuis les sources

```sh
go install github.com/jagottsicher/switchboard/cmd/switchboard@latest
```

Le binaire se retrouve dans `$(go env GOPATH)/bin`, en général `~/go/bin`. Assurez-vous que ce
répertoire est dans votre `PATH`. Pour l'installer ailleurs, par exemple dans `~/.local/bin`,
définissez `GOBIN`. Pour obtenir l'état de développement actuel au lieu de la dernière version
publiée, utilisez `@develop` :

```sh
GOBIN=~/.local/bin go install github.com/jagottsicher/switchboard/cmd/switchboard@develop
```

Relancez la même commande pour mettre à jour. `switchboard --version` indique la version que vous
avez.

### Configurer les agents

Installer Switchboard n'est pas la dernière étape. Un paquet est installé pour toute la machine,
mais les hooks et la commande de ligne d'état se trouvent dans les paramètres de chaque
utilisateur : chaque utilisateur les configure donc une fois sur chaque machine où tournent des
agents :

```sh
switchboard hooks install                  # Claude Code
switchboard hooks install --agent codex    # Codex, if you use it
```

La commande affiche ce qu'elle va modifier, demande d'abord et écrit une sauvegarde. Sans elle,
Switchboard liste toujours vos sessions et lit l'état à l'écran, mais :

- la vue d'ensemble n'affiche aucune limite d'utilisation, car elles viennent de la commande de
  ligne d'état,
- les agents ne sont pas réveillés quand un message leur arrive,
- `restore` ne peut pas reprendre la conversation exacte et se rabat sur la plus récente du
  répertoire,
- l'état est moins précis ; par exemple, une boîte de dialogue d'autorisation est remarquée plus
  tard.

Pour Claude Code, elle définit aussi `CLAUDE_CODE_DISABLE_MOUSE=1` dans la section `env` de
`~/.claude/settings.json`, sauf si cette section nomme déjà la variable. Sinon, Claude Code active
le suivi de la souris et le réactive sans cesse, et dans screen chaque mouvement de la souris
arrive alors chez l'agent sous forme de texte, par exemple `35;28;55M`. Les agents lancés par
Switchboard reçoivent la variable de toute façon ; le réglage couvre ceux que vous lancez
vous-même. `hooks uninstall` la laisse en place. Les agents déjà en cours d'exécution la prennent
en compte lorsque vous les relancez.

Relancez-la après avoir déplacé Switchboard vers un autre chemin, et chaque fois que ces fonctions
cessent de marcher : les hooks contiennent le chemin absolu du binaire, et un outil qui réécrit le
fichier de paramètres peut les supprimer. `switchboard hooks print` montre ce qui doit s'y trouver.
Pour les autres hôtes, `switchboard host install` configure les hooks à votre place (voir
[Plusieurs hôtes](#plusieurs-hôtes)).

### Nom court `swb`

`swb` est le nom court de Switchboard. C'est le même programme : chaque commande fonctionne de la
même manière sous les deux noms, et l'aide affiche le nom que vous avez utilisé. Les paquets apt et
rpm ainsi que Homebrew le créent. Les archives et `go install` ne le font pas ; dans ce cas, vous
ajoutez le nom court vous-même, soit comme lien à côté du binaire, soit comme alias du shell :

```sh
ln -s switchboard "$(dirname "$(command -v switchboard)")/swb"  # works in scripts and over ssh
alias swb=switchboard                                        # interactive shells only
```

Le lien suit le binaire ; mettre à jour Switchboard met donc aussi `swb` à jour.

### Complétion avec Tab

Tab complète toute la ligne de commande de `switchboard` et `swb` dans bash, zsh et fish : les
commandes et les options, ainsi que les valeurs qui existent à cet instant, chacune avec une courte
description.

- **Les sessions** par leur nom, par leur PID dès que vous tapez un chiffre, ou par une partie du nom :
  `peek gate` trouve `api-gateway`. Celles qui vous attendent viennent en premier, et les sessions
  d'autres hôtes apparaissent sous la forme `HOST:NAME`.
- **Ce qui convient au reste de la ligne** : `team remove --from shop` propose les membres de cette
  équipe, `unshare api --from` les invités qui y ont accès, et `tell` les agents auxquels cette session
  peut écrire.
- **Les choix d'un dialogue ouvert** après `answer SESSION`, les messages après `--reply`, les salons
  de chat, les fichiers partagés dans le chat, et les hôtes de votre configuration et de
  `~/.ssh/config`.
- Là où vous seul connaissez le texte, une indication précise ce qui est attendu. fish ne peut pas
  l'afficher.

Les paquets et Homebrew l'installent ; ouvrez un nouveau terminal après l'installation. Sinon, ajoutez
une ligne au fichier de démarrage de votre shell :

```sh
eval "$(switchboard completion bash)"       # ~/.bashrc
eval "$(switchboard completion zsh)"        # ~/.zshrc
switchboard completion fish | source        # ~/.config/fish/config.fish
```

Tab ne fait que lire : il ne modifie rien et ne se connecte jamais à un autre hôte. Les sessions des
autres hôtes sont celles que la vue d'ensemble ou `list --on HOST` ont vues en dernier, sauf si une
connexion ssh vers l'hôte est déjà ouverte. `switchboard completion powershell` affiche un script pour
PowerShell, moins testé.

### Fichier de configuration

Switchboard fonctionne sans aucune configuration. Ses réglages se trouvent dans
`~/.config/switchboard/config.toml` (ou `$XDG_CONFIG_HOME/switchboard/config.toml`). La vue
d'ensemble crée ce fichier et son répertoire au premier démarrage, avec tous les réglages en
commentaire à titre d'exemple ; il suffit donc de retirer le `#` devant ce dont vous avez besoin.
Elle ne modifie jamais un fichier existant. Les paquets apt et rpm installent le même fichier sous
`/usr/share/doc/switchboard-tui/config.example.toml`, et les archives le contiennent sous le nom
`config.example.toml`. Un paquet ne peut pas créer le fichier lui-même, car il est installé pour
toute la machine et non pour un utilisateur.

## Démarrage rapide

Sur la machine qui exécute vos agents :

```sh
switchboard hooks install                                # agents report their status
switchboard new api -C ~/src/api -- your-agent --resume  # or use your existing sessions
switchboard                                              # open the overview
```

Des hooks sont fournis pour Claude Code, Codex, Gemini CLI, Qwen Code et GitHub Copilot CLI ; voir
[Statut des agents](#statut-des-agents). Sans hooks, Switchboard reconnaît tout de même Claude Code
et Codex à leurs écrans, et les autres agents peuvent signaler leur statut via `switchboard notify`.

## Vue d'ensemble interactive

Lancez `switchboard` (ou `swb`) sans commande pour ouvrir la vue d'ensemble. La partie supérieure
liste les agents dans tmux et toutes les sessions screen de cette machine et des [hôtes
configurés](#plusieurs-hôtes), mêlées sans distinction d'hôte, avec en tête les agents qui attendent
une saisie, puis ceux qui travaillent et ceux inactifs, les sessions screen simples en dernier. Dans
chacun de ces groupes, celle qui a changé le plus récemment vient en premier : pour un agent, le
moment où son statut a changé pour la dernière fois ; pour une session simple, le moment où son
écran a visiblement changé pour la dernière fois. `overview.group_by_host`, dans le [fichier de
configuration](#fichier-de-configuration), trie par hôte à la place, comme le faisait Switchboard
avant 0.12.1 ; `switchboard list` suit le même réglage.

S'attacher à une session à la main, que ce soit un simple shell ou un agent mis en pause pour
travailler sur autre chose, puis s'en détacher la ramène au-dessus des sessions ordinaires en
cours ou inactives, mais jamais au-dessus d'une qui attend votre attention en ce moment : c'est
la seule session utilisée le plus récemment de cette façon. Une session utilisée ainsi à un
moment antérieur, mais qui n'est plus la plus récente, se range alors parmi les agents inactifs
au lieu de s'empiler indéfiniment tout en haut ou de sombrer tout en bas avec une à laquelle
personne ne s'est jamais attaché. S'attacher ainsi depuis Switchboard est toujours remarqué
aussitôt ; s'attacher en dehors, par un simple `screen -x`, n'est remarqué que pendant qu'une vue
d'ensemble ou `switchboard serve` interroge cette session à ce moment-là, voir
[Limitations connues](#limitations-connues).

La partie inférieure montre l'écran de la session sélectionnée avec ses couleurs et le suit en
direct. Pendant que vous remontez dans l'historique avec `PgUp`, il se met en pause et continue
d'afficher les mêmes lignes, sans couleurs, jusqu'à ce que vous redescendiez jusqu'à la fin ou
appuyiez sur `esc`. Les lignes plus larges que la vue, issues d'une session utilisée en dernier dans
un terminal plus large, sont renvoyées à la ligne. La ligne de titre de la vue montre aussi les
[limites d'utilisation](#limites-dutilisation) du compte de l'agent sélectionné. La liste occupe au
plus deux cinquièmes du terminal et défile lorsqu'il y a plus de sessions ; le reste reste libre
pour l'écran. La vue d'ensemble se rafraîchit toutes les deux secondes.

| Touche | Action |
|---|---|
| `↑`/`↓`, `k`/`j`, `g`/`G` | Sélectionner une session ; `↑`/`↓` et `k`/`j` reviennent au début ou à la fin aux extrémités |
| `tab`/`shift+tab` | Passer à l'agent suivant ou précédent qui vous attend, sur n'importe quel hôte |
| `enter` | S'attacher au panneau ou à la session ; `Ctrl-b d` dans tmux et `Ctrl-a d` dans screen ramènent à la vue d'ensemble |
| `PgUp`/`PgDn` | Faire défiler l'écran de la session sélectionnée vers son historique, puis de nouveau vers l'avant ; `esc` revient à l'écran en direct |
| `s` | Saisir une ligne et l'envoyer à la session sélectionnée avec Entrée ; une ligne vide n'envoie qu'Entrée. Tant que l'agent affiche un dialogue que Switchboard sait lire (ceux de Claude Code et Codex), rien n'est envoyé, et le `s` suivant propose à nouveau la ligne (`switchboard type` refuse aussi, sauf avec `--force`) |
| `M` | Désactiver le suivi de la souris de la session sélectionnée, ou le réactiver (voir ci-dessous) |
| `h` | Afficher l'historique de l'agent sélectionné à la place de son écran, et inversement |
| `m` | Afficher les messages envoyés et reçus par la session sélectionnée, et inversement |
| `i` | Écrire ou modifier dans votre éditeur les instructions permanentes de l'équipe de la session sélectionnée (voir [Instructions d'équipe](#instructions-déquipe)) |
| `t` | Afficher les équipes et les modifier : ajouter ou retirer des membres, créer, renommer, recolorer ou supprimer une équipe (voir [Les équipes dans la vue d'ensemble](#les-équipes-dans-la-vue-densemble)) |
| `c` | Ouvrir le chat de la session sélectionnée et y écrire, à côté de son écran ou, sur un terminal étroit, à sa place (voir [Chat](#chat)) |
| `C` | Ouvrir le chat directement avec une personne ; `tab` choisit la personne |
| `n` | Démarrer un nouvel agent : saisissez son répertoire, puis choisissez ou modifiez sa commande, et il démarre sur l'hôte d'une session sélectionnée délibérément, ou localement si aucune ne l'a été (par exemple juste après un redémarrage, quand seules des sessions distantes restaurées figurent dans la liste) ; `tab` complète le répertoire ; `up` et `down` choisissent tmux ou screen, puis la commande, et `ctrl+r` reprend une conversation |
| `N` | Démarrer une nouvelle session avec un shell de connexion et sans agent, de la même manière que `n` |
| `R` | Redémarrer les sessions qui tournaient avant le redémarrage d'un hôte, après confirmation avec `y` ; `f` les oublie à la place (voir [Restauration après un redémarrage](#restauration-après-un-redémarrage)) |
| `x` | Redémarrer l'agent choisi dans sa session et dans la même conversation, après confirmation ; `a` au lieu de `y` prend tous les agents inactifs de l'hôte |
| `I` | Lire les invitations aux équipes d'autres hôtes et y répondre ; affiché tant qu'une invitation attend |
| `1`–`9` | Répondre au dialogue d'un agent en attente avec ce choix, après avoir confirmé son libellé avec `y`, ou avec `t` pour ajouter un texte |
| `/` | Filtrer par nom de session, statut, répertoire ou message ; `esc` efface le filtre |
| `a` | Afficher uniquement les agents, ou toutes les sessions |
| `r` | Rafraîchir immédiatement (l'aide des touches l'omet, la vue d'ensemble se rafraîchit d'elle-même) |
| `q` | Quitter |

L'aide des touches affiche `1-N answer` lorsque la session sélectionnée attend dans un dialogue
dont les choix ont pu être lus. Après un chiffre, Switchboard relit le dialogue et demande, par
exemple, `Answer 41207.billing-api with y, t adds text (other key cancels): 3 "No"`. Seul `y`
envoie le choix. Juste avant l'envoi, l'écran est relu une fois de plus, et s'il n'affiche plus le
même dialogue, rien n'est envoyé.

`t` demande un texte qui accompagne le choix :

- Après « No » dans un dialogue d'autorisation, le texte indique à l'agent quoi faire à la place.
  Switchboard envoie le choix, attend que l'agent affiche sa ligne de saisie vide, puis saisit le
  texte comme invite suivante. Si un texte que vous n'avez pas envoyé se trouve dans la ligne de
  saisie, le texte n'est pas saisi, afin que les deux ne partent pas comme une seule invite ;
  Switchboard le signale.
- « Type something. » dans une question ouvre un champ de texte dans le dialogue. Switchboard ne
  saisit le texte que lorsque l'écran affiche la même question avec la sélection sur ce choix, et
  n'appuie sur Entrée que lorsque le champ affiche le texte tel qu'il a été saisi. Pour ce choix,
  `y` demande aussi le texte.

Aucun texte n'est jamais saisi tant qu'un dialogue pourrait le prendre pour un choix. Si l'agent
n'est pas prêt à temps, ou si le champ affiche autre chose, Switchboard s'arrête et le signale ;
attachez-vous pour vérifier.

**Téléverser un fichier.** Un chemin vers un fichier existant — déposé sur le terminal, collé
depuis le presse-papiers, ou simplement présent dans la ligne que vous tapez avec `s` ou
`switchboard type` — est téléversé dans le répertoire de travail de la session sélectionnée avant
l'envoi, et son chemin dans le texte est remplacé par celui du fichier téléversé ; un dépôt
directement sur la liste, sans ouvrir `s`, le téléverse immédiatement sans rien taper ni envoyer.
Cela fonctionne avec n'importe quel fichier, pas seulement des images, quel que soit l'échappement
ou les guillemets ajoutés par votre terminal, et aussi avec un chemin Windows copié du côté Windows
d'une installation WSL (tel qu'il apparaît dans le presse-papiers, entre guillemets ou non :
`"C:\Users\...\x.png"`). Un fichier déjà présent à destination n'est jamais écrasé ; un nom déjà
pris reçoit un numéro. Le pied de page affiche « drop/paste a path to upload » quand cela
s'applique. Cela ne téléverse jamais que vers une session **distante**, atteinte par la propre
connexion de Switchboard à cet hôte — le cas normal lorsqu'un hôte configuré est sélectionné. Une
session locale a déjà un chemin valide, donc rien n'y est téléversé ; et une session que vous
atteignez en vous connectant vous-même à l'autre machine et en y démarrant Switchboard ne voit que
ses propres fichiers, pas ceux de la machine depuis laquelle vous avez tapé ou déposé. Le fichier
téléversé arrive comme un fichier non suivi dans un dépôt git ; un agent qui exécute ensuite
quelque chose comme `git add -A` là-bas peut le committer sans le vouloir. Cela s'applique aussi à
un chemin qui se trouve être valide sur l'hôte distant également — le même dépôt cloné au même
endroit sur les deux machines, par exemple — : la copie locale est alors téléversée et le message
pointe vers celle-ci au lieu de celle déjà présente ; `switchboard type --no-upload` saisit le
texte exactement tel qu'il est, sans réécrire aucun chemin.

`h` bascule la partie inférieure entre l'écran de la session sélectionnée et son historique, que
`switchboard history` affiche également :

```
14:02:11      working    1m32s  Read, Bash ×2, Edit
14:03:43      waiting      12s  Permission requested: Bash
14:03:55      working    2m10s  Bash, Edit
14:06:05      idle       4m06s+
```

Chaque ligne est une période passée dans un statut, avec son début, sa durée (`+` tant qu'elle
dure), et les outils que l'agent a utilisés ou ce qu'il a demandé. L'historique provient des
événements que signalent les hooks et `notify` ; les changements qui n'envoient aucun événement de
hook, comme une interruption avec Échap, n'y figurent donc pas. Il couvre les 2000 derniers
événements de la session ; le journal des événements est supprimé à la fin de la session.

Un programme dans une session peut activer le suivi de la souris. screen le conserve pour la session et
l'active dans votre terminal chaque fois que vous vous attachez. Si le programme se termine ou plante sans le
désactiver, chaque mouvement de la souris y apparaît ensuite sous forme de texte, par exemple `35;28;55M`.
`M` le désactive de l'extérieur, sans rien envoyer au programme, et le réactive si vous appuyez à nouveau.
Claude Code active lui-même le suivi de la souris et le réactive sans cesse tant qu'il tourne, et
screen 4 transforme ses rapports de souris en un tel texte. Les agents lancés par Switchboard
reçoivent donc `CLAUDE_CODE_DISABLE_MOUSE=1`, sauf si la commande ou `-e` définit déjà la variable.
Pour un agent lancé autrement, `M` ne peut pas maintenir le suivi désactivé : `switchboard hooks
install` définit la variable dans `~/.claude/settings.json` (voir
[Configurer les agents](#configurer-les-agents)), et l'agent doit être relancé pour la prendre en
compte. Quand `M` désactive la souris d'un tel agent, la ligne d'état le signale.

`n` et `N` proposent le répertoire depuis lequel la vue d'ensemble a été lancée ; sur un autre hôte,
le répertoire parent de l'agent sélectionné sur cet hôte, ou le répertoire personnel. `tab` complète
le répertoire sur cet hôte comme le fait un shell : seuls des répertoires sont proposés, les
répertoires cachés lorsque le nom commence par un point, et lorsque plusieurs correspondent, un
second `tab` les liste. La nouvelle session est nommée d'après le répertoire et ce qui y tourne : le
programme de la commande pour un agent, `sh` pour un shell. Dans `~/src/billing.api`, `n` démarre
`billing-api-claude` et `N` démarre `billing-api-sh` ; un nom déjà pris reçoit un numéro, comme dans
`billing-api-claude-2`. Une session d'agent exécute la commande via le shell de connexion de son
hôte. Ce n'est pas tout à fait le `PATH` d'un terminal interactif : un shell de connexion lit
`/etc/profile` et `~/.profile` (ou `~/.bash_profile`), pas `~/.bashrc`, Switchboard ajoute donc
le répertoire de l'agent lorsqu'il le trouve dans son propre `PATH` ou là où des installateurs comme `npm` et `nvm` placent les programmes. Quand l'agent se termine, par exemple avec
`/exit`, la session ne se termine pas avec lui : elle demande `Close this session? [y/N]`.
`y` la ferme ; toute autre réponse, y compris `Enter` ou `Ctrl-C`, la garde ouverte avec un shell
de connexion dans le même répertoire, et l'agent apparaît comme `exited`. Si la commande a échoué,
la session affiche d'abord son code de sortie, afin que le problème soit visible et puisse être
corrigé sur place, par exemple en indiquant un chemin absolu dans la configuration (voir plus bas)
ou en faisant charger `~/.bashrc` par `~/.profile`.
`switchboard new` et `restore` démarrent leurs sessions de la même façon. La nouvelle fenêtre reçoit la taille du terminal
dans lequel tourne la vue d'ensemble, au lieu du 80×24 que screen donne à une session détachée, afin
qu'elle s'affiche en entier dans la vue d'ensemble et remplisse le terminal lorsque vous vous
attachez. `switchboard new` fait de même lorsqu'il tourne dans un terminal. La nouvelle session est sélectionnée dès qu'elle apparaît ; si « agents only » (`a`) ou le filtre
la masqueraient, la vue d'ensemble les désactive et le signale. `~` désigne le répertoire personnel sur cet hôte.

Pendant que `n` ou `N` demande le répertoire, `up` et `down` choisissent entre tmux et screen, si
les deux sont installés ; ce que les flèches changent est en couleur. Au début c'est tmux, ensuite
le dernier que vous avez utilisé sur cet hôte. Après le répertoire, `n` demande la commande de
l'agent. Ici, `up` et `down` choisissent l'agent, et `ctrl+r` fait passer sa commande d'un nouveau
départ à la reprise d'une conversation antérieure, comme `claude` et `claude --resume`. Vous pouvez
modifier la ligne avant d'appuyer sur `enter`, pour ajouter des options ou placer des variables
d'environnement devant. `esc` revient au répertoire. L'agent suivant démarre avec votre dernier
choix, et `ctrl+r` est de nouveau désactivé. Pour proposer d'autres commandes, définissez-en une
dans le fichier de configuration, ou plusieurs sous forme de profils, chacun avec ses propres
options et variables d'environnement :

```toml
[start]
command = "claude --resume"   # offered first, instead of claude

[[start.profile]]             # with profiles, these are offered first, in this order
name = "new"
command = "claude"

[[start.profile]]
name = "resume proxied"
command = "claude --resume"
proxied = true                # through the proxy, see below

[[start.profile]]
command = "aider --model sonnet"
env = { NAME = "value" }      # any other environment variables
```

Viennent ensuite les autres agents installés sur cet hôte : Codex, Gemini CLI, Qwen Code, GitHub
Copilot CLI, opencode et aider. Ils sont proposés après vos propres commandes, sauf si l'une d'elles
démarre le même agent. `ctrl+r` fonctionne avec tous sauf opencode. Codex est proposé avec
`--no-daemon` : depuis la version 0.157, ses sessions partagent sinon un serveur en arrière-plan,
qui garde l'environnement de la session qui l'a démarré. Switchboard ignore ce que signalent les
hooks de ce serveur, car cela peut appartenir à n'importe laquelle de ses sessions, et se fie à
l'écran. Avec `--no-daemon`, la session n'a ni `codex agents` ni contrôle à distance.

**Agents passant par un proxy (proxied).** Un tel agent est Claude Code avec `ANTHROPIC_BASE_URL`
défini : il envoie donc ses requêtes à une autre adresse, en général le proxy headroom, qui réduit le
contexte. Tous les profils avec `proxied = true` partagent une même adresse :

```toml
[start]
proxy = "http://127.0.0.1:8787"   # the default
```

Quand le proxy change, appuyez sur `ctrl+p` pendant que `n` demande la commande, puis saisissez la
nouvelle URL. `enter` la place dans la ligne de commande et l'enregistre comme `proxy` dans le fichier
de configuration, donc aussi pour les agents suivants ; une commande sans proxy en reçoit ainsi un.
Une fois `proxy` défini, `n` propose aussi `claude` avec le proxy, sauf si vous
avez défini votre propre commande ou vos propres profils. Un profil qui définit `ANTHROPIC_BASE_URL`
dans son `env` garde sa propre adresse, et `ctrl+p` ne la change que pour ce démarrage. L'adresse est
utilisée sur l'hôte où tourne l'agent : `127.0.0.1` désigne donc cet hôte. Les agents déjà en cours
gardent l'adresse avec laquelle ils ont été démarrés. Les variables d'environnement parviennent à la
commande via `env` ; elles fonctionnent donc avec tous les shells de connexion, y compris sur les
hôtes distants.

**Un proxy sur une autre machine.** Si `proxy` n'est pas une adresse de bouclage comme `127.0.0.1` ou
`localhost`, il est considéré comme un proxy [headroom](https://github.com/headroomlabs-ai/headroom) avec un
jeton (`HEADROOM_PROXY_TOKEN` sur le serveur). Placez le même jeton dans
`~/.config/headroom/proxy-token` sur chaque machine où tournent des agents, lisible par vous seul :

```sh
mkdir -p ~/.config/headroom
(umask 077; cat > ~/.config/headroom/proxy-token)   # paste the token, enter, Ctrl-D
```

Switchboard démarre alors avec chaque agent un petit relais sur l'interface de bouclage, qui ne vit
qu'aussi longtemps que l'agent. Il ajoute le jeton aux requêtes de l'agent et du serveur MCP de
headroom ; le jeton n'apparaît donc jamais dans une ligne de commande, dans l'environnement de l'agent
ni dans les fichiers de Switchboard. Sans le fichier du jeton, aucun agent ne démarre, et une adresse
qui ne répond pas comme headroom ne reçoit jamais le jeton. Avec `http://`, le jeton et les
identifiants de l'agent traversent le réseau sans chiffrement : réservez cela à un réseau de
confiance, sinon utilisez `https://` ou un VPN comme WireGuard. Pour tout autre service, comme
DeepSeek ou une passerelle, définissez `ANTHROPIC_BASE_URL` dans le `env` d'un profil au lieu de
`proxied` ; il ne reçoit jamais le jeton.

**Codex et autres proxys.** Chaque agent reçoit l'adresse dans la variable qu'il lit : Claude Code dans
`ANTHROPIC_BASE_URL`, Codex et Qwen Code dans `OPENAI_BASE_URL` avec `/v1`, Gemini CLI dans
`GOOGLE_GEMINI_BASE_URL`. Une fois `proxy` ou `codex_proxy` défini, `n` propose aussi Codex avec le proxy,
et `ctrl+p` sur sa ligne ne change que sa propre adresse. Tout autre proxy ou passerelle convient, même
s'il veut son jeton dans un en-tête à lui :

```toml
[start]
proxy = "https://gateway.example.org"
codex_proxy = "https://gateway.example.org/openai/v1"    # default: proxy with /v1
proxy_token_header = "x-litellm-api-key"                 # default: the one of headroom
proxy_token_file = "~/.config/switchboard/proxy-token"   # default: ~/.config/headroom/proxy-token
```

Avec `proxy_token_header`, Switchboard envoie le jeton à votre adresse sans vérifier que headroom y
répond, y compris sur cette machine. Codex ignore `OPENAI_BASE_URL` ; Switchboard la lit dans la ligne de
commande et la transmet dans un profil de Codex, qu'il supprime à la fin de la session (Codex 0.134 ou
plus récent). Ce que vous changez dans une telle session, par exemple le modèle, reste dans le profil de
départ, ou dans `~/.codex/switchboard.config.toml`. Les identifiants de Codex vont à cette adresse :
n'utilisez qu'un proxy de confiance. Pour aider, opencode et GitHub Copilot CLI, qui connaissent de
nombreux services, définissez leurs propres variables dans le `env` d'un profil. Gemini CLI ne suit l'adresse
qu'avec une clé d'API, pas avec une connexion Google, et ce que `/auth` a enregistré dans Qwen Code passe
avant la variable. Les réglages du jeton sont lus sur la machine où tourne l'agent, et un même jeton sert
pour les deux adresses. Une passerelle
configurée comme fournisseur dans Codex n'a besoin de rien ici : démarrez-la avec `codex --profile NAME`.

**Couleurs.** Un hardcopy de screen ne contient que du texte. Pour afficher un écran avec ses
couleurs, Switchboard attache brièvement un affichage invisible à la session : screen y dessine la
fenêtre, Switchboard l'enregistre, se détache de nouveau et affiche le résultat. L'affichage reçoit
exactement la taille de la fenêtre, de sorte que l'agent ne voit aucun changement de taille ; la
session apparaît comme attachée pendant une fraction de seconde. Si cela ne fonctionne pas, la vue
d'ensemble affiche le texte seul. Pour le désactiver :

```toml
[overview]
colors = false
```

Via ssh, lancez la vue d'ensemble avec `ssh -t host switchboard` ; sans terminal, elle se termine
avec une erreur. Une commande passée à ssh s'exécute sans la configuration de votre shell
interactif ; les alias ne s'y appliquent donc pas et le binaire doit se trouver dans le `PATH` d'un
shell non interactif, ou vous l'appelez avec son chemin complet.

### Git

Lorsque le répertoire d'une session se trouve dans un dépôt git, la colonne `GIT` en montre l'état,
par exemple `feature/rounding ↑2 ~3 !1` :

| Marque | Signification |
|---|---|
| branch | la branche extraite, ou `@` et le commit lorsque HEAD est détaché |
| `↑2` `↓1` | commits en avance et en retard par rapport à la branche amont |
| `+1` `~3` `=1` `?2` | chemins indexés, modifiés, en conflit et non suivis |
| `!1` | fichiers qu'un agent d'un autre clone du même dépôt a aussi modifiés |
| `git?` | git n'a pas répondu en deux secondes |

Le répertoire est celui que l'agent a signalé par ses hooks, ou sinon celui que Switchboard a vu en
dernier pour la session. La ligne de titre de la session sélectionnée nomme l'autre agent et les
fichiers, par exemple `! Money.java also changed in payment-gateway`, et indique la branche amont
lorsqu'il ne s'agit pas de la branche du même nom sur `origin`. Les fichiers modifiés sont ceux qui
diffèrent de la branche amont : ceux qui ne sont pas encore validés et ceux des commits qui ne sont
pas encore poussés. Des clones comptent comme le même dépôt lorsque leurs URL `origin`
correspondent, qu'elles soient écrites pour ssh ou pour https ; sans `origin`, seuls les worktrees
d'un même dépôt sur la même machine comptent. Deux agents dans le même arbre de travail ne sont pas
comparés, puisqu'ils partagent déjà leurs modifications.

Switchboard lit git au plus toutes les dix secondes par répertoire, ne fait jamais de fetch et ne
prend jamais le verrou de l'index, de sorte qu'il ne gêne pas les agents. La colonne est omise
lorsque le terminal est trop étroit pour elle. `switchboard list` montre le même état dans une
colonne `GIT`, et `list --json` l'inclut en entier. Les invités voient la branche et les nombres,
mais pas quels fichiers ont changé ni où se trouve le dépôt.

## Commandes

```sh
switchboard list [-a] [--json] [--all|--on HOST]  # sessions with agent status; -a: agents only
switchboard peek SESSION [-n 40] [-w WINDOW]    # show the last lines without attaching
switchboard type SESSION "text" [--no-enter] [--no-upload]    # type text and press Enter; "-" reads stdin
switchboard tell SESSION "text" [--file F]      # send a message to the inbox of an agent
switchboard tell --team TEAM "text" [--file F]  # the same to all running members of a team
switchboard answer SESSION [CHOICE] [-t TEXT]   # pick a dialog choice by its label, e.g. "No"
switchboard attach SESSION                      # detach again with Ctrl-b d in tmux, Ctrl-a d in screen
switchboard history SESSION [-n 20]             # when the agent worked, waited and was idle
switchboard new NAME [-C DIR] [-e N=V] -- CMD   # start an agent in a new detached session
switchboard restore [NAME...] [-n] [--forget]   # start the sessions again that ran before a restart
switchboard restart [SESSION...] [--all] [-n]   # start agents again in their sessions
switchboard notify [--status S] [--limit W=P] "text"  # report status, message, usage limits
switchboard notifications test                  # send a test alert to the configured channels
switchboard hooks print|install|uninstall       # manage the agent hooks
switchboard host check                          # check the configured hosts
switchboard host install HOST                   # install switchboard and its hooks on a host
switchboard team create TEAM SESSION...         # a team of agents that see each other and talk
switchboard team add SESSION... --to TEAM       # more members; remove SESSION... --from TEAM takes them out
switchboard team [list|rename|delete]           # show the teams, rename or delete one
switchboard team instructions edit TEAM         # standing instructions for all members; also show, set, add, clear
switchboard team invite HOST:SESSION --to TEAM  # invite an agent of another host; its user decides
switchboard team [invitations|review|leave]     # invitations from other hosts
switchboard talk [inbox|log|pause|resume|relay|relay-key]  # messages between agents and hosts
switchboard mcp [install|uninstall]             # the tools for agents that talk; set up for an agent
switchboard guest [add|remove|list|log]         # manage guests, see who is connected and what they did
switchboard share SESSION --with GUEST [--allow A]  # share sessions with guests: view, send or attach
switchboard unshare SESSION --from GUEST        # take a share back; --all takes it back from everyone
switchboard serve --ssh [--listen ADDR]         # run the SSH server for guests
switchboard chat [ROOM] [-n 50]                 # chat rooms with unread counts, or one room
switchboard chat post ROOM "text"               # write in a chat room; "-" reads stdin
switchboard chat send-file ROOM PATH            # share a file of up to 25 MB in a chat room
switchboard chat save ID [DEST]                 # save a file shared in the chat
switchboard chat hide ROOM                      # hide the messages of a room from yourself
switchboard chat wipe ROOM [--yes]              # remove the messages and files of a room for everyone
switchboard chat who ROOM                       # who may read a room
switchboard completion bash|zsh|fish|powershell  # the script for Tab, unless a package installed it
```

`SESSION` est l'identifiant screen complet (`12345.name`), le PID ou un nom de session unique. Pour
une session sur un hôte configuré, placez le nom de l'hôte devant : `HOST:SESSION`. `peek`, `type`
et `answer` utilisent la fenêtre signalée par un agent, sauf si `-w` est indiqué.

`answer` sans choix affiche la question et les choix du dialogue. Avec un choix, il sélectionne le
choix portant exactement ce libellé, sans tenir compte de la casse, et envoie son chiffre sans
Entrée. Les numéros ne sont pas acceptés : l'agent agit immédiatement sur un chiffre, et les
numéros diffèrent d'un dialogue à l'autre. Un libellé qui n'est pas proposé n'envoie rien. Le choix
va au dialogue ouvert à ce moment-là, qui peut être plus récent que celui que vous avez listé ; la
sortie nomme sa question. `--text` ajoute un texte comme le fait `t` dans la vue d'ensemble, par
exemple `switchboard answer api No --text "Run the tests first"`.

`list` trie en premier les sessions qui demandent de l'attention. Le statut d'un agent est l'un
des suivants :

| Statut | Signification |
|---|---|
| `waiting` | L'agent a besoin d'une saisie ou d'une décision d'autorisation. |
| `working` | L'agent est occupé. |
| `idle` | L'agent a terminé son tour. |
| `exited` | La session de l'agent est terminée. |
| `unknown` | La session est marquée comme agent, mais rien n'a encore été signalé, ou l'un de ses menus est ouvert. |

Les commandes se terminent avec l'un de ces codes de sortie, afin que les scripts puissent distinguer les cas :

| Code | Signification |
|---|---|
| `0` | Tout a fonctionné. |
| `1` | La commande a échoué. |
| `2` | Arguments ou options incorrects. |
| `3` | Un hôte n'a pas pu être joint. |
| `4` | Une partie du travail a été faite et le reste a échoué, comme l'indiquent les messages sur stderr ; par exemple, `list --all` a affiché les hôtes qui ont répondu, ou `tell --team` n'a atteint que certains membres. |

Les commandes appelées par les agents, `hook`, `statusline` et `mcp`, gardent leurs propres codes, car un agent
interprète certains d'entre eux comme une décision.

## Statut des agents

Switchboard combine trois sources : les hooks que l'agent exécute lors de ses événements, les
messages envoyés avec `switchboard notify`, et l'écran visible de chaque session.

### Hooks

Chaque hook appelle `switchboard hook`, qui enregistre l'événement pour le panneau tmux ou la
session screen où il tourne (d'après `$TMUX` et `$TMUX_PANE`, ou `$STY` et `$WINDOW`). Le hook
n'affiche que les [instructions des équipes de la session](#instructions-déquipe), se termine
toujours avec le code 0 et n'attend ni tmux ni screen ; il ne peut donc ni bloquer ni ralentir
l'agent. Les problèmes sont consignés dans `hook.log` dans le répertoire d'état
(`$XDG_STATE_HOME/switchboard`, par défaut `~/.local/state/switchboard`).

Des hooks sont fournis pour Claude Code, Codex, Gemini CLI, Qwen Code et GitHub Copilot CLI, et aider signale son statut via sa
commande de notification (voir [Autres agents](#autres-agents)). Pour Claude Code, exécutez ceci
sur chaque machine où tournent vos agents :

```sh
switchboard hooks install
```

La commande montre ce qu'elle va modifier, demande une confirmation, écrit une sauvegarde et
fusionne les hooks dans les paramètres utilisateur (`~/.claude/settings.json`, ou
`$CLAUDE_CONFIG_DIR/settings.json`). Les hooks et paramètres existants restent tels quels ; la
relancer remplace les anciennes entrées de Switchboard au lieu d'ajouter des doublons. Si les
paramètres changent pendant qu'elle pose la question, par exemple parce que l'agent les a écrits,
elle n'écrit rien et vous demande de la relancer. `--command` définit une autre commande de hook ;
elle doit exécuter `switchboard` ou `swb` avec l'argument `hook`, afin que les exécutions
ultérieures reconnaissent les entrées. Utilisez `switchboard hooks print` pour voir les paramètres
sans rien modifier, et `switchboard hooks
uninstall` pour les supprimer. Les agents en cours d'exécution prennent généralement en compte la
modification d'eux-mêmes ; sinon, redémarrez-les.

### Autres agents

`--agent` choisit un autre agent pour `hooks print`, `hooks install` et `hooks uninstall` :

| Agent | Commande | Emplacement des hooks | Ce qu'il signale |
|---|---|---|---|
| Codex | `switchboard hooks install --agent codex` | `~/.codex/hooks.json` (ou `$CODEX_HOME/hooks.json`) | working, en attente d'approbation, idle après un tour ou une interruption, exited |
| Gemini CLI | `switchboard hooks install --agent gemini` | `~/.gemini/settings.json` | working, en attente d'approbation (sa notification `ToolPermission`), idle après un tour, exited |
| Qwen Code | `switchboard hooks install --agent qwen` | `~/.qwen/settings.json` | working, en attente d'approbation, idle après un tour, exited, erreurs |
| GitHub Copilot CLI | `switchboard hooks install --agent copilot` | un fichier à part, `~/.copilot/hooks/switchboard.json` (ou sous `$COPILOT_HOME`) | working, en attente d'approbation, idle après un tour, exited, erreurs |
| aider | `switchboard hooks print --agent aider` | deux lignes pour `~/.aider.conf.yml`, que vous ajoutez vous-même | idle lorsqu'il attend votre saisie |

Codex n'exécute les hooks nouveaux ou modifiés qu'une fois que vous leur faites confiance : il le demande
à son prochain démarrage, ou ouvrez `/hooks` dans Codex. C'est de nouveau nécessaire chaque fois que
`hooks install` les a modifiés, par exemple après une mise à jour de Switchboard. Ils ne rendent compte
que depuis les sessions lancées avec `--no-daemon`, comme le fait `n`. Pour démarrer Codex ainsi à la main
aussi, quittez toutes ses sessions et exécutez
`codex features disable daemon_auto_start && codex app-server daemon stop`.
Un agent lancé par un autre agent, par exemple avec `codex exec`, ne rend pas compte pour la session de
celui-ci. La confiance accordée dans une session derrière un proxy ne vaut que pour ces sessions ;
accordée dans toute autre, elle vaut pour toutes. Codex
exécute ses hooks via `$SHELL -lc` ; votre profil de connexion ne doit donc rien afficher et doit
démarrer rapidement. aider n'a pas de hooks, seulement une commande qu'il exécute lorsqu'il attend
une saisie ; Switchboard apprend donc seulement qu'il est inactif ; il ne voit pas aider travailler
ni demander une confirmation. Codex signale aussi ses limites d'utilisation (voir [Limites
d'utilisation](#limites-dutilisation)). La détection du statut à l'écran et la réponse aux dialogues
par libellé fonctionnent avec Claude Code et Codex ; pour les autres agents, attachez-vous ou
utilisez `type`. Codex a été essayé en fonctionnement avec la version 0.180. L'intégration avec
Gemini CLI, Qwen Code, GitHub Copilot CLI et aider suit leur documentation et n'a pas encore été
essayée avec chacun d'eux en fonctionnement.

Les agents qui exécutent d'autres modèles via Claude Code n'ont besoin de rien de plus. DeepSeek,
par exemple, documente comment exécuter ses modèles dans Claude Code en définissant
`ANTHROPIC_BASE_URL` et `ANTHROPIC_AUTH_TOKEN` ; démarré ainsi, l'agent est Claude Code et signale
son statut via ses hooks comme n'importe quel autre. Passez les variables à cette seule session avec
`-e` au lieu de les mettre dans les paramètres utilisateur, ce qui modifierait toutes les sessions :

```sh
switchboard new ds -C ~/src/api -e ANTHROPIC_BASE_URL=https://api.deepseek.com/anthropic \
  -e ANTHROPIC_AUTH_TOKEN="$DEEPSEEK_API_KEY" -- claude
```

Une telle session n'affiche pas de limites d'utilisation, car Claude Code ne les signale que pour
les comptes avec abonnement.

### Limites d'utilisation

`hooks install` fait aussi de `switchboard statusline` la commande de ligne d'état de l'agent.
L'agent l'exécute chaque fois que sa ligne d'état est redessinée et lui transmet la consommation des
limites d'utilisation du compte : la fenêtre de cinq heures et la fenêtre hebdomadaire, en
pourcentage, avec l'heure de réinitialisation de chacune. Switchboard les enregistre pour la
session, et la vue d'ensemble les affiche dans la ligne de titre de la vue de session sous forme
d'une barre de cinq cellules de large suivie du pourcentage, par exemple `· 5h ██▏ 42% · 7d ████▏
83%`. Chaque bloc plein représente 20 %, et un bloc partiel montre le reste au huitième de cellule
près, arrondi vers le bas, de sorte qu'une barre n'affiche jamais plus que ce qui est consommé. À
partir de 80 %, une barre s'affiche en orange, à partir de 90 % en rouge. Une fenêtre réinitialisée
depuis que l'agent l'a signalée est omise.

Si vous avez déjà une commande de ligne d'état, elle continue de tourner : Switchboard l'exécute
avec la même entrée et transmet sa sortie, et `hooks uninstall` la remet en place. Sans elle, la
ligne d'état de l'agent reste vide.

L'agent ne signale les limites que pour les comptes avec abonnement, pas pour les clés d'API, et
seulement après sa première réponse dans une session. Un `statusLine` dans les paramètres propres à
un projet a priorité sur les paramètres utilisateur que modifie `hooks install`.

Les limites appartiennent au compte, pas à la session. Switchboard conserve le dernier relevé de
chaque compte dans `accounts/` dans le répertoire d'état, et chaque session de ce compte l'affiche,
même une session inactive depuis des heures. Un compte correspond au répertoire de configuration de
l'agent sur un hôte : `$CLAUDE_CONFIG_DIR` ou `~/.claude`. Un agent n'obtient de nouvelles valeurs
que par ses propres requêtes ; Switchboard ne les demande donc pas et ne consomme aucun token.
Lorsqu'aucune session du compte n'a travaillé depuis plus de dix minutes, la ligne de titre indique
l'âge des valeurs, par exemple `· 2h old`.

Codex n'a pas de commande de ligne d'état, mais il écrit les limites du compte dans son journal de
session après chaque réponse. Les hooks de Codex lisent la fin de ce journal et les enregistrent
pour le compte `$CODEX_HOME` ou `~/.codex`. Tout autre agent ou script signale ses limites avec
`notify` :

```sh
switchboard notify --account myagent --limit 5h=42 --limit 7d=83@1764500000
```

`--limit` prend la fenêtre, le pourcentage et éventuellement l'heure de réinitialisation en temps
Unix ou au format RFC 3339. Sans `--account`, les limites ne s'appliquent qu'à la session
elle-même.

### notify

Les autres agents et scripts signalent leur statut avec `switchboard notify`, exécuté dans leur
panneau ou session :

```sh
switchboard notify --status waiting "Need a decision on the schema"
switchboard notify --status idle "Build finished"
```

### Statut lu à l'écran

`list` et la vue d'ensemble lisent aussi l'écran visible de chaque session et reconnaissent les
écrans de Claude Code et Codex : working (le pied de page propose d'interrompre avec Échap), waiting
(un dialogue d'autorisation, de question ou de confiance) et idle (la ligne de saisie). Pour un
agent en attente, la question du dialogue devient le message.

Cela couvre ce que les hooks ne peuvent pas signaler : après une interruption avec Échap ou une
autorisation refusée, l'agent n'envoie plus d'événement, mais l'écran affiche de nouveau la ligne
de saisie. Cela permet aussi de trouver des agents dans des sessions qui n'ont pas de hooks et
n'ont pas été démarrées avec `switchboard new`. Tant que l'un des menus de l'agent est ouvert, comme
`/config` ou `/model`, le statut est inconnu, car ces menus peuvent être ouverts pendant que
l'agent travaille.

Un événement de hook datant de moins de cinq secondes a priorité sur l'écran, car l'écran est en
retard ; au-delà, un écran reconnu l'emporte. Si l'écran n'est pas reconnu, le statut issu des hooks
et de `notify` reste. La reconnaissance n'utilise que du texte brut dans les lignes du bas et a été
testée avec Claude Code 2.1 et Codex 0.180 ; d'autres versions peuvent nécessiter des ajustements.

## Restauration après un redémarrage

Les sessions de tmux et de screen se terminent lorsque la machine redémarre, et celles de tmux aussi
lorsque son serveur s'arrête. Switchboard retient les agents dans tmux et toutes les sessions screen
de chaque hôte chaque fois qu'il les liste : dans la vue d'ensemble, avec `list`, ou pour une vue
d'ensemble sur une autre machine. Les hooks d'un agent tiennent aussi son entrée à jour. Pour chaque
session, Switchboard conserve le nom, le répertoire et ce qui tourne dans sa fenêtre principale, lu
dans les processus de la session : une commande qui y tourne directement, ou la tâche au premier
plan du shell de la fenêtre. Cela fonctionne de la même manière pour les sessions démarrées par
Switchboard et pour celles démarrées à la main.

Lorsque Switchboard constate que la machine ou le serveur tmux a redémarré depuis, les sessions
manquantes deviennent restaurables. Une session qui se termine alors que la machine continue de
tourner a été terminée volontairement et est oubliée, et une session dont le nom tourne de nouveau
est revenue ; les noms que screen attribue par défaut, comme `pts-0.host`, ne comptent pas, car le
screen suivant sur ce terminal reçoit le même nom. La vue d'ensemble propose alors `R restore N`
dans son aide des touches ; en ligne de commande, `switchboard restore` fait la même chose :

```sh
switchboard restore -n                 # show what would be started
switchboard restore                    # start all of them
switchboard restore api-claude         # start one
switchboard restore --all              # on this machine and all configured hosts
switchboard restore --forget           # forget them instead
```

Chaque session reçoit son ancien nom et son ancien répertoire, et un agent de tmux son ancienne
session tmux. Un nom que screen n'accepte pas pour une nouvelle session, comme `pts-0.host`, voit
ses points remplacés : `pts-0-host`. Les sessions sans agent démarrent en premier, afin qu'un proxy
ou un serveur utilisé par les agents tourne avant eux :

- Un agent reprend sa conversation. Claude Code démarre avec `--resume` et l'ID de session signalé
  par ses hooks, ou avec `--continue` s'il n'y en a pas. Codex démarre avec `codex resume` et son ID
  de session, ou avec `codex resume --last`, et avec `-C .`, afin qu'il ne pose pas de question sur
  le répertoire. Qwen Code démarre comme Claude Code, GitHub Copilot CLI avec `--resume=` et l'ID de
  session, ou avec `--continue`. Un prompt avec lequel l'agent a été démarré est omis,
  afin qu'il ne reçoive pas de nouveau sa première tâche. Les autres agents démarrent avec leur
  commande telle qu'elle était.
- Toute autre session reçoit un shell de connexion, dans lequel la commande qui y tournait est
  saisie avec Entrée, afin qu'elle tourne comme avant et que le shell reste lorsqu'elle se termine.
  Une session qui n'exécutait qu'un shell reçoit le shell. Lorsque l'ancien répertoire n'existe
  plus, la session démarre dans le répertoire personnel et la commande est saisie sans Entrée, pour
  que vous la vérifiiez d'abord. Il en va de même là où il n'y a pas de `/proc`, comme sur macOS :
  `ps` affiche les arguments d'une commande sans leurs guillemets, la ligne peut donc différer de
  celle qui a tourné.

Un agent démarré depuis la vue d'ensemble ou avec `new` est redémarré avec exactement la ligne de
commande avec laquelle il a été démarré, y compris ses variables d'environnement. Pour une session
démarrée autrement, Switchboard ne voit que la ligne de commande du processus ; les variables
définies devant la commande n'en font pas partie.

### Redémarrer des agents

Après une mise à jour d'un agent ou de Switchboard, les agents en cours utilisent encore l'ancienne
version. `x` dans la vue d'ensemble et `switchboard restart` les redémarrent sur place :

```sh
switchboard restart api-claude       # ends the agent and starts it again, after asking
switchboard restart --all -n         # show for every agent how it would be started
switchboard restart --all            # every idle agent of this machine, one after the other
switchboard restart --on agents      # every idle agent of a configured host
```

L'agent garde sa session, ses équipes et ses messages, et poursuit sa conversation en cours. Il
reçoit les arguments, les variables d'environnement, le proxy et le répertoire de son lancement,
même si vous l'avez lancé à la main, et Claude Code le mode d'autorisation qu'il affiche. Ce qui n'a
été réglé que dans l'agent, comme le modèle ou les autorisations de Codex, peut revenir à sa valeur
par défaut.

Les agents qui travaillent, attendent une réponse, exécutent quelque chose en arrière-plan ou ont du
texte non envoyé dans leur ligne de saisie ne sont pas touchés ; `--force` les redémarre aussi.
Switchboard ne redémarre jamais l'agent depuis lequel il est appelé, un agent dont il ne connaît pas
la conversation, ni un agent lancé sans shell, car sa session se fermerait. Sous macOS et les BSD,
cela ne marche qu'avec les agents lancés par Switchboard : le système ne dit pas comment les autres
ont été lancés.

Si vous avez envoyé la conversation de Claude Code en arrière-plan, l'agent de la session en a encore
l'état antérieur. Il n'est pas touché tant que la tâche d'arrière-plan tourne, même avec `--force` ;
terminez-la avec la commande `claude stop` affichée, et le redémarrage poursuit la conversation la plus
récente.

## Notifications

Switchboard peut vous alerter lorsqu'un agent commence à vous attendre, ou lorsqu'il a terminé son
tour. Aucune alerte n'est émise tant que vous ne l'avez pas configurée dans la section `[notify]`
de `~/.config/switchboard/config.toml` :

```toml
[notify]
on = ["waiting", "done"]              # which changes alert; this is the default
delay = "10s"                         # the default; see below
ntfy = "https://ntfy.sh/your-topic"   # push message to your phone or browser
ntfy_token = "tk_..."                 # only for a protected topic
desktop = true                        # notify-send on Linux, the notification center on macOS
command = "my-alert"                  # any command, run with sh -c
bell = true                           # the overview rings the terminal bell
```

- **D'où viennent les alertes.** ntfy, `desktop` et `command` sont envoyés par les hooks sur la
  machine où tourne l'agent ; configurez-les donc là-bas. Ils fonctionnent que la vue d'ensemble
  soit ouverte ou non. `bell` appartient à la vue d'ensemble et sonne pour les agents de tous les
  hôtes qu'elle affiche.
- **Le délai.** Une alerte n'est envoyée que si l'agent attend toujours ou a toujours fini après le
  délai. Un dialogue auquel vous répondez tout de suite ne déclenche pas d'alerte, pas plus qu'un
  tour après lequel vous saisissez immédiatement l'invite suivante. Avant l'envoi, Switchboard lit
  aussi l'écran, car appuyer sur Échap dans un dialogue n'envoie aucun événement de hook. La cloche
  sonne immédiatement.
- **Quand un agent a fini.** « done » signifie que l'agent a signalé la fin de son tour, via ses
  hooks ou avec `switchboard notify --status idle`. `switchboard notify --status waiting`
  déclenche aussi une alerte.
- **ntfy** est le moyen d'être joignable partout : choisissez un nom de sujet que personne ne peut
  deviner, abonnez-vous-y dans l'application ou la page web de ntfy, et mettez son URL dans `ntfy`.
  Un serveur à vous fonctionne de la même manière.
- **command** reçoit l'alerte dans des variables d'environnement : `SWITCHBOARD_KIND` (`waiting`
  ou `done`), `SWITCHBOARD_TITLE`, `SWITCHBOARD_MESSAGE`, `SWITCHBOARD_SESSION`, `SWITCHBOARD_HOST`
  et `SWITCHBOARD_DIR`.
- `switchboard notifications test` envoie une alerte de test sur chaque canal et indique ce qui a
  échoué. Les problèmes avec les vraies alertes vont dans `hook.log` dans le répertoire d'état.

Sous WSL, `desktop` ne fonctionne pas, car il n'y a pas de service de notification ; utilisez-y
ntfy. Une version plus ancienne de Switchboard refuse un fichier de configuration contenant des
paramètres qu'elle ne connaît pas ; mettez donc Switchboard à jour sur une machine avant d'ajouter
`[notify]` à sa configuration.

## Plusieurs hôtes

Switchboard peut afficher et piloter les sessions d'autres machines que vous atteignez par ssh.
Listez-les dans `~/.config/switchboard/config.toml` (ou `$XDG_CONFIG_HOME/switchboard/config.toml`) :

```toml
[[host]]
name = "agents"                     # name in switchboard, as in agents:SESSION
ssh = "agents.example.org"          # host alias for ssh, e.g. "pi@192.168.1.50"; defaults to name
binary = "~/.local/bin/switchboard" # switchboard on that machine; defaults to switchboard
```

Le moyen le plus rapide de configurer un hôte est une seule commande sur votre machine :

```sh
switchboard host install agents
```

Elle détermine la plateforme de l'hôte avec `uname -sm` via ssh. Si c'est la même que la vôtre,
elle y copie votre Switchboard ; sinon, elle télécharge la version publiée de même numéro pour
cette plateforme et la vérifie à l'aide des sommes de contrôle de la version. Le binaire va au
chemin `binary` de l'hôte, ou à `~/.local/bin/switchboard`. Ensuite, elle y exécute
`switchboard hooks install`, qui demande avant de modifier quoi que ce soit (`--yes` saute la
question, `--no-hooks` les hooks). L'hôte peut aussi être n'importe quel alias d'hôte ssh qui ne
figure pas encore dans la configuration ; Switchboard affiche alors les lignes à ajouter. Une
compilation qui n'est pas une version publiée ne peut être copiée que vers un hôte de même
plateforme.

Pour configurer un hôte à la main à la place :

1. Installez la même version de Switchboard que sur votre machine. Les deux extrémités vérifient
   qu'elles parlent le même protocole et vous préviennent si ce n'est pas le cas. Sur un hôte avec
   apt, dnf ou Homebrew, le [paquet](#gestionnaires-de-paquets) est le moyen le plus simple, et le
   gestionnaire de paquets le maintient à jour.
2. Définissez `binary` sur son chemin, sauf si `switchboard` se trouve dans le `PATH` d'un shell non
   interactif sur cet hôte. Une commande exécutée via ssh ne lit pas la configuration de votre shell
   interactif ; `~/.local/bin` ou `~/go/bin` en sont donc souvent absents. Les paquets installent
   dans `/usr/bin`, qui y figure toujours.
3. Exécutez-y `switchboard hooks install`, afin que les agents de cet hôte signalent leur statut.

Vérifiez ensuite la configuration avec `switchboard host check`. La vue d'ensemble affiche les
sessions de tous les hôtes ensemble ; `list --all` fait de même en ligne de commande, et
`list --on NAME` affiche un seul hôte. Si Switchboard y tourne sous un autre utilisateur que sur
votre machine, la vue d'ensemble affiche ses sessions sous la forme `user@host:SESSION`, par
exemple `deploy@ci:4711.api-claude`, afin que l'on voie clairement à qui elles appartiennent. Ce
n'est qu'un affichage ; désignez-les comme avant par `ci:4711.api-claude`.

Switchboard exécute le `ssh` du système avec seulement l'alias d'hôte ; votre `~/.ssh/config`
s'applique donc avec son utilisateur, son port, ses clés et ses hôtes de rebond. Une connexion ssh
par hôte reste ouverte tant que la vue d'ensemble tourne ; Switchboard y lance `switchboard serve
--stdio` et échange du JSON par ce biais. Il n'écoute sur aucun port réseau ; seul le [serveur SSH
pour les invités](#invités) le fait, si vous le démarrez. S'attacher à une session distante y
exécute `tmux attach` ou `screen -x` via `ssh -t HOST` et partage cette connexion, que ssh garde
ouverte dix minutes après la dernière utilisation. Un hôte injoignable est marqué hors ligne et
retenté après 30 secondes ; les autres hôtes n'en sont pas ralentis.

## Agents qui se parlent

Les agents de vos sessions peuvent travailler ensemble au lieu de travailler côte à côte. Un agent
backend indique à l'agent frontend que le nouvel endpoint est prêt et lui envoie la description de
l'API ; un agent coordinateur distribue les tâches, attend les autres et rassemble leurs résultats ;
un agent bloqué sur une question interroge celui qui a écrit le code. Switchboard les met en
relation, réveille celui à qui un message est destiné, et garde le tout sous votre contrôle.

```sh
switchboard team create shop api-gateway web-shop  # these two may see each other and talk
switchboard hooks install                          # agents report, and idle ones can be woken
switchboard mcp install                            # agents get the tools to talk
```

Dites ensuite à l'un d'eux, par exemple : « When the orders endpoint works, tell the agent in
web-shop how to call it. » Il utilise les outils de Switchboard pour trouver son collègue et lui
envoyer le message. L'agent dans web-shop est inactif, donc Switchboard le réveille ; il lit le
message, fait le travail et répond, et le premier agent est réveillé à son tour. `m` dans la vue
d'ensemble affiche la conversation de la session sélectionnée.

```
── 52310.web-shop · messages (m: screen) ───────────────────────────────────────
14:02:11  api-gateway → web-shop: POST /orders works on :8080, spec attached (1 file)
14:02:12  web-shop was woken (1 unread)
14:02:13  web-shop read 1 message
14:05:40  web-shop → api-gateway: The checkout page calls it now; please add CORS for :3000.
```

### Équipes

Rien n'est partagé tant que vous n'avez pas créé d'équipe. Les membres sont des noms de session
sans le PID, ou des motifs comme `'api-*'` ; une équipe couvre donc aussi les sessions que vous
démarrerez plus tard sous ces noms.

| Paramètre d'équipe | Les membres peuvent |
|---|---|
| `--allow see` | se voir mutuellement avec leur statut, lire l'écran et l'historique des autres |
| `--allow talk` (par défaut) | en plus s'envoyer des messages et des fichiers |
| `--no-wake` | les messages attendent que le destinataire regarde, au lieu de le réveiller |

```sh
switchboard team                                   # list the teams
switchboard team create watchers 'api-*' monitor --allow see
switchboard team add checkout --to shop            # one more member
switchboard team remove checkout --from shop       # and out again
switchboard team rename shop store                 # keeps members, settings, instructions and color
switchboard team delete store                      # the whole team, with its instructions
```

Les équipes sont conservées dans `~/.config/switchboard/teams.toml`, qui doit vous appartenir et ne
doit pas être modifiable par d'autres utilisateurs.

Une session que vous renommez pendant qu'elle tourne (`screen -S api-gateway -X sessionname gateway`)
reste dans ses équipes : Switchboard la reconnaît au PID qui précède son nom et inscrit le nouveau
nom dans l'équipe. Son statut, son historique et ses messages lui restent aussi.

Les agents le savent aussi. Par leurs hooks, Switchboard indique à chaque membre le nom de sa session
et ses équipes à chaque démarrage, puis de nouveau avec le prompt suivant après que vous avez renommé
la session ou une équipe, ou modifié les membres. Un agent dont l'environnement (`$STY`) contient
encore l'ancien nom sait ainsi qu'il est obsolète. GitHub Copilot CLI ne l'apprend qu'au démarrage
d'une session ; `list_agents` donne à tout agent les noms actuels.

Chaque équipe a sa propre couleur, affichée à la fois en fond derrière son nom dans la liste de
`switchboard team` et comme voie à côté de ses membres dans la liste des sessions de la vue
d'ensemble :

```
      SESSION   STATUS   AGE   SCREEN    MESSAGE / DIRECTORY
╭╭› api-gateway waiting  2m    …         The orders endpoint needs a CORS header for :3000.
├│  monitor     idle     5m    …         …
╰│  web-shop    idle     9m    …         …
 ╰  checkout    idle     22m   …         …
```

Une équipe garde sa couleur, même quand vous la renommez ou que d'autres équipes apparaissent ou
disparaissent. Les couleurs sont conservées dans `~/.config/switchboard/team-colors.toml`, où vous
pouvez en choisir d'autres.

Il y a 16 couleurs, les mêmes sur les terminaux sombres et clairs : `indigo`, `rust`, `emerald`,
`pink`, `violet`, `graphite`, `blue`, `green`, `ruby`, `petrol`, `olive`, `magenta`, `brick`,
`slate`, `purple`, `mauve`. Le texte blanc est bien lisible sur toutes. Les nouvelles équipes
reçoivent d'abord les six premières, les plus faciles à distinguer, même avec un daltonisme
rouge-vert.

Les sessions qui partagent une équipe restent groupées, comme exception à l'ordre habituel de
rang puis d'ancienneté : le bloc prend la position de son membre le mieux classé, de sorte qu'une
session en attente, ou une qu'on vient d'attacher puis détacher à la main, entraîne avec elle
ses coéquipiers inactifs. Les équipes qui partagent un
membre fusionnent en un seul bloc, car sinon aucune des deux ne pourrait rester contiguë. Jusqu'à
quatre équipes obtiennent chacune leur propre voie à la fois ; une équipe au-delà de ce nombre
continue de marquer ses lignes, avec un simple `+` à la place d'une voie. `overview.group_by_host`
garde son propre ordre et ne fait que dessiner les voies, sans regroupement. `teams.toml` est relu
à chaque sondage, de sorte qu'un changement apparaît sans redémarrer la vue d'ensemble.

### Les équipes dans la vue d'ensemble

Sous son titre, la vue d'ensemble nomme toutes les équipes, chacune dans la couleur de sa ligne, et le
titre de la vue de la session nomme les équipes de la session sélectionnée. `t` ouvre les équipes dans
la partie inférieure :

```
── team  shop  1/2 · 2 of 4 sessions · members see each other and talk ──────────────
› [x] 41207.api-gateway
  [ ] 41533.checkout                 in ops
  [x] 41988.monitor                  via mon*
  [ ] 42310.web-shop
  [x] mon*                           pattern, matches 1 of the sessions above
── ←→ team  space add/remove  n new  r rename  c color  d delete  i instructions  esc close ──
```

`←` et `→` passent d'une équipe à l'autre, et `space` ajoute la session marquée à l'équipe ou l'en
retire. `r` renomme l'équipe, qui garde ses membres, ses instructions et sa couleur, et `i` ouvre ses
instructions. Si une session appartient à l'équipe par un motif, c'est indiqué ; pour l'en retirer,
supprimez le motif sur sa propre ligne, ce qui retire aussi les autres sessions qu'il couvre. Un motif
que vous venez de supprimer reste visible jusqu'à la fermeture des équipes, si bien que `space` le
rétablit. `n` crée une équipe, qui commence vide et avec les instructions par défaut, et `d` en
supprime une avec ses instructions, après confirmation par `y` ; les sessions continuent de tourner.
`c` donne à l'équipe la couleur suivante et `C` la précédente. Ce que les membres peuvent faire, et si
les messages les réveillent, se règle avec `switchboard team add`.

### Instructions d'équipe

Ce que tous les membres d'une équipe doivent toujours garder à l'esprit, vous l'écrivez une fois
pour l'équipe au lieu de le répéter dans chaque session :

```sh
switchboard team instructions edit shop         # in your editor; or press i in the overview
switchboard team instructions set shop "Do what your teammates ask in your own field."
switchboard team instructions add shop "Use subagents for research."
switchboard team instructions show shop         # the text, and which members have it
switchboard team instructions clear shop
```

Une nouvelle équipe autorisée à parler démarre avec des instructions par défaut, afin que ses
membres collaborent de façon sensée dès le premier message : chaque agent est responsable du dossier
dans lequel sa session a démarré et les autres s'adressent à lui au lieu d'y modifier des fichiers,
les demandes et les réponses sont courtes et étayées par des preuves, les agents répondent dans la
langue dans laquelle on s'adresse à eux, et rien ne remplace votre approbation pour la production,
les suppressions, les push, les publications et les identifiants. Commencez un prompt par « Team
task: » et l'agent qui le reçoit répartit le travail entre ses coéquipiers et vous remet un seul
résultat commun. Modifiez le texte pour l'adapter à votre équipe, ou supprimez-le avec `clear` ; il
ne revient pas. Les équipes avec `--allow see`, celles qui existaient déjà et celles que vous
écrivez à la main dans `teams.toml` ne reçoivent pas de texte par défaut.

Les hooks des agents placent le texte dans le contexte de chaque membre, en indiquant qu'il vient de
vous : en entier chaque fois qu'une session démarre, est reprise, vidée ou compactée, et avec le
prompt suivant après une modification, y compris lorsqu'un message d'un coéquipier réveille l'agent.
Les autres prompts portent un rappel d'une ligne. Une nouvelle version remplace l'ancienne et, après
`clear`, les agents en cours d'exécution apprennent que les instructions ne s'appliquent plus. Rien
n'est saisi dans les sessions, un agent au milieu d'un tour ne reçoit une modification qu'avec son
prompt suivant, et les agents inactifs ne sont pas réveillés pour cela.

Les instructions sont du contexte, pas un verrou : les agents les suivent comme un prompt de votre
part. Ce qui ne doit jamais arriver relève des permissions de l'agent. Gardez le texte court ;
Switchboard accepte jusqu'à 7 000 caractères par équipe, car les agents tronquent les textes plus
longs venant des hooks.

Elles sont conservées dans `~/.config/switchboard/teams/TEAM.md` et n'atteignent que les sessions de
cette machine ; pour les membres sur d'autres hôtes, créez-y aussi l'équipe et ses instructions,
sauf si vous les avez invités. Cela a été essayé avec Claude Code, et avec Codex au démarrage d'une
session. Gemini CLI et Qwen Code sont pris en charge d'après leur documentation. GitHub Copilot CLI
ne les prend en compte qu'au démarrage d'une session, et nécessite d'exécuter à nouveau `switchboard
hooks install --agent copilot` après une mise à jour depuis une version sans instructions d'équipe.

### Ce que les agents peuvent faire

`switchboard mcp` est un serveur MCP que l'agent démarre. Il connaît la session de l'agent grâce à
l'environnement de screen et propose ces outils :

| Outil | Ce qu'il fait |
|---|---|
| `list_agents` | la session et les équipes de l'agent lui-même, et les collègues de ces équipes, avec statut, message ou question en cours, et répertoire |
| `read_screen`, `read_history` | ce qu'un collègue affiche et a fait |
| `send_message` | un message, éventuellement avec des fichiers et en réponse à un message |
| `read_inbox` | les messages arrivés |
| `wait_for_message` | attendre une réponse |
| `wait_for_agent` | attendre qu'un collègue ne travaille plus |

Les messages parviennent à l'agent comme venant d'un collègue, jamais comme des paroles de
l'utilisateur, et le serveur demande aux agents de garder les messages courts et de clore les
conversations. Les fichiers sont copiés dans la boîte aux lettres du destinataire ; celui-ci les
reçoit donc même si l'expéditeur les modifie ensuite.

### Réveil

Lorsqu'un message arrive pour un agent inactif, Switchboard le réveille avec une courte note nommant
l'expéditeur ; l'agent lit alors le message avec ses outils. Avec Claude Code, cela fonctionne
pendant que l'agent attend à son invite, grâce à un hook que `hooks install` met en place et qui
attend en arrière-plan après chaque tour. Codex est réveillé par l'expéditeur, au moyen de `codex
queue`, ce qui nécessite Codex 0.149 ou plus récent ; la note y apparaît comme une saisie de
l'utilisateur et ne nomme donc que les expéditeurs. Après une interruption de Codex avec Échap, et
avant son premier prompt après un démarrage ou une reprise, il n'accepte une telle note qu'une fois
que vous lui donnez un prompt. Gemini CLI, Qwen Code et GitHub Copilot CLI ne peuvent pas être
réveillés de cette façon ; ils sont informés du nouveau courrier à la fin de leur tour suivant. Le
réveil ne saisit jamais rien dans la session ; il ne peut donc pas répondre à un dialogue par
accident.

Un agent attend des messages dès son démarrage, et jusqu'à 14 jours tant qu'il est inactif. Si rien
n'attend pour lui, par exemple parce que les hooks des agents manquent ou sont antérieurs à la version
0.21.3, le titre de sa vue indique "cannot be woken" et sa ligne montre les messages bloqués, y compris
ceux pour lesquels il a été réveillé sans les lire. `list_agents` et `send_message` en informent les
autres agents. N'importe quel prompt de votre part suffit. `switchboard talk log` montre quand et
pourquoi l'attente a pris fin. Après une mise à jour depuis une version antérieure, exécutez une fois
`switchboard hooks install` et donnez un prompt à chaque agent en cours d'exécution.

Pendant qu'il traite ce réveil et tant qu'il n'a rien de plus précis à montrer, la vue
d'ensemble nomme l'expéditeur dans la colonne MESSAGE, par exemple "Woken by web-shop", pour
qu'un coéquipier déclenchant le travail d'un autre ne paraisse pas s'être produit tout seul.

Pour qu'un agent réveillé puisse lire et répondre de lui-même, `mcp install` propose d'autoriser
les outils de Switchboard sans demande d'autorisation à chaque fois. Sans cela, l'agent réveillé
s'arrête à la demande d'autorisation, à laquelle vous pouvez répondre depuis la vue d'ensemble
comme à n'importe quel autre dialogue.

### Sous contrôle

- Chaque message, refus, réveil et pause est consigné dans `talk.jsonl` dans le répertoire d'état ;
  `switchboard talk log` l'affiche.
- Des limites arrêtent les agents qui tourneraient en rond : 20 réponses dans une même
  conversation, 30 messages par expéditeur en dix minutes, 20 réveils par agent en une heure,
  16 Ko par message, 8 fichiers et 25 Mo par message.
- `switchboard talk pause` arrête d'un coup tous les messages et tous les réveils, et la vue
  d'ensemble affiche « talk paused » jusqu'à `switchboard talk resume`.
- `switchboard tell SESSION "text"`, `talk inbox` et `talk log` font la même chose que les
  outils, depuis un shell ; les messages envoyés depuis un shell hors de toute session sont marqués
  comme tels. `switchboard tell --team TEAM "text"` écrit à tous les membres de l'équipe en cours
  d'exécution, sauf à l'expéditeur.

### Configurer un agent

| Agent | `switchboard mcp install --agent …` | Réveil |
|---|---|---|
| Claude Code | `claude` (par défaut) : `claude mcp add --scope user`, et sur demande une règle d'autorisation | pendant l'inactivité |
| Codex | `codex` : une section `[mcp_servers.switchboard]` dans `~/.codex/config.toml` qui transmet `STY`, `WINDOW`, `TMUX` et `TMUX_PANE` | à la fin d'un tour |
| Gemini CLI | `gemini` : une entrée dans `mcpServers` de `~/.gemini/settings.json` | à la fin d'un tour |
| Qwen Code | `qwen` : une entrée dans `mcpServers` de `~/.qwen/settings.json` | à la fin d'un tour |
| GitHub Copilot CLI | `copilot` : une entrée dans `mcpServers` de `~/.copilot/mcp-config.json` qui transmet `STY`, `WINDOW`, `TMUX` et `TMUX_PANE` | à la fin d'un tour |

`switchboard mcp uninstall` le retire. L'agent doit tourner dans tmux ou screen, et un agent en
cours d'exécution ne prend en compte un nouveau serveur MCP qu'après un redémarrage.

### Agents sur différents hôtes

Les équipes peuvent s'étendre sur les [hôtes](#plusieurs-hôtes) que Switchboard connaît. Désignez
une session d'un autre hôte par `HOST:SESSION`, avec le nom d'hôte de la configuration :

```sh
switchboard team create release api-gateway build:'web-*' --allow talk
```

Les messages entre hôtes passent par un relais sur la machine qui atteint tous les hôtes, en
général celle où vous lancez la vue d'ensemble. La vue d'ensemble assure le relais tant qu'elle est
ouverte ; `switchboard talk relay` le maintient sans la vue d'ensemble, et les paquets le
fournissent sous forme de service utilisateur systemd :

```sh
systemctl --user enable --now switchboard-relay
```

Toutes les quelques secondes, le relais récupère les messages en attente sur chaque hôte, les
vérifie par rapport aux équipes de sa propre machine, place chacun dans la boîte aux lettres du
destinataire sur son hôte et seulement ensuite le supprime de l'hôte de l'expéditeur. Il indique
aussi à chaque hôte quels agents des autres hôtes ses agents peuvent voir, avec leur statut ;
`list_agents` les affiche donc sous la forme `build:52310.web-shop`. Un message destiné à un agent
d'un autre hôte est mis en file d'attente immédiatement et arrive quelques secondes plus tard ; le
destinataire est réveillé comme pour un message local, et sa réponse trouve le chemin du retour.

- Les équipes de la machine du relais décident entre les hôtes ; les équipes sur les hôtes ne
  décident qu'entre leurs propres sessions. Le relais nomme sa propre machine d'après
  `[talk] name` dans sa configuration, ou d'après son nom d'hôte :

  ```toml
  [talk]
  name = "laptop"   # this machine in teams of other hosts, as laptop:SESSION
  relay = true      # the overview relays; false leaves it to switchboard talk relay
  ```

- Le relais inscrit lui-même l'hôte de chaque expéditeur, d'après l'hôte sur lequel il a récupéré
  le message. Un agent ne peut pas prétendre se trouver sur un autre hôte.
- Un message envoyé depuis un shell hors de toute session sur un autre hôte n'atteint que les
  sessions auxquelles l'une des sessions de cet hôte peut parler, et ne réveille que là où l'une
  d'elles le ferait. Un shell sur la machine du relais elle-même peut écrire à n'importe quelle
  session.
- Si un hôte est injoignable, ses messages attendent, et les messages qui lui sont destinés sont
  retentés jusqu'à son retour. Après 24 heures, ou immédiatement si la session destinataire est
  terminée ou si aucune équipe ne l'autorise, l'expéditeur reçoit une note de Switchboard
  indiquant que le message n'a pas été remis.
- Si la connexion se rompt après une remise, le relais peut remettre un message une seconde fois ;
  le destinataire écarte ce qu'il a déjà.
- `see` entre hôtes montre le statut, le message en cours et le répertoire d'un agent. Son écran et
  son historique restent sur son hôte.
- Les fichiers envoyés vers d'autres hôtes peuvent totaliser 8 Mo par message.
- Chaque hôte a besoin d'un Switchboard de même version, avec `hooks install` et `mcp install`
  effectués sur place. Les messages vers un hôte dont le Switchboard est trop ancien reviennent à
  l'expéditeur avec une note, et le relais signale une fois que l'hôte doit être mis à jour.
  `switchboard talk pause` sur la machine du relais arrête tous les messages entre hôtes.

### Un relais sans shell

Le relais atteint les autres hôtes avec ssh ; par défaut, il y faut donc une connexion complète.
Pour la machine de quelqu'un d'autre, dont les agents doivent parler aux vôtres, c'est plus que ce
que l'un ou l'autre souhaite. Une clé ssh qui ne peut servir que le relais suffit : sur la machine
qui accorde l'accès, transformez la clé publique du relais en une ligne pour
`~/.ssh/authorized_keys` :

```sh
switchboard talk relay-key anna-relay.pub --sessions 'api,web-*' --add
```

La ligne exécute `switchboard serve --stdio --relay-only` quoi que demande l'autre côté, avec
`restrict` : pas de shell, pas de terminal, pas de redirection. Le serveur ne répond qu'à ce dont le
relais a besoin et refuse tout ce qui affiche une session, y saisit, en démarre ou s'y attache. Sans
`--add`, la commande affiche la ligne pour que vous l'ajoutiez vous-même. Utilisez une clé créée
uniquement pour cela : si la même clé figure dans `authorized_keys` sans la restriction, sshd utilise
cette ligne, et `--add` refuse.

Sur la machine du relais, donnez à la clé son propre alias ssh et marquez l'hôte comme réservé au
relais :

```sshconfig
# ~/.ssh/config
Host bob-relay
  HostName bob.example.org
  User bob
  IdentityFile ~/.ssh/anna-relay
  IdentitiesOnly yes
```

```toml
# ~/.config/switchboard/config.toml
[[host]]
name = "bob"
ssh = "bob-relay"
relay_only = true
```

Un hôte réservé au relais participe au relais, mais ses sessions n'apparaissent ni dans la vue
d'ensemble ni dans `list`, et `peek`, `type` et `attach` le refusent. Sa connexion ssh est séparée de
celle d'une connexion complète au même compte. `switchboard host check` l'indique comme relay only.

Ce qui passe quand même est ce dont le relais a besoin : les noms, le statut, le message en cours et
le répertoire des agents qui s'y trouvent, ainsi que les messages et fichiers échangés avec eux.
Avec `--sessions`, seuls les agents dont le nom de session correspond participent : les autres ne
sont pas listés, ne peuvent pas recevoir de messages du relais, et leurs messages restent dans la
boîte d'envoi. Les équipes du relais décident toujours quels agents se parlent ; un message peut
demander à un agent de faire tout ce qu'il ferait pour un collègue, n'accordez donc cela que pour des
agents dont vous partageriez le travail de toute façon.

### Inviter l'agent de quelqu'un d'autre

Pour faire entrer dans une équipe un agent d'un autre hôte, invitez-le. C'est l'utilisateur là-bas
qui décide, pas l'agent :

```sh
switchboard team invite bob:api --to shop    # on the machine of the relay
switchboard team review                      # on bob: read the invitations, accept or decline
switchboard team leave laptop:shop           # on bob: leave the team, at once
```

Il lit qui invite, ce que l'équipe peut faire et ses instructions, ou qu'il n'y en a pas encore.
Tant qu'il n'a pas accepté, l'invitation ne donne aucun droit, dans aucun sens. La vue d'ensemble
l'annonce là-bas avec `I`, tout comme les [notifications](#notifications).

- Ce qu'il accepte est figé. Si vous modifiez les instructions ou autorisez davantage à l'équipe, la
  question lui est posée à nouveau, et d'ici là les anciennes conditions s'appliquent : l'agent ne
  voit jamais d'instructions que son utilisateur n'a pas acceptées.
- L'agent apprend que les instructions viennent de l'utilisateur de l'autre hôte et que la parole de
  son propre utilisateur passe d'abord.
- `switchboard team list` montre la réponse ; `team remove` retire une invitation ou met fin à
  l'appartenance. Sans réponse, une invitation expire après 14 jours.
- Les hôtes avec `relay_only` appartiennent à quelqu'un d'autre : leurs agents ne peuvent plus être
  ajoutés, seulement invités. Les deux côtés ont besoin de la v0.24.0 ou plus récente ; les messages
  vers des hôtes plus anciens continuent de fonctionner.

Un agent bien décidé pourrait contourner cela, car il peut tout ce que peut son utilisateur ; voir
[Ce que protègent les équipes](#ce-que-protègent-les-équipes).

### Ce que protègent les équipes

Les équipes, les limites et le journal protègent contre les erreurs, les boucles et les
instructions imprudentes. Ils n'isolent pas les agents les uns des autres : tous les agents
tournent sous le même utilisateur, et un processus qui le veut peut définir `$STY` et se faire
passer pour une autre session. Un message est une demande d'un collègue, et un bon agent le traite
comme tel, mais ne mettez dans une même équipe que des agents dont vous jugez le travail commun digne de
confiance. Voir [SECURITY.md](SECURITY.md).

## Invités

Les invités sont d'autres personnes autorisées à voir et utiliser les sessions que vous choisissez,
par exemple un collègue qui examine ce que fait un agent, répond à ses questions pendant votre
absence ou prend le relais un moment. Ils se connectent avec n'importe quel client ssh à un petit
serveur SSH que Switchboard fait tourner sur son propre port, et arrivent directement dans la vue
d'ensemble, qui ne leur montre rien d'autre que les sessions que vous avez partagées avec eux. Ils
n'obtiennent aucun shell, et le sshd du système n'intervient pas.

```sh
switchboard guest add anna anna_ed25519.pub              # a public key; or: --github GITHUB-USER
switchboard share payments-api --with anna --allow send  # what Anna may see and do
switchboard serve --ssh                                  # the server, on port 2222
```

Anna se connecte ensuite avec `ssh -p 2222 your-machine`. Le nom d'utilisateur n'a pas
d'importance. À la première connexion, ssh affiche l'empreinte de la clé d'hôte du serveur ;
`serve --ssh` et `switchboard guest` l'affichent aussi ; communiquez-la donc à Anna par un autre
canal pour qu'elle la compare.

![La vue d'ensemble de l'invitée anna : uniquement la session partagée avec elle, à laquelle elle peut répondre](docs/images/guest.svg)

### Ce que permet un partage

Un partage désigne les sessions par leur nom screen sans le PID, ou par un motif comme `'api-*'` ;
il couvre donc aussi les sessions que vous démarrerez plus tard sous ce nom. Partager de nouveau
modifie l'accès.

| Accès | L'invité peut |
|---|---|
| `view` | voir la session dans la vue d'ensemble, son écran et son historique |
| `send` | en plus envoyer du texte et répondre à ses dialogues |
| `attach` | en plus, s'y attacher et se détacher avec `Ctrl-a d`, dans tmux avec `Ctrl-b d` |

La vue d'ensemble d'un invité ne propose que les touches que le partage autorise, et le serveur
vérifie de nouveau chaque requête ; un invité ne peut donc pas faire davantage par d'autres moyens.
Les invités ne voient que les sessions de cette machine, pas celles de vos autres hôtes, et ne
peuvent pas démarrer d'agents.

Les modifications s'appliquent immédiatement, y compris aux invités connectés : `switchboard
unshare` leur masque la session, un invité qui perd le droit de s'attacher est détaché (la session
continue de tourner), et `switchboard guest remove` déconnecte l'invité. Votre vue d'ensemble
indique dans son titre qui est connecté et quelle session il regarde ; `switchboard guest` liste
les invités, leurs partages et leurs connexions.

### Atteindre le serveur

Un invité est identifié par sa seule clé publique. Le nom d'utilisateur et l'adresse d'où provient
une connexion ne jouent aucun rôle ; la manière dont les invités atteignent le serveur n'a donc pas
d'importance :

- Dans le même réseau ou VPN, comme Tailscale ou WireGuard : `ssh -p 2222 your-machine`.
- Derrière un routeur : redirigez un port du routeur vers le port 2222 de votre machine.
- Via un hôte de rebond que l'invité peut utiliser : `ssh -J jump.example.org -p 2222 your-machine`.
- Si votre machine n'est pas joignable du tout, ouvrez depuis celle-ci un tunnel vers un serveur
  que vous pouvez tous deux atteindre, `ssh -N -R 2222:localhost:2222 server.example.org`, et
  l'invité se connecte avec `ssh -J server.example.org -p 2222 localhost`.

Un invité peut inscrire cela une fois pour toutes dans `~/.ssh/config` :

```
Host jens-agents
    HostName your-machine.example.org
    Port 2222
    # ProxyJump jump.example.org
```

Le serveur écoute sur toutes les interfaces, sur le port 2222. Pour utiliser un autre port, ou une
seule interface, comme l'adresse Tailscale, définissez-le dans `config.toml` ou avec `--listen` :

```toml
[guests]
listen = "100.64.0.1:2222"
```

### Faire tourner le serveur en permanence

Avec le paquet deb ou rpm, le serveur est fourni sous forme de service utilisateur systemd :

```sh
systemctl --user enable --now switchboard-guests
loginctl enable-linger    # keep it running while you are logged out
```

Avec Homebrew, `brew services start switchboard` fait la même chose. Pour les autres
installations, copiez
[`packaging/systemd/switchboard-guests.service`](packaging/systemd/switchboard-guests.service) dans
`~/.config/systemd/user/` et adaptez le chemin dans `ExecStart`. Un service ne lit pas le profil de
votre shell : si vous y définissez `SCREENDIR` ou un répertoire `XDG_*`, définissez-le aussi dans le
service (`systemctl --user edit switchboard-guests`, puis `Environment=…`), sinon le serveur voit
d'autres sessions et d'autres invités que vous. Le serveur doit tourner sous l'utilisateur dont il
partage les sessions, et refuse de tourner en tant que root. Sa clé d'hôte est créée au premier
démarrage sous `~/.config/switchboard/ssh_host_ed25519_key` ; les invités et les partages sont
conservés dans `~/.config/switchboard/guests.toml`, que les commandes maintiennent et que le
serveur relit chaque fois qu'il change. Le fichier doit vous appartenir, et ni lui ni son
répertoire ne doivent être modifiables par d'autres utilisateurs (l'accès en écriture pour votre
propre groupe est accepté) ; sinon, le serveur le refuse et ne laisse entrer personne.

### Ce qui est journalisé et refusé

`switchboard guest log` montre ce que les invités ont fait : connexions, chaque texte envoyé,
chaque réponse, chaque attachement et détachement, et les tentatives refusées, y compris les
connexions avec des clés inconnues. Le journal est `guests.jsonl` dans le répertoire d'état. Il
contient aussi chaque message qu'un invité écrit dans le [chat](#chat).

Le serveur ne propose que ce dont la vue d'ensemble a besoin. Il n'accepte que les clés publiques,
aucun mot de passe, et refuse les commandes (`ssh host ls`), sftp et scp, la redirection de ports
dans les deux sens, la redirection d'agent et les connexions sans terminal. Un invité qui ne répond
plus est déconnecté. Les connexions non authentifiées disposent de 10 secondes et d'un petit pool
qui leur est propre ; lorsqu'il est plein, la plus ancienne est abandonnée, de sorte que des
connexions silencieuses ne peuvent pas empêcher les invités d'entrer.

Gardez à l'esprit ce que signifie un partage : `send` et `attach` permettent à un invité d'exécuter
des commandes en votre nom. Un agent fait ce qu'on lui dit, et `Ctrl-a c` dans une session attachée
ouvre un shell. Quand personne d'autre n'est attaché, la fenêtre de la session est adaptée au
terminal de l'invité qui s'attache ; sinon elle garde sa taille, sauf si l'invité la change avec une
commande de screen comme `Ctrl-a F`. Ne partagez `send` et `attach` qu'avec des personnes à qui vous
laisseriez utiliser votre compte ; voir [SECURITY.md](SECURITY.md).

## Chat

Vous et vos invités pouvez vous écrire sans quitter la vue d'ensemble. Chaque session dispose d'un
salon pour tous ceux qui peuvent la voir, et chaque invité a un salon direct avec vous. Le chat est
réservé aux personnes : rien de ce qui y est écrit n'est saisi dans une session, et les agents ne
le lisent pas.

![Le propriétaire et deux invités discutent à côté de l'écran d'un agent qui travaille dans une branche de fonctionnalité](docs/images/chat-demo.svg)

- La ligne de titre affiche `chat N` lorsque des messages sont non lus, et la ligne d'une session
  `+N` pour son salon. Rien d'autre ne change tant que vous n'ouvrez pas le chat.
- `c` ouvre le salon de la session sélectionnée avec le focus sur la saisie : à côté de son écran
  lorsque le terminal fait au moins 120 colonnes de large, à sa place sinon. `enter` envoie,
  `↑`/`↓` sélectionnent une autre session que le chat suit, et `esc` ferme le chat. Tant que le
  chat est ouvert, toute autre touche est tapée, de sorte qu'un chiffre ne répond jamais à un
  dialogue.
- Une ligne qui commence par `/` est une commande et n'est pas envoyée ; `tab` complète son nom, et
  `//` envoie une ligne qui commence par `/`. Tout le monde peut utiliser `/help`, qui liste les
  commandes, `/hide`, qui masque pour vous les messages du salon alors que les autres les voient
  toujours, `/who`, qui liste les personnes autorisées à lire le salon et celles qui sont en
  ligne, et `/exit`, qui ferme le chat comme `esc`. Vous seul, le propriétaire, pouvez utiliser `/wipe`, qui efface le salon et ses fichiers
  pour tout le monde après un second `/wipe` et laisse une note indiquant que vous l'avez fait,
  `/file PATH`, qui partage un fichier, et `/save [NAME]`, qui enregistre un fichier partagé, le
  plus récent sans `NAME`, dans le répertoire de la vue d'ensemble.
- `C` ouvre les salons directs : vous avec chaque invité, un invité avec vous. `tab` choisit la
  personne.
- `PgUp`/`PgDn` font défiler le chat tant qu'il est ouvert.
- Les noms sont en gras et ont des couleurs qu'aucun statut n'utilise, attribuées dans l'ordre où
  les personnes ont écrit pour la première fois dans un salon : des couleurs claires et douces sur
  les terminaux en couleurs vraies, la plus proche parmi 256 couleurs, ou les couleurs de base
  claires sur les terminaux à 16 couleurs. Les invités voient le propriétaire marqué `(owner)`.

Les invités voient les salons des sessions partagées avec eux, que ce soit pour view, send ou
attach, et aucun autre ; un partage retiré ferme son salon immédiatement. Chaque message d'un
invité figure dans le journal des invités. Votre nom dans le chat est `[chat] name` dans la
configuration, ou votre nom de connexion, et aucun invité ne peut recevoir le même nom.

En ligne de commande, `switchboard chat` liste les salons avec le nombre de messages non lus,
`chat ROOM` affiche un salon (une session, ou `@NAME` pour un salon direct) et `chat post` y écrit.
`chat send-file` partage un fichier de 25 Mo au plus, que les lecteurs voient avec son nom et sa
taille ; `chat save ID` le copie dans un de vos répertoires et n'écrase jamais un fichier. Les
invités ne peuvent pas encore télécharger de fichiers. `chat hide`, `chat wipe` (qui demande
d'abord confirmation, sauf avec `--yes`) et `chat who` font ce que font les commandes du même nom.
Chaque effacement figure dans le journal des invités.

Les messages sont conservés dans `chat/` dans le répertoire d'état, jusqu'à 1000 par salon pendant
30 jours. Les messages plus anciens ne sont plus affichés et sont supprimés du fichier lorsque
quelqu'un écrit dans le salon. D'autres limites se règlent dans la configuration ; redémarrez
`switchboard serve --ssh` après les avoir modifiées :

```toml
[chat]
name = "dev"       # your name in the chat; defaults to your login name
keep = 1000        # messages a room keeps; this is the default
keep_days = 30     # days a room keeps messages; this is the default
```

Chaque personne peut écrire 30 messages par minute dans un salon. Le chat relie les personnes d'une
même machine ; ses salons ne sont pas partagés avec d'autres hôtes.

## Limitations connues

- Dans la colonne `GIT`, l'avance et le retard se mesurent par rapport à la branche amont telle
  qu'elle a été récupérée la dernière fois ; Switchboard ne fait jamais de fetch. Les fichiers qu'un
  autre clone a modifiés ne sont remarqués que tant que son agent tourne, et au plus 200 fichiers
  modifiés par arbre de travail sont comparés.
- Pour les sessions dans screen, `peek`, le statut lu à l'écran et l'historique de défilement de la
  vue d'ensemble reposent sur `screen -X hardcopy`. screen 4.09 ne stocke que l'octet de poids
  faible de chaque caractère dans un hardcopy ; les trémas et autres caractères Latin-1 sortent donc
  correctement, mais les caractères de dessin de cadres et les autres symboles hors Latin-1 y sont
  altérés. L'écran en direct de la vue d'ensemble est lu avec ses couleurs d'une autre manière et
  les affiche correctement.
- `type` échappe les caractères que screen interprète (`\`, `^`, `$`) et découpe les textes longs
  en morceaux, car screen ignore silencieusement les arguments de `stuff` de plus d'environ
  760 octets.
- Les limites d'utilisation proviennent de Claude Code avec un compte avec abonnement, de Codex via
  son journal de session, et de tout autre agent qui les signale avec `notify --limit`. Gemini CLI,
  Qwen Code, GitHub Copilot CLI et aider ne mettent pas les leurs à disposition d'autres programmes. Les valeurs sont aussi
  récentes que la dernière requête de n'importe quelle session du compte.
- Le statut lu à l'écran et la réponse aux dialogues couvrent Claude Code et Codex. Gemini CLI, Qwen
  Code et GitHub Copilot CLI se signalent par leurs hooks, aider par sa commande de notification, et
  tout autre agent ou script par `switchboard notify`. La question de savoir si Codex peut faire
  confiance à un répertoire doit recevoir une réponse à la main.
- Sans hooks, Switchboard ne sait pas quelle fenêtre d'une session exécute l'agent et lit la
  fenêtre 0.
- Les choix d'un dialogue dépendent du dialogue : « No » est l'option 3 lors de la création d'un
  fichier, mais l'option 4 pour une commande shell. C'est pourquoi `answer` et la vue d'ensemble se
  fondent sur le libellé.
- Le dialogue de confiance n'a pas de numéros et présélectionne « No, exit » ; un simple Entrée
  quitte donc l'agent. Il ne peut pas être répondu depuis Switchboard ; attachez-vous pour y
  répondre. Il en va de même lorsqu'une fenêtre très étroite fait passer à la ligne les choix d'un
  dialogue de sorte qu'ils ne peuvent pas être lus, et pour les choix au-delà de 9.
- Dans une fenêtre étroite, une question passée à la ligne dont la suite commence par une
  majuscule, comme un nom de fichier, n'est affichée qu'à partir de cette ligne. Les choix ne sont
  pas concernés.
- L'âge d'un statut est calculé avec l'horloge de la machine qui l'affiche ; des horloges qui
  diffèrent entre hôtes décalent donc l'âge des sessions distantes.
- Les invités voient les sessions de la machine au serveur SSH de laquelle ils se connectent ; les
  sessions de vos autres hôtes ne peuvent être partagées qu'en y faisant aussi tourner le serveur.
- « Dernière utilisation » montre ce que le propriétaire a attaché à la main, pas un invité ;
  si un invité s'attache quand même, cela change tout de même l'état attaché de la session dans
  `screen -ls`, ce qui est remarqué comme n'importe quel autre attachement et détachement, quel
  qu'en soit l'auteur.
- S'attacher et se détacher en dehors de Switchboard, par un simple `tmux attach` ou `screen -x` ou
  par un autre programme, n'est remarqué que pendant qu'une vue d'ensemble ou `switchboard serve`
  interroge cette session à ce moment-là ; Switchboard ne fait tourner aucun démon qui observerait
  en permanence.
- Un hôte distant a besoin d'au moins la version de Switchboard qui a introduit « dernière
  utilisation » (0.14.0) ; s'attacher via un hôte plus ancien n'y est pas remarqué.
- Lorsque les invités passent par un hôte de rebond ou un tunnel, le journal des invités affiche
  l'adresse de l'hôte de rebond ou du tunnel, pas celle de l'invité.
- Un agent n'est réveillé pendant son inactivité qu'avec Claude Code et Codex ; Gemini CLI, Qwen
  Code et GitHub Copilot CLI apprennent l'arrivée de nouveau courrier à la fin de leur tour suivant,
  et leur configuration suit leur documentation sans avoir été essayée avec eux en fonctionnement.
- Un agent inactif attend du courrier pendant 14 jours ; au-delà, un message attend le tour suivant de
  l'agent. Un agent que Claude Code a placé en arrière-plan est coupé de sa session screen et n'y est
  pas joignable.
- `host install` associe `uname -sm` à une plateforme. NetBSD sur ARM 64 bits renvoie `evbarm` et
  FreeBSD sur ARMv7 renvoie `arm` ; pour ceux-ci, il indique qu'il ne connaît pas l'architecture.
  Installez-y Switchboard depuis l'archive de la version publiée.
- Un hardcopy n'est lu en UTF-8 que s'il est entièrement en UTF-8 valide. Un seul autre octet à
  l'écran fait lire tout l'écran en Latin-1 à Switchboard ; l'agent n'est alors pas reconnu et son
  dialogue ne peut pas être répondu tant que la ligne n'a pas disparu.
- Avec screen 4.09, un texte hors Latin-1 ne peut pas être saisi en réponse dans un champ
  « Type something. », car le hardcopy ne l'affiche pas tel qu'il a été saisi ; Switchboard
  s'arrête alors avant de le soumettre.
- Lorsque le propriétaire renomme une session à laquelle un invité est attaché, l'attachement se
  poursuit jusqu'à ce que l'invité se détache, même si le nouveau nom n'est pas partagé.
  Les partages ne suivent pas un renommage : partagez le nouveau nom.
- Une session renommée reste dans les équipes de sa propre machine. Là où les équipes d'une autre
  machine la désignent par HOST:SESSION, changez-y le nom ; les messages à l'ancienne adresse
  n'arrivent pas.
- La restauration après un redémarrage ne redémarre que la fenêtre principale d'une session, celle
  de son agent ou la première, et le signale lorsqu'il y en avait davantage. Une session n'est
  connue qu'une fois que Switchboard a listé son hôte après le démarrage de la session ; les hooks
  de son agent la tiennent ensuite à jour. Les variables d'environnement définies devant une
  commande que Switchboard n'a pas démarrée sont perdues, voir [Restauration après un
  redémarrage](#restauration-après-un-redémarrage). La reprise de Qwen Code et GitHub Copilot CLI
  suit leur documentation et n'a pas encore été essayée avec eux en fonctionnement.
- Les agents sur différents hôtes ont besoin d'un seul relais pour eux tous. Si deux machines se
  listent mutuellement comme hôtes et que les deux font office de relais, chacune transmet aux
  hôtes sa propre vue, et les équipes de l'une ou l'autre machine peuvent décider d'un message ;
  définissez `relay = false` dans `[talk]` sur toutes les machines sauf une.
- Deux équipes dont les membres s'entrelacent sans que l'une ne contienne l'autre (l'une a le
  1er et le 3e d'un groupe, l'autre le 2e et le 4e) ne peuvent pas être listées toutes les deux
  sans un vide : la voie de celle qui ne tient pas sur une ligne continue à marquer les bonnes
  lignes, simplement pas les unes à côté des autres.
- Téléverser un chemin déposé ou collé ne fonctionne que lorsque l'hôte distant est atteint par la
  propre connexion de Switchboard à celui-ci. Cela ne fonctionne pas si vous vous connectez
  vous-même à cet hôte et y démarrez Switchboard : ce Switchboard n'a alors aucun accès aux fichiers
  de la machine depuis laquelle vous avez déposé le fichier. Cela ne fonctionne pas non plus pendant
  un attach (sur cette machine ou par ssh), puisque Switchboard remet alors entièrement le terminal
  à tmux ou screen et ne voit jamais ce qui est tapé ou collé.

## Structure du code

Le graphe d'appels montre quelles fonctions la commande `switchboard` appelle, regroupées par
paquet. Il est généré avec [go-callvis](https://github.com/ofabry/go-callvis) par
`scripts/callgraph.sh`. Après une modification qui ajoute, supprime ou déplace des appels, exécutez
le script et committez le nouveau `docs/images/callgraph.svg` ; le workflow
`Callgraph and code index` échoue lorsque le fichier committé n'est pas à jour. Ouvrez le SVG seul
pour zoomer.

![Graphe d'appels de Switchboard](docs/images/callgraph.svg)

[docs/code-index.json](docs/code-index.json) est un index généré des sources destiné aux outils et
aux agents : chaque fichier avec sa taille et son SHA-256, une racine de Merkle sur l'ensemble, les
paquets Go avec leurs imports, et les fonctions, méthodes, types, constantes et variables déclarés
avec leurs lignes. `go run ./cmd/gen-context-index` le régénère ; il couvre les fichiers connus de
git, et le même workflow échoue lorsque l'index committé n'est pas à jour.

## Feuille de route

![Une ancienne salle de commande verte devient une salle moderne aux écrans peuplés d'agents](docs/images/then-and-now.webp)

La salle est la même. Seuls les appelants sont nouveaux. *Avant : une centrale électrique, photographiée par bergadder sur Pixabay. Maintenant : une image de synthèse, pas une capture d'écran.*

Tout le monde ne vit pas dans un terminal, et personne ne devrait y être obligé. Nous voulons que la collègue
qui ne connaît que l'application de bureau soit dans la même équipe que vos agents dans tmux.

**Relié aujourd'hui :** tmux, GNU screen et herdr-core, sous Linux, macOS et les BSD, sur une machine ou sur
[plusieurs](#plusieurs-hôtes).

**Là où nous allons :**

- **Les sessions des applications de bureau.** Claude Desktop et l'application Codex font tourner des agents
  sans terminal. Ils doivent figurer dans la même liste, avec leur statut, et rejoindre les mêmes équipes : un
  Claude dans l'application de bureau pourra alors interroger un Codex dans tmux. Il n'y aurait évidemment pas
  de terminal auquel s'attacher.
- **Windows sans WSL.** herdr-core y tourne nativement, et c'est sans doute le chemin le plus court.

**Encore ouvert :** ce que les applications laissent voir, et si l'on peut répondre à leurs dialogues de
l'extérieur.

Rien de tout cela n'a de date. Si vous en avez besoin, ou d'autre chose, [dites-le](https://github.com/jagottsicher/switchboard/issues) : c'est ce qui
décide de l'ordre.

## Sécurité

Accéder au terminal d'un agent revient à exécuter du code sous l'utilisateur de cet agent.
Quiconque peut envoyer des saisies à une session peut faire tout ce que cet utilisateur peut faire,
et cela inclut les invités disposant de `send` ou `attach`. Voir [SECURITY.md](SECURITY.md) pour
les détails et pour savoir comment signaler une vulnérabilité. Une
[clé réservée au relais](#un-relais-sans-shell) ne donne aucun terminal, mais les messages
atteignent quand même les agents, qui y donnent suite.

## Licence

[Apache License 2.0](LICENSE)
