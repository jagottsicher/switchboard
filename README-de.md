<!-- Translated from README.md, git blob 9ae9fb7bd438785142c76b46a18dab05795f277e. Do not edit by hand; update README.md and run the update-readme skill. -->
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-2db94d.svg)](LICENSE) [![CI (Linux)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml)
[![CI (Linux ARM64)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml)
[![CI (macOS)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml)

[English](README.md) · [Español](README-es.md) · [Français](README-fr.md) · **Deutsch** · [한국어](README-ko.md) · [简体中文](README-zh.md) · [日本語](README-ja.md)

<img src="docs/images/switchboard-logo.png" alt="switchboard" width="160">

# Switchboard

## *Here we go!*

![Eine Frau in Uniform lächelt gelassen an einer Telefonvermittlung voller Kabel, 1967](docs/images/operators/offutt-1967.jpg)

**Alle rufen an. Du hast das im Griff.**

**Sieh alle Coding-Agenten in einer Liste, antworte dem, der wartet, ohne sein Fenster zu öffnen, und lass Agenten verschiedener Hersteller im Team arbeiten.**

Claude Code in tmux. Codex in screen. Gemini CLI auf dem Server im Keller. Switchboard holt alle deine
Coding-Agenten an ein Schaltpult, zeigt dir, wer dich braucht, und stellt sie zueinander durch.

In der Telefonvermittlung rannte niemand von Apparat zu Apparat. Wer dort saß, sah alle Leitungen
zugleich, wusste, welche klingelt, und verband die richtigen Leute. Diesen Beruf gibt es wieder. Nur
rufen diesmal Coding-Agenten an.

![Farbige Kabel stecken sich selbst in eine Vermittlung](docs/images/cords.svg)

Umziehen muss dafür nichts. Deine Agenten bleiben in den tmux-Panes, screen-Sessions und
[herdr-core](#herdr-core)-Terminals, in denen sie sind, auf deinem Laptop und auf deinen Servern. Es
gibt keinen Daemon und kein Konto, und die Agenten laufen weiter, wenn Switchboard nicht läuft.

**Probier es aus:**

```sh
brew install jagottsicher/switchboard/switchboard   # on macOS or Linux
switchboard hooks install                           # the agents report their status
switchboard                                         # open the overview
```

Unter Debian, Ubuntu, Fedora oder openSUSE [nimmst du die signierten Pakete](#installation). Sessions von
Claude Code und Codex, die schon laufen, erscheinen sofort.

Zwölf Agenten auf drei Rechnern: `tab` springt zum nächsten, der wartet, eine Ziffer beantwortet ihn, `m`
zeigt, was die Agenten einander schreiben.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/demo-phone.svg">
  <img src="docs/images/demo.svg" alt="Die Übersicht in Aktion: Ein Entwickler mit zwölf Agenten auf drei Rechnern beantwortet ihre Dialoge, gibt ihnen neue Aufgaben, liest ihre Nachrichten untereinander und startet einen neuen Agenten">
</picture>

Gefällt dir das? [Ein Stern](https://github.com/jagottsicher/switchboard) hilft anderen, es zu finden.

## Ein Tag an der Vermittlung

### 09:12: Einer wartet, seit du Kaffee holen warst

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/potsdam-1945.jpg">
  <img src="docs/images/operators/potsdam-1945-wide.jpg" alt="Eine Reihe von Telefonistinnen mit Headsets arbeitet lächelnd nebeneinander">
</picture>

Fünf Agenten sind beschäftigt. Der sechste hat vor neunzehn Minuten um Erlaubnis gebeten und sitzt seitdem sehr höflich da, in einem Fenster, das du gerade nicht offen hast.

Am Schaltpult steht er ganz oben. Du drückst seine Ziffer, bestätigst mit `y` und machst weiter mit dem, was du gerade getan hast. Und wenn du wirklich beim Kaffee bist, [summt dein Handy](#benachrichtigungen).

### 11:40: Claude weiß es nicht. Codex schon.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/san-francisco-1918.jpg">
  <img src="docs/images/operators/san-francisco-1918-wide.jpg" alt="Telefonistinnen der chinesischen Vermittlung in San Francisco an ihren Schaltpulten, 1918">
</picture>

Sie kommen von verschiedenen Firmen und laufen in verschiedenen Terminals, vielleicht auf verschiedenen Rechnern. Steck sie [in ein Team](#agenten-die-miteinander-reden), und sie schreiben einander, schicken Dateien mit und wecken sich gegenseitig, wenn die Antwort da ist.

Die Regeln machst du: wer wen sehen und wer mit wem reden darf. Es gibt ein Protokoll, es gibt Limits, und es gibt eine Pause.

### 14:05: Anna will gucken. Nicht anfassen.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-dix-1950.jpg">
  <img src="docs/images/operators/fort-dix-1950-wide.jpg" alt="Lachende Soldaten lehnen am Tresen, während zwei Telefonistinnen ihr Gespräch vermitteln, um 1950">
</picture>

Deine Kollegin kennt diesen Code besser als du. [Gib ihr die eine Session frei](#gäste), und nur die. Sie braucht nichts außer ssh und bekommt keine Shell auf deinem Rechner.

`view`, `send` oder `attach`: Du entscheidest, für jede Person und jede Session. Alles, was sie tut, wird protokolliert, und Zurücknehmen wirkt sofort.

### 16:48: Zwei Agenten. Eine Datei. Keiner hat es gemerkt.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-richardson-1950.jpg">
  <img src="docs/images/operators/fort-richardson-1950-wide.jpg" alt="Drei Telefonistinnen sitzen dicht an einer kleinen Vermittlung, ihre Kabel kreuzen sich, 1950">
</picture>

Jeder arbeitet in seinem eigenen Klon, jeder kommt gut voran, und beide haben gerade `checkout.ts` geändert. Normalerweise erfährst du das morgen, beim Merge.

Switchboard vergleicht die Klone, auch über Rechner hinweg, und markiert beide rot, solange es noch ein kleines Problem ist.

### 03:17: Der Strom fällt aus

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/montreal-1898.jpg">
  <img src="docs/images/operators/montreal-1898-wide.jpg" alt="Die langen Reihen der Telefonistinnen in der Vermittlung von Montreal, um 1898">
</picture>

Am Morgen drückst du `R`. Jeder Agent ist wieder an seinem alten Platz, unter seinem alten Namen, [in dem Gespräch, in dem er war](#wiederherstellen-nach-einem-neustart). Das gilt für Claude Code und Codex, und auch für Agenten, die du von Hand gestartet hattest.

*Die Sessions und Uhrzeiten oben sind erfunden, die Tasten und Befehle sind echt. Die [Fotos](docs/images/operators/README.md) sind gemeinfrei und zeigen echte Telefonistinnen bei der Arbeit.*

## So sieht es aus

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/overview-phone.svg">
  <img src="docs/images/overview.svg" alt="Die Übersicht von Switchboard: Sessions mit dem Status ihrer Agenten und dem farbigen Bildschirm der ausgewählten">
</picture>

Die Liste zeigt deine Agenten, ob sie in tmux oder in screen laufen: zuerst die, die auf dich
warten, dann die, die arbeiten oder untätig sind, und zuletzt einfache screen-Sessions. Sessions mit
dem Präfix `agents:` laufen auf einem anderen Rechner, und `guests: anna (payment-gateway)` im Titel
besagt, dass ein Gast verbunden ist und sich diese Session ansieht. Unter der Liste zeigt
Switchboard den Bildschirm der ausgewählten Session mit seinen Farben. Seine Titelzeile enthält die
Nutzungslimits des Agentenkontos als Balken (`5h ████▏ 84%`: jeder Block steht für 20 %; orange ab
80 % und rot ab 90 %) und, wenn der Bildschirm mehr enthält, als hineinpasst, den Hinweis, dass
`pgup` zurückblättert.

### Chat zwischen Nutzern

Du und deine Gäste schreibt euch direkt neben dem Bildschirm einer Session, ohne die Übersicht zu
verlassen: `c` öffnet den Raum der ausgewählten Session und `C` einen direkten Raum zu zweit. Jeder
Name hat seine eigene Farbe, `/who` zeigt, wer mitliest, und eine Zeile, die mit `/` beginnt, ist
ein Befehl. Nichts aus dem Chat wird je in eine Session getippt oder von einem Agenten gelesen.
Siehe [Chat](#chat).

![Der Besitzer und zwei Gäste chatten neben dem Bildschirm eines Agenten, der in einem Feature-Branch arbeitet](docs/images/chat-demo.svg)

Du suchst einen Ort, an dem Agenten laufen, mit einer App für Desktop und Handy? Das macht
[herdr](#switchboard-und-herdr) gut. Switchboard verbindet Agenten dort, wo sie schon laufen, in tmux, GNU
screen und herdr-core, und seine Teams legen fest, wer mit wem reden darf.

## Inhalt

- [Ein Tag an der Vermittlung](#ein-tag-an-der-vermittlung)
- [So sieht es aus](#so-sieht-es-aus)
- [Was du damit tun kannst](#was-du-damit-tun-kannst)
- [Arbeiten mit tmux und screen](#arbeiten-mit-tmux-und-screen)
- [Switchboard und herdr](#switchboard-und-herdr)
- [Voraussetzungen](#voraussetzungen)
- [Installation](#installation)
- [Schnellstart](#schnellstart)
- [Interaktive Übersicht](#interaktive-übersicht)
- [Befehle](#befehle)
- [Agentenstatus](#agentenstatus)
- [Wiederherstellen nach einem Neustart](#wiederherstellen-nach-einem-neustart)
- [Benachrichtigungen](#benachrichtigungen)
- [Mehrere Hosts](#mehrere-hosts)
- [Agenten, die miteinander reden](#agenten-die-miteinander-reden)
- [Gäste](#gäste)
- [Chat](#chat)
- [Bekannte Einschränkungen](#bekannte-einschränkungen)
- [Codestruktur](#codestruktur)
- [Roadmap](#roadmap)
- [Sicherheit](#sicherheit)
- [Lizenz](#lizenz)

## Was du damit tun kannst

- **Jeden Agenten auf einen Blick sehen.** Die Übersicht listet die Agenten in deinen tmux-Panes und
  alle deine screen-Sessions auf und markiert die Agenten als `waiting`, `working` oder `idle`. Die,
  die auf dich warten, stehen oben, und `tab` springt von einem zum nächsten.
- **Hinsehen, ohne dich anzuhängen.** Der Bildschirm der ausgewählten Session wird live unter der
  Liste angezeigt. `peek` macht dasselbe auf der Kommandozeile.
- **Sehen, was passiert ist, während du weg warst.** `h` zeigt den Verlauf eines Agenten: wann er
  gearbeitet, gewartet und nichts zu tun hatte, wie lange, welche Tools er benutzt und was er
  gefragt hat.
- **Git im Auge behalten.** Eine Spalte zeigt den Branch des Verzeichnisses jeder Session, wie weit
  er dem Upstream voraus ist oder hinterherhinkt und was geändert ist. Ändern zwei Agenten in
  verschiedenen Clones eines Repositorys, auf diesem Rechner oder auf anderen, dieselbe Datei, sind
  beide rot markiert, bevor ihre Arbeit in einem Merge aufeinandertrifft.
- **In eine Session tippen.** Eine Textzeile oder nur Enter senden, ohne dich anzuhängen. Eine
  lokale Datei per Drag-and-Drop oder Einfügen auf einer entfernten Session ablegen, oder sie in
  der gesendeten Zeile nennen, und Switchboard lädt sie vorher hoch.
- **Nutzungslimits im Blick behalten.** Die Übersicht zeigt, wie viel vom Fünf-Stunden- und vom
  Wochenlimit des Kontos des ausgewählten Agenten verbraucht ist, orange ab 80 % und rot ab 90 %.
- **Benachrichtigt werden.** Wenn ein Agent anfängt, auf dich zu warten, oder seinen Durchlauf
  beendet, kann Switchboard eine Push-Nachricht über ntfy senden, eine Desktop-Benachrichtigung
  anzeigen, einen eigenen Befehl ausführen oder in der Übersicht die Glocke läuten.
- **Dialoge beantworten.** Wenn ein Agent um Erlaubnis fragt oder Auswahlmöglichkeiten anbietet,
  wählst du direkt in der Übersicht eine aus. Switchboard lässt dich die Beschriftung bestätigen
  und sendet nichts, wenn sich der Dialog inzwischen geändert hat. Füge einen Text hinzu, um zu
  sagen, was der Agent stattdessen tun soll, oder um eine Frage in deinen eigenen Worten zu
  beantworten.
- **Anhängen, wenn es nötig ist.** `enter` hängt sich an die Pane oder Session an; `Ctrl-b d` in
  tmux und `Ctrl-a d` in screen bringen dich zurück zur Übersicht.
- **Agenten starten.** `n` in der Übersicht startet einen Agenten in einer neuen, abgehängten
  Session in dem Verzeichnis, das du eingibst, auf einem beliebigen Host, und `N` startet dort eine
  einfache Shell; `tab` vervollständigt das Verzeichnis;
  danach wählst du den Befehl des Agenten mit Flags und Umgebungsvariablen aus Profilen oder
  bearbeitest ihn. Neue Sessions werden nach dem Verzeichnis
  und dem, was in ihnen läuft, benannt und bekommen die Größe deines Terminals. `switchboard new`
  startet einen Agenten auf der Kommandozeile.
- **Nach einem Neustart weitermachen.** Sessions überleben keinen Neustart des Rechners. Switchboard
  merkt sich, was in deinen screen-Sessions lief und welche Agenten in tmux liefen, und startet sie
  mit einer Taste wieder: jede in ihrem alten Verzeichnis und unter ihrem alten Namen, Agenten
  setzen ihre Unterhaltung fort, andere Befehle werden in eine neue Shell getippt. Das funktioniert
  auch für Sessions, die ohne Switchboard gestartet wurden, und auf anderen Hosts.
- **Mehrere Rechner beobachten.** Sessions auf anderen Hosts, die du per ssh erreichst, erscheinen
  in derselben Übersicht und lassen sich genauso bedienen. `switchboard host install` richtet
  einen Host in einem Schritt ein.
- **Agenten zusammenarbeiten lassen.** Agenten in einem Team sehen einander, tauschen Nachrichten
  und Dateien aus und warten aufeinander; ein untätiger Agent wird geweckt, wenn eine Nachricht
  für ihn eintrifft, auch über Rechner hinweg, wo ein Schlüssel genügt, der nur das Relay bedient.
  Limits, ein Protokoll und eine Pause halten das unter Kontrolle. Jedes Team bekommt seine
  eigene Farbe, die als Spur neben seinen Mitgliedern in der Sitzungsliste und als Hintergrund
  hinter seinem Namen bei `switchboard team` erscheint, und seine Mitglieder bleiben in der Liste
  zusammen.
  Dauerhafte [Anweisungen für ein Team](#team-anweisungen) erreichen jedes Mitglied in jeder neuen
  oder fortgesetzten Session.
- **Andere hereinlassen.** Gib Sessions für Kollegen frei, die sich mit einem beliebigen
  ssh-Client verbinden und nur sehen, was du freigegeben hast: zum Zusehen, zum Senden von
  Eingaben und Beantworten von Dialogen oder zum Anhängen. Alles, was sie tun, wird protokolliert,
  und das Zurücknehmen einer Freigabe wirkt sofort.
- **Mit ihnen chatten.** Du und deine Gäste schreibt einander in der Übersicht: im Raum einer
  Session, neben ihrem Bildschirm, oder direkt. Nichts aus dem Chat erreicht einen Agenten.
- **Mit Tab vervollständigen.** Befehle, Sessions, Teams, Gäste, Hosts und sogar die Auswahl eines
  offenen Dialogs vervollständigen sich in bash, zsh und fish, siehe
  [Vervollständigung mit Tab](#vervollständigung-mit-tab).
- **Mit verschiedenen Agenten arbeiten.** Claude Code, Codex, Gemini CLI, Qwen Code und GitHub
  Copilot CLI melden ihren Status über Hooks, aider über seinen Benachrichtigungsbefehl und jedes
  Skript oder jeder andere Agent mit `switchboard notify`.

## Arbeiten mit tmux und screen

Switchboard arbeitet mit tmux und mit GNU screen und mischt beide. Es braucht dafür keine
Einstellung: Was installiert ist, wird benutzt, und eines von beiden genügt. Es geht von einer
bestimmten Arbeitsweise aus und passt am besten, wenn du ihr folgst:

1. **Ein Agent pro Pane oder Session.** Gib jedem Agenten ein eigenes tmux-Fenster oder eine eigene
   screen-Session, in der Regel eins pro Projekt oder Git-Klon. Benenne es nach dem Projekt, denn du
   sprichst Agenten mit ihrem Namen an:

   ```sh
   tmux new -s api -n api -c ~/src/api      # tmux: the name of the window counts
   screen -S api                            # screen: the name of the session counts
   ```

   Starte dann den Agenten darin. Oder mach es in einem Schritt, wobei die Session von Anfang an als
   Agent markiert ist:

   ```sh
   switchboard new api --in tmux -C ~/src/api -- your-agent --resume
   switchboard new api --in screen -C ~/src/api -- your-agent --resume
   ```

2. **Abhängen, nie beenden.** Verlasse tmux mit `Ctrl-b d` und screen mit `Ctrl-a d`. Der Agent
   läuft weiter, auch wenn deine ssh-Verbindung abbricht, und du kannst jederzeit zu ihm
   zurückkehren.
3. **Arbeite von dem Rechner aus, auf dem die Agenten laufen.** Melde dich mit `ssh -t host` an und
   starte dort `switchboard` (oder `swb`). Damit auch die Übersicht Verbindungsabbrüche übersteht,
   starte sie in einem eigenen tmux-Fenster oder einer eigenen screen-Session.
4. **Hänge dich nur für echte Arbeit an.** Sieh in der Übersicht nach, wer dich braucht, beantworte
   einfache Dialoge und sende kurze Antworten. Hänge dich mit `enter` an, wenn du länger mit einem
   Agenten sprechen willst, und hänge dich ab, um zur Übersicht zurückzukehren.

### Was anders ist

| | tmux | GNU screen |
|---|---|---|
| Aufgelistet | jede Pane, in der ein Agent läuft; Shells und Editoren in anderen Panes bleiben draußen | jede Session, auch reine Shells |
| Name | der des Fensters, wenn du ihm einen gegeben hast, sonst der seines Verzeichnisses; ein zweiter Agent im Fenster heißt `NAME-2`; eine Pane, die du neben andere verschiebst, behält ihren Namen | der der Session |
| Umbenennen; Teams folgen | `tmux rename-window -t api gateway` | `screen -S api -X sessionname gateway` |
| `enter` | zeigt die Pane in einer eigenen Ansicht | `screen -x` |
| Zurück zur Übersicht | `Ctrl-b d`; läuft die Übersicht im selben tmux, die Taste, die tmux beim Anhängen anzeigt | `Ctrl-a d`; `Ctrl-a a d`, wenn die Übersicht in screen läuft |
| Andere, die angehängt sind | behalten ihr Fenster und dessen Größe, außer sie sehen dasselbe Fenster an | bekommen die Größe deines Terminals |
| Zeilen zum Zurückblättern | 2000, oder `history-limit` | 1000, wenn von Switchboard gestartet, sonst 100, oder `defscrollback` |
| Maus | tmux hat einen eigenen Schalter, `set -g mouse on` oder `off` | `M` in der Übersicht |
| Agent beendet | eine von Hand gestartete Pane bleibt als `exited` aufgelistet, bis sie sich schließt | die Session bleibt, bis ihre Shell endet |
| [Wiederherstellen nach einem Neustart](#wiederherstellen-nach-einem-neustart) | die Agenten, jeder in seiner alten tmux-Session | jede Session, auch reine Shells |
| [Für Gäste freigeben](#gäste) | nur die Pane des Agenten; Freigaben von vor 0.25.0 gelten nur für screen, bis du sie neu erteilst | die Session |
| Benötigt | 3.2 oder neuer; 3.0 geht, gibt aber allen die Größe des kleinsten Terminals | 4.09 oder neuer |

Alles andere ist bei beiden gleich: Status, Live-Bildschirm, Verlauf, Tippen, Dialoge beantworten,
Nachrichten, Aufwecken, Teams, Nutzungslimits, Benachrichtigungen, andere Hosts und das Neustarten
von Agenten an Ort und Stelle.

Die Liste zeigt, wo in tmux ein Agent ist, etwa `tmux work:2.1`, und folgt ihm, wenn du seine Pane
verschiebst. Endet der tmux-Server, von selbst oder mit dem Rechner, lassen sich seine Agenten
wiederherstellen, jeder in seiner alten tmux-Session. Ein Gast, der sich an einen Agenten in tmux
anhängt, sieht nur dessen Pane, nie deine anderen Fenster.

### Wo neue Agenten starten

`n` und `N` in der Übersicht beginnen mit tmux und danach mit dem, was du auf diesem Host zuletzt
benutzt hast; `up` und `down` wählen das andere. `switchboard new` nimmt das, worin es selbst läuft,
sonst screen, oder tmux, wo screen nicht installiert oder so alt ist wie das von macOS
mitgelieferte; `--in tmux` und `--in screen` wählen für einen Aufruf. Damit immer dasselbe zuerst
kommt, lege es in `~/.config/switchboard/config.toml` fest:

```toml
[start]
multiplexer = "tmux"
```

Welches du benutzt, ist dir überlassen. tmux ist verbreiteter und zeigt mehrere Panes nebeneinander.
Bei screen ist jede Session ein eigener Prozess, sodass eine, die abstürzt, keine andere mitreißt;
tmux hält alle in einem Server.

### herdr-core

Switchboard arbeitet auch mit [herdr-core](https://github.com/herdrdev/herdr-core), der Laufzeit
unter der Herdr-App. Die Agenten dort stehen in derselben Liste und können in denselben Teams sein.
Was für tmux gilt, gilt auch hier, bis auf Folgendes:

- **Agenten finden.** Ein Agent, der herdr-core seinen Status meldet, erscheint von selbst, ebenso
  einer, dessen Hooks oder Bildschirm Switchboard kennt. Nachsehen startet herdr-core nie.
- **Agenten starten.** `--in herdr-core`, `up` und `down` in der Übersicht oder `multiplexer =
  "herdr-core"`. Das startet herdr-core, falls es nicht läuft.
- **Zurück zur Übersicht** mit `Ctrl-\`. Gäste gehen mit `Ctrl-b d`.
- **Umbenennen.** herdr-core kann ein Terminal nicht umbenennen, deshalb steht der Name in einem
  Label: `herdr-core label t7 switchboard.name=gateway`.
- **Angehängt oder nicht.** herdr-core verrät es nicht, also steht es nicht in der Liste.
- **Wiederherstellen.** Switchboard startet die Agenten neu, und zwar im selben Terminal, wenn
  herdr-core es behalten hat (`--keep`).
- **Freigeben.** Freigaben aus der Zeit, bevor Switchboard herdr-core kannte, gelten dort erst, wenn
  du sie erneut erteilst.
- **Keine Wände im Inneren.** Jeder Agent in herdr-core kann mit dessen Befehl alle Terminals dort
  lesen und benutzen. Teams ändern daran nichts.

Die ältere Terminal-App, herdr 0.9, hat eigene Terminals. Switchboard zeigt sie nicht an.

### Tipps

- **Ein eigener tmux-Server.** Agenten auf einem anderen als dem Standardserver (`tmux -L` oder ein
  eigenes `TMUX_TMPDIR`) werden über ihre Hooks gefunden.
- **Agenten, die du neu startest.** `tmux respawn-pane` beginnt für Switchboard eine neue Session:
  Ungelesene Nachrichten der alten gehen verloren. `switchboard restart` behält sie.
- **Kopiermodus und synchronisierte Panes.** Switchboard weigert sich, in eine tmux-Pane im
  Kopiermodus zu tippen, wo der Text verloren ginge, und solange `synchronize-panes` eingeschaltet
  ist, wo er jede Pane des Fensters erreichen würde.
- **Fenster von screen.** Eine screen-Session kann mehrere Fenster haben. Agenten, die über Hooks
  berichten, melden auch ihr Fenster, und Switchboard liest dieses Fenster und tippt dort hinein.
  Ohne Hooks nimmt es Fenster 0; starte den Agenten also im ersten Fenster oder gib bei `peek`,
  `type` und `answer` `-w` an. In tmux hat jeder Agent einen eigenen Eintrag, da gibt es nichts zu
  wählen.
- **Die Übersicht in tmux oder screen.** Ihre eigene Session ist in screen mit `(here)` markiert und
  lässt sich nicht anhängen. In tmux wechselt `enter` zur Pane, statt ein tmux in ein anderes zu
  schachteln.
- **Scrollback.** `PgUp` in der Übersicht und `peek -n 0` zeigen ihn. Für mehr Zeilen setzt du `set
  -g history-limit 10000` in `~/.tmux.conf` oder `defscrollback 10000` in `~/.screenrc`; beides gilt
  für Fenster, die nach der Änderung geöffnet werden.
- **Mehrere Zuschauer.** Du kannst dich von mehreren Terminals gleichzeitig an denselben Agenten
  anhängen. Alle tippen in denselben Agenten.
- **Die Breite deines Terminals.** In tmux teilen sich alle, die dasselbe Fenster ansehen, seine
  Größe. In screen passt das Anhängen über Switchboard das Fenster an dein Terminal an, auch wenn
  irgendwo noch ein breiteres oder schmaleres angehängt ist; ein bloßes `screen -x` behält dann die
  alte Größe. Das andere Terminal bleibt angehängt und zeigt die neue Größe; drücke dort `Ctrl-a F`,
  um das Fenster wieder daran anzupassen.
- **Nach einem Update von vor 0.23.0** führst du `switchboard mcp install` noch einmal aus: Es
  reicht jetzt auch `TMUX` und `TMUX_PANE` durch, damit Agenten in tmux die Werkzeuge nutzen können.

## Switchboard und herdr

[herdr](https://herdr.dev) ist ein weiteres Open-Source-Werkzeug, um viele Coding-Agenten im
Terminal zu betreiben. Beide zeigen auf einen Blick, welcher Agent arbeitet, welcher fertig ist
und welcher auf dich wartet, und beide erreichen andere Rechner über ssh. Sie stehen auf
unterschiedlichen Fundamenten:

- **herdr ist ein eigener Terminal-Multiplexer**, neu um Agenten herum gebaut. Die Agenten laufen
  in seinen Panes, Tabs und Workspaces, ein Hintergrundserver hält sie am Laufen, wenn du dich
  abhängst, und du siehst mehrere Agenten live nebeneinander.
- **Switchboard ist eine Leitstelle auf dem, was du hast:** tmux, GNU screen und [herdr-core](#herdr-core). Die Agenten laufen in gewöhnlichen
  Panes und Sessions, auch in solchen, die du von Hand gestartet hast, und laufen ohne Switchboard
  weiter, das keinen Daemon betreibt. Du siehst dir jeweils einen Bildschirm an und hängst dich für
  echte Arbeit an.

| | herdr (Terminal-App) | Switchboard |
|---|---|---|
| Agenten laufen in | Panes von herdrs eigenem Server | deinen tmux-Panes, GNU-screen-Sessions und herdr-core-Terminals, auch bestehenden, gemischt in einer Liste |
| Wenn das Werkzeug weg ist | der herdr-Server hält sie; nach einem vollständigen Neustart des Servers kommt das Layout zurück, die Prozesse nicht | tmux, screen oder herdr-core hält sie; Switchboard hat keinen Server, der verloren gehen könnte |
| Mehrere Agenten gleichzeitig | gekachelte Panes, live nebeneinander | eine Liste mit Status und der Live-Bildschirm des ausgewählten Agenten |
| Status | der Prozess des Agenten und der untere Rand seines Bildschirms, per Erkennungsregeln für mehr als 20 Agenten; manche Agenten melden ihren Zustand selbst | Hooks von Claude Code, Codex, Gemini CLI, Qwen Code und GitHub Copilot CLI, der Benachrichtigungsbefehl von aider und `switchboard notify` für alles andere; Auslesen des Bildschirms als Fallback für Claude Code und Codex |
| Dialoge | in die Pane tippen oder Tasten über die Socket-API senden | vom Bildschirm gelesen und über die Beschriftung einer Auswahl beantwortet, aus der Übersicht oder auf der Kommandozeile, abgeglichen mit dem, was der Dialog angezeigt hat |
| Andere Rechner | `herdr machine add`, über SSH, mit einem herdr-Server auf jedem Rechner | `[[host]]` in der Konfiguration, über dein System-ssh mit `~/.ssh/config`; zwischen den Nutzungen läuft nichts auf dem Host |
| Zusammenarbeit von Agenten | eine Socket-API, über die Agenten Panes öffnen, andere Panes lesen, in sie tippen und aufeinander warten; ihre Dokumentation beschreibt keine Zugriffskontrolle zwischen Agenten | Nachrichten und Dateien über MCP-Tools; Teams legen fest, wer wen sehen und mit wem reden darf, untätige Agenten werden geweckt, mit Limits, einer Pause und einem Protokoll, auch über Hosts hinweg; Agenten tippen nie in die Terminals anderer |
| Andere Leute | mehrere Clients können sich an einen Server hängen; Gastzugang ist nicht beschrieben | [Gäste](#gäste) über Switchboards eigenen SSH-Server, mit Zusehen, Senden oder Anhängen pro Session und einem Audit-Log |
| Benachrichtigungen | innerhalb von herdr, im Terminal oder als Systembenachrichtigungen, mit Tönen | Terminal-Glocke, Desktop, ntfy-Push oder ein beliebiger Befehl |
| Plattformen | Linux, macOS, Windows | Linux, macOS und die BSDs, überall wo tmux oder GNU screen läuft |
| Lizenz | Apache-2.0 | Apache-2.0 |

herdr passt zu dir, wenn du eine neue, um Agenten herum gebaute Terminal-Arbeitsumgebung willst, mit
Panes nebeneinander und Erkennung für viele Agenten. Es kümmert sich um die Agenten in seinen
eigenen Panes; laut seiner Dokumentation schaut es nicht in tmux-Sessions hinein. Switchboard passt
zu dir, wenn deine Agenten in tmux oder screen leben, auf deinem Rechner oder auf Servern, und dort
bleiben sollen, und wenn du ihre Dialoge beantworten willst, ohne dich anzuhängen, andere Leute mit
begrenzten Rechten hereinlassen oder Agenten nach Regeln zusammenarbeiten lassen willst, die du
festlegst. Das [Wiki](https://github.com/jagottsicher/switchboard/wiki/switchboard-and-herdr)
enthält die Details.

Die Angaben zu herdr stammen aus seiner Dokumentation auf herdr.dev vom Dezember 2026 (Version
0.9.5) und beschreiben seine Terminal-App; herdr bietet außerdem eine separate native und mobile App
an. Sie können sich inzwischen geändert haben; Korrekturen sind als Issues willkommen.

### Was Switchboard dazugibt

Jedes dieser Werkzeuge kann etwas besser als Switchboard: herdr und die Desktop-Apps der Hersteller haben
Fenster nebeneinander, laufen unter Windows und bringen Apps fürs Handy mit. Switchboard ist für das da,
was dazwischen liegt:

- **Alle Orte in einer Liste.** tmux, GNU screen und herdr-core, auf allen deinen Rechnern.
- **Nachrichten zwischen Herstellern.** Seine eigenen anderen Sessions erreicht Claude Code selbst.
  Switchboard verbindet es auch mit Codex, Gemini CLI, Qwen Code und GitHub Copilot CLI, mit Dateien,
  einem Postfach und einem Protokoll.
- **Regeln zwischen Agenten.** Teams legen fest, wer wen sieht und wer mit wem redet.
- **Andere Leute, aber nur in einzelne Sessions.** [Gäste](#gäste) sehen zu, tippen oder hängen sich an,
  mehr nicht.
- **Dialoge nach Beschriftung beantwortet**, nachdem geprüft ist, dass noch derselbe Dialog offen ist.
- **Eine Warnung vor dem Merge**, wenn Agenten in verschiedenen Klonen dieselbe Datei ändern.

Innerhalb von herdr-core kann jeder Agent mit dessen eigenem Befehl alle Terminals benutzen. Teams von
Switchboard ändern daran nichts.

## Voraussetzungen

- Linux oder ein anderes unixartiges System
- tmux (3.2 oder neuer) oder GNU screen (getestet mit 4.09 und 5.0); eines von beiden genügt
- Optional: [herdr-core](https://github.com/herdrdev/herdr-core), erprobt mit 0.1.23
- Go 1.26 oder neuer, um aus dem Quellcode zu bauen
- Für andere Hosts: ssh-Zugang ohne Passwortabfrage, zum Beispiel mit einem Schlüssel in deinem
  ssh-agent

## Installation

### Paketmanager

Debian, Ubuntu und ihre Derivate (amd64, arm64, armhf) installieren Switchboard aus seinem
signierten apt-Repository:

```sh
curl -fsSL https://pkg.switchboard.jens-schendel.com/signing-key.asc | sudo gpg --dearmor -o /usr/share/keyrings/switchboard.gpg
echo "deb [signed-by=/usr/share/keyrings/switchboard.gpg] https://pkg.switchboard.jens-schendel.com/apt stable main" | sudo tee /etc/apt/sources.list.d/switchboard.list
sudo apt update
sudo apt install switchboard-tui
```

Fedora, RHEL und Abwandlungen davon nutzen das rpm-Repository:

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

openSUSE nutzt dasselbe Repository, braucht aber eine eigene Datei, weil dort drei Dinge anders
sind: zypper liest `/etc/zypp/repos.d/` und nicht `/etc/yum.repos.d/`; sein `gpgcheck=1` verlangt
zusätzlich eine Signatur des Repository-Index, die dieses Repository nicht mitbringt (dnf prüft
den Index von sich aus nicht, deshalb genügt sie im Block darüber); und openSUSE liefert ein
eigenes, unverwandtes Paket namens `switchboard` mit — die Einstellungs-App von elementary OS —
mit einer weit höheren Versionsnummer, weshalb `priority` dieses hier davor bewahrt, davon
überschrieben zu werden:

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

Jedes Paket wird weiterhin gegen den Signaturschlüssel geprüft — dafür steht `pkg_gpgcheck=1` —
und `zypper update` meldet dann „the following package update will NOT be installed: Switchboard“,
statt es durch das fremde Paket zu ersetzen.

Auf macOS und Linux installiert Homebrew es aus seinem Tap:

```sh
brew install jagottsicher/switchboard/switchboard
```

Die Pakete für apt und dnf bringen GNU screen mit, falls weder screen noch tmux da ist. Sie legen `switchboard` nach `/usr/bin`
(Homebrew: in sein eigenes `bin`) und fügen den Kurznamen `swb` hinzu. Updates kommen mit dem
üblichen `apt upgrade`, `dnf upgrade`, `zypper update` oder `brew upgrade`. Die `.deb`- und
`.rpm`-Dateien hängen außerdem an jedem Release.

Das Paket heißt `switchboard-tui` und nicht `switchboard`, weil ein unverwandtes Programm dieses
Namens — die Einstellungs-App von elementary OS — in vielen Distributionen mit einer weit höheren
Versionsnummer paketiert ist, auf die apt und zypper sonst verfallen. Geändert ist nur der
Paketname: das Programm heißt weiter `switchboard`, der Kurzname bleibt `swb`, und die Konfiguration
liegt weiter in `~/.config/switchboard/config.toml`. Eine Installation unter einem der alten Namen —
`switchboard` oder dem vorherigen `switchboard-ai-tui` — wird von `dnf upgrade` und `zypper update`
von selbst übernommen; apt braucht einmal `sudo apt install switchboard-tui`, weil es die Übernahme
erst ausführt, wenn das neue Paket tatsächlich angefasst wird.

### Release-Binaries

Jedes [Release](https://github.com/jagottsicher/switchboard/releases) enthält fertige Binaries für
Linux (amd64, arm64, ARMv7, ARMv6), macOS (amd64, arm64), FreeBSD (amd64, ARMv7), OpenBSD und
NetBSD (amd64, arm64). Lade das Archiv für deine Plattform herunter, prüfe es und lege das Binary
in ein Verzeichnis in deinem `PATH`:

```sh
sha256sum -c --ignore-missing checksums.txt
tar xzf switchboard_*_linux_amd64.tar.gz
install -m 0755 switchboard ~/.local/bin/
```

Zum Aktualisieren machst du dasselbe mit einem neueren Release.

### Aus dem Quellcode

```sh
go install github.com/jagottsicher/switchboard/cmd/switchboard@latest
```

Das Binary landet in `$(go env GOPATH)/bin`, meist `~/go/bin`. Stelle sicher, dass dieses
Verzeichnis in deinem `PATH` liegt. Um es woanders zu installieren, etwa in `~/.local/bin`, setze
`GOBIN`. Um statt des neuesten Releases den aktuellen Entwicklungsstand zu bekommen, verwende
`@develop`:

```sh
GOBIN=~/.local/bin go install github.com/jagottsicher/switchboard/cmd/switchboard@develop
```

Führe denselben Befehl erneut aus, um zu aktualisieren. `switchboard --version` zeigt, welche
Version du hast.

### Die Agenten einrichten

Mit der Installation ist es nicht getan. Ein Paket wird für den ganzen Rechner installiert, die
Hooks und das Statuszeilen-Kommando stehen aber in den Einstellungen jedes Benutzers. Deshalb
richtet jeder Benutzer sie einmal auf jedem Rechner ein, auf dem Agenten laufen:

```sh
switchboard hooks install                  # Claude Code
switchboard hooks install --agent codex    # Codex, if you use it
```

Der Befehl zeigt, was er ändern wird, fragt vorher und legt eine Sicherungskopie an. Ohne ihn
listet Switchboard deine Sessions weiterhin und liest den Status vom Bildschirm, aber:

- die Übersicht zeigt keine Nutzungslimits, denn die kommen vom Statuszeilen-Kommando,
- Agenten werden nicht geweckt, wenn eine Nachricht für sie eintrifft,
- `restore` kann nicht das genaue Gespräch fortsetzen und nimmt stattdessen das letzte im
  Verzeichnis,
- der Status ist ungenauer, zum Beispiel wird ein Berechtigungsdialog später bemerkt.

Für Claude Code setzt es außerdem `CLAUDE_CODE_DISABLE_MOUSE=1` im Abschnitt `env` von
`~/.claude/settings.json`, außer der Abschnitt nennt die Variable schon. Sonst schaltet Claude Code
das Maus-Tracking ein und immer wieder ein, und in screen kommt dann jede Mausbewegung als Text wie
`35;28;55M` beim Agenten an. Agenten, die Switchboard startet, bekommen die Variable ohnehin; die
Einstellung deckt die ab, die du selbst startest. `hooks uninstall` lässt sie stehen. Laufende
Agenten übernehmen sie, wenn du sie neu startest.

Führe ihn erneut aus, nachdem du Switchboard an einen anderen Pfad verschoben hast, und immer dann,
wenn diese Funktionen nicht mehr gehen: Die Hooks enthalten den absoluten Pfad des Binaries, und
ein Werkzeug, das die Einstellungsdatei neu schreibt, kann sie entfernen. `switchboard hooks print`
zeigt, was dort hineingehört. Für andere Hosts richtet `switchboard host install` die Hooks für
dich ein (siehe [Mehrere Hosts](#mehrere-hosts)).

### Kurzname `swb`

`swb` ist der Kurzname für Switchboard. Es ist dasselbe Programm: Jeder Befehl funktioniert unter
beiden Namen gleich, und die Hilfe zeigt den Namen, den du benutzt hast. Die apt- und rpm-Pakete
und Homebrew legen ihn an. Die Archive und `go install` tun das nicht; dort fügst du den Kurznamen
selbst hinzu, entweder als Link neben dem Binary oder als Shell-Alias:

```sh
ln -s switchboard "$(dirname "$(command -v switchboard)")/swb"  # works in scripts and over ssh
alias swb=switchboard                                        # interactive shells only
```

Der Link folgt dem Binary, sodass ein Update von Switchboard auch `swb` aktualisiert.

### Vervollständigung mit Tab

Tab vervollständigt die ganze Befehlszeile von `switchboard` und `swb` in bash, zsh und fish: Befehle
und Flags sowie die Werte, die es in diesem Moment gibt, jeweils mit einer kurzen Beschreibung.

- **Sessions** über den Namen, über die PID, sobald du eine Ziffer tippst, oder über einen Teil des
  Namens: `peek gate` findet `api-gateway`. Sessions, die auf dich warten, stehen vorn, und Sessions
  anderer Hosts erscheinen als `HOST:NAME`.
- **Was zum Rest der Zeile passt**: `team remove --from shop` bietet die Mitglieder dieses Teams an,
  `unshare api --from` die Gäste mit dieser Freigabe und `tell` die Agenten, denen diese Session
  schreiben darf.
- **Die Auswahl eines offenen Dialogs** nach `answer SESSION`, Nachrichten nach `--reply`, Chat-Räume,
  im Chat geteilte Dateien und Hosts aus deiner Konfiguration und aus `~/.ssh/config`.
- Wo nur du den Text kennst, sagt ein Hinweis, was erwartet wird. fish kann ihn nicht anzeigen.

Die Pakete und Homebrew installieren sie mit; öffne nach der Installation ein neues Terminal. Sonst
füge der Startdatei deiner Shell eine Zeile hinzu:

```sh
eval "$(switchboard completion bash)"       # ~/.bashrc
eval "$(switchboard completion zsh)"        # ~/.zshrc
switchboard completion fish | source        # ~/.config/fish/config.fish
```

Tab liest nur: Es ändert nichts und verbindet sich nie mit einem anderen Host. Die Sessions anderer
Hosts sind die, die die Übersicht oder `list --on HOST` zuletzt gesehen hat, außer es ist schon eine
ssh-Verbindung zu dem Host offen. `switchboard completion powershell` gibt ein Skript für PowerShell
aus, das weniger getestet ist.

### Konfigurationsdatei

Switchboard funktioniert ganz ohne Konfiguration. Die Einstellungen stehen in
`~/.config/switchboard/config.toml` (oder `$XDG_CONFIG_HOME/switchboard/config.toml`). Die
Übersicht legt diese Datei samt Verzeichnis beim ersten Start an, mit allen Einstellungen als
auskommentierte Beispiele; du entfernst also nur das `#` vor dem, was du brauchst. Eine vorhandene
Datei ändert sie nie. Die apt- und rpm-Pakete installieren dieselbe Datei als
`/usr/share/doc/switchboard-tui/config.example.toml`, und die Archive enthalten sie als
`config.example.toml`. Ein Paket kann die Datei nicht selbst anlegen, weil es für den ganzen Rechner
installiert wird und nicht für einen Benutzer.

## Schnellstart

Auf dem Rechner, auf dem deine Agenten laufen:

```sh
switchboard hooks install                                # agents report their status
switchboard new api -C ~/src/api -- your-agent --resume  # or use your existing sessions
switchboard                                              # open the overview
```

Hooks gibt es für Claude Code, Codex, Gemini CLI, Qwen Code und GitHub Copilot CLI; siehe
[Agentenstatus](#agentenstatus). Ohne Hooks erkennt Switchboard Claude Code und Codex trotzdem an
ihren Bildschirmen, und andere Agenten können über `switchboard notify` berichten.

## Interaktive Übersicht

Starte `switchboard` (oder `swb`) ohne Befehl, um die Übersicht zu öffnen. Der obere Teil listet die
Agenten in tmux und alle screen-Sessions dieses Rechners und der [konfigurierten
Hosts](#mehrere-hosts) auf, host-übergreifend gemischt, mit den Agenten, die auf Eingabe warten,
ganz oben, dann arbeitenden und untätigen, reine screen-Sessions zuletzt. Innerhalb dieser Gruppen
steht die zuletzt geänderte zuerst: bei einem Agenten, wann sich sein Status zuletzt geändert hat;
bei einer reinen Session, wann sich ihr Bildschirm zuletzt sichtbar geändert hat.
`overview.group_by_host` in der [Konfigurationsdatei](#konfigurationsdatei) sortiert stattdessen
nach Host, wie Switchboard es vor 0.12.1 tat; `switchboard list` folgt derselben Einstellung.

Hängt man sich von Hand an eine Session an, egal ob eine reine Shell oder ein Agent, an dem man
pausiert etwas anderes erledigt, und hängt sich wieder aus, kommt sie über gewöhnliche arbeitende
oder untätige Sessions zurück nach oben, aber nie über eine, die gerade auf dich wartet: Es ist
die eine Session, die so zuletzt benutzt wurde. Eine Session, die so irgendwann früher einmal
benutzt wurde, aber nicht mehr die zuletzt benutzte ist, reiht sich stattdessen bei den untätigen
Agenten ein, statt sich dauerhaft ganz oben zu stapeln oder ganz unten bei einer zu landen, an
die sich nie jemand angehängt hat. Ein Anhängen auf diese Weise innerhalb von Switchboard wird
immer sofort bemerkt; ein Anhängen außerhalb davon, etwa ein bloßes `screen -x`, wird nur
bemerkt, während gerade eine Übersicht oder `switchboard serve` diese Session abfragt, siehe
[Bekannte Einschränkungen](#bekannte-einschränkungen).

Der untere Teil zeigt den Bildschirm der ausgewählten Session mit seinen Farben und folgt ihm live.
Während du mit `PgUp` zurückblätterst, hält er an und zeigt weiter dieselben Zeilen, ohne Farben,
bis du wieder ganz nach unten blätterst oder `esc` drückst. Zeilen, die breiter als die Ansicht
sind, weil die Session zuletzt in einem breiteren Terminal lief, werden umbrochen. Die Titelzeile
der Ansicht zeigt außerdem die [Nutzungslimits](#nutzungslimits) des Kontos des ausgewählten
Agenten. Die Liste nimmt höchstens zwei Fünftel des Terminals ein und scrollt, wenn es mehr Sessions
gibt; der Rest bleibt für den Bildschirm frei. Die Übersicht aktualisiert sich alle zwei Sekunden.

| Taste | Aktion |
|---|---|
| `↑`/`↓`, `k`/`j`, `g`/`G` | Eine Session auswählen; `↑`/`↓` und `k`/`j` springen an den Enden auf die andere Seite |
| `tab`/`shift+tab` | Zum nächsten oder vorherigen Agenten springen, der auf dich wartet, auf jedem Host |
| `enter` | An die Pane oder Session anhängen; `Ctrl-b d` in tmux und `Ctrl-a d` in screen führen zurück zur Übersicht |
| `PgUp`/`PgDn` | Den Bildschirm der ausgewählten Session in ihren Scrollback zurück- und wieder vorblättern; `esc` kehrt zum Live-Bildschirm zurück |
| `s` | Eine Zeile tippen und mit Enter an die ausgewählte Session senden; eine leere Zeile sendet nur Enter. Solange der Agent einen Dialog zeigt, den Switchboard lesen kann (die von Claude Code und Codex), wird nichts gesendet, und das nächste `s` bietet die Zeile erneut an (`switchboard type` lehnt ebenfalls ab, außer mit `--force`) |
| `M` | Das Maus-Tracking der ausgewählten Session ausschalten oder wieder einschalten (siehe unten) |
| `h` | Statt des Bildschirms den Verlauf des ausgewählten Agenten zeigen, und zurück |
| `m` | Die Nachrichten zeigen, die die ausgewählte Session gesendet und empfangen hat, und zurück |
| `i` | Die dauerhaften Anweisungen für das Team der ausgewählten Session im Editor schreiben oder ändern (siehe [Team-Anweisungen](#team-anweisungen)) |
| `t` | Die Teams anzeigen und ändern: Mitglieder hinzufügen oder entfernen, ein Team anlegen, umbenennen, umfärben oder löschen (siehe [Teams in der Übersicht](#teams-in-der-übersicht)) |
| `c` | Den Chat der ausgewählten Session öffnen und darin schreiben, neben ihrem Bildschirm oder, bei einem schmalen Terminal, an seiner Stelle (siehe [Chat](#chat)) |
| `C` | Den Chat direkt mit einer Person öffnen; `tab` wählt die Person |
| `n` | Einen neuen Agenten starten: sein Verzeichnis eingeben, dann seinen Befehl wählen oder bearbeiten, und er startet auf dem Host einer bewusst ausgewählten Session, oder lokal, wenn keine bewusst ausgewählt wurde (etwa direkt nach einem Neustart, wenn nur wiederhergestellte entfernte Sessions in der Liste stehen); `tab` vervollständigt das Verzeichnis; `up` und `down` wählen tmux oder screen, danach den Befehl, und `ctrl+r` setzt ein Gespräch fort |
| `N` | Eine neue Session mit einer Login-Shell und ohne Agent starten, genauso wie mit `n` |
| `R` | Die Sessions wieder starten, die vor dem Neustart eines Hosts liefen, nachdem du mit `y` bestätigt hast; `f` vergisst sie stattdessen (siehe [Wiederherstellen nach einem Neustart](#wiederherstellen-nach-einem-neustart)) |
| `x` | Den gewählten Agenten nach Rückfrage in seiner Session neu starten, im selben Gespräch; `a` statt `y` nimmt alle untätigen Agenten des Hosts |
| `I` | Die Einladungen in Teams anderer Hosts lesen und beantworten; erscheint, solange eine wartet |
| `1`–`9` | Den Dialog eines wartenden Agenten mit dieser Auswahl beantworten, nachdem du ihre Beschriftung mit `y` bestätigt hast, oder mit `t`, um einen Text hinzuzufügen |
| `/` | Nach Session-Name, Status, Verzeichnis oder Meldung filtern; `esc` löscht den Filter |
| `a` | Nur Agenten oder alle Sessions zeigen |
| `r` | Sofort aktualisieren (die Tastenhilfe lässt das weg, die Übersicht aktualisiert sich von selbst) |
| `q` | Beenden |

Die Tastenhilfe zeigt `1-N answer`, wenn die ausgewählte Session in einem Dialog wartet, dessen
Auswahlmöglichkeiten gelesen werden konnten. Nach einer Ziffer liest Switchboard den Dialog erneut
und fragt zum Beispiel
`Answer 41207.billing-api with y, t adds text (other key cancels): 3 "No"`. Nur `y` sendet die
Auswahl. Unmittelbar vor dem Senden wird der Bildschirm noch einmal gelesen, und wenn er nicht mehr
denselben Dialog zeigt, wird nichts gesendet.

`t` fragt nach einem Text, der zur Auswahl gehört:

- Nach „No“ in einem Berechtigungsdialog sagt der Text dem Agenten, was er stattdessen tun soll.
  Switchboard sendet die Auswahl, wartet, bis der Agent seine leere Eingabezeile zeigt, und tippt
  den Text dann als nächsten Prompt. Steht noch nicht abgeschickter Text von dir in der
  Eingabezeile, wird der Text nicht getippt, damit beides nicht als ein einziger Prompt hinausgeht;
  Switchboard sagt dir das.
- „Type something.“ in einer Frage öffnet ein Textfeld im Dialog. Switchboard tippt den Text nur,
  wenn der Bildschirm dieselbe Frage mit der Markierung auf dieser Auswahl zeigt, und drückt Enter
  nur, wenn das Feld den Text so zeigt, wie er getippt wurde. Bei dieser Auswahl fragt auch `y`
  nach dem Text.

Text wird nie getippt, solange ein Dialog ihn als Auswahl verstehen könnte. Wird der Agent nicht
rechtzeitig bereit oder zeigt das Feld etwas anderes, hört Switchboard auf und sagt dir das; häng
dich an, um nachzusehen.

**Eine Datei hochladen.** Ein Pfad zu einer vorhandenen Datei — per Drag-and-Drop aufs Terminal
gezogen, aus der Zwischenablage eingefügt, oder einfach Teil der Zeile, die du mit `s` oder
`switchboard type` tippst — wird vor dem Senden in das Arbeitsverzeichnis der ausgewählten Session
hochgeladen, und der Pfad im Text wird durch den hochgeladenen ersetzt; ein Ablegen direkt auf der
Liste, ohne `s` zu öffnen, lädt sie sofort hoch, ohne dass etwas getippt oder gesendet wird. Das
funktioniert mit jeder Datei, nicht nur Bildern, egal welche Escapes oder Anführungszeichen dein
Terminal hinzufügt, und auch mit einem Windows-Pfad, der auf der Windows-Seite einer
WSL-Installation kopiert wurde (so, wie er in der Zwischenablage aussieht, mit oder ohne
Anführungszeichen: `"C:\Users\...\x.png"`). Eine am Ziel schon vorhandene Datei wird nie
überschrieben; ein schon vergebener Name bekommt eine Nummer. Die Fußzeile zeigt
„drop/paste a path to upload", wann immer das zutrifft. Hochgeladen wird immer nur zu einer
**entfernten** Session, erreicht über Switchboards eigene Verbindung zu diesem Host — der normale
Fall, wenn ein konfigurierter Host ausgewählt ist. Eine lokale Session hat schon einen gültigen
Pfad, dort wird also nichts hochgeladen; und eine Session, die du erreichst, indem du dich selbst
auf dem anderen Rechner einloggst und dort Switchboard startest, sieht nur dessen eigene Dateien,
nicht die der Maschine, von der du getippt oder abgelegt hast. Die hochgeladene Datei landet als
unversionierte Datei in einem git-Arbeitsverzeichnis; ein Agent, der dort später etwas wie
`git add -A` ausführt, kann sie versehentlich committen. Das gilt auch für einen Pfad, der auf dem
entfernten Host zufällig ebenfalls gültig ist — etwa dasselbe Repository, am selben Ort auf beiden
Rechnern ausgecheckt —: dann wird die lokale Kopie dorthin hochgeladen und die Nachricht zeigt auf
diese statt auf die, die dort schon liegt; `switchboard type --no-upload` tippt den Text genau
so, wie er ist, ohne einen Pfad umzuschreiben.

`h` schaltet den unteren Teil zwischen dem Bildschirm der ausgewählten Session und ihrem Verlauf
um, den auch `switchboard history` ausgibt:

```
14:02:11      working    1m32s  Read, Bash ×2, Edit
14:03:43      waiting      12s  Permission requested: Bash
14:03:55      working    2m10s  Bash, Edit
14:06:05      idle       4m06s+
```

Jede Zeile ist ein Zeitabschnitt in einem Status, mit seinem Beginn, seiner Dauer (`+`, solange er
andauert) und den Tools, die der Agent benutzt hat, oder dem, was er gefragt hat. Der Verlauf
stammt aus den Ereignissen, die die Hooks und `notify` melden; Änderungen ohne Hook-Ereignis, etwa
ein Abbruch mit Esc, sind daher nicht enthalten. Er umfasst die letzten 2000 Ereignisse der
Session; das Ereignisprotokoll wird entfernt, wenn die Session endet.

Ein Programm in einer Session kann das Maus-Tracking einschalten. screen merkt sich das für die Session und
schaltet es in deinem Terminal bei jedem Anhängen wieder ein. Beendet sich das Programm oder stürzt es ab,
ohne es auszuschalten, erscheint danach jede Mausbewegung dort als Text wie `35;28;55M`. `M` schaltet es von
außen aus, ohne dem Programm etwas zu schicken, und ein zweites `M` schaltet es wieder ein.
Claude Code schaltet das Maus-Tracking selbst ein und schaltet es, solange es läuft, immer wieder
ein, und screen 4 macht aus seinen Mausmeldungen solchen Text. Agenten, die Switchboard startet,
bekommen deshalb `CLAUDE_CODE_DISABLE_MOUSE=1`, außer der Befehl oder `-e` setzt die Variable
selbst. Bei einem anders gestarteten Agenten kann `M` das Tracking nicht dauerhaft ausschalten:
`switchboard hooks install` setzt die Variable in `~/.claude/settings.json` (siehe
[Die Agenten einrichten](#die-agenten-einrichten)), und der Agent übernimmt sie erst nach einem
Neustart. Schaltet `M` die Maus eines solchen Agenten aus, sagt die Statuszeile das dazu.

`n` und `N` schlagen das Verzeichnis vor, in dem die Übersicht gestartet wurde; auf einem anderen
Host das übergeordnete Verzeichnis des dort ausgewählten Agenten oder das Home-Verzeichnis. `tab`
vervollständigt das Verzeichnis auf diesem Host wie eine Shell: Es werden nur Verzeichnisse
angeboten, versteckte, wenn der Name mit einem Punkt beginnt, und wenn mehrere passen, listet ein
zweites `tab` sie auf. Die neue Session wird nach dem Verzeichnis und dem, was in ihr läuft,
benannt: dem Programm des Befehls bei einem Agenten, `sh` bei einer Shell. In `~/src/billing.api`
startet `n` die Session `billing-api-claude` und `N` die Session `billing-api-sh`; ein bereits
vergebener Name bekommt eine Nummer, wie in `billing-api-claude-2`. Eine Agenten-Session führt den
Befehl über die Login-Shell ihres Hosts aus. Das ist nicht ganz der `PATH` eines interaktiven
Terminals: Eine Login-Shell liest `/etc/profile` und `~/.profile` (oder `~/.bash_profile`), nicht
`~/.bashrc`. Switchboard ergänzt deshalb das Verzeichnis des Agenten, wenn es ihn im eigenen `PATH`
findet oder dort, wo Installer wie `npm` und `nvm` Programme ablegen. Endet der Agent, etwa mit `/exit`, endet die
Session nicht mit ihm: Sie fragt `Close this session? [y/N]`. `y` schließt sie; jede
andere Antwort, auch `Enter` oder `Ctrl-C`, hält sie mit einer Login-Shell im selben Verzeichnis
offen, und der Agent wird als `exited` angezeigt. Ist der Befehl fehlgeschlagen, zeigt die Session
zuerst den Exit-Status, sodass man das Problem gleich dort sieht und beheben kann, etwa mit einem absoluten Pfad in der
Konfiguration (siehe unten) oder indem `~/.profile` die `~/.bashrc` einliest.
`switchboard new` und `restore` starten ihre Sessions genauso. Das neue Fenster
bekommt die Größe des Terminals, in dem die Übersicht läuft, statt der 80×24, die screen einer
abgehängten Session gibt, damit es in der Übersicht vollständig zu sehen ist und das Terminal
ausfüllt, wenn du dich anhängst. `switchboard new` macht dasselbe, wenn es in einem Terminal läuft.
Die neue Session wird ausgewählt, sobald sie erscheint; würden „agents only“ (`a`) oder der
Filter sie ausblenden, schaltet die Übersicht beides ab und sagt das. `~` steht für das Home-Verzeichnis auf
diesem Host.

Während `n` oder `N` nach dem Verzeichnis fragt, wählst du mit `up` und `down` zwischen tmux und
screen, sofern beide installiert sind; was die Pfeile ändern, ist farbig. Anfangs ist es tmux,
später das, was du auf diesem Host zuletzt benutzt hast. Nach dem Verzeichnis fragt `n` nach dem
Befehl des Agenten. Hier wählst du mit `up` und `down` den Agenten, und `ctrl+r` wechselt zwischen
einem neuen und einem früheren Gespräch, etwa `claude` und `claude --resume`. Vor `enter` kannst du
die Zeile bearbeiten, um Flags anzuhängen oder Umgebungsvariablen voranzustellen. `esc` führt zurück
zum Verzeichnis. Der nächste Agent startet mit deiner letzten Wahl, und `ctrl+r` ist dann wieder
aus. Für andere Befehle legst du in der Konfigurationsdatei einen fest, oder mehrere als Profile,
jedes mit eigenen Flags und Umgebungsvariablen:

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

Danach folgen die anderen Agenten, die auf diesem Host installiert sind: Codex, Gemini CLI, Qwen
Code, GitHub Copilot CLI, opencode und aider. Sie stehen hinter deinen eigenen Befehlen, sofern
keiner davon denselben Agenten startet. `ctrl+r` geht bei allen außer opencode. Codex wird mit
`--no-daemon` angeboten: Seit Version 0.157 teilen sich seine Sessions sonst einen
Hintergrunddienst, der die Umgebung der Session behält, die ihn gestartet hat. Was die Hooks dieses
Dienstes melden, ignoriert Switchboard, weil es zu jeder seiner Sessions gehören kann, und richtet
sich nach dem Bildschirm. Mit `--no-daemon` fehlen der Session `codex agents` und die Fernsteuerung.

**Agenten über einen Proxy (proxied).** Ein solcher Agent ist Claude Code mit gesetztem
`ANTHROPIC_BASE_URL` und schickt seine Anfragen deshalb an eine andere Adresse: meist an den
headroom-Proxy, der den Kontext kürzt. Alle Profile mit `proxied = true` teilen sich eine Adresse:

```toml
[start]
proxy = "http://127.0.0.1:8787"   # the default
```

Wenn sich der Proxy ändert, drückst du `ctrl+p`, während `n` nach dem Befehl fragt, und gibst die neue
URL ein. `enter` setzt sie in die Befehlszeile ein und speichert sie als `proxy` in der
Konfigurationsdatei, also auch für die nächsten Agenten; ein Befehl ohne Proxy bekommt so einen.
Sobald `proxy` gesetzt ist, bietet `n` `claude` auch mit Proxy an, sofern du
keinen eigenen Befehl und keine eigenen Profile festgelegt hast. Ein Profil, das `ANTHROPIC_BASE_URL`
in seinem `env` setzt, behält seine eigene Adresse, und `ctrl+p` ändert sie nur für diesen einen
Start. Die Adresse gilt auf dem Host, auf dem der Agent läuft; `127.0.0.1` meint also diesen Host.
Bereits laufende Agenten behalten die Adresse, mit der sie gestartet wurden. Die Umgebungsvariablen
erreichen den Befehl über `env`; sie funktionieren deshalb mit jeder Login-Shell, auch auf entfernten
Hosts.

**Ein Proxy auf einem anderen Rechner.** Ist `proxy` keine Loopback-Adresse wie `127.0.0.1` oder
`localhost`, gilt er als [headroom](https://github.com/headroomlabs-ai/headroom)-Proxy mit Token
(`HEADROOM_PROXY_TOKEN` auf dem Server). Lege denselben Token auf jedem Rechner, auf dem Agenten
laufen, in `~/.config/headroom/proxy-token` ab, nur für dich lesbar:

```sh
mkdir -p ~/.config/headroom
(umask 077; cat > ~/.config/headroom/proxy-token)   # paste the token, enter, Ctrl-D
```

Switchboard startet dann mit jedem Agenten einen kleinen Weiterleiter auf der Loopback-Schnittstelle,
der nur so lange läuft wie der Agent. Er ergänzt den Token bei den Anfragen des Agenten und des
MCP-Servers von headroom; der Token steht deshalb nie in einer Befehlszeile, in der Umgebung des
Agenten oder in den Dateien von Switchboard. Ohne die Token-Datei startet kein Agent, und eine
Adresse, die nicht wie headroom antwortet, bekommt den Token nie. Mit `http://` gehen der Token und
die Anmeldung des Agenten unverschlüsselt durchs Netz: Nutze das nur in einem Netz, dem du vertraust,
sonst `https://` oder ein VPN wie WireGuard. Für jeden anderen Dienst, etwa DeepSeek oder ein Gateway,
setzt du statt `proxied` `ANTHROPIC_BASE_URL` im `env` eines Profils; er bekommt den Token nie.

**Codex und andere Proxys.** Jeder Agent bekommt die Adresse in der Variablen, die er liest: Claude Code
in `ANTHROPIC_BASE_URL`, Codex und Qwen Code in `OPENAI_BASE_URL` mit `/v1`, Gemini CLI in
`GOOGLE_GEMINI_BASE_URL`. Sobald `proxy` oder `codex_proxy` gesetzt ist, bietet `n` auch Codex mit Proxy
an, und `ctrl+p` ändert auf dessen Zeile nur seine eigene Adresse. Jeder andere Proxy und jedes Gateway
geht ebenfalls, auch wenn der Token in einem eigenen Header stehen muss:

```toml
[start]
proxy = "https://gateway.example.org"
codex_proxy = "https://gateway.example.org/openai/v1"    # default: proxy with /v1
proxy_token_header = "x-litellm-api-key"                 # default: the one of headroom
proxy_token_file = "~/.config/switchboard/proxy-token"   # default: ~/.config/headroom/proxy-token
```

Mit `proxy_token_header` schickt Switchboard den Token an deine Adresse, ohne zu prüfen, ob dort headroom
antwortet, auch auf diesem Rechner. Codex selbst ignoriert `OPENAI_BASE_URL`; Switchboard liest die
Variable aus der Befehlszeile und reicht sie in einem Profil von Codex weiter, das es am Ende der Session
entfernt (ab Codex 0.134). Was du in einer solchen Session änderst, etwa das Modell, bleibt in dem Profil,
mit dem du gestartet hast, oder in `~/.codex/switchboard.config.toml`. Die Anmeldung von Codex geht an
diese Adresse; nutze also nur einen Proxy, dem du vertraust. Für aider, opencode und GitHub Copilot CLI,
die viele Dienste kennen, setzt du deren eigene Variablen im `env` eines Profils. Gemini CLI folgt der
Adresse nur mit API-Schlüssel, nicht mit Google-Anmeldung, und was `/auth` in Qwen Code gespeichert hat,
geht der Variablen vor. Die Token-Einstellungen gelten auf dem Rechner, auf dem der Agent läuft, und ein
Token gilt für beide Adressen. Ein Gateway, das in der
Konfiguration von Codex als Anbieter eingerichtet ist, braucht hier nichts: Starte es mit
`codex --profile NAME`.

**Farben.** Eine hardcopy von screen enthält nur Text. Um einen Bildschirm mit seinen Farben zu
zeigen, hängt Switchboard kurz ein unsichtbares Display an die Session: screen zeichnet das
Fenster dafür, Switchboard zeichnet das auf, hängt sich wieder ab und zeigt das Ergebnis. Das
Display bekommt genau die Größe des Fensters, sodass der Agent keine Größenänderung bemerkt; die
Session erscheint für den Bruchteil einer Sekunde als angehängt. Klappt das nicht, zeigt die
Übersicht nur den Text. Zum Abschalten:

```toml
[overview]
colors = false
```

Über ssh startest du die Übersicht mit `ssh -t host switchboard`; ohne Terminal beendet sie sich
mit einem Fehler. Ein an ssh übergebener Befehl läuft ohne deine interaktive Shell-Einrichtung,
daher greifen dort keine Aliase, und das Binary muss im `PATH` einer nicht interaktiven Shell
liegen, oder du rufst es mit vollem Pfad auf.

### Git

Liegt das Verzeichnis einer Session in einem git-Repository, zeigt die Spalte `GIT` dessen Zustand,
zum Beispiel `feature/rounding ↑2 ~3 !1`:

| Zeichen | Bedeutung |
|---|---|
| branch | der ausgecheckte Branch, oder `@` und der Commit bei losgelöstem HEAD |
| `↑2` `↓1` | Commits vor und hinter dem Upstream-Branch |
| `+1` `~3` `=1` `?2` | gestagte, geänderte, nicht zusammengeführte und unversionierte Pfade |
| `!1` | Dateien, die ein Agent in einem anderen Clone desselben Repositorys ebenfalls geändert hat |
| `git?` | git hat nicht innerhalb von zwei Sekunden geantwortet |

Das Verzeichnis ist das, das der Agent über seine Hooks gemeldet hat, sonst das, das Switchboard
zuletzt für die Session gesehen hat. Die Titelzeile der ausgewählten Session nennt den anderen
Agenten und die Dateien, zum Beispiel `! Money.java also changed in payment-gateway`, und zeigt den
Upstream, wenn er nicht der gleichnamige Branch auf `origin` ist. Geänderte Dateien sind die, die
sich vom Upstream unterscheiden: nicht committete und die in Commits, die noch nicht gepusht sind.
Clones gelten als dasselbe Repository, wenn ihre `origin`-URLs übereinstimmen, egal ob für ssh oder
https geschrieben; ohne `origin` zählen nur Worktrees eines Repositorys auf demselben Rechner. Zwei
Agenten im selben Arbeitsverzeichnis werden nicht verglichen, da sie ihre Änderungen ohnehin teilen.

Switchboard liest git höchstens alle zehn Sekunden pro Verzeichnis, führt nie ein fetch aus und
nimmt nie die Index-Sperre, sodass es den Agenten nicht in die Quere kommt. Die Spalte entfällt,
wenn das Terminal dafür zu schmal ist. `switchboard list` zeigt denselben Zustand in einer Spalte
`GIT`, und `list --json` enthält ihn vollständig. Gäste sehen den Branch und die Zähler, aber nicht,
welche Dateien sich geändert haben oder wo das Repository liegt.

## Befehle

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

`SESSION` ist die vollständige screen-ID (`12345.name`), die PID oder ein eindeutiger
Session-Name. Für eine Session auf einem konfigurierten Host stellst du den Hostnamen voran:
`HOST:SESSION`. `peek`, `type` und `answer` verwenden das Fenster, das ein Agent gemeldet hat,
sofern nicht `-w` angegeben ist.

`answer` ohne Auswahl gibt die Frage und die Auswahlmöglichkeiten des Dialogs aus. Mit einer
Auswahl wählt es die Auswahl mit genau dieser Beschriftung, ohne Rücksicht auf Groß- und
Kleinschreibung, und sendet ihre Ziffer ohne Enter. Nummern werden nicht akzeptiert: Der Agent
reagiert sofort auf eine Ziffer, und die Nummern unterscheiden sich von Dialog zu Dialog. Eine
Beschriftung, die nicht angeboten wird, sendet nichts. Die Auswahl geht an den Dialog, der in
diesem Moment offen ist, und das kann ein neuerer sein als der, den du aufgelistet hast; die
Ausgabe nennt seine Frage. `--text` fügt einen Text hinzu, wie `t` in der Übersicht, zum Beispiel
`switchboard answer api No --text "Run the tests first"`.

`list` sortiert Sessions, die Aufmerksamkeit brauchen, nach oben. Der Status eines Agenten ist
einer der folgenden:

| Status | Bedeutung |
|---|---|
| `waiting` | Der Agent braucht eine Eingabe oder eine Entscheidung über eine Berechtigung. |
| `working` | Der Agent ist beschäftigt. |
| `idle` | Der Agent hat seinen Durchlauf beendet. |
| `exited` | Die Agenten-Session ist beendet. |
| `unknown` | Die Session ist als Agent markiert, aber es wurde noch nichts gemeldet, oder eines ihrer Menüs ist offen. |

Die Befehle enden mit einem dieser Exit-Status, damit Skripte die Fälle unterscheiden können:

| Status | Bedeutung |
|---|---|
| `0` | Alles hat funktioniert. |
| `1` | Der Befehl ist fehlgeschlagen. |
| `2` | Falsche Argumente oder Flags. |
| `3` | Ein Host war nicht erreichbar. |
| `4` | Ein Teil der Arbeit wurde erledigt, der Rest ist fehlgeschlagen, wie die Meldungen auf stderr sagen; zum Beispiel hat `list --all` die Hosts ausgegeben, die geantwortet haben, oder `tell --team` hat nur einige Mitglieder erreicht. |

Die Befehle, die Agenten aufrufen, `hook`, `statusline` und `mcp`, behalten ihre eigenen Status, weil ein Agent
einige davon als Entscheidung liest.

## Agentenstatus

Switchboard kombiniert drei Quellen: Hooks, die der Agent bei seinen Ereignissen ausführt,
Meldungen, die mit `switchboard notify` gesendet werden, und den sichtbaren Bildschirm jeder
Session.

### Hooks

Jeder Hook ruft `switchboard hook` auf, das das Ereignis für die tmux-Pane oder screen-Session
speichert, in der er läuft (ermittelt aus `$TMUX` und `$TMUX_PANE` oder `$STY` und `$WINDOW`). Der
Hook gibt nur die [Anweisungen der Teams dieser Session](#team-anweisungen) aus, endet immer mit
Status 0 und wartet nicht auf tmux oder screen, sodass er den Agenten weder blockieren noch bremsen
kann. Probleme werden in `hook.log` im State-Verzeichnis protokolliert
(`$XDG_STATE_HOME/switchboard`, standardmäßig `~/.local/state/switchboard`).

Hooks gibt es für Claude Code, Codex, Gemini CLI, Qwen Code und GitHub Copilot CLI, und aider
berichtet über seinen Benachrichtigungsbefehl (siehe [Andere Agenten](#andere-agenten)). Für Claude Code führst du das
auf jedem Rechner aus, auf dem deine Agenten laufen:

```sh
switchboard hooks install
```

Es zeigt, was es ändern wird, fragt nach einer Bestätigung, legt eine Sicherung an und führt die
Hooks in die Benutzereinstellungen ein (`~/.claude/settings.json` oder
`$CLAUDE_CONFIG_DIR/settings.json`). Vorhandene Hooks und Einstellungen bleiben, wie sie sind; ein
erneuter Aufruf ersetzt ältere Switchboard-Einträge, statt Duplikate anzulegen. Ändern sich die
Einstellungen, während es fragt, etwa weil der Agent sie geschrieben hat, schreibt es nichts und
bittet dich, es erneut auszuführen. `--command` legt einen anderen Hook-Befehl fest; er muss
`switchboard` oder `swb` mit dem Argument `hook` ausführen, damit spätere Aufrufe die Einträge
wiedererkennen. Mit `switchboard hooks print` siehst du die Einstellungen, ohne etwas zu ändern,
und mit `switchboard hooks uninstall` entfernst du sie. Laufende Agenten übernehmen die Änderung
meist von selbst; andernfalls starte sie neu.

### Andere Agenten

`--agent` wählt einen anderen Agenten für `hooks print`, `hooks install` und `hooks uninstall`:

| Agent | Befehl | Wohin die Hooks kommen | Was er meldet |
|---|---|---|---|
| Codex | `switchboard hooks install --agent codex` | `~/.codex/hooks.json` (oder `$CODEX_HOME/hooks.json`) | working, waiting auf Freigabe, idle nach einem Durchlauf oder einem Abbruch, exited |
| Gemini CLI | `switchboard hooks install --agent gemini` | `~/.gemini/settings.json` | working, waiting auf Freigabe (seine `ToolPermission`-Benachrichtigung), idle nach einem Durchlauf, exited |
| Qwen Code | `switchboard hooks install --agent qwen` | `~/.qwen/settings.json` | working, waiting auf Freigabe, idle nach einem Durchlauf, exited, Fehler |
| GitHub Copilot CLI | `switchboard hooks install --agent copilot` | eine eigene Datei, `~/.copilot/hooks/switchboard.json` (oder unter `$COPILOT_HOME`) | working, waiting auf Freigabe, idle nach einem Durchlauf, exited, Fehler |
| aider | `switchboard hooks print --agent aider` | zwei Zeilen für `~/.aider.conf.yml`, die du selbst einträgst | idle, wenn er auf deine Eingabe wartet |

Codex führt neue oder geänderte Hooks erst aus, wenn du ihnen vertraust: Es fragt beim nächsten Start,
oder du öffnest `/hooks` in Codex. Das ist jedes Mal wieder nötig, wenn `hooks install` sie geändert hat,
etwa nach einem Update von Switchboard. Sie melden nur aus Sessions, die mit `--no-daemon` laufen, so wie
`n` sie startet. Damit Codex auch von Hand so startet, beende alle seine Sessions und führe
`codex features disable daemon_auto_start && codex app-server daemon stop` aus.
Ein Agent, den ein anderer Agent startet, etwa mit `codex exec`, meldet nicht für dessen Session.
Vertrauen, das du in einer Session hinter einem Proxy gibst, gilt nur für solche Sessions; in jeder
anderen gegeben, gilt es für alle. Codex führt seine Hooks über `$SHELL -lc` aus;
dein Login-Profil darf also nichts ausgeben und sollte schnell starten. aider hat keine Hooks, nur
einen Befehl, den es ausführt, wenn es auf Eingabe wartet; Switchboard erfährt daher nur, dass es
idle ist; es sieht weder, dass aider arbeitet, noch, dass es um Bestätigung bittet. Codex meldet
außerdem seine Nutzungslimits (siehe [Nutzungslimits](#nutzungslimits)). Die Statuserkennung am
Bildschirm und das Beantworten von Dialogen über die Beschriftung funktionieren mit Claude Code und
Codex; bei den anderen Agenten hängst du dich an oder verwendest `type`. Codex wurde mit Version
0.180 im laufenden Betrieb ausprobiert. Die Integration mit Gemini CLI, Qwen Code, GitHub Copilot
CLI und aider folgt deren Dokumentation und wurde noch nicht mit jedem von ihnen im laufenden
Betrieb ausprobiert.

Agenten, die andere Modelle über Claude Code nutzen, brauchen nichts weiter. DeepSeek zum Beispiel
dokumentiert, wie man seine Modelle in Claude Code betreibt, indem man `ANTHROPIC_BASE_URL` und
`ANTHROPIC_AUTH_TOKEN` setzt; so gestartet ist der Agent Claude Code und meldet sich wie jeder
andere über dessen Hooks. Gib die Variablen mit `-e` nur dieser einen Session mit, statt sie in die
Benutzereinstellungen zu schreiben, was jede Session ändern würde:

```sh
switchboard new ds -C ~/src/api -e ANTHROPIC_BASE_URL=https://api.deepseek.com/anthropic \
  -e ANTHROPIC_AUTH_TOKEN="$DEEPSEEK_API_KEY" -- claude
```

Eine solche Session zeigt keine Nutzungslimits, weil Claude Code sie nur für Abo-Konten meldet.

### Nutzungslimits

`hooks install` macht außerdem `switchboard statusline` zum Statuszeilenbefehl des Agenten. Der
Agent führt ihn aus, sobald seine Statuszeile neu gezeichnet wird, und übergibt ihm die Auslastung
der Nutzungslimits des Kontos: das Fünf-Stunden-Fenster und das Wochenfenster, in Prozent, jeweils
mit dem Zeitpunkt, zu dem es zurückgesetzt wird. Switchboard speichert sie für die Session, und die
Übersicht zeigt sie in der Titelzeile der Session-Ansicht als fünf Zellen breiten Balken mit dem
Prozentwert dahinter, zum Beispiel `· 5h ██▏ 42% · 7d ████▏ 83%`. Jeder volle Block steht für 20 %,
und ein Teilblock zeigt den Rest auf ein Achtel einer Zelle genau, abgerundet, sodass ein Balken nie
mehr zeigt, als verbraucht ist. Ab 80 % wird ein Balken orange angezeigt, ab 90 % rot. Ein Fenster,
das seit der Meldung des Agenten zurückgesetzt wurde, wird weggelassen.

Hast du bereits einen Statuszeilenbefehl, läuft er weiter: Switchboard führt ihn mit derselben
Eingabe aus und reicht seine Ausgabe durch, und `hooks uninstall` stellt ihn wieder her. Ohne
einen bleibt die Statuszeile des Agenten leer.

Der Agent meldet die Limits nur für Abo-Konten, nicht für API-Schlüssel, und erst nach seiner
ersten Antwort in einer Session. Eine `statusLine` in den eigenen Einstellungen eines Projekts hat
Vorrang vor den Benutzereinstellungen, die `hooks install` ändert.

Die Limits gehören zum Konto, nicht zur Session. Switchboard bewahrt die letzte Meldung jedes
Kontos in `accounts/` im State-Verzeichnis auf, und jede Session dieses Kontos zeigt sie, auch eine,
die seit Stunden untätig ist. Ein Konto ist das Konfigurationsverzeichnis des Agenten auf einem
Host: `$CLAUDE_CONFIG_DIR` oder `~/.claude`. Ein Agent erfährt neue Werte nur aus seinen eigenen
Anfragen; Switchboard fragt sie also nicht ab und verbraucht keine Tokens. Hat seit mehr als zehn
Minuten keine Session des Kontos gearbeitet, sagt die Titelzeile, wie alt die Werte sind, zum
Beispiel `· 2h old`.

Codex hat keinen Statuszeilenbefehl, schreibt aber die Limits des Kontos nach jeder Antwort in sein
Session-Log. Die Codex-Hooks lesen das Ende dieses Logs und speichern die Limits für das Konto
`$CODEX_HOME` oder `~/.codex`. Jeder andere Agent und jedes Skript meldet seine Limits mit
`notify`:

```sh
switchboard notify --account myagent --limit 5h=42 --limit 7d=83@1764500000
```

`--limit` nimmt das Fenster, den Prozentwert und optional den Zeitpunkt des Zurücksetzens als
Unix-Zeit oder RFC 3339. Ohne `--account` gelten die Limits nur für die Session selbst.

### notify

Andere Agenten und Skripte melden ihren Status mit `switchboard notify`, ausgeführt innerhalb ihrer
Pane oder Session:

```sh
switchboard notify --status waiting "Need a decision on the schema"
switchboard notify --status idle "Build finished"
```

### Status vom Bildschirm

`list` und die Übersicht lesen außerdem den sichtbaren Bildschirm jeder Session und erkennen die
Bildschirme von Claude Code und Codex: working (die Fußzeile bietet an, mit Esc abzubrechen),
waiting (ein Berechtigungs-, Frage- oder Vertrauensdialog) und idle (die Eingabezeile). Bei einem
wartenden Agenten wird die Frage des Dialogs zur Meldung.

Das deckt ab, was Hooks nicht melden können: Nach einem Abbruch mit Esc oder einer verweigerten
Berechtigung sendet der Agent kein weiteres Ereignis, aber der Bildschirm zeigt wieder die
Eingabezeile. Es findet auch Agenten in Sessions, die keine Hooks haben und nicht mit
`switchboard new` gestartet wurden. Solange eines der Menüs des Agenten offen ist, etwa `/config`
oder `/model`, ist der Status unbekannt, weil sich diese Menüs öffnen lassen, während der Agent
arbeitet.

Ein Hook-Ereignis, das weniger als fünf Sekunden alt ist, hat Vorrang vor dem Bildschirm, weil der
Bildschirm hinterherhinkt; danach gewinnt ein erkannter Bildschirm. Wird der Bildschirm nicht
erkannt, bleibt der Status aus Hooks und `notify` bestehen. Die Erkennung nutzt nur reinen Text in
den unteren Zeilen und wurde mit Claude Code 2.1 und Codex 0.180 getestet; andere Versionen brauchen
möglicherweise Anpassungen.

## Wiederherstellen nach einem Neustart

Sessions in tmux und screen enden, wenn der Rechner neu startet, die in tmux auch, wenn dessen
Server endet. Switchboard merkt sich die Agenten in tmux und alle screen-Sessions jedes Hosts,
sobald es sie auflistet: in der Übersicht, mit `list` oder für eine Übersicht auf einem anderen
Rechner. Auch die Hooks eines Agenten halten seinen Eintrag aktuell. Für jede Session speichert
Switchboard den Namen, das Verzeichnis und das, was in ihrem Hauptfenster läuft, ausgelesen aus den
Prozessen der Session: ein Befehl, der dort direkt läuft, oder der Job im Vordergrund der Shell im
Fenster. Das funktioniert gleich für Sessions, die Switchboard gestartet hat, und für solche, die
von Hand gestartet wurden.

Stellt Switchboard fest, dass der Rechner oder der tmux-Server seitdem neu gestartet wurde, werden
die fehlenden Sessions wiederherstellbar. Eine Session, die endet, während der Rechner weiterläuft,
wurde mit Absicht beendet und wird vergessen, und eine, deren Name wieder läuft, ist zurück; Namen,
die screen standardmäßig vergibt, etwa `pts-0.host`, zählen nicht, weil der nächste screen auf
diesem Terminal denselben Namen bekommt. Die Übersicht bietet dann in ihrer Tastenhilfe `R restore
N` an; auf der Kommandozeile macht `switchboard restore` dasselbe:

```sh
switchboard restore -n                 # show what would be started
switchboard restore                    # start all of them
switchboard restore api-claude         # start one
switchboard restore --all              # on this machine and all configured hosts
switchboard restore --forget           # forget them instead
```

Jede Session bekommt ihren alten Namen und ihr altes Verzeichnis, und ein Agent aus tmux seine alte
tmux-Session. Bei einem Namen, den screen für eine neue Session nicht annimmt, etwa `pts-0.host`,
werden die Punkte ersetzt: `pts-0-host`. Sessions ohne Agent starten zuerst, damit ein Proxy oder
Server, den die Agenten nutzen, vor ihnen läuft:

- Ein Agent setzt seine Unterhaltung fort. Claude Code startet mit `--resume` und der Session-ID,
  die seine Hooks gemeldet haben, oder mit `--continue`, wenn es keine gibt. Codex startet mit
  `codex resume` und seiner Session-ID oder mit `codex resume --last`, jeweils mit `-C .`, damit
  es nicht nach dem Verzeichnis fragt. Qwen Code startet wie Claude Code, GitHub Copilot CLI mit
  `--resume=` und der Session-ID oder mit `--continue`. Ein Prompt, mit dem der Agent gestartet
  wurde, wird weggelassen, damit er seine erste Aufgabe nicht noch einmal bekommt.
  Andere Agenten starten mit ihrem Befehl, wie er war.
- Jede andere Session bekommt eine Login-Shell, in die der Befehl, der in ihr lief, mit Enter
  getippt wird, damit er wie vorher läuft und die Shell bleibt, wenn er endet. Eine Session, in der
  nur eine Shell lief, bekommt die Shell. Gibt es das alte Verzeichnis nicht mehr, startet die
  Session im Home-Verzeichnis, und der Befehl wird ohne Enter getippt, damit du ihn erst prüfen
  kannst. Dasselbe passiert, wo es kein `/proc` gibt, wie unter macOS: `ps` zeigt die Argumente
  eines Befehls ohne ihre Anführungszeichen, daher kann die Zeile von der abweichen, die lief.

Ein Agent, der aus der Übersicht oder mit `new` gestartet wurde, wird mit genau der Befehlszeile
neu gestartet, mit der er gestartet wurde, einschließlich seiner Umgebungsvariablen. Bei einer
anders gestarteten Session sieht Switchboard nur die Befehlszeile des Prozesses; Variablen, die vor
den Befehl gesetzt wurden, gehören nicht dazu.

### Agenten neu starten

Nach einem Update eines Agenten oder von Switchboard nutzen die laufenden Agenten noch die alte
Version. `x` in der Übersicht und `switchboard restart` starten sie an Ort und Stelle neu:

```sh
switchboard restart api-claude       # ends the agent and starts it again, after asking
switchboard restart --all -n         # show for every agent how it would be started
switchboard restart --all            # every idle agent of this machine, one after the other
switchboard restart --on agents      # every idle agent of a configured host
```

Der Agent behält seine Session, seine Teams und seine Nachrichten und setzt sein aktuelles Gespräch
fort. Er bekommt die Argumente, Umgebungsvariablen, den Proxy und das Verzeichnis, mit denen er
gestartet wurde, auch wenn du ihn von Hand gestartet hast, und Claude Code den angezeigten
Berechtigungsmodus. Was nur im Agenten selbst eingestellt wurde, etwa das Modell oder die
Berechtigungen von Codex, kann wieder auf dem Standard stehen.

Agenten, die arbeiten, auf eine Antwort warten, etwas im Hintergrund ausführen oder nicht
abgeschickten Text in der Eingabezeile haben, bleiben unberührt; `--force` startet auch sie neu. Nie
neu gestartet wird der Agent, aus dem Switchboard aufgerufen wurde, einer mit unbekanntem Gespräch
und einer, der ohne Shell läuft, weil sich seine Session schließen würde. Auf macOS und den BSDs
geht das nur mit Agenten, die Switchboard gestartet hat: Das System verrät nicht, wie die anderen
gestartet wurden.

Hast du das Gespräch von Claude Code in den Hintergrund geschickt, hat der Agent in der Session noch
dessen älteren Stand. Solange der Hintergrundauftrag läuft, bleibt er unberührt, auch mit `--force`.
Beende den Auftrag mit dem angezeigten Befehl `claude stop`, dann setzt der Neustart das neuere
Gespräch fort.

## Benachrichtigungen

Switchboard kann dich benachrichtigen, wenn ein Agent anfängt, auf dich zu warten, oder wenn er
seinen Durchlauf beendet hat. Es gibt keine Benachrichtigungen, bis du sie im Abschnitt `[notify]`
von `~/.config/switchboard/config.toml` einrichtest:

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

- **Woher Benachrichtigungen kommen.** ntfy, `desktop` und `command` werden von den Hooks auf dem
  Rechner gesendet, auf dem der Agent läuft; richte sie also dort ein. Sie funktionieren
  unabhängig davon, ob die Übersicht offen ist. `bell` gehört zur Übersicht und läutet für Agenten
  auf allen Hosts, die sie zeigt.
- **Die Verzögerung.** Eine Benachrichtigung wird nur gesendet, wenn der Agent nach der
  Verzögerung immer noch wartet oder fertig ist. Ein Dialog, den du sofort beantwortest, löst
  keine Benachrichtigung aus, und ebenso wenig ein Durchlauf, nach dem du sofort den nächsten
  Prompt tippst. Vor dem Senden liest Switchboard außerdem den Bildschirm, weil Esc in einem Dialog
  kein Hook-Ereignis sendet. Die Glocke läutet sofort.
- **Wann ein Agent fertig ist.** „done“ bedeutet, dass der Agent das Ende seines Durchlaufs
  gemeldet hat, über seine Hooks oder mit `switchboard notify --status idle`.
  `switchboard notify --status waiting` löst ebenfalls eine Benachrichtigung aus.
- **ntfy** ist der Weg, überall erreichbar zu sein: Wähle einen Topic-Namen, den niemand erraten
  kann, abonniere ihn in der ntfy-App oder auf der Webseite und trage seine URL in `ntfy` ein. Ein
  eigener Server funktioniert genauso.
- **command** bekommt die Benachrichtigung in Umgebungsvariablen: `SWITCHBOARD_KIND` (`waiting`
  oder `done`), `SWITCHBOARD_TITLE`, `SWITCHBOARD_MESSAGE`, `SWITCHBOARD_SESSION`,
  `SWITCHBOARD_HOST` und `SWITCHBOARD_DIR`.
- `switchboard notifications test` sendet eine Testbenachrichtigung an jeden Kanal und meldet, was
  fehlgeschlagen ist. Probleme mit echten Benachrichtigungen landen in `hook.log` im
  State-Verzeichnis.

Unter WSL funktioniert `desktop` nicht, weil es dort keinen Benachrichtigungsdienst gibt; nutze
dort ntfy. Ein älteres Switchboard lehnt eine Konfigurationsdatei mit Einstellungen ab, die es
nicht kennt; aktualisiere Switchboard auf einem Rechner also, bevor du `[notify]` zu seiner
Konfiguration hinzufügst.

## Mehrere Hosts

Switchboard kann die Sessions anderer Rechner, die du per ssh erreichst, anzeigen und steuern.
Trage sie in `~/.config/switchboard/config.toml` (oder `$XDG_CONFIG_HOME/switchboard/config.toml`)
ein:

```toml
[[host]]
name = "agents"                     # name in switchboard, as in agents:SESSION
ssh = "agents.example.org"          # host alias for ssh, e.g. "pi@192.168.1.50"; defaults to name
binary = "~/.local/bin/switchboard" # switchboard on that machine; defaults to switchboard
```

Am schnellsten richtest du einen Host mit einem Befehl auf deinem Rechner ein:

```sh
switchboard host install agents
```

Der Befehl liest die Plattform des Hosts mit `uname -sm` über ssh aus. Ist sie dieselbe wie deine, kopiert
er dein Switchboard dorthin; andernfalls lädt er das Release derselben Version für diese Plattform
herunter und prüft es gegen die Prüfsummen des Releases. Das Binary landet unter dem
`binary`-Pfad des Hosts oder in `~/.local/bin/switchboard`. Danach führt er dort
`switchboard hooks install` aus, das fragt, bevor es etwas ändert (`--yes` überspringt die Frage,
`--no-hooks` die Hooks). Der Host kann auch ein beliebiger ssh-Host-Alias sein, der noch nicht in
der Konfiguration steht; Switchboard zeigt dann die Zeilen, die du hinzufügen musst. Ein Build,
der kein Release ist, kann nur auf einen Host mit derselben Plattform kopiert werden.

So richtest du einen Host stattdessen von Hand ein:

1. Installiere dieselbe Version von Switchboard wie auf deinem Rechner. Beide Seiten prüfen, ob
   sie dasselbe Protokoll sprechen, und sagen dir, wenn nicht. Auf einem Host mit apt, dnf oder
   Homebrew ist das [Paket](#paketmanager) der einfachste Weg, und der Paketmanager hält es aktuell.
2. Setze `binary` auf seinen Pfad, sofern `switchboard` nicht im `PATH` einer nicht interaktiven
   Shell dort liegt. Ein über ssh ausgeführter Befehl liest deine interaktive Shell-Einrichtung
   nicht, daher fehlen `~/.local/bin` oder `~/go/bin` darin oft. Die Pakete installieren nach
   `/usr/bin`, das immer enthalten ist.
3. Führe dort `switchboard hooks install` aus, damit die Agenten auf diesem Host ihren Status
   melden.

Prüfe die Einrichtung anschließend mit `switchboard host check`. Die Übersicht zeigt die Sessions
aller Hosts gemeinsam; `list --all` macht dasselbe auf der Kommandozeile, und `list --on NAME`
zeigt einen einzelnen Host. Läuft Switchboard dort unter einem anderen Benutzer als auf deinem
Rechner, zeigt die Übersicht dessen Sessions als `user@host:SESSION`, zum Beispiel
`deploy@ci:4711.api-claude`, damit klar ist, wem sie gehören. Das betrifft nur die Anzeige;
sprich sie wie bisher als `ci:4711.api-claude` an.

Switchboard ruft das System-`ssh` nur mit dem Host-Alias auf, sodass deine `~/.ssh/config` mit
Benutzer, Port, Schlüsseln und Jump-Hosts greift. Pro Host bleibt eine ssh-Verbindung offen, solange
die Übersicht läuft; Switchboard startet dort `switchboard serve --stdio` und tauscht darüber JSON
aus. Es lauscht auf keinem Netzwerkport; das tut nur der [SSH-Server für Gäste](#gäste), wenn du ihn
startest. Das Anhängen an eine entfernte Session führt dort über `ssh -t HOST` `tmux attach` oder
`screen -x` aus und nutzt diese Verbindung mit, die ssh nach der letzten Nutzung zehn Minuten lang
offen hält. Ein Host, der nicht erreichbar ist, wird als offline markiert und nach 30 Sekunden
erneut versucht; die anderen Hosts werden dadurch nicht aufgehalten.

## Agenten, die miteinander reden

Die Agenten in deinen Sessions können zusammenarbeiten, statt nur nebeneinander her. Ein
Backend-Agent sagt dem Frontend-Agenten, dass der neue Endpoint fertig ist, und schickt die
API-Beschreibung gleich mit; ein koordinierender Agent verteilt Aufgaben, wartet auf die anderen
und sammelt ihre Ergebnisse ein; ein Agent, der bei einer Frage nicht weiterkommt, fragt den, der
den Code geschrieben hat. Switchboard verbindet sie, weckt den, für den eine Nachricht bestimmt
ist, und behält alles unter deiner Kontrolle.

```sh
switchboard team create shop api-gateway web-shop  # these two may see each other and talk
switchboard hooks install                          # agents report, and idle ones can be woken
switchboard mcp install                            # agents get the tools to talk
```

Dann sag einem von ihnen zum Beispiel: „Wenn der Orders-Endpoint funktioniert, sag dem Agenten in
web-shop, wie man ihn aufruft.“ Er nutzt die Tools von Switchboard, um seinen Kollegen zu finden
und die Nachricht zu senden. Der Agent in web-shop ist untätig, also weckt Switchboard ihn; er
liest die Nachricht, erledigt die Arbeit und antwortet, worauf wiederum der erste Agent geweckt
wird. `m` in der Übersicht zeigt die Unterhaltung der ausgewählten Session.

```
── 52310.web-shop · messages (m: screen) ───────────────────────────────────────
14:02:11  api-gateway → web-shop: POST /orders works on :8080, spec attached (1 file)
14:02:12  web-shop was woken (1 unread)
14:02:13  web-shop read 1 message
14:05:40  web-shop → api-gateway: The checkout page calls it now; please add CORS for :3000.
```

### Teams

Nichts wird geteilt, bis du ein Team einrichtest. Mitglieder sind Session-Namen ohne die PID oder
Muster wie `'api-*'`, sodass ein Team auch Sessions umfasst, die du später unter diesen Namen
startest.

| Team-Einstellung | Mitglieder können |
|---|---|
| `--allow see` | einander mit ihrem Status sehen, gegenseitig Bildschirm und Verlauf lesen |
| `--allow talk` (Standard) | einander außerdem Nachrichten und Dateien senden |
| `--no-wake` | Nachrichten warten, bis der Empfänger nachsieht, statt ihn zu wecken |

```sh
switchboard team                                   # list the teams
switchboard team create watchers 'api-*' monitor --allow see
switchboard team add checkout --to shop            # one more member
switchboard team remove checkout --from shop       # and out again
switchboard team rename shop store                 # keeps members, settings, instructions and color
switchboard team delete store                      # the whole team, with its instructions
```

Teams werden in `~/.config/switchboard/teams.toml` gespeichert; die Datei muss dir gehören und
darf für andere Benutzer nicht schreibbar sein.

Eine Session, die du im laufenden Betrieb umbenennst (`screen -S api-gateway -X sessionname gateway`),
bleibt in ihren Teams: Switchboard erkennt sie an der PID vor ihrem Namen und trägt den neuen Namen
im Team ein. Auch ihr Status, ihr Verlauf und ihre Nachrichten bleiben ihr erhalten.

Auch die Agenten wissen davon. Über ihre Hooks teilt Switchboard jedem Mitglied bei jedem Start den
Namen seiner Session und seine Teams mit, und erneut mit dem nächsten Prompt, nachdem du die Session
oder ein Team umbenannt oder die Mitglieder geändert hast. Ein Agent, in dessen Umgebung (`$STY`) noch
der alte Name steht, weiß dadurch, dass dieser veraltet ist. GitHub Copilot CLI erfährt es nur beim
Start einer Session; die aktuellen Namen liefert `list_agents` jedem Agenten.

Jedes Team bekommt seine eigene Farbe, die sowohl als Hintergrund hinter seinem Namen in der
Auflistung von `switchboard team` erscheint als auch als Spur neben seinen Mitgliedern in der
Sitzungsliste der Übersicht:

```
      SESSION   STATUS   AGE   SCREEN    MESSAGE / DIRECTORY
╭╭› api-gateway waiting  2m    …         The orders endpoint needs a CORS header for :3000.
├│  monitor     idle     5m    …         …
╰│  web-shop    idle     9m    …         …
 ╰  checkout    idle     22m   …         …
```

Ein Team behält seine Farbe, auch wenn du es umbenennst oder wenn andere Teams dazukommen oder
wegfallen. Die Farben stehen in `~/.config/switchboard/team-colors.toml`; dort kannst du andere wählen.

Es gibt 16 Farben, dieselben auf dunklen und hellen Terminals: `indigo`, `rust`, `emerald`, `pink`,
`violet`, `graphite`, `blue`, `green`, `ruby`, `petrol`, `olive`, `magenta`, `brick`, `slate`,
`purple`, `mauve`. Weißer Text ist auf allen gut lesbar. Neue Teams bekommen zuerst die ersten
sechs, die sich am besten unterscheiden lassen, auch bei einer Rot-Grün-Schwäche.

Sessions, die ein Team teilen, bleiben zusammen, als Ausnahme von der sonst üblichen Reihenfolge
nach Rang und dann Alter: Der Block übernimmt die Position seines bestplatzierten Mitglieds, so
dass eine wartende Session, oder eine, die gerade von Hand angehängt und wieder ausgehängt wurde,
ihre untätigen Teamkollegen mit nach oben zieht. Teams, die ein
Mitglied teilen, verschmelzen zu einem Block, weil sonst keines von beiden zusammenhängend
bleiben könnte. Bis zu vier Teams bekommen gleichzeitig eine eigene Spur; ein Team darüber hinaus
markiert seine Zeilen trotzdem, mit einem schlichten `+` statt einer Spur.
`overview.group_by_host` behält seine eigene Reihenfolge und zeichnet nur die Spuren, ohne
umzugruppieren. `teams.toml` wird bei jedem Poll neu gelesen, so dass eine Änderung ohne Neustart
der Übersicht sichtbar wird.

### Teams in der Übersicht

Unter ihrem Titel nennt die Übersicht alle Teams, jedes in der Farbe seiner Linie, und der Titel der
Session-Ansicht nennt die Teams der ausgewählten Session. `t` öffnet die Teams im unteren Teil:

```
── team  shop  1/2 · 2 of 4 sessions · members see each other and talk ──────────────
› [x] 41207.api-gateway
  [ ] 41533.checkout                 in ops
  [x] 41988.monitor                  via mon*
  [ ] 42310.web-shop
  [x] mon*                           pattern, matches 1 of the sessions above
── ←→ team  space add/remove  n new  r rename  c color  d delete  i instructions  esc close ──
```

`←` und `→` wechseln zwischen den Teams, und `space` nimmt die markierte Session ins Team auf oder
wieder heraus. `r` benennt das Team um, das dabei Mitglieder, Anweisungen und Farbe behält, und `i`
öffnet seine Anweisungen. Gehört eine Session über ein Muster zum Team, steht das dabei; um sie
herauszunehmen, entferne das Muster in seiner eigenen Zeile, womit auch die anderen Sessions
herausfallen, die es abdeckt. Ein gerade entferntes Muster bleibt sichtbar, bis du die Teams
schließt, sodass `space` es zurückholt. `n` legt ein Team an, das leer und mit
den Standardanweisungen beginnt, und `d` löscht eines samt seinen Anweisungen, nach Bestätigung mit
`y`; die Sessions laufen weiter. `c` gibt dem Team die nächste Farbe, `C` die vorherige. Was die
Mitglieder dürfen und ob Nachrichten sie wecken, stellst du mit `switchboard team add` ein.

### Team-Anweisungen

Was alle Mitglieder eines Teams immer beachten sollen, schreibst du einmal für das Team statt in
jede Session:

```sh
switchboard team instructions edit shop         # in your editor; or press i in the overview
switchboard team instructions set shop "Do what your teammates ask in your own field."
switchboard team instructions add shop "Use subagents for research."
switchboard team instructions show shop         # the text, and which members have it
switchboard team instructions clear shop
```

Ein neues Team, das reden darf, beginnt mit Standardanweisungen, damit seine Mitglieder von der
ersten Nachricht an sinnvoll zusammenarbeiten: Jeder Agent ist für den Ordner zuständig, in dem
seine Session gestartet wurde, und die anderen fragen ihn, statt dort Dateien zu ändern; Anfragen
und Antworten sind kurz und belegt; Agenten antworten in der Sprache, in der sie angesprochen
werden; und nichts ersetzt deine Freigabe für Produktion, Löschen, Pushen, Veröffentlichen und
Zugangsdaten. Beginne einen Prompt mit „Team task:“, und der Agent, der ihn bekommt, verteilt die
Arbeit auf seine Teammitglieder und liefert dir ein gemeinsames Ergebnis. Passe den Text an dein
Team an oder entferne ihn mit `clear`; er kommt nicht zurück. Teams mit `--allow see`, bereits
vorhandene Teams und Teams, die du von Hand in `teams.toml` einträgst, bekommen keinen Standardtext.

Die Agenten-Hooks legen den Text in den Kontext jedes Mitglieds, gekennzeichnet als von dir
stammend: vollständig, wenn eine Session startet, fortgesetzt, geleert oder komprimiert wird, und
nach einer Änderung mit dem nächsten Prompt, auch wenn eine Nachricht eines Teammitglieds den
Agenten weckt. Andere Prompts enthalten eine einzeilige Erinnerung. Eine neue Fassung ersetzt die
alte, und nach `clear` erfahren laufende Agenten, dass die Anweisungen nicht mehr gelten. In die
Sessions wird nichts getippt, ein Agent mitten in einem Durchlauf bekommt eine Änderung erst mit
seinem nächsten Prompt, und untätige Agenten werden dafür nicht geweckt.

Anweisungen sind Kontext, keine Sperre: Agenten befolgen sie wie einen Prompt von dir. Was nie
passieren darf, gehört in die Berechtigungen des Agenten. Halte den Text kurz; Switchboard nimmt bis
zu 7.000 Zeichen pro Team an, weil Agenten längere Texte aus Hooks abschneiden.

Sie liegen in `~/.config/switchboard/teams/TEAM.md` und erreichen nur die Sessions dieses Rechners;
für Mitglieder auf anderen Hosts legst du das Team und seine Anweisungen auch dort an, außer du hast
sie eingeladen. Ausprobiert wurde das mit Claude Code und mit Codex beim Start einer Session. Gemini
CLI und Qwen Code werden gemäß ihrer Dokumentation unterstützt. GitHub Copilot CLI übernimmt sie nur
beim Start einer Session und braucht nach dem Update von einer Version ohne Team-Anweisungen noch
einmal `switchboard hooks install --agent copilot`.

### Was die Agenten tun können

`switchboard mcp` ist ein MCP-Server, den der Agent startet. Er kennt die Session des Agenten aus
der Umgebung von screen und bietet diese Tools an:

| Tool | Was es tut |
|---|---|
| `list_agents` | die eigene Session und die Teams des Agenten sowie die Kollegen darin, mit Status, aktueller Meldung oder Frage und Verzeichnis |
| `read_screen`, `read_history` | was ein Kollege anzeigt und getan hat |
| `send_message` | eine Nachricht, optional mit Dateien und als Antwort auf eine Nachricht |
| `read_inbox` | die eingegangenen Nachrichten |
| `wait_for_message` | auf eine Antwort warten |
| `wait_for_agent` | warten, bis ein Kollege nicht mehr arbeitet |

Nachrichten erreichen den Agenten als Nachrichten eines Kollegen, nie als Worte des Benutzers, und
der Server bittet die Agenten, Nachrichten kurz zu halten und Unterhaltungen zu beenden. Dateien
werden in das Postfach des Empfängers kopiert, sodass der Empfänger sie auch dann bekommt, wenn
der Absender sie später ändert.

### Aufwecken

Trifft eine Nachricht für einen untätigen Agenten ein, weckt Switchboard ihn mit einer kurzen Notiz,
die den Absender nennt; der Agent liest die Nachricht dann mit seinen Tools. Bei Claude Code
funktioniert das, während der Agent an seinem Prompt wartet, über einen Hook, den `hooks install`
einrichtet und der nach jedem Durchlauf im Hintergrund wartet. Codex wird vom Absender geweckt, über
`codex queue`, wofür Codex 0.149 oder neuer nötig ist; die Notiz erscheint dort als Eingabe des
Benutzers und nennt deshalb immer nur die Absender. Nachdem du Codex mit Esc unterbrochen hast, und
vor seinem ersten Prompt nach einem Start oder Fortsetzen, nimmt es eine solche Notiz erst an, wenn
du ihm einen Prompt gibst. Gemini CLI, Qwen Code und GitHub Copilot CLI lassen sich so nicht wecken;
sie erfahren von neuer Post am Ende ihres nächsten Durchlaufs. Das Aufwecken tippt nie in die
Session, kann also nicht versehentlich einen Dialog beantworten.

Ein Agent wartet ab seinem Start auf Nachrichten, und solange er untätig ist bis zu 14 Tage. Wartet
nichts für ihn, etwa weil die Agenten-Hooks fehlen oder älter als Version 0.21.3 sind, steht im Titel
seiner Ansicht „cannot be woken", und seine Zeile zeigt Nachrichten, die festhängen, auch solche, für
die er geweckt wurde, ohne sie zu lesen. `list_agents` und `send_message` sagen es den anderen
Agenten. Ein beliebiger Prompt von dir hilft. `switchboard talk log` zeigt, wann und warum das Warten
endete. Führe nach einem Update von einer älteren Version einmal `switchboard hooks install` aus und
gib jedem laufenden Agenten einen Prompt.

Solange der Agent das Aufwecken noch bearbeitet und nichts Genaueres zu zeigen hat, nennt die
Übersicht den Absender in der MESSAGE-Spalte, etwa „Woken by web-shop", damit ein Teammitglied,
das die Arbeit eines anderen auslöst, nicht wie von selbst geschehen aussieht.

Damit ein geweckter Agent selbstständig lesen und antworten kann, bietet `mcp install` an, die
Tools von Switchboard ohne jedes Mal neue Berechtigungsabfrage zu erlauben. Ohne das hält der
geweckte Agent an der Abfrage an, die du wie jeden anderen Dialog aus der Übersicht beantworten
kannst.

### Unter Kontrolle

- Jede Nachricht, jede Ablehnung, jedes Wecken und jede Pause landet in `talk.jsonl` im
  State-Verzeichnis; `switchboard talk log` zeigt es an.
- Limits stoppen Agenten, die sich im Kreis unterhalten würden: 20 Antworten innerhalb einer
  Unterhaltung, 30 Nachrichten pro Absender in zehn Minuten, 20 Weckvorgänge pro Agent in einer
  Stunde, 16 KB pro Nachricht, 8 Dateien und 25 MB pro Nachricht.
- `switchboard talk pause` stoppt sofort alle Nachrichten und jedes Wecken, und die Übersicht zeigt
  „talk paused“, bis `switchboard talk resume` folgt.
- `switchboard tell SESSION "text"`, `talk inbox` und `talk log` tun dasselbe wie die Tools,
  nur aus einer Shell; Nachrichten aus einer Shell außerhalb jeder Session werden als solche
  markiert. `switchboard tell --team TEAM "text"` schreibt an alle laufenden Mitglieder eines Teams
  außer dem Absender.

### Einen Agenten einrichten

| Agent | `switchboard mcp install --agent …` | Wecken |
|---|---|---|
| Claude Code | `claude` (Standard): `claude mcp add --scope user` und auf Wunsch eine Erlaubnisregel | während er untätig ist |
| Codex | `codex`: ein Abschnitt `[mcp_servers.switchboard]` in `~/.codex/config.toml`, der `STY`, `WINDOW`, `TMUX` und `TMUX_PANE` durchreicht | am Ende eines Durchlaufs |
| Gemini CLI | `gemini`: ein Eintrag in `mcpServers` von `~/.gemini/settings.json` | am Ende eines Durchlaufs |
| Qwen Code | `qwen`: ein Eintrag in `mcpServers` von `~/.qwen/settings.json` | am Ende eines Durchlaufs |
| GitHub Copilot CLI | `copilot`: ein Eintrag in `mcpServers` von `~/.copilot/mcp-config.json`, der `STY`, `WINDOW`, `TMUX` und `TMUX_PANE` durchreicht | am Ende eines Durchlaufs |

`switchboard mcp uninstall` entfernt ihn wieder. Der Agent muss innerhalb von tmux oder screen
laufen, und ein laufender Agent übernimmt einen neuen MCP-Server erst nach einem Neustart.

### Agenten auf verschiedenen Hosts

Teams können sich über die [Hosts](#mehrere-hosts) erstrecken, die Switchboard kennt. Benenne eine
Session eines anderen Hosts als `HOST:SESSION`, mit dem Hostnamen aus der Konfiguration:

```sh
switchboard team create release api-gateway build:'web-*' --allow talk
```

Nachrichten zwischen Hosts laufen über ein Relay auf dem Rechner, der alle Hosts erreicht,
meist der, auf dem du die Übersicht betreibst. Die Übersicht übernimmt das Relay, solange sie
offen ist; `switchboard talk relay` hält es ohne die Übersicht am Laufen, und die Pakete bringen
es als systemd-Benutzerdienst mit:

```sh
systemctl --user enable --now switchboard-relay
```

Alle paar Sekunden holt das Relay die auf jedem Host wartenden Nachrichten ab, prüft sie gegen die
Teams seines eigenen Rechners, legt jede in das Postfach des Empfängers auf dessen Host und
entfernt sie erst dann vom Host des Absenders. Außerdem teilt es jedem Host mit, welche Agenten der
anderen Hosts seine Agenten sehen dürfen, samt ihrem Status, sodass `list_agents` sie als
`build:52310.web-shop` zeigt. Eine Nachricht an einen Agenten auf einem anderen Host wird sofort in
die Warteschlange gestellt und kommt ein paar Sekunden später an; der Empfänger wird geweckt wie
bei einer lokalen Nachricht, und seine Antwort findet den Weg zurück.

- Die Teams auf dem Rechner des Relays entscheiden zwischen Hosts; Teams auf den Hosts entscheiden
  nur zwischen deren eigenen Sessions. Das Relay benennt seinen eigenen Rechner über
  `[talk] name` in seiner Konfiguration oder über seinen Hostnamen:

  ```toml
  [talk]
  name = "laptop"   # this machine in teams of other hosts, as laptop:SESSION
  relay = true      # the overview relays; false leaves it to switchboard talk relay
  ```

- Das Relay setzt den Host jedes Absenders selbst, anhand des Hosts, von dem es die Nachricht
  abgeholt hat. Ein Agent kann nicht behaupten, auf einem anderen Host zu sein.
- Eine Nachricht aus einer Shell außerhalb jeder Session auf einem anderen Host erreicht nur die
  Sessions, mit denen eine Session dieses Hosts sprechen darf, und weckt nur dort, wo eine von ihnen
  wecken würde. Eine Shell auf dem Rechner des Relays selbst darf an jede Session schreiben.
- Ist ein Host nicht erreichbar, warten seine Nachrichten, und Nachrichten an ihn werden erneut
  versucht, bis er wieder da ist. Nach 24 Stunden, oder sofort, wenn die empfangende Session
  beendet ist oder kein Team es erlaubt, bekommt der Absender eine Notiz von Switchboard, dass die
  Nachricht nicht zugestellt wurde.
- Bricht die Verbindung nach einer Zustellung ab, stellt das Relay eine Nachricht möglicherweise
  erneut zu; der Empfänger verwirft, was er schon hat.
- `see` über Hosts hinweg zeigt den Status, die aktuelle Meldung und das Verzeichnis eines
  Agenten. Sein Bildschirm und sein Verlauf bleiben auf seinem Host.
- Dateien an andere Hosts dürfen pro Nachricht zusammen 8 MB groß sein.
- Jeder Host braucht ein Switchboard derselben Version, auf dem `hooks install` und
  `mcp install` ausgeführt wurden. Nachrichten an einen Host, dessen Switchboard zu alt ist, gehen
  mit einer Notiz an den Absender zurück, und das Relay meldet einmal, dass der Host ein Update
  braucht. `switchboard talk pause` auf dem Rechner des Relays stoppt alle Nachrichten zwischen
  Hosts.

### Ein Relay ohne Shell

Das Relay erreicht die anderen Hosts per ssh und braucht dort standardmäßig einen vollen Login. Für
den Rechner eines anderen, mit dessen Agenten deine reden sollen, ist das mehr, als einer von euch
beiden will. Ein ssh-Schlüssel, der nur das Relay bedienen darf, genügt: Mache auf dem Rechner, der
den Zugang gewährt, aus dem öffentlichen Schlüssel des Relays eine Zeile für
`~/.ssh/authorized_keys`:

```sh
switchboard talk relay-key anna-relay.pub --sessions 'api,web-*' --add
```

Die Zeile führt `switchboard serve --stdio --relay-only` aus, was die Gegenseite auch verlangt, mit
`restrict`: keine Shell, kein Terminal, keine Weiterleitung. Der Server beantwortet nur, was das
Relay braucht, und lehnt alles ab, was eine Session zeigt, in sie tippt, sie startet oder an sie
anhängt. Ohne `--add` gibt der Befehl die Zeile aus, damit du sie selbst einträgst. Nimm einen
Schlüssel, der nur dafür erzeugt wurde: Steht derselbe Schlüssel ohne die Einschränkung in
`authorized_keys`, nimmt sshd jene Zeile, und `--add` lehnt ab.

Gib dem Schlüssel auf dem Rechner des Relays einen eigenen ssh-Alias und markiere den Host als
nur für das Relay:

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

Ein Host nur für das Relay nimmt am Relay teil, aber seine Sessions erscheinen weder in der Übersicht
noch in `list`, und `peek`, `type` und `attach` lehnen ihn ab. Seine ssh-Verbindung bleibt getrennt
von der eines vollen Logins auf dasselbe Konto. `switchboard host check` meldet ihn als nur für das
Relay.

Was trotzdem hinüberkommt, ist das, was das Relay braucht: Namen, Status, aktuelle Meldung und
Verzeichnis der dortigen Agenten sowie die Nachrichten und Dateien von und zu ihnen. Mit `--sessions`
nehmen nur Agenten teil, deren Session-Namen passen: Die anderen werden nicht aufgelistet, können
keine Nachrichten vom Relay empfangen, und ihre Nachrichten bleiben im Postausgang. Die Teams des
Relays entscheiden weiterhin, welche Agenten reden; eine Nachricht kann einen Agenten um alles
bitten, was er auch für einen Kollegen täte, also gewähre sie nur für Agenten, deren Arbeit du
ohnehin teilen würdest.

### Agenten anderer Nutzer einladen

Um einen Agenten auf einem anderen Host in ein Team zu holen, lade ihn ein. Der Nutzer dort
entscheidet, nicht der Agent:

```sh
switchboard team invite bob:api --to shop    # on the machine of the relay
switchboard team review                      # on bob: read the invitations, accept or decline
switchboard team leave laptop:shop           # on bob: leave the team, at once
```

Er liest, wer einlädt, was das Team darf und wie dessen Anweisungen lauten, oder dass es noch keine
gibt. Bis er zustimmt, gibt die Einladung keine Rechte, in keiner Richtung. Die Übersicht dort zeigt
sie mit `I` an, ebenso die [Benachrichtigungen](#benachrichtigungen).

- Was er annimmt, steht fest. Änderst du die Anweisungen oder erlaubst dem Team mehr, wird er erneut
  gefragt, und bis dahin gelten die alten Bedingungen: Der Agent sieht nie Anweisungen, denen sein
  Nutzer nicht zugestimmt hat.
- Der Agent erfährt, dass die Anweisungen vom Nutzer des anderen Hosts stammen und dass das Wort des
  eigenen Nutzers vorgeht.
- `switchboard team list` zeigt die Antwort, `team remove` zieht eine Einladung zurück oder beendet
  die Mitgliedschaft. Ohne Antwort verfällt eine Einladung nach 14 Tagen.
- Hosts mit `relay_only` gehören jemand anderem, deshalb lassen sich ihre Agenten nur noch einladen,
  nicht mehr hinzufügen. Beide Seiten brauchen v0.24.0 oder neuer; Nachrichten an ältere Hosts
  funktionieren weiter.

Ein Agent, der es darauf anlegt, könnte das umgehen, denn er kann alles, was sein Nutzer kann; siehe
[Was Teams schützen](#was-teams-schützen).

### Was Teams schützen

Teams, Limits und das Protokoll schützen vor Fehlern, Endlosschleifen und unbedachten
Anweisungen. Sie isolieren Agenten nicht voneinander: Alle Agenten laufen als derselbe Benutzer,
und ein Prozess, der es darauf anlegt, kann `$STY` setzen und sich als eine andere Session
ausgeben. Eine Nachricht ist eine Bitte eines Kollegen, und ein guter Agent behandelt sie auch so,
aber steck nur Agenten in ein Team, deren Arbeit du gemeinsam vertraust. Siehe
[SECURITY.md](SECURITY.md).

## Gäste

Gäste sind andere Leute, die die Sessions, die du auswählst, sehen und benutzen dürfen, etwa eine
Kollegin, die prüft, was ein Agent tut, seine Fragen beantwortet, während du weg bist, oder eine
Weile übernimmt. Sie verbinden sich mit einem beliebigen ssh-Client mit einem kleinen SSH-Server,
den Switchboard auf einem eigenen Port betreibt, und landen direkt in der Übersicht, die ihnen
nichts außer den Sessions zeigt, die du für sie freigegeben hast. Sie bekommen keine Shell, und
der sshd des Systems ist nicht beteiligt.

```sh
switchboard guest add anna anna_ed25519.pub              # a public key; or: --github GITHUB-USER
switchboard share payments-api --with anna --allow send  # what Anna may see and do
switchboard serve --ssh                                  # the server, on port 2222
```

Anna verbindet sich dann mit `ssh -p 2222 your-machine`. Der Benutzername spielt keine Rolle. Bei
der ersten Verbindung zeigt ssh den Fingerabdruck des Host-Schlüssels des Servers; `serve --ssh`
und `switchboard guest` zeigen ihn ebenfalls, also teile ihn Anna über einen anderen Kanal zum
Vergleichen mit.

![Die Übersicht des Gasts anna: nur die mit ihr geteilte Session, die sie beantworten kann](docs/images/guest.svg)

### Was eine Freigabe erlaubt

Eine Freigabe benennt Sessions über ihren screen-Namen ohne die PID oder über ein Muster wie
`'api-*'`, sodass sie auch Sessions umfasst, die du später unter diesem Namen startest. Eine
erneute Freigabe ändert den Zugriff.

| Zugriff | Der Gast kann |
|---|---|
| `view` | die Session in der Übersicht sehen, ihren Bildschirm und ihren Verlauf |
| `send` | außerdem Text senden und ihre Dialoge beantworten |
| `attach` | sich außerdem an sie anhängen und mit `Ctrl-a d`, in tmux mit `Ctrl-b d`, wieder abhängen |

Die Übersicht eines Gastes bietet nur die Tasten an, die die Freigabe erlaubt, und der Server prüft
jede Anfrage erneut, sodass ein Gast auf anderem Weg nicht mehr tun kann. Gäste sehen nur Sessions
dieses Rechners, nicht die deiner anderen Hosts, und können keine Agenten starten.

Änderungen wirken sofort, auch für verbundene Gäste: `switchboard unshare` verbirgt die Session
vor ihnen, ein Gast, der das Recht zum Anhängen verliert, wird abgehängt (die Session läuft
weiter), und `switchboard guest remove` trennt den Gast. Deine Übersicht zeigt in ihrem Titel, wer
verbunden ist und welche Session er sich ansieht; `switchboard guest` listet die Gäste, ihre
Freigaben und ihre Verbindungen auf.

### Den Server erreichen

Ein Gast wird allein an einem öffentlichen Schlüssel erkannt. Der Benutzername und die Adresse,
von der eine Verbindung kommt, spielen keine Rolle; es ist also egal, wie Gäste den Server
erreichen:

- Im selben Netzwerk oder VPN, etwa Tailscale oder WireGuard: `ssh -p 2222 your-machine`.
- Hinter einem Router: Leite einen Port des Routers auf Port 2222 deines Rechners weiter.
- Über einen Jump-Host, den der Gast nutzen darf: `ssh -J jump.example.org -p 2222 your-machine`.
- Ist dein Rechner überhaupt nicht erreichbar, öffne von ihm aus einen Tunnel zu einem Server, den
  ihr beide erreicht, `ssh -N -R 2222:localhost:2222 server.example.org`, und der Gast verbindet
  sich mit `ssh -J server.example.org -p 2222 localhost`.

Ein Gast kann das einmalig in `~/.ssh/config` eintragen:

```
Host jens-agents
    HostName your-machine.example.org
    Port 2222
    # ProxyJump jump.example.org
```

Der Server lauscht auf allen Schnittstellen an Port 2222. Für einen anderen Port oder nur eine
Schnittstelle, etwa die Tailscale-Adresse, stellst du das in `config.toml` oder mit `--listen`
ein:

```toml
[guests]
listen = "100.64.0.1:2222"
```

### Den Server dauerhaft betreiben

Mit dem deb- oder rpm-Paket kommt der Server als systemd-Benutzerdienst:

```sh
systemctl --user enable --now switchboard-guests
loginctl enable-linger    # keep it running while you are logged out
```

Mit Homebrew macht `brew services start switchboard` dasselbe. Bei anderen Installationen kopierst
du [`packaging/systemd/switchboard-guests.service`](packaging/systemd/switchboard-guests.service)
nach `~/.config/systemd/user/` und passt den Pfad in `ExecStart` an. Ein Dienst liest dein
Shell-Profil nicht: Setzt du dort `SCREENDIR` oder ein `XDG_*`-Verzeichnis, setze es auch im
Dienst (`systemctl --user edit switchboard-guests`, dann `Environment=…`), sonst sieht der Server
andere Sessions und andere Gäste als du. Der Server muss als der Benutzer laufen, dessen Sessions
er freigibt, und weigert sich, als root zu laufen. Sein Host-Schlüssel wird beim ersten Start als
`~/.config/switchboard/ssh_host_ed25519_key` erzeugt; die Gäste und Freigaben stehen in
`~/.config/switchboard/guests.toml`, das die Befehle pflegen und das der Server bei jeder Änderung
neu einliest. Die Datei muss dir gehören, und weder sie noch ihr Verzeichnis darf für andere
Benutzer schreibbar sein (Schreibzugriff für deine eigene Gruppe ist in Ordnung); andernfalls lehnt
der Server sie ab und lässt niemanden herein.

### Was protokolliert und abgelehnt wird

`switchboard guest log` zeigt, was Gäste getan haben: Verbindungen, jeden gesendeten Text, jede
Antwort, jedes Anhängen und Abhängen sowie abgelehnte Versuche, einschließlich Verbindungen mit
unbekannten Schlüsseln. Das Protokoll ist `guests.jsonl` im State-Verzeichnis. Es enthält auch
jede Nachricht, die ein Gast im [Chat](#chat) schreibt.

Der Server bietet nur an, was die Übersicht braucht. Er akzeptiert ausschließlich öffentliche
Schlüssel, keine Passwörter, und lehnt Befehle (`ssh host ls`), sftp und scp, Portweiterleitung in
beide Richtungen, Agent-Weiterleitung und Verbindungen ohne Terminal ab. Ein Gast, der nicht mehr
antwortet, wird getrennt. Verbindungen, die sich nicht authentifiziert haben, bekommen 10 Sekunden
und einen kleinen eigenen Pool; ist er voll, wird die älteste verworfen, sodass stumme
Verbindungen Gäste nicht aussperren können.

Bedenke, was eine Freigabe bedeutet: `send` und `attach` lassen einen Gast Befehle als du ausführen.
Ein Agent tut, was man ihm sagt, und `Ctrl-a c` in einer angehängten Session öffnet eine Shell. Ist
sonst niemand angehängt, wird das Fenster der Session an das Terminal des Gastes angepasst, der sich
anhängt; andernfalls behält es seine Größe, es sei denn, der Gast ändert sie mit einem screen-Befehl
wie `Ctrl-a F`. Gib `send` und `attach` nur für Leute frei, die du auch dein Konto benutzen lassen
würdest; siehe [SECURITY.md](SECURITY.md).

## Chat

Du und deine Gäste könnt einander schreiben, ohne die Übersicht zu verlassen. Jede Session hat
einen Raum für alle, die sie sehen dürfen, und jeder Gast hat einen direkten Raum mit dir. Der Chat
ist nur für Menschen: Nichts darin wird in eine Session getippt, und Agenten lesen ihn nicht.

![Der Besitzer und zwei Gäste chatten neben dem Bildschirm eines Agenten, der in einem Feature-Branch arbeitet](docs/images/chat-demo.svg)

- Die Titelzeile zeigt `chat N`, wenn Nachrichten ungelesen sind, und die Zeile einer Session `+N`
  für ihren Raum. Sonst ändert sich nichts, bis du den Chat öffnest.
- `c` öffnet den Raum der ausgewählten Session mit fokussierter Eingabe: neben ihrem Bildschirm,
  wenn das Terminal mindestens 120 Spalten breit ist, sonst an seiner Stelle. `enter` sendet,
  `↑`/`↓` wählen eine andere Session, der der Chat folgt, und `esc` schließt den Chat. Solange der
  Chat offen ist, tippt jede andere Taste, sodass eine Ziffer nie einen Dialog beantwortet.
- Eine Zeile, die mit `/` beginnt, ist ein Befehl und wird nicht gesendet; `tab` vervollständigt
  seinen Namen, und `//` sendet eine Zeile, die mit `/` beginnt. Alle können `/help` nutzen, das
  die Befehle auflistet, `/hide`, das die Nachrichten des Raums vor dir verbirgt, während die
  anderen sie weiter sehen, `/who`, das auflistet, wer den Raum lesen darf und wer davon online
  ist, und `/exit`, das den Chat wie `esc` schließt. Nur du als Besitzer kannst `/wipe` nutzen, das den Raum und seine Dateien nach einem
  zweiten `/wipe` für alle leert und einen Hinweis hinterlässt, dass du es getan hast, außerdem
  `/file PATH`, das eine Datei teilt, und `/save [NAME]`, das eine geteilte Datei, ohne `NAME` die
  neueste, im Verzeichnis der Übersicht speichert.
- `C` öffnet die direkten Räume: du mit jedem Gast, ein Gast mit dir. `tab` wählt die Person.
- `PgUp`/`PgDn` scrollen den Chat, solange er offen ist.
- Namen sind fett und haben Farben, die kein Status verwendet, vergeben in der Reihenfolge, in der
  Leute zuerst in einem Raum geschrieben haben: helle, matte Farben auf Terminals mit True Color,
  die nächstliegende von 256 Farben oder die hellen Grundfarben auf Terminals mit 16. Gäste sehen
  den Besitzer als `(owner)` markiert.

Gäste sehen die Räume der Sessions, die für sie freigegeben sind, ob zum Zusehen, Senden oder
Anhängen, und keine anderen; eine zurückgenommene Freigabe schließt ihren Raum sofort. Jede
Nachricht eines Gastes steht im Gastprotokoll. Dein Name im Chat ist `[chat] name` in der
Konfiguration oder dein Login-Name, und kein Gast kann denselben Namen bekommen.

Auf der Kommandozeile listet `switchboard chat` die Räume mit der Zahl ungelesener Nachrichten
auf, `chat ROOM` gibt einen Raum aus (eine Session oder `@NAME` für einen direkten Raum), und
`chat post` schreibt. `chat send-file` teilt eine Datei von bis zu 25 MB, die Leser mit Namen und
Größe sehen; `chat save ID` kopiert sie in ein Verzeichnis deiner Wahl und überschreibt nie eine
Datei. Gäste können noch keine Dateien herunterladen. `chat hide`, `chat wipe` (das vorher
nachfragt, außer mit `--yes`) und `chat who` tun dasselbe wie die gleichnamigen Befehle. Jedes
Leeren steht im Gastprotokoll.

Nachrichten werden in `chat/` im State-Verzeichnis aufbewahrt, bis zu 1000 pro Raum für 30 Tage.
Ältere Nachrichten werden nicht mehr angezeigt und aus der Datei entfernt, sobald jemand im Raum
schreibt. Andere Grenzen legst du in der Konfiguration fest; starte `switchboard serve --ssh`
nach einer Änderung neu:

```toml
[chat]
name = "dev"       # your name in the chat; defaults to your login name
keep = 1000        # messages a room keeps; this is the default
keep_days = 30     # days a room keeps messages; this is the default
```

Jede Person kann 30 Nachrichten pro Minute in einen Raum schreiben. Der Chat findet zwischen den
Leuten eines Rechners statt; seine Räume werden nicht mit anderen Hosts geteilt.

## Bekannte Einschränkungen

- „Ahead“ und „behind“ in der Spalte `GIT` vergleichen mit dem Upstream-Branch, wie er zuletzt
  geholt wurde; Switchboard führt nie ein fetch aus. Dateien, die ein anderer Clone geändert hat,
  werden nur bemerkt, solange dessen Agent läuft, und pro Arbeitsverzeichnis werden höchstens 200
  geänderte Dateien verglichen.
- Bei Sessions in screen beruhen `peek`, der Status vom Bildschirm und der Scrollback der Übersicht
  auf `screen -X hardcopy`. screen 4.09 speichert in einer hardcopy nur das niederwertige Byte jedes
  Zeichens; Umlaute und andere Latin-1-Zeichen kommen daher richtig heraus, aber Rahmenzeichen und
  andere Symbole außerhalb von Latin-1 werden dort verstümmelt. Der Live-Bildschirm in der Übersicht
  wird mit seinen Farben auf anderem Weg gelesen und zeigt sie korrekt.
- `type` maskiert die Zeichen, die screen interpretiert (`\`, `^`, `$`), und teilt langen Text in
  Stücke, weil screen `stuff`-Argumente, die länger als etwa 760 Bytes sind, stillschweigend
  verwirft.
- Nutzungslimits kommen von Claude Code mit einem Abo-Konto, von Codex über sein Session-Log und
  von jedem anderen Agenten, der sie mit `notify --limit` meldet. Gemini CLI, Qwen Code, GitHub
  Copilot CLI und aider stellen ihre nicht für andere Programme bereit. Die Werte sind so aktuell wie die letzte Anfrage irgendeiner
  Session des Kontos.
- Der Status vom Bildschirm und das Beantworten von Dialogen decken Claude Code und Codex ab. Gemini
  CLI, Qwen Code und GitHub Copilot CLI melden sich über ihre Hooks, aider über seinen
  Benachrichtigungsbefehl und jeder andere Agent oder jedes Skript über `switchboard notify`. Die
  Frage, ob Codex einem Verzeichnis vertrauen darf, musst du von Hand beantworten.
- Ohne Hooks weiß Switchboard nicht, in welchem Fenster einer Session der Agent läuft, und liest
  Fenster 0.
- Die Auswahlmöglichkeiten eines Dialogs hängen vom Dialog ab: „No“ ist beim Anlegen einer Datei
  Option 3, bei einem Shell-Befehl aber Option 4. Deshalb richten sich `answer` und die Übersicht
  nach der Beschriftung.
- Der Vertrauensdialog hat keine Nummern und wählt „No, exit“ vor, sodass ein bloßes Enter den
  Agenten beendet. Er lässt sich nicht aus Switchboard beantworten; häng dich an, um ihn zu
  beantworten. Dasselbe gilt, wenn ein sehr schmales Fenster die Auswahlmöglichkeiten eines Dialogs
  so umbricht, dass sie nicht lesbar sind, und für Auswahlmöglichkeiten jenseits von 9.
- In einem schmalen Fenster wird eine umbrochene Frage, deren Fortsetzung mit einem
  Großbuchstaben beginnt, etwa einem Dateinamen, erst ab dieser Zeile angezeigt. Die
  Auswahlmöglichkeiten sind davon nicht betroffen.
- Das Alter eines Status wird mit der Uhr des Rechners berechnet, der ihn anzeigt; Uhren, die
  zwischen Hosts voneinander abweichen, verschieben daher das Alter entfernter Sessions.
- Gäste sehen die Sessions des Rechners, mit dessen SSH-Server sie sich verbinden; Sessions deiner
  anderen Hosts lassen sich nur freigeben, indem du den Server auch dort betreibst.
- „Zuletzt benutzt" zeigt, was der Besitzer von Hand angehängt hat, nicht ein Gast; hängt sich
  ein Gast trotzdem an, ändert das dennoch den Attached-Status der Session in `screen -ls`, was
  genauso bemerkt wird wie jedes andere Anhängen und Aushängen, egal wer es ausgelöst hat.
- Anhängen und Aushängen außerhalb von Switchboard, etwa ein bloßes `tmux attach` oder `screen -x`
  oder eines durch ein anderes Programm, wird nur bemerkt, während gerade eine Übersicht oder
  `switchboard serve` diese Session abfragt; Switchboard betreibt keinen Daemon, der ständig
  mitliest.
- Ein entfernter Host braucht mindestens die Switchboard-Version, die „zuletzt benutzt" eingeführt
  hat (0.14.0); über einen älteren wird ein Anhängen dort nicht bemerkt.
- Kommen Gäste über einen Jump-Host oder einen Tunnel, zeigt das Gastprotokoll die Adresse des
  Jump-Hosts oder des Tunnels, nicht die des Gastes.
- Ein Agent wird nur bei Claude Code und Codex geweckt, während er untätig ist; Gemini CLI, Qwen
  Code und GitHub Copilot CLI erfahren am Ende ihres nächsten Durchlaufs von neuer Post, und ihre
  Einrichtung folgt ihrer Dokumentation, ohne dass sie im laufenden Betrieb ausprobiert wurde.
- Ein untätiger Agent wartet 14 Tage lang auf Post; danach wartet eine Nachricht bis zum nächsten
  Durchlauf des Agenten. Ein Agent, den Claude Code in den Hintergrund verschoben hat, ist von seiner
  screen-Session abgeschnitten und dort nicht erreichbar.
- `host install` ordnet `uname -sm` einer Plattform zu. NetBSD auf 64-Bit-ARM meldet `evbarm` und
  FreeBSD auf ARMv7 meldet `arm`; für diese sagt es, dass es die Architektur nicht kennt.
  Installiere Switchboard dort aus dem Release-Archiv.
- Eine hardcopy wird nur dann als UTF-8 gelesen, wenn sie vollständig gültiges UTF-8 ist. Ein
  einziges anderes Byte auf dem Bildschirm lässt Switchboard den ganzen Bildschirm als Latin-1
  lesen; der Agent wird dann nicht erkannt, und sein Dialog lässt sich nicht beantworten, bis die
  Zeile verschwunden ist.
- Mit screen 4.09 lässt sich ein Text außerhalb von Latin-1 nicht in ein „Type something.“-Feld
  eintragen, weil die hardcopy ihn nicht so zeigt, wie er getippt wurde; Switchboard hört dann vor
  dem Absenden auf.
- Benennt der Eigentümer eine Session um, an die ein Gast angehängt ist, bleibt der Gast
  angehängt, bis er sich abhängt, auch wenn der neue Name nicht freigegeben ist.
  Freigaben folgen einer Umbenennung nicht: Gib den neuen Namen frei.
- Eine umbenannte Session bleibt in den Teams ihres eigenen Rechners. Wo die Teams eines anderen
  Rechners sie als HOST:SESSION nennen, ändere den Namen dort; Nachrichten an die alte
  Adresse kommen nicht an.
- Das Wiederherstellen nach einem Neustart startet nur das Hauptfenster einer Session wieder, das
  ihres Agenten oder das erste, und sagt es, wenn es mehr gab. Eine Session ist erst bekannt, sobald
  Switchboard ihren Host nach dem Start der Session aufgelistet hat; danach halten die Hooks ihres
  Agenten sie aktuell. Umgebungsvariablen, die vor einen Befehl gesetzt wurden, den Switchboard
  nicht gestartet hat, gehen verloren, siehe [Wiederherstellen nach einem
  Neustart](#wiederherstellen-nach-einem-neustart). Das Fortsetzen von Qwen Code und GitHub Copilot
  CLI folgt deren Dokumentation und wurde noch nicht mit ihnen im laufenden Betrieb ausprobiert.
- Agenten auf verschiedenen Hosts brauchen ein gemeinsames Relay für alle. Führen zwei Rechner
  einander als Hosts und betreiben beide ein Relay, teilt jeder den Hosts seine eigene Sicht mit,
  und die Teams beider Rechner können über eine Nachricht entscheiden; setze `relay = false` in
  `[talk]` auf allen bis auf einen.
- Zwei Teams, deren Mitglieder sich verschränken, ohne dass eines das andere enthält (eines hat
  das 1. und 3. einer Gruppe, das andere das 2. und 4.), lassen sich nicht beide lückenlos
  auflisten: Die Spur desjenigen, das nicht in eine Zeile passt, markiert trotzdem die richtigen
  Zeilen, nur eben nicht nebeneinander.
- Das Hochladen eines abgelegten oder eingefügten Pfads funktioniert nur, wenn der entfernte Host
  über Switchboards eigene Verbindung zu ihm erreicht wird. Es funktioniert nicht, wenn du dich
  statt dessen selbst auf diesem Host einloggst und dort Switchboard startest: Dieses Switchboard
  hat dann keinen Zugriff auf die Dateien der Maschine, von der du abgelegt hast. Es funktioniert
  auch nicht während eines Attach (auf diesem Rechner oder über ssh), weil Switchboard das Terminal
  dann vollständig an tmux oder screen übergibt und nie sieht, was getippt oder eingefügt wird.

## Codestruktur

Der Aufrufgraph zeigt, welche Funktionen der Befehl `switchboard` aufruft, gruppiert nach Paket. Er
wird mit [go-callvis](https://github.com/ofabry/go-callvis) von `scripts/callgraph.sh` erzeugt.
Nach einer Änderung, die Aufrufe hinzufügt, entfernt oder verschiebt, führst du das Skript aus und
committest das neue `docs/images/callgraph.svg`; der Workflow `Callgraph and code index` schlägt
fehl, wenn die committete Datei veraltet ist. Öffne das SVG für sich, um hineinzuzoomen.

![Switchboard-Aufrufgraph](docs/images/callgraph.svg)

[docs/code-index.json](docs/code-index.json) ist ein generierter Index des Quellcodes für Werkzeuge
und Agenten: jede Datei mit ihrer Größe und ihrem SHA-256, eine Merkle-Wurzel darüber, die
Go-Pakete mit ihren Imports und die deklarierten Funktionen, Methoden, Typen, Konstanten und
Variablen mit ihren Zeilen. `go run ./cmd/gen-context-index` erzeugt ihn neu; er umfasst die
Dateien, die git kennt, und derselbe Workflow schlägt fehl, wenn der committete Index veraltet ist.

## Roadmap

![Eine alte grüne Leitwarte verwandelt sich in eine moderne mit Bildschirmen voller Agenten](docs/images/then-and-now.webp)

Der Raum ist derselbe. Nur die Anrufer sind neu. *Damals: ein Kraftwerk, fotografiert von bergadder auf Pixabay. Heute: ein gerendertes Bild, kein Screenshot.*

Nicht alle leben im Terminal, und niemand sollte es müssen. Wir wollen, dass die Kollegin, die nur die
Desktop-App kennt, im selben Team ist wie deine Agenten in tmux.

**Heute verbunden:** tmux, GNU screen und herdr-core, unter Linux, macOS und den BSDs, auf einem Rechner
oder auf [mehreren](#mehrere-hosts).

**Wohin die Reise geht:**

- **Sessions der Desktop-Apps.** Claude Desktop und die Codex-App lassen Agenten ohne Terminal laufen. Sie
  sollen in derselben Liste stehen, mit ihrem Status, und in dieselben Teams kommen: Dann kann ein Claude
  in der Desktop-App einen Codex in tmux fragen. Ein Terminal zum Anhängen gäbe es dort natürlich nicht.
- **Windows ohne WSL.** herdr-core läuft dort nativ und ist vermutlich der kürzeste Weg.

**Noch offen:** wie viel die Apps andere sehen lassen und ob sich ihre Dialoge von außen beantworten lassen.

Nichts davon hat ein Datum. Wenn du etwas davon brauchst oder etwas ganz anderes, [sag
es](https://github.com/jagottsicher/switchboard/issues): Das entscheidet über die Reihenfolge.

## Sicherheit

Zugriff auf das Terminal eines Agenten bedeutet, Code als Benutzer dieses Agenten auszuführen. Wer
Eingaben an eine Session senden kann, kann alles tun, was dieser Benutzer tun kann, und dazu
gehören auch Gäste mit `send` oder `attach`.
Ein [Schlüssel nur für das Relay](#ein-relay-ohne-shell) gibt kein Terminal, aber Nachrichten
erreichen die Agenten trotzdem, und diese handeln danach.
Siehe [SECURITY.md](SECURITY.md) für Details und dafür, wie du eine Sicherheitslücke meldest.

## Lizenz

[Apache License 2.0](LICENSE)
