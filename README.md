[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-2db94d.svg)](LICENSE) [![CI (Linux)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml)
[![CI (Linux ARM64)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml)
[![CI (macOS)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml)

**English** · [Español](README-es.md) · [Français](README-fr.md) · [Deutsch](README-de.md) · [한국어](README-ko.md) · [简体中文](README-zh.md) · [日本語](README-ja.md)

<img src="docs/images/switchboard-logo.png" alt="switchboard" width="160">

# Switchboard

## *Here we go!*

![A woman in uniform smiles calmly at a telephone switchboard full of cords, 1967](docs/images/operators/offutt-1967.jpg)

**Everybody's calling. You've got this.**

**See every coding agent in one list, answer the one that waits without opening its window, and let agents of different vendors work as a team.**

Claude Code in tmux. Codex in screen. Gemini CLI on the server in the basement. Switchboard puts all
your coding agents on one board, shows you who needs you, and puts them through to each other.

A switchboard operator never ran from phone to phone. She saw every line at once, knew which one was
ringing, and connected the right people. That job is back. This time, the callers are coding agents.

![Colored cords plug themselves into a switchboard](docs/images/cords.svg)

Nothing has to move for that. Your agents stay in the tmux panes, screen sessions and
[herdr-core](#herdr-core) terminals they are in, on your laptop and on your servers. There is no daemon
and no account, and the agents run on when Switchboard does not.

**Try it:**

```sh
brew install jagottsicher/switchboard/switchboard   # on macOS or Linux
switchboard hooks install                           # the agents report their status
switchboard                                         # open the overview
```

On Debian, Ubuntu, Fedora or openSUSE, [use the signed packages](#installation). Claude Code and Codex
sessions that already run show up right away.

Twelve agents on three machines: `tab` jumps to the next one that waits, a digit answers it, `m` shows what
the agents write to each other.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/demo-phone.svg">
  <img src="docs/images/demo.svg" alt="The overview in motion: a developer with twelve agents on three machines answers their dialogs, gives them new tasks, reads their messages to each other and starts a new agent">
</picture>

Like what you see? [A star](https://github.com/jagottsicher/switchboard) helps others find it.

## A day at the switchboard

### 09:12: One of them has been waiting since you got coffee

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/potsdam-1945.jpg">
  <img src="docs/images/operators/potsdam-1945-wide.jpg" alt="A row of operators with headsets work side by side, smiling">
</picture>

Five agents are busy. The sixth asked for permission nineteen minutes ago and has been sitting there ever since, very politely, in a window you don't have open.

On the board it is right at the top. Press its digit, confirm with `y`, and go on with what you were doing. And when you really are out for coffee, [your phone buzzes](#notifications).

### 11:40: Claude doesn't know. Codex does.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/san-francisco-1918.jpg">
  <img src="docs/images/operators/san-francisco-1918-wide.jpg" alt="Operators of the Chinese Telephone Exchange in San Francisco at their boards, 1918">
</picture>

They come from different companies and run in different terminals, maybe on different machines. Put them [in a team](#agents-that-talk-to-each-other), and they write to each other, send files along, and wake each other when the answer is there.

You set the rules: who may see whom, and who may talk to whom. There is a log, there are limits, and there is a pause.

### 14:05: Anna wants to look. Not touch.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-dix-1950.jpg">
  <img src="docs/images/operators/fort-dix-1950-wide.jpg" alt="Laughing soldiers lean on a counter while operators place their call, around 1950">
</picture>

Your colleague knows that code better than you do. [Share the one session](#guests) with her, and only that one. She needs nothing but ssh, and gets no shell on your machine.

`view`, `send` or `attach`: you choose, for each person and each session. Everything she does is logged, and taking it back works at once.

### 16:48: Two agents. One file. Nobody noticed.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-richardson-1950.jpg">
  <img src="docs/images/operators/fort-richardson-1950-wide.jpg" alt="Three operators sit close together at a small switchboard, their cords crossing, 1950">
</picture>

Each works in its own clone, each is doing fine, and both have just changed `checkout.ts`. Normally you would find out tomorrow, in the merge.

Switchboard compares the clones, also across machines, and marks both in red while it is still a small problem.

### 03:17: The power goes out

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/montreal-1898.jpg">
  <img src="docs/images/operators/montreal-1898-wide.jpg" alt="The long rows of operators in the Montreal telephone exchange, around 1898">
</picture>

In the morning you press `R`. Each agent is back in its old place, under its old name, [in the conversation it was in](#restoring-after-a-restart). That goes for Claude Code and Codex, and also for agents you had started by hand.

*The sessions and times above are made up; the keys and commands are real. The [photographs](docs/images/operators/README.md) are in the public domain and show real operators at work.*

## What it looks like

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/overview-phone.svg">
  <img src="docs/images/overview.svg" alt="The Switchboard overview: sessions with the status of their agents, and the colored screen of the selected one">
</picture>

The list shows your agents, whether they run in tmux or in screen, with those that wait for you
first, then those that are working or idle, and plain screen sessions last. Sessions with the
`agents:` prefix run on another machine, and `guests: anna (payment-gateway)` in the title says that
a guest is connected and looking at that session.
Below the list, Switchboard shows the screen of the selected session, with its colors. Its title
line has the usage limits of the agent's account as bars (`5h ████▏ 84%`: each block stands for
20 %; orange from 80 % and red from 90 %) and, when the screen holds more than fits, the hint
that `pgup` scrolls back.

### User chat

You and your guests talk to each other right beside the screen of a session, without leaving the
overview: `c` opens the room of the selected session and `C` a direct room for two. Every name has
a color of its own, `/who` shows who reads along, and a line that starts with `/` is a command.
Nothing in the chat is ever typed into a session or read by an agent. See [Chat](#chat).

![The owner and two guests chat beside the screen of an agent at work in a feature branch](docs/images/chat-demo.svg)

Want a place to run agents in, with an app for the desktop and the phone? [herdr](#switchboard-and-herdr)
does that well. Switchboard connects agents where they already run, in tmux, GNU screen and herdr-core, and
its teams decide who may talk to whom.

## Contents

- [A day at the switchboard](#a-day-at-the-switchboard)
- [What it looks like](#what-it-looks-like)
- [What you can do](#what-you-can-do)
- [Working with tmux and screen](#working-with-tmux-and-screen)
- [Switchboard and herdr](#switchboard-and-herdr)
- [Requirements](#requirements)
- [Installation](#installation)
- [Quick start](#quick-start)
- [Interactive overview](#interactive-overview)
- [Commands](#commands)
- [Agent status](#agent-status)
- [Restoring after a restart](#restoring-after-a-restart)
- [Notifications](#notifications)
- [Several hosts](#several-hosts)
- [Agents that talk to each other](#agents-that-talk-to-each-other)
- [Guests](#guests)
- [Chat](#chat)
- [Known limitations](#known-limitations)
- [Code structure](#code-structure)
- [Roadmap](#roadmap)
- [Security](#security)
- [License](#license)

## What you can do

- **See every agent at a glance.** The overview lists the agents in your tmux panes and all your
  screen sessions, and marks the agents as `waiting`, `working` or `idle`. Those that wait for you
  come first, and `tab` jumps from one to the next.
- **Look without attaching.** The screen of the selected session is shown live below the list.
  `peek` does the same on the command line.
- **See what happened while you were away.** `h` shows the history of an agent: when it worked,
  waited and was idle, for how long, which tools it used and what it asked.
- **Type into a session.** Send a line of text, or just Enter, without attaching. Drop or paste a
  local file onto a remote session, or name it in the line you send, and Switchboard uploads it
  there first.
- **Watch usage limits.** The overview shows how much of the five-hour and the weekly usage limit
  of the selected agent's account is used, in orange from 80 % and in red from 90 %.
- **Keep an eye on git.** A column shows the branch of each session's directory, how far it is
  ahead of or behind its upstream, and what is changed. When two agents change the same file in
  different clones of one repository, on this machine or on others, both are marked in red before
  their work meets in a merge.
- **Get alerted.** When an agent starts to wait for you or finishes its turn, Switchboard can send
  a push message through ntfy, show a desktop notification, run a command of your own, or ring
  the bell in the overview.
- **Answer dialogs.** When an agent asks for permission or offers choices, pick one from the
  overview. Switchboard asks you to confirm the label and sends nothing if the dialog has changed
  in the meantime. Add a text to say what the agent should do instead, or to answer a question
  in your own words.
- **Attach when you need to.** `enter` attaches to the pane or the session; `Ctrl-b d` in tmux and
  `Ctrl-a d` in screen bring you back to the overview.
- **Start agents.** `n` in the overview starts an agent in a new detached session in the
  directory you type, on any host, and `N` starts a plain shell there; `tab` completes the
  directory, then pick the agent's command, with flags and environment variables, from profiles
  or edit it. New sessions are named after the directory and what runs in them, and get the size
  of your terminal. `switchboard new` starts an agent on the command line.
- **Pick up after a restart.** Sessions do not survive a restart of the machine. Switchboard
  remembers what ran in your screen sessions and which agents ran in tmux, and starts them again with
  one key: each in its old directory and under its old name, agents resuming their conversation, other
  commands typed into a new shell. This also works for sessions started without Switchboard and on
  other hosts.
- **Watch several machines.** Sessions on other hosts that you reach with ssh appear in the same
  overview and can be used the same way. `switchboard host install` sets up a host in one step.
- **Let agents work together.** Agents in a team see each other, exchange messages and files,
  and wait for each other; an idle agent is woken when a message arrives for it, also across
  machines, where a key that only serves the relay is enough. Limits, a log and a pause keep it
  under control. Each team gets its own color, shown as a lane next to its members in the
  session list and behind its name in `switchboard team`, and its members are kept next to each
  other in the list.
  Standing [instructions for a team](#team-instructions) reach every member in each new or resumed
  session.
- **Let others in.** Share sessions with colleagues, who connect with any ssh client and see
  only what you shared: to watch, to send input and answer dialogs, or to attach. Everything they
  do is logged, and taking a share back applies at once.
- **Chat with them.** You and your guests write to each other in the overview: in the room of a
  session, beside its screen, or directly. Nothing in the chat reaches an agent.
- **Complete with Tab.** Commands, sessions, teams, guests, hosts and even the choices of an open
  dialog complete in bash, zsh and fish, see [Tab completion](#tab-completion).
- **Work with several agents.** Claude Code, Codex, Gemini CLI, Qwen Code and GitHub Copilot CLI
  report their status through hooks, aider through its notification command, and any script or other agent with
  `switchboard notify`.

## Working with tmux and screen

Switchboard works with tmux and with GNU screen, and mixes them. It needs no setting: what is
installed is used, and one of the two is enough. It assumes one way of working, and fits best if you
follow it:

1. **One agent per pane or session.** Give each agent a tmux window or a screen session of its own,
   usually one per project or Git clone. Name it after the project, because you address agents by
   name:

   ```sh
   tmux new -s api -n api -c ~/src/api      # tmux: the name of the window counts
   screen -S api                            # screen: the name of the session counts
   ```

   Then start the agent in it. Or do it in one step, with the session marked as an agent from the
   start:

   ```sh
   switchboard new api --in tmux -C ~/src/api -- your-agent --resume
   switchboard new api --in screen -C ~/src/api -- your-agent --resume
   ```

2. **Detach, never quit.** Leave with `Ctrl-b d` in tmux and with `Ctrl-a d` in screen. The agent
   keeps running, also when your ssh connection drops, and you can come back to it at any time.
3. **Work from the machine that runs the agents.** Log in with `ssh -t host` and start
   `switchboard` (or `swb`) there. To keep the overview itself running across disconnects, start
   it in a tmux window or screen session of its own.
4. **Attach only for real work.** Use the overview to see who needs you, answer simple dialogs
   and send short replies. Attach with `enter` when you want to talk to an agent at length, and
   detach to return to the overview.

### What is different

| | tmux | GNU screen |
|---|---|---|
| Listed | every pane that runs an agent; shells and editors in other panes stay out | every session, also plain shells |
| Name | that of the window if you gave it one, otherwise of its directory; a second agent in the window is `NAME-2`; a pane you move beside others keeps its name | that of the session |
| Rename; teams follow | `tmux rename-window -t api gateway` | `screen -S api -X sessionname gateway` |
| `enter` | shows the pane in a view of its own | `screen -x` |
| Back to the overview | `Ctrl-b d`; if the overview runs in the same tmux, the key that tmux shows when you attach | `Ctrl-a d`; `Ctrl-a a d` if the overview runs in screen |
| Others attached to it | keep their window and its size, unless they look at the same window | get the size of your terminal |
| Lines to scroll back | 2000, or `history-limit` | 1000 if started by Switchboard, otherwise 100, or `defscrollback` |
| Mouse | tmux has its own switch, `set -g mouse on` or `off` | `M` in the overview |
| Agent ended | a pane you started by hand stays listed as `exited` until it closes | the session stays until its shell ends |
| [Restore after a restart](#restoring-after-a-restart) | the agents, each in its old tmux session | every session, also plain shells |
| [Share with guests](#guests) | the agent's pane alone; shares from before 0.25.0 cover only screen until you give them again | the session |
| Needed | 3.2 or newer; 3.0 works, but gives everybody the size of the smallest terminal | 4.09 or newer |

Everything else is the same for both: status, live screen, history, typing, answering dialogs,
messages, waking, teams, usage limits, notifications, other hosts and restarting agents in place.

The list says where in tmux an agent is, as in `tmux work:2.1`, and follows it when you move its pane.
When the tmux server ends, by itself or with the machine, its agents can be restored, each in its old
tmux session. A guest who attaches to an agent in tmux sees its pane alone, never your other windows.

### Where new agents start

`n` and `N` in the overview begin with tmux, and from then on with the one you used last on that host;
`up` and `down` choose the other. `switchboard new` takes the one it runs in itself, else screen, or
tmux where screen is not installed or as old as the one macOS brings along; `--in tmux` and
`--in screen` choose for one call. To always begin with the same one, set it in
`~/.config/switchboard/config.toml`:

```toml
[start]
multiplexer = "tmux"
```

Which one to use is up to you. tmux is more common, and shows several panes side by side. With
screen, every session is a process of its own, so one that crashes takes no other along; tmux keeps
all of them in one server.

### herdr-core

Switchboard also works with [herdr-core](https://github.com/herdrdev/herdr-core), the runtime below
the Herdr app. Its agents stand in the same list and can be in the same teams. What holds for tmux
holds for it as well, except for this:

- **Finding agents.** An agent that reports its status to herdr-core appears by itself, and so does
  one whose hooks or screen Switchboard knows. Looking never starts herdr-core.
- **Starting agents.** `--in herdr-core`, `up` and `down` in the overview, or `multiplexer =
  "herdr-core"`. This starts herdr-core if it does not run.
- **Back to the overview** with `Ctrl-\`. Guests leave with `Ctrl-b d`.
- **Renaming.** herdr-core cannot rename a terminal, so a label holds the name: `herdr-core label t7
  switchboard.name=gateway`.
- **Attached or not.** herdr-core does not tell, so the list does not say it.
- **Restoring.** Switchboard starts the agents again, in the same terminal where herdr-core kept it
  (`--keep`).
- **Sharing.** Shares from before Switchboard knew herdr-core do not cover it until you give them
  again.
- **No walls inside.** Every agent in herdr-core can read and use all its terminals with the command
  of herdr-core. Teams do not change that.

The older terminal app, herdr 0.9, has terminals of its own. Switchboard does not show them.

### Tips

- **A tmux server of your own.** Agents on another server than the default one (`tmux -L`, or a
  `TMUX_TMPDIR` of its own) are found through their hooks.
- **Agents you respawn.** `tmux respawn-pane` starts a new session for Switchboard: unread messages of
  the old one are lost. `switchboard restart` keeps them.
- **Copy mode and synchronized panes.** Switchboard refuses to type into a tmux pane in copy mode,
  where the text would be lost, and while `synchronize-panes` is on, where it would reach every pane
  of the window.
- **Windows of screen.** A screen session can have several windows. Agents that report through hooks
  also report their window, and Switchboard reads and types into that window. Without hooks it uses
  window 0, so start the agent in the first window or use `-w` with `peek`, `type` and `answer`. In
  tmux, every agent has an entry of its own, so there is nothing to choose.
- **The overview inside tmux or screen.** Its own session is marked `(here)` in screen and cannot be
  attached. Inside tmux, `enter` switches to the pane instead of nesting one tmux in another.
- **Scrollback.** `PgUp` in the overview and `peek -n 0` show it. For more lines, set
  `set -g history-limit 10000` in `~/.tmux.conf`, or `defscrollback 10000` in `~/.screenrc`; both
  apply to windows opened after the change.
- **Several viewers.** You can attach to the same agent from several terminals at once. Everybody
  types into the same agent.
- **The width of your terminal.** In tmux, those who look at the same window share its size. In
  screen, attaching through Switchboard fits the window to your terminal, also when a wider or
  narrower one is still attached somewhere; plain `screen -x` keeps the old size then. The other
  terminal stays attached and shows the new size; press `Ctrl-a F` there to fit the window to it
  again.
- **After an update from before 0.23.0**, run `switchboard mcp install` once more: it now also
  passes `TMUX` and `TMUX_PANE`, so that agents in tmux can use the tools.

## Switchboard and herdr

[herdr](https://herdr.dev) is another open-source tool for running many coding agents in the
terminal. Both show at a glance which agent works, which is done and which waits for you, and
both reach other machines over ssh. They stand on different foundations:

- **herdr is a terminal multiplexer of its own**, rebuilt around agents. The agents run in its
  panes, tabs and workspaces, a background server keeps them running when you detach, and you see
  several agents live side by side.
- **Switchboard is a control room on top of what you have:** tmux, GNU screen and [herdr-core](#herdr-core). The agents run in ordinary panes
  and sessions, including the ones you started by hand, and keep running without Switchboard, which
  runs no daemon. You look at one screen at a time and attach for real work.

| | herdr (terminal app) | Switchboard |
|---|---|---|
| Agents run in | panes of herdr's own server | your tmux panes, GNU screen sessions and herdr-core terminals, also existing ones, mixed in one list |
| When the tool is gone | the herdr server keeps them; after a full restart of the server, the layout comes back, the processes do not | tmux, screen or herdr-core keeps them; Switchboard has no server to lose |
| Several agents at once | tiled panes, live side by side | a list with status, and the live screen of the selected agent |
| Status | the agent's process and the bottom of its screen, by detection rules for more than 20 agents; some agents report their state themselves | hooks of Claude Code, Codex, Gemini CLI, Qwen Code and GitHub Copilot CLI, the notification command of aider, and `switchboard notify` for anything else; reading the screen as a fallback for Claude Code and Codex |
| Dialogs | type into the pane, or send keys through the socket API | read from the screen and answered by the label of a choice, from the overview or the command line, checked against what the dialog showed |
| Other machines | `herdr machine add`, over SSH, with a herdr server on each machine | `[[host]]` in the configuration, over your system ssh with `~/.ssh/config`; nothing runs on the host between uses |
| Agents working together | a socket API through which agents open panes, read other panes, type into them and wait for each other; its documentation describes no access control between agents | messages and files through MCP tools; teams decide who may see and talk to whom, idle agents are woken, with limits, a pause and a log, also across hosts; agents never type into each other's terminals |
| Other people | several clients can attach to one server; guest access is not described | [guests](#guests) through Switchboard's own SSH server, with view, send or attach per session, and an audit log |
| Notifications | inside herdr, in the terminal or as system notifications, with sounds | terminal bell, desktop, ntfy push, or any command |
| Platforms | Linux, macOS, Windows | Linux, macOS and the BSDs, wherever tmux or GNU screen runs |
| License | Apache-2.0 | Apache-2.0 |

herdr suits you if you want a new terminal workspace built around agents, with panes side by side
and detection for many agents. It looks after the agents in its own panes; according to its
documentation, it does not look into tmux sessions. Switchboard suits you if your agents live in tmux
or screen, on your machine or on servers, and should stay there, and if you want to answer dialogs
without attaching, let other people in with limited rights, or let agents work together under
rules you set. The [wiki](https://github.com/jagottsicher/switchboard/wiki/switchboard-and-herdr)
has the details.

The facts about herdr are taken from its documentation at herdr.dev in December 2026 (version
0.9.5) and describe its terminal app; herdr also offers a separate native and mobile app. They
may have changed since; corrections are welcome as issues.

### What Switchboard adds

Each of these tools does something better than Switchboard: herdr and the desktop apps of the vendors have
windows side by side, run on Windows and come with apps for the phone. Switchboard is there for what lies
between them:

- **All places in one list.** tmux, GNU screen and herdr-core, on all your machines.
- **Messages between vendors.** Claude Code can reach its own other sessions by itself. Switchboard also
  connects it with Codex, Gemini CLI, Qwen Code and GitHub Copilot CLI, with files, an inbox and a log.
- **Rules between agents.** Teams decide who sees whom and who talks to whom.
- **Other people, one session at a time.** [Guests](#guests) watch, type or attach, and nothing more.
- **Dialogs answered by label**, after checking that the same dialog is still open.
- **A warning before the merge**, when agents in different clones change the same file.

Inside herdr-core, every agent can use all terminals with the command of herdr-core itself. Teams of
Switchboard do not change that.

## Requirements

- Linux or another Unix-like system
- tmux (3.2 or newer) or GNU screen (tested with 4.09 and 5.0); one of the two is enough
- Optional: [herdr-core](https://github.com/herdrdev/herdr-core), tried with 0.1.23
- Go 1.26 or newer to build from source
- For other hosts: ssh access without a password prompt, for example with a key in your ssh agent

## Installation

### Package managers

Debian, Ubuntu and their derivatives (amd64, arm64, armhf) install Switchboard from its signed apt
repository:

```sh
curl -fsSL https://pkg.switchboard.jens-schendel.com/signing-key.asc | sudo gpg --dearmor -o /usr/share/keyrings/switchboard.gpg
echo "deb [signed-by=/usr/share/keyrings/switchboard.gpg] https://pkg.switchboard.jens-schendel.com/apt stable main" | sudo tee /etc/apt/sources.list.d/switchboard.list
sudo apt update
sudo apt install switchboard-tui
```

Fedora, RHEL and their derivatives use the rpm repository:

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

openSUSE uses the same repository, but needs its own file, because three things differ there:
zypper reads `/etc/zypp/repos.d/`, not `/etc/yum.repos.d/`; its `gpgcheck=1` would also require a
signature on the repository index, which this repository does not carry (dnf does not check the
index by default, which is why the block above can use it); and openSUSE ships an unrelated
package of its own called `switchboard` — elementary OS's settings app — at a much higher version
number, so `priority` is what keeps this one from being overwritten by it:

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

Every package is still checked against the signing key — that is what `pkg_gpgcheck=1` does — and
`zypper update` then reports "the following package update will NOT be installed: Switchboard"
instead of replacing it with the unrelated one.

On macOS and Linux, Homebrew installs it from its tap:

```sh
brew install jagottsicher/switchboard/switchboard
```

The packages of apt and dnf bring GNU screen along unless screen or tmux is there. They put `switchboard` into `/usr/bin` (Homebrew: its
own `bin`) and add the short name `swb`. Updates come with the usual `apt upgrade`, `dnf upgrade`,
`zypper update` or `brew upgrade`. The `.deb` and `.rpm` files are also attached to every release.

The package is called `switchboard-tui` rather than `switchboard`, because an unrelated program of
that name — elementary OS's settings app — is packaged by many distributions at a much higher
version number, which both apt and zypper would resolve to instead. Only the package name changes:
the program is still `switchboard`, still with `swb` as its short name, still reading
`~/.config/switchboard/config.toml`. An install from the old name — `switchboard`, or the earlier
`switchboard-ai-tui` — is taken over automatically by `dnf upgrade` and `zypper update`; apt needs
`sudo apt install switchboard-tui` once, because it acts on the takeover only when the new package
is actually pulled in.

### Release binaries

Every [release](https://github.com/jagottsicher/switchboard/releases) has ready-made binaries for
Linux (amd64, arm64, ARMv7, ARMv6), macOS (amd64, arm64), FreeBSD (amd64, ARMv7), OpenBSD and
NetBSD (amd64, arm64). Download the archive for your platform, check it and put the binary into a
directory in your `PATH`:

```sh
sha256sum -c --ignore-missing checksums.txt
tar xzf switchboard_*_linux_amd64.tar.gz
install -m 0755 switchboard ~/.local/bin/
```

To update, do the same with a newer release.

### From source

```sh
go install github.com/jagottsicher/switchboard/cmd/switchboard@latest
```

The binary ends up in `$(go env GOPATH)/bin`, usually `~/go/bin`. Make sure that directory is in
your `PATH`. To install it somewhere else, such as `~/.local/bin`, set `GOBIN`. To get the current
development state instead of the latest release, use `@develop`:

```sh
GOBIN=~/.local/bin go install github.com/jagottsicher/switchboard/cmd/switchboard@develop
```

Run the same command again to update. `switchboard --version` shows which version you have.

### Setting up the agents

Installing Switchboard is not the last step. A package is installed for the whole machine, but the
hooks and the status line command live in the settings of each user, so every user sets them up
once on every machine where agents run:

```sh
switchboard hooks install                  # Claude Code
switchboard hooks install --agent codex    # Codex, if you use it
```

It shows what it is going to change, asks first and writes a backup. Without it, Switchboard still
lists your sessions and reads the status from the screen, but:

- the overview shows no usage limits, because they come from the status line command,
- agents are not woken when a message for them arrives,
- `restore` cannot resume the exact conversation and falls back to the latest one in the
  directory,
- the status is less precise, for example a permission dialog is noticed later.

For Claude Code, it also sets `CLAUDE_CODE_DISABLE_MOUSE=1` in the `env` section of
`~/.claude/settings.json`, unless that section names the variable already. Claude Code otherwise
switches on mouse tracking and keeps switching it on, and inside screen every mouse movement then
reaches the agent as text such as `35;28;55M`. Agents that Switchboard starts get the variable
anyway; the setting covers those you start yourself. `hooks uninstall` leaves it in place. Agents
that already run pick it up when you start them again.

Run it again after moving Switchboard to another path, and whenever these features stop working:
the hooks contain the absolute path of the binary, and a tool that rewrites the settings file may
drop them. `switchboard hooks print` shows what belongs there. For other hosts,
`switchboard host install` sets up the hooks for you (see [Several hosts](#several-hosts)).

### Short name `swb`

`swb` is the short name for Switchboard. It is the same program: every command works the same
way under both names, and the help shows the name you used. The apt and rpm packages and Homebrew
create it. The archives and `go install` do not, so there you add the short name yourself, either
as a link next to the binary or as a shell alias:

```sh
ln -s switchboard "$(dirname "$(command -v switchboard)")/swb"  # works in scripts and over ssh
alias swb=switchboard                                        # interactive shells only
```

The link follows the binary, so updating Switchboard updates `swb` as well.

### Tab completion

Tab completes the whole command line of `switchboard` and `swb` in bash, zsh and fish: commands and
flags, and the values there are at that moment, each with a short description.

- **Sessions** by name, by PID once you type a digit, or by a part of the name: `peek gate` finds
  `api-gateway`. Those that wait for you come first, and sessions of other hosts show as `HOST:NAME`.
- **What fits the rest of the line**: `team remove --from shop` offers the members of that team,
  `unshare api --from` the guests who have it, and `tell` the agents this session may write to.
- **Choices of an open dialog** after `answer SESSION`, messages after `--reply`, chat rooms, files
  shared in the chat, and hosts from your configuration and `~/.ssh/config`.
- Where only you know the text, a hint says what is expected. fish cannot show it.

The packages and Homebrew install it; open a new terminal after the installation. Otherwise add one
line to the startup file of your shell:

```sh
eval "$(switchboard completion bash)"       # ~/.bashrc
eval "$(switchboard completion zsh)"        # ~/.zshrc
switchboard completion fish | source        # ~/.config/fish/config.fish
```

Tab only reads: it changes nothing and never connects to another host. The sessions of other hosts
are the ones the overview or `list --on HOST` saw last, unless an ssh connection to the host is open
already. `switchboard completion powershell` prints a script for PowerShell, which is less tested.

### Configuration file

Switchboard works without any configuration. Its settings go into
`~/.config/switchboard/config.toml` (or `$XDG_CONFIG_HOME/switchboard/config.toml`). The overview
creates this file and its directory the first time it starts, with every setting commented out as
an example, so you only remove the `#` in front of what you need. It never changes a file that is
there. The apt and rpm packages install the same file as
`/usr/share/doc/switchboard-tui/config.example.toml`, and the archives contain it as
`config.example.toml`. A package cannot create the file itself, because it is installed for the
whole machine and not for one user.

## Quick start

On the machine that runs your agents:

```sh
switchboard hooks install                                # agents report their status
switchboard new api -C ~/src/api -- your-agent --resume  # or use your existing sessions
switchboard                                              # open the overview
```

Hooks are provided for Claude Code, Codex, Gemini CLI, Qwen Code and GitHub Copilot CLI; see
[Agent status](#agent-status).
Without hooks, Switchboard still recognizes Claude Code and Codex from their screens, and other agents can
report through `switchboard notify`.

## Interactive overview

Run `switchboard` (or `swb`) without a command to open the overview. The upper part lists the
agents in tmux and all screen sessions of this machine and of the
[configured hosts](#several-hosts), mixed together
regardless of host, with agents that wait for input at the top, then working and idle ones, plain
screen sessions last. Within each of those groups, the one that changed most recently comes first:
for an agent, when it last changed status; for a plain session, when its screen last visibly
changed. `overview.group_by_host` in the [configuration file](#configuration-file) sorts by host
instead, as Switchboard did before 0.12.1; `switchboard list` follows the same setting.

Attaching to a session by hand, whether a plain shell or an agent paused to work on something
else, and detaching again brings it back above ordinary working or idle sessions, though never
above one waiting for you right now: it is the one session most recently worked on this way. A
session used that way at some earlier point, but no longer the most recent one, settles among
idle agents instead of piling up at the very top forever or sinking to the bottom with one nobody
ever attached to. Attaching this way from within Switchboard is always noticed right away;
attaching outside it, such as a bare `screen -x`, is only noticed while an overview or
`switchboard serve` happens to be polling the session at the time, see
[Known limitations](#known-limitations).

The lower part shows the screen of the selected session with its
colors and follows it live. While you scroll it back with `PgUp`, it pauses and keeps showing the
same lines, without colors, until you scroll down to the end again or press `esc`. Lines wider than
the view, from a session that last ran in a wider terminal, are wrapped. The title line of the view
also shows the [usage limits](#usage-limits) of the selected agent's account. The list takes at most
two fifths of the terminal and scrolls when there are more sessions; the rest stays free for the
screen. The overview refreshes every two seconds.

| Key | Action |
|---|---|
| `↑`/`↓`, `k`/`j`, `g`/`G` | Select a session; `↑`/`↓` and `k`/`j` wrap around at the ends |
| `tab`/`shift+tab` | Jump to the next or previous agent that waits for you, on any host |
| `enter` | Attach to the pane or session; `Ctrl-b d` in tmux and `Ctrl-a d` in screen bring you back to the overview |
| `PgUp`/`PgDn` | Scroll the screen of the selected session back into its scrollback and forward again; `esc` returns to the live screen |
| `s` | Type a line and send it to the selected session with Enter; an empty line sends only Enter. While the agent shows a dialog Switchboard can read (those of Claude Code and Codex), nothing is sent, and the next `s` offers the line again (`switchboard type` refuses too, unless given `--force`) |
| `M` | Switch the mouse tracking of the selected session off, or on again (see below) |
| `h` | Show the history of the selected agent instead of its screen, and back |
| `m` | Show the messages the selected session sent and received, and back |
| `i` | Write or change the standing instructions of the selected session's team in your editor (see [Team instructions](#team-instructions)) |
| `t` | Show the teams and change them: add or remove members, create, rename, recolor or delete a team (see [Teams in the overview](#teams-in-the-overview)) |
| `c` | Open the chat of the selected session and write in it, beside its screen or, on a narrow terminal, in its place (see [Chat](#chat)) |
| `C` | Open the chat with one person directly; `tab` picks the person |
| `n` | Start a new agent: type its directory, then pick or edit its command, and it starts on the host of a session moved to on purpose, or locally when none was (for instance right after a restart, with only restored remote sessions in the list); `tab` completes the directory; `up` and `down` choose tmux or screen, then the command, and `ctrl+r` resumes |
| `N` | Start a new session with a login shell and no agent, the same way as `n` |
| `R` | Start the sessions again that ran before a host restarted, after confirming with `y`; `f` forgets them instead (see [Restoring after a restart](#restoring-after-a-restart)) |
| `x` | Restart the selected agent in its session, in the same conversation, after asking; `a` instead of `y` takes every idle agent of the host |
| `I` | Read and answer the invitations to teams of other hosts; shown while one waits |
| `1`–`9` | Answer the dialog of a waiting agent with that choice, after confirming its label with `y`, or with `t` to add a text |
| `/` | Filter by session name, status, directory or message; `esc` clears the filter |
| `a` | Show only agents, or all sessions |
| `r` | Refresh now (the key help leaves it out, the overview refreshes by itself) |
| `q` | Quit |

The key help shows `1-N answer` when the selected session waits in a dialog whose choices could
be read. After a digit, Switchboard reads the dialog again and asks, for example,
`Answer 41207.billing-api with y, t adds text (other key cancels): 3 "No"`. Only `y` sends the
choice. Right before sending, the screen is read once more, and if it no longer shows the same
dialog, nothing is sent.

`t` asks for a text that goes with the choice:

- After "No" in a permission dialog, the text tells the agent what to do instead. Switchboard sends
  the choice, waits until the agent shows its empty input line, and then types the text as the next
  prompt. If text you left unsent stands in the input line, the text is not typed, so that the two
  do not go out as one prompt; Switchboard says so.
- "Type something." in a question opens a text field in the dialog. Switchboard types the text
  only when the screen shows the same question with the selection on that choice, and presses
  Enter only when the field shows the text as typed. For this choice, `y` asks for the text as
  well.

Text is never typed while a dialog could take it as a choice. If the agent does not get ready in
time, or the field shows something else, Switchboard stops and says so; attach to check.

**Uploading a file.** A path to an existing file — dropped onto the terminal, pasted from the
clipboard, or simply part of the line you type with `s` or `switchboard type` — is uploaded to the
selected session's working directory before it is sent, and the path in the text is replaced with
the uploaded one; a drop onto the list itself, without opening `s`, uploads it right away with
nothing typed or sent. This works for any file, not only images, whatever quoting or escaping your
terminal adds, and for a Windows path copied on the Windows side of a WSL install (as it looks on
the clipboard, quoted or not: `"C:\Users\...\x.png"`). An existing file at the destination is
never overwritten; a name already there gets a number. The footer shows
"drop/paste a path to upload" whenever this applies. It only ever uploads to a **remote** session
reached through Switchboard's own connection to that host — the normal case when a configured host
is selected. A local session already has a valid path, so nothing is uploaded there; and a session
you reach by logging into the other machine yourself and starting Switchboard there sees only its
own files, not the ones on the machine you typed or dropped from. The uploaded file lands as an
untracked file in a git working tree; an agent that later runs something like `git add -A` there
can commit it. This also catches a path that happens to be valid on the remote host too — the
same repository checked out at the same place on both machines, say — uploading the local copy
there and pointing the message at that instead of the one already on the remote host;
`switchboard type --no-upload` types the text exactly as given, with no path rewritten.

`h` switches the lower part between the screen of the selected session and its history, which
`switchboard history` prints as well:

```
14:02:11      working    1m32s  Read, Bash ×2, Edit
14:03:43      waiting      12s  Permission requested: Bash
14:03:55      working    2m10s  Bash, Edit
14:06:05      idle       4m06s+
```

Each line is a stretch of time in one status, with its start, how long it lasted (`+` while it
lasts), and the tools the agent used or what it asked. The history comes from the events the
hooks and `notify` report, so changes that send no hook event, such as an interrupt with Esc, are
not in it. It covers the latest 2000 events of the session; the event log is removed when the
session ends.

A program in a session can switch on mouse tracking. screen keeps it for the session and switches
it on in your terminal whenever you attach. If the program ends or crashes without switching it
off, every mouse movement then shows up there as text such as `35;28;55M`. `M` switches it off
from outside, without sending anything to the program, and switches it on again if pressed once
more. Claude Code switches mouse tracking on by itself and keeps switching it on while it runs, and
screen 4 turns its mouse reports into such text. Agents that Switchboard starts therefore get
`CLAUDE_CODE_DISABLE_MOUSE=1`, unless the command or `-e` sets the variable itself. For an agent
started otherwise, `M` cannot keep tracking off: `switchboard hooks install` sets the variable in
`~/.claude/settings.json` (see [Setting up the agents](#setting-up-the-agents)), and the agent
needs a restart to pick it up. When `M` switches off the mouse of such an agent, the status line
says so.

`n` and `N` suggest the directory the overview was started in; on another host, the parent
directory of the selected agent there, or the home directory. `tab` completes the directory on
that host the way a shell does: only directories are offered, hidden ones when the name starts
with a dot, and when several match, a second `tab` lists them. The new session is named after
the directory and what runs in it: the program of the command for an agent, `sh` for a shell.
In `~/src/billing.api`, `n` starts `billing-api-claude` and `N` starts `billing-api-sh`; a name
that is taken gets a number, as in `billing-api-claude-2`. An agent session runs the command
through the login shell of its host. That is not quite the `PATH` of an interactive terminal: a
login shell reads `/etc/profile` and `~/.profile` (or `~/.bash_profile`), not `~/.bashrc`, so
Switchboard adds the directory of the agent when it finds it in its own `PATH` or where installers
such as `npm` and `nvm` put programs. When the agent ends, for example with `/exit`, the session does
not end with it: it asks
`Close this session? [y/N]`. `y` closes it; anything else, also `Enter` or `Ctrl-C`, keeps
it open with a login shell in the same directory, and the agent is listed as `exited`. If the
command failed, the session shows its exit status first, so the problem can be seen and fixed
right there, for example by setting an absolute path in the configuration (see below) or by
having `~/.profile` source `~/.bashrc`. `switchboard new` and `restore` start their sessions the
same way. The new window gets the size of the terminal the overview runs in, instead of
the 80×24 that screen gives a detached session, so that it shows in full in the overview and
fills the terminal when you attach. `switchboard new` does the same when it runs in a terminal.
The new session is selected as soon as it appears; if "agents only" (`a`) or the filter would
hide it, the overview switches them off and says so. `~` stands for the home directory on that
host.

While `n` or `N` asks for the directory, `up` and `down` choose between tmux and screen, where both
are installed; what the arrows change is colored. At first it is tmux, later the one you used last
on that host. After the directory, `n` asks for the command of the agent. Here `up` and `down`
choose the agent, and `ctrl+r` changes its command between starting anew and resuming an earlier
conversation, such as `claude` and `claude --resume`. You can edit the line before you press
`enter`, to add flags or set environment variables in front. `esc` goes back to the directory. The
next agent starts with the choice you made last, and `ctrl+r` is off again. To offer other commands,
set one in the configuration file, or set several profiles, each with flags and environment
variables of its own:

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

The other agents installed on that host follow in the list: Codex, Gemini CLI, Qwen Code, GitHub
Copilot CLI, opencode and aider. They are offered after your own commands, unless one of those
starts the same agent. `ctrl+r` works for all of them except opencode. Codex is offered with
`--no-daemon`: since version 0.157, its sessions otherwise share one background server, which keeps
the environment of the session that started it. Switchboard ignores what the hooks of that server
report, because it may belong to any of its sessions, and goes by the screen instead. With
`--no-daemon`, the session has no `codex agents` and no remote control.

**Proxied agents.** A proxied agent is Claude Code with `ANTHROPIC_BASE_URL` set, so that it sends its
requests to another address: usually the headroom proxy, which trims the context. All profiles with `proxied = true` share
one address:

```toml
[start]
proxy = "http://127.0.0.1:8787"   # the default
```

When the proxy changes, press `ctrl+p` while `n` asks for the command, and type the new URL. `enter`
puts it into the command line and saves it as `proxy` in the configuration file, for the next agents
as well; this also turns a command that is not proxied into a proxied one. Once `proxy` is set, `n`
offers `claude` proxied too, unless you have set a command or profiles of your
own. A profile that sets `ANTHROPIC_BASE_URL` in its `env` keeps its own address, and `ctrl+p` changes
it for that one start only. The address is used on the host the agent runs on, so `127.0.0.1` means
that host. Agents that are already running keep the address they were started with. Environment
variables reach the command through `env`, so they work with every login shell, on remote hosts as
well.

**A proxy on another machine.** If `proxy` is not a loopback address such as `127.0.0.1` or
`localhost`, it is taken for a [headroom](https://github.com/headroomlabs-ai/headroom) proxy with a
token (`HEADROOM_PROXY_TOKEN` on the server). Put the same token into
`~/.config/headroom/proxy-token` on every machine that runs agents, readable only for you:

```sh
mkdir -p ~/.config/headroom
(umask 077; cat > ~/.config/headroom/proxy-token)   # paste the token, enter, Ctrl-D
```

Switchboard then starts a small relay with each agent, on the loopback interface and only for as long
as the agent runs. It adds the token to the requests of the agent and of headroom's MCP server, so the
token never appears in a command line, in the environment of the agent or in the files of Switchboard.
Without the token file no agent starts, and an address that does not answer like headroom never gets
the token. With `http://`, the token and the login of the agent cross the network unencrypted: use
that only in a network you trust, otherwise `https://` or a VPN such as WireGuard. For any other
service, such as DeepSeek or a gateway, set `ANTHROPIC_BASE_URL` in the `env` of a profile instead of
`proxied`; it never gets the token.

**Codex and other proxies.** Each agent gets the address in the variable it reads: Claude Code in
`ANTHROPIC_BASE_URL`, Codex and Qwen Code in `OPENAI_BASE_URL` with `/v1`, Gemini CLI in
`GOOGLE_GEMINI_BASE_URL`. Once `proxy` or `codex_proxy` is set, `n` offers Codex proxied as well, and
`ctrl+p` on its line changes only its own address. Any other proxy or gateway works too, also one that
wants its token in a header of its own:

```toml
[start]
proxy = "https://gateway.example.org"
codex_proxy = "https://gateway.example.org/openai/v1"    # default: proxy with /v1
proxy_token_header = "x-litellm-api-key"                 # default: the one of headroom
proxy_token_file = "~/.config/switchboard/proxy-token"   # default: ~/.config/headroom/proxy-token
```

With `proxy_token_header`, Switchboard sends the token to your address without checking that headroom
answers there, also on this machine. Codex itself ignores `OPENAI_BASE_URL`; Switchboard reads it from
the command line and hands it on in a profile of Codex, which it removes when the session ends (Codex
0.134 or newer). What you change in such a session, for example the model, stays in the profile you
started with, or in `~/.codex/switchboard.config.toml`. The login of Codex goes to that address, so use
only a proxy you trust. For aider, opencode and GitHub Copilot CLI, which know many services, set their
own variables in the `env` of a profile. Gemini CLI follows the address only with an API key, not with a
Google login, and what `/auth` in Qwen Code saved goes before the variable. The token settings are read
on the machine the agent runs on, and one token serves both addresses. A gateway that is set up as a provider in the configuration of
Codex needs nothing here: start it with `codex --profile NAME`.

**Colors.** A hardcopy of screen holds only text. To show a screen with its colors, Switchboard
attaches an invisible display to the session for a moment: screen draws the window for it,
Switchboard records that, detaches again and shows the result. The display gets exactly the size
of the window, so the agent sees no change of size; the session shows as attached for a fraction
of a second. If that does not work, the overview shows the text alone. To switch it off:

```toml
[overview]
colors = false
```

Over ssh, start the overview with `ssh -t host switchboard`; without a terminal it exits with an
error. A command given to ssh runs without your interactive shell setup, so aliases do not apply
there and the binary has to be in the `PATH` of a non-interactive shell, or you call it with its
full path.

### Git

When the directory of a session is in a git repository, the `GIT` column shows its state, such as
`feature/rounding ↑2 ~3 !1`:

| Mark | Meaning |
|---|---|
| branch | the checked-out branch, or `@` and the commit when HEAD is detached |
| `↑2` `↓1` | commits ahead of and behind the upstream branch |
| `+1` `~3` `=1` `?2` | staged, modified, unmerged and untracked paths |
| `!1` | files that an agent in another clone of the same repository changed too |
| `git?` | git did not answer within two seconds |

The directory is the one the agent reported through its hooks, or else the one Switchboard last
saw for the session. The title line of the selected session names the other agent and the files,
for example `! Money.java also changed in payment-gateway`, and shows the upstream when it is not
the branch of the same name on `origin`. Changed files are those that differ from the upstream:
uncommitted ones and those in commits that are not pushed yet. Clones count as the same repository
when their `origin` URLs match, whether written for ssh or https; without an `origin`, only
worktrees of one repository on the same machine do. Two agents in the same working tree are not
compared, since they share their changes anyway.

Switchboard reads git at most every ten seconds per directory, never fetches and never takes the
index lock, so it does not get in the way of the agents. The column is left out when the terminal
is too narrow for it. `switchboard list` shows the same state in a `GIT` column, and
`list --json` includes it in full. Guests see the branch and the counts, but not which files
changed or where the repository is.

## Commands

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

`SESSION` is the full screen ID (`12345.name`), the PID, or a unique session name. For a session
on a configured host, put the host name in front: `HOST:SESSION`. `peek`, `type` and `answer` use
the window an agent reported, unless `-w` is given.

`answer` without a choice prints the question and the choices of the dialog. With a choice, it
picks the choice with exactly that label, regardless of case, and sends its digit without Enter.
Numbers are not accepted: the agent acts on a digit at once, and the numbers differ between
dialogs. A label that is not offered sends nothing. The choice goes to the dialog that is open at
that moment, which may be a newer one than you listed; the output names its question. `--text`
adds a text as `t` does in the overview, for example
`switchboard answer api No --text "Run the tests first"`.

`list` sorts sessions that need attention first. The status of an agent is one of:

| Status | Meaning |
|---|---|
| `waiting` | The agent needs input or a permission decision. |
| `working` | The agent is busy. |
| `idle` | The agent has finished its turn. |
| `exited` | The agent session has ended. |
| `unknown` | The session is marked as an agent, but nothing has been reported yet, or one of its menus is open. |

The commands end with one of these exit statuses, so that scripts can tell the cases apart:

| Status | Meaning |
|---|---|
| `0` | Everything worked. |
| `1` | The command failed. |
| `2` | Wrong arguments or flags. |
| `3` | A host could not be reached. |
| `4` | Part of the work was done and the rest failed, as the messages on stderr say; for example, `list --all` printed the hosts that answered, or `tell --team` reached only some members. |

The commands that agents call, `hook`, `statusline` and `mcp`, keep their own statuses, since an agent
reads some of them as a decision.

## Agent status

Switchboard combines three sources: hooks that the agent runs on its events, messages sent with
`switchboard notify`, and the visible screen of each session.

### Hooks

Each hook calls `switchboard hook`, which stores the event for the tmux pane or screen session it runs in
(taken from `$TMUX` and `$TMUX_PANE`, or `$STY` and `$WINDOW`). The hook prints nothing but the
[instructions of the session's teams](#team-instructions), always exits with status 0 and does not wait for tmux or screen, so it cannot block or slow down the agent. Problems are logged to `hook.log` in the
state directory (`$XDG_STATE_HOME/switchboard`, by default `~/.local/state/switchboard`).

Hooks are provided for Claude Code, Codex, Gemini CLI, Qwen Code and GitHub Copilot CLI, and aider
reports through its notification command (see [Other agents](#other-agents)). For Claude Code, run this on every
machine where your agents run:

```sh
switchboard hooks install
```

It shows what it is going to change, asks for confirmation, writes a backup and merges the hooks
into the user settings (`~/.claude/settings.json`, or `$CLAUDE_CONFIG_DIR/settings.json`). Existing
hooks and settings stay as they are; running it again replaces older Switchboard entries instead of
adding duplicates. If the settings change while it asks, for example because the agent wrote them,
it writes nothing and asks you to run it again. `--command` sets another hook command; it must run
`switchboard` or `swb` with the argument `hook`, so that later runs recognize the entries. Use
`switchboard hooks print` to see the settings without changing anything, and `switchboard hooks
uninstall` to remove them. Running agents usually pick up the change on their own; otherwise
restart them.

### Other agents

`--agent` picks another agent for `hooks print`, `hooks install` and `hooks uninstall`:

| Agent | Command | Where the hooks go | What it reports |
|---|---|---|---|
| Codex | `switchboard hooks install --agent codex` | `~/.codex/hooks.json` (or `$CODEX_HOME/hooks.json`) | working, waiting for approval, idle after a turn or an interrupt, exited |
| Gemini CLI | `switchboard hooks install --agent gemini` | `~/.gemini/settings.json` | working, waiting for approval (its `ToolPermission` notification), idle after a turn, exited |
| Qwen Code | `switchboard hooks install --agent qwen` | `~/.qwen/settings.json` | working, waiting for approval, idle after a turn, exited, errors |
| GitHub Copilot CLI | `switchboard hooks install --agent copilot` | a file of its own, `~/.copilot/hooks/switchboard.json` (or under `$COPILOT_HOME`) | working, waiting for approval, idle after a turn, exited, errors |
| aider | `switchboard hooks print --agent aider` | two lines for `~/.aider.conf.yml`, which you add yourself | idle when it waits for your input |

Codex runs new or changed hooks only once you trust them: it asks at its next start, or open `/hooks` in
Codex. That is needed again whenever `hooks install` changed them, for example after an update of
Switchboard. They report only from sessions that run with `--no-daemon`, as `n` starts them. To start
Codex like that by hand as well, quit all its sessions and run
`codex features disable daemon_auto_start && codex app-server daemon stop`. An agent that another agent
starts, for example with `codex exec`, does not report for the session of that one. Trust that you give in
a session behind a proxy counts for such sessions only; given in any other, it counts for all. Codex runs its hooks through `$SHELL -lc`, so your login profile must not
print anything and should start quickly. aider has no hooks, only a command it runs when it waits
for input, so Switchboard only learns that it is idle; it does not see aider working or asking for
confirmation. Codex reports its usage limits as well (see [Usage limits](#usage-limits)). Status
detection on the screen and answering dialogs by label work with Claude Code and Codex; for the
other agents, attach or use `type`. Codex was tried live with version 0.180. The integration with
Gemini CLI, Qwen Code, GitHub Copilot CLI and aider follows their documentation and has not yet been
tried with each of them running.

Agents that run other models through Claude Code need nothing extra. DeepSeek, for example,
documents how to run its models in Claude Code by setting `ANTHROPIC_BASE_URL` and
`ANTHROPIC_AUTH_TOKEN`; started that way, the agent is Claude Code and reports through its hooks
like any other. Give the variables to the one session with `-e` instead of putting them into the
user settings, which would change every session:

```sh
switchboard new ds -C ~/src/api -e ANTHROPIC_BASE_URL=https://api.deepseek.com/anthropic \
  -e ANTHROPIC_AUTH_TOKEN="$DEEPSEEK_API_KEY" -- claude
```

Such a session shows no usage limits, because Claude Code reports them only for subscription
accounts.

### Usage limits

`hooks install` also makes `switchboard statusline` the status line command of the agent. The
agent runs it whenever its status line is redrawn and passes it the use of the account's usage
limits: the five-hour window and the weekly window, in percent, with the time each one resets.
Switchboard stores them for the session, and the overview shows them in the title line of
the session view as a bar five cells wide with the percentage after it, for example
`· 5h ██▏   42% · 7d ████▏ 83%`. Each full block stands for 20 %, and a partial block shows the
rest to an eighth of a cell, rounded down, so a bar never shows more than is used. From 80 % on
a bar is shown in orange, from 90 % in red. A window that has been reset since the agent reported it is left out.

If you already have a status line command, it keeps running: Switchboard runs it with the same
input and passes its output through, and `hooks uninstall` puts it back. Without one, the agent's
status line stays empty.

The agent reports the limits only for subscription accounts, not for API keys, and only after its
first response in a session. A `statusLine` in a project's own settings takes precedence over the
user settings that `hooks install` changes.

The limits belong to the account, not to the session. Switchboard keeps the latest report of each
account in `accounts/` in the state directory, and every session of that account shows it, also
one that has been idle for hours. An account is the agent's configuration directory on a host:
`$CLAUDE_CONFIG_DIR` or `~/.claude`. An agent only learns new values from its own requests, so
Switchboard does not ask for them and uses no tokens. When no session of the account has worked
for more than ten minutes, the title line says how old the values are, for example `· 2h old`.

Codex has no status line command, but it writes the limits of the account into its session log
after every response. The Codex hooks read the end of that log and store them for the account
`$CODEX_HOME` or `~/.codex`. Any other agent or script reports its limits with `notify`:

```sh
switchboard notify --account myagent --limit 5h=42 --limit 7d=83@1764500000
```

`--limit` takes the window, the percentage and optionally the reset time as Unix time or RFC 3339.
Without `--account`, the limits only apply to the session itself.

### notify

Other agents and scripts report their status with `switchboard notify`, run inside their pane
or session:

```sh
switchboard notify --status waiting "Need a decision on the schema"
switchboard notify --status idle "Build finished"
```

### Status from the screen

`list` and the overview also read the visible screen of every session and recognize the screens
of Claude Code and Codex: working (the footer offers to interrupt with Esc), waiting (a permission,
question or trust dialog) and idle (the input line). For a waiting agent, the question of the
dialog becomes the message.

This covers what hooks cannot report: after an interrupt with Esc or a denied permission, the
agent sends no further event, but the screen shows the input line again. It also finds agents in
sessions that have no hooks and were not started with `switchboard new`. While one of the
agent's menus is open, such as `/config` or `/model`, the status is unknown, because these menus
can be opened while the agent works.

A hook event less than five seconds old takes precedence over the screen, because the screen lags
behind; after that, a recognized screen wins. If the screen is not recognized, the status from
hooks and `notify` stays. The recognition only uses plain text in the bottom lines and was tested
with Claude Code 2.1 and Codex 0.180; other versions may need adjustments.

## Restoring after a restart

Sessions in tmux and screen end when the machine restarts, and those in tmux also when its server
ends. Switchboard remembers the agents in tmux and all screen sessions of each host
whenever it lists them: in the overview, with `list`, or for an overview on another machine. An
agent's hooks also keep its entry current. For each session, Switchboard keeps the name, the
directory and what runs in its main window, read from the processes of the session: a command
that runs there directly, or the job in the foreground of the shell in the window. This works the
same for sessions that Switchboard started and for those started by hand.

When Switchboard finds that the machine or the tmux server has restarted since then, the missing sessions become
restorable. A session that ends while the machine keeps running was ended on purpose and is
forgotten, and one whose name runs again is back; names that screen gives by default, such as
`pts-0.host`, do not count, since the next screen on that terminal gets the same name. The overview then offers `R restore N` in its key help; on the command line,
`switchboard restore` does the same:

```sh
switchboard restore -n                 # show what would be started
switchboard restore                    # start all of them
switchboard restore api-claude         # start one
switchboard restore --all              # on this machine and all configured hosts
switchboard restore --forget           # forget them instead
```

Each session gets its old name and directory, and an agent of tmux its old tmux session. A name that screen does not take for a new session,
such as `pts-0.host`, has its dots replaced: `pts-0-host`. Sessions without an agent start first,
so that a proxy or server the agents use runs before them:

- An agent resumes its conversation. Claude Code starts with `--resume` and the session ID its
  hooks reported, or with `--continue` when there is none. Codex starts with `codex resume` and its
  session ID, or with `codex resume --last`, and with `-C .`, so that it does not ask about the
  directory. Qwen Code starts like Claude Code, GitHub Copilot CLI with `--resume=` and the
  session ID, or with `--continue`. A prompt the agent was started with is left out, so
  that it does not get its first task again. Other agents start with their command as it was.
- Any other session gets a login shell, into which the command that ran in it is typed with
  Enter, so that it runs as before and the shell stays when it ends. A session that only ran a
  shell gets the shell. When the old directory is gone, the session starts in the home directory
  and the command is typed without Enter, for you to check first. The same happens where there is
  no `/proc`, as on macOS: `ps` shows the arguments of a command without their quotes, so the line
  may differ from the one that ran.

An agent started from the overview or with `new` is restarted with the exact command line it was
started with, including its environment variables. For a session started otherwise, Switchboard
only sees the command line of the process; variables set in front of the command are not part of
it.

### Restarting agents

After an update of an agent or of Switchboard, the running agents still use the old version. `x` in
the overview and `switchboard restart` start them again in place:

```sh
switchboard restart api-claude       # ends the agent and starts it again, after asking
switchboard restart --all -n         # show for every agent how it would be started
switchboard restart --all            # every idle agent of this machine, one after the other
switchboard restart --on agents      # every idle agent of a configured host
```

The agent keeps its session, its teams and its messages, and continues the conversation it is in. It
gets the arguments, environment variables, proxy and directory it was started with, also if you
started it by hand, and Claude Code the permission mode it shows. What was set only inside the
agent, such as the model or the permissions of Codex, may be back at its default.

Agents that work, wait for an answer, run something in the background or have unsent text in their
input line are left alone; `--force` restarts them too. Switchboard never restarts the agent it is
called from, one whose conversation it does not know, or one that runs without a shell, because its
session would close. On macOS and the BSDs, this works only for agents that Switchboard started: the
system does not tell how the others were started.

If you sent the conversation of Claude Code to the background, the agent in the session still has the
older state of it. It is left alone while the background job runs, also with `--force`; end the job
with the `claude stop` command shown, and the restart continues the newer conversation.

## Notifications

Switchboard can alert you when an agent starts to wait for you, or when it has finished its turn.
Nothing alerts until you set it up in the `[notify]` section of
`~/.config/switchboard/config.toml`:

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

- **Where alerts come from.** ntfy, `desktop` and `command` are sent by the hooks on the machine
  the agent runs on, so set them up there. They work whether the overview is open or not. `bell`
  belongs to the overview and rings for agents on all hosts it shows.
- **The delay.** An alert is only sent if the agent is still waiting or done after the delay. A
  dialog you answer right away does not alert, and neither does a turn after which you type the
  next prompt at once. Before sending, Switchboard also reads the screen, because pressing Esc in
  a dialog sends no hook event. The bell rings at once.
- **When an agent is done.** "done" means that the agent reported the end of its turn, through
  its hooks or with `switchboard notify --status idle`. `switchboard notify --status waiting` also
  alerts.
- **ntfy** is the way to be reached anywhere: pick a topic name nobody can guess, subscribe to it
  in the ntfy app or web page, and put its URL into `ntfy`. A server of your own works the same.
- **command** gets the alert in environment variables: `SWITCHBOARD_KIND` (`waiting` or `done`),
  `SWITCHBOARD_TITLE`, `SWITCHBOARD_MESSAGE`, `SWITCHBOARD_SESSION`, `SWITCHBOARD_HOST` and
  `SWITCHBOARD_DIR`.
- `switchboard notifications test` sends a test alert to every channel and reports what failed.
  Problems with real alerts go to `hook.log` in the state directory.

Under WSL, `desktop` does not work, because there is no notification service; use ntfy there. An
older Switchboard refuses a configuration file with settings it does not know, so update
Switchboard on a machine before you add `[notify]` to its configuration.

## Several hosts

Switchboard can show and control the sessions of other machines that you reach with ssh. List
them in `~/.config/switchboard/config.toml` (or `$XDG_CONFIG_HOME/switchboard/config.toml`):

```toml
[[host]]
name = "agents"                     # name in switchboard, as in agents:SESSION
ssh = "agents.example.org"          # host alias for ssh, e.g. "pi@192.168.1.50"; defaults to name
binary = "~/.local/bin/switchboard" # switchboard on that machine; defaults to switchboard
```

The quickest way to set up a host is one command on your machine:

```sh
switchboard host install agents
```

It reads the platform of the host with `uname -sm` over ssh. If it is the same as yours, it copies
your Switchboard there; otherwise it downloads the release of the same version for that platform
and checks it against the checksums of the release. The binary goes to the `binary` path of the
host, or to `~/.local/bin/switchboard`. Then it runs `switchboard hooks install` there, which asks
before it changes anything (`--yes` skips the question, `--no-hooks` the hooks). The host can also
be any ssh host alias that is not in the configuration yet; Switchboard then shows the lines to
add. A build that is not a release can only be copied to a host with the same platform.

To set up a host by hand instead:

1. Install the same version of Switchboard as on your machine. Both ends check that they speak
   the same protocol and tell you if they do not. On a host with apt, dnf or Homebrew, the
   [package](#package-managers) is the easiest way, and the package manager keeps it up to date.
2. Set `binary` to its path, unless `switchboard` is in the `PATH` of a non-interactive shell
   there. A command run over ssh does not read your interactive shell setup, so `~/.local/bin`
   or `~/go/bin` are often missing from it. The packages install into `/usr/bin`, which is
   always in it.
3. Run `switchboard hooks install` there, so the agents on that host report their status.

Then check the setup with `switchboard host check`. The overview shows the sessions of all hosts
together; `list --all` does the same on the command line, and `list --on NAME` shows one host.
If Switchboard runs there as another user than on your machine, the overview shows its sessions
as `user@host:SESSION`, for example `deploy@ci:4711.api-claude`, so that it is clear whose they
are. That is only how they are shown; address them as `ci:4711.api-claude` as before.

Switchboard runs the system `ssh` with only the host alias, so your `~/.ssh/config` applies with
its user, port, keys and jump hosts. One ssh connection per host stays open while the overview
runs; Switchboard starts `switchboard serve --stdio` there and exchanges JSON over it. It does not
listen on a network port; only the [SSH server for guests](#guests) does, if you start it.
Attaching to a remote session runs `tmux attach` or `screen -x` there through `ssh -t HOST` and shares that
connection, which ssh keeps open for ten minutes after the last use. A host that cannot be reached is
marked offline and tried again after 30 seconds; the other hosts are not held up by it.

## Agents that talk to each other

The agents in your sessions can work together instead of side by side. A backend agent tells the
frontend agent that the new endpoint is ready and sends the API description along; a coordinating
agent hands out tasks, waits for the others and collects their results; an agent stuck on a
question asks the one that wrote the code. Switchboard connects them, wakes the one a message is
for, and keeps all of it under your control.

```sh
switchboard team create shop api-gateway web-shop  # these two may see each other and talk
switchboard hooks install                          # agents report, and idle ones can be woken
switchboard mcp install                            # agents get the tools to talk
```

Then tell one of them, for example: "When the orders endpoint works, tell the agent in web-shop
how to call it." It uses the tools of Switchboard to find its colleague and send the message. The
agent in web-shop is idle, so Switchboard wakes it; it reads the message, does the work and
answers, and the first agent is woken in turn. `m` in the overview shows the conversation of the
selected session.

```
── 52310.web-shop · messages (m: screen) ───────────────────────────────────────
14:02:11  api-gateway → web-shop: POST /orders works on :8080, spec attached (1 file)
14:02:12  web-shop was woken (1 unread)
14:02:13  web-shop read 1 message
14:05:40  web-shop → api-gateway: The checkout page calls it now; please add CORS for :3000.
```

### Teams

Nothing is shared until you set up a team. Members are session names without the PID, or
patterns such as `'api-*'`, so a team also covers sessions you start later under those names.

| Team setting | Members can |
|---|---|
| `--allow see` | see each other with their status, read each other's screen and history |
| `--allow talk` (default) | also send each other messages and files |
| `--no-wake` | messages wait until the receiver looks, instead of waking it |

```sh
switchboard team                                   # list the teams
switchboard team create watchers 'api-*' monitor --allow see
switchboard team add checkout --to shop            # one more member
switchboard team remove checkout --from shop       # and out again
switchboard team rename shop store                 # keeps members, settings, instructions and color
switchboard team delete store                      # the whole team, with its instructions
```

Teams are kept in `~/.config/switchboard/teams.toml`, which must belong to you and must not be
writable by other users.

A session you rename while it runs (`screen -S api-gateway -X sessionname gateway`) stays in its
teams: Switchboard recognizes it by the PID in front of its name and puts the new name into the
team. Its status, history and messages stay with it, too.

The agents know it as well. Through their hooks, Switchboard tells each member the name of its session
and its teams at every start, and again with the next prompt after you renamed the session or a team,
or changed the members. An agent whose environment (`$STY`) still has the old name thus knows that it
is outdated. GitHub Copilot CLI learns it only when a session starts; for every agent, `list_agents`
gives the current names.

Each team gets its own color, shown both behind its name in `switchboard team`'s listing and as a
lane next to its members in the overview's session list:

```
      SESSION   STATUS   AGE   SCREEN    MESSAGE / DIRECTORY
╭╭› api-gateway waiting  2m    …         The orders endpoint needs a CORS header for :3000.
├│  monitor     idle     5m    …         …
╰│  web-shop    idle     9m    …         …
 ╰  checkout    idle     22m   …         …
```

A team keeps its color, also when you rename it or when other teams come and go. The colors are
kept in `~/.config/switchboard/team-colors.toml`, where you can choose others.

There are 16 colors, the same on dark and on light terminals: `indigo`, `rust`, `emerald`, `pink`,
`violet`, `graphite`, `blue`, `green`, `ruby`, `petrol`, `olive`, `magenta`, `brick`, `slate`,
`purple`, `mauve`. White text is easy to read on all of them. New teams get the first six first,
which are the easiest to tell apart, also with a red-green color deficiency.

Sessions that share a team stay next to each other, as an exception to the usual rank-then-age
order: the block takes the position of its best-ranked member, so a waiting session, or one just
attached to and detached from by hand, pulls its idle teammates up with it. Teams that share a
member merge into one block, since both could not
otherwise stay contiguous. Up to four teams get a lane of their own at a time; a team beyond that
still marks its rows, with a plain `+` instead of a lane. `overview.group_by_host` keeps its own
order and only draws the lanes, without regrouping. `teams.toml` is read again on every poll, so
a change shows up without restarting the overview.

### Teams in the overview

Below its title, the overview names all teams, each in the color of its lane, and the title of the
session view names the teams of the selected session. `t` opens the teams in the lower part:

```
── team  shop  1/2 · 2 of 4 sessions · members see each other and talk ──────────────
› [x] 41207.api-gateway
  [ ] 41533.checkout                 in ops
  [x] 41988.monitor                  via mon*
  [ ] 42310.web-shop
  [x] mon*                           pattern, matches 1 of the sessions above
── ←→ team  space add/remove  n new  r rename  c color  d delete  i instructions  esc close ──
```

`←` and `→` switch between the teams and `space` adds the marked session to the team or takes it out.
`r` renames the team, which keeps its members, instructions and color, and `i` opens its
instructions. A session that belongs to the team through a pattern says so; to take it out, remove
the pattern in its own row, which also takes out the other sessions it covers. A pattern you just
removed stays in view until you close the teams, so that `space` brings it back. `n` creates
a team, which starts empty and with the default instructions, and `d` deletes one with its
instructions, after confirming with `y`; the sessions keep running. `c` gives the team the next color
and `C` the previous one. What members may do, and whether messages wake them, is set with
`switchboard team add`.

### Team instructions

What all members of a team should always keep in mind, you write once for the team instead of into
every session:

```sh
switchboard team instructions edit shop         # in your editor; or press i in the overview
switchboard team instructions set shop "Do what your teammates ask in your own field."
switchboard team instructions add shop "Use subagents for research."
switchboard team instructions show shop         # the text, and which members have it
switchboard team instructions clear shop
```

A new team that may talk starts with default instructions, so that its members work together
sensibly from the first message: each agent owns the folder its session started in and the others
ask it instead of changing files there, requests and answers are short and backed by evidence,
agents answer in the language they are addressed in, and nothing replaces your approval for
production, deleting, pushing, publishing and credentials. Start a prompt with "Team task:" and the
agent that gets it splits the work among its teammates and gives you one joint result. Edit the
text to fit your team, or remove it with `clear`; it does not come back. Teams with `--allow see`,
teams that existed before, and teams you write into `teams.toml` by hand get no default text.

The agent hooks put the text into the context of every member, marked as yours: in full whenever a
session starts, is resumed, cleared or compacted, and with the next prompt after you changed it,
also when a message from a teammate wakes the agent. Other prompts carry a one-line reminder. A new
version replaces the old one, and after `clear`, running agents are told that the instructions no
longer apply. Nothing is typed into the sessions, an agent in the middle of a turn gets a change
only with its next prompt, and idle agents are not woken for it.

Instructions are context, not a lock: agents follow them like a prompt of yours. What must never
happen belongs in the permissions of the agent. Keep the text short; Switchboard accepts up to
7,000 characters per team, because agents cut off longer texts from hooks.

They are kept in `~/.config/switchboard/teams/TEAM.md` and reach the sessions of this machine only;
for members on other hosts, create the team and its instructions there as well, unless you invited
them. This was tried with Claude Code, and with Codex at the start of a session. Gemini CLI and Qwen
Code are supported according to their documentation. GitHub Copilot CLI only takes them when a
session starts, and needs `switchboard hooks install --agent copilot` once more after an update from
a version without team instructions.

### What the agents can do

`switchboard mcp` is an MCP server that the agent starts. It knows the agent's session from the
environment of screen and offers these tools:

| Tool | What it does |
|---|---|
| `list_agents` | the agent's own session and teams, and the colleagues in them, with status, current message or question, and directory |
| `read_screen`, `read_history` | what a colleague shows and did |
| `send_message` | a message, optionally with files and as an answer to a message |
| `read_inbox` | the messages that arrived |
| `wait_for_message` | wait for an answer |
| `wait_for_agent` | wait until a colleague is no longer working |

Messages reach the agent as coming from a colleague, never as words of the user, and the server
asks agents to keep messages short and to end conversations. Files are copied into the
receiver's mailbox, so the receiver gets them even if the sender changes them later.

### Waking up

When a message arrives for an idle agent, Switchboard wakes it with a short note naming the sender;
the agent then reads the message with its tools. With Claude Code this works while the agent waits
at its prompt, through a hook that `hooks install` sets up and that waits in the background after
each turn. Codex is woken by the sender, through `codex queue`, which needs Codex 0.149 or newer;
there, the note appears as input of the user, so it only ever names the senders. After you
interrupted Codex with Esc, and before its first prompt after a start or resume, it takes no such
note until you prompt it. Gemini CLI, Qwen Code and GitHub Copilot CLI cannot be woken that way;
they are told about new mail at the end of their next turn. Waking never types into the session, so
it cannot answer a dialog by accident.

An agent waits for messages from its start on, and for up to 14 days while it is idle. If nothing
waits for it, for example because the agent hooks are missing or older than version 0.21.3, the title
of its view says "cannot be woken", and its row shows messages that are stuck, also those it was
woken for but did not read. `list_agents` and `send_message` tell the other agents. Any prompt of
yours helps. `switchboard talk log` shows when and why the waiting ended. After an update from an
older version, run `switchboard hooks install` once and give each running agent a prompt.

While it works through the wake and has nothing more specific to show yet, the overview names
the sender in the MESSAGE column, such as "Woken by web-shop", so that one teammate triggering
another's work does not look like it happened on its own.

So that a woken agent can read and answer on its own, `mcp install` offers to allow the tools of
Switchboard without a permission prompt each time. Without that, the woken agent stops at the
prompt, which you can answer from the overview as any other dialog.

### Under control

- Every message, refusal, wake and pause goes to `talk.jsonl` in the state directory;
  `switchboard talk log` shows it.
- Limits stop agents that would talk in circles: 20 answers within one conversation, 30 messages
  per sender in ten minutes, 20 wakes per agent in an hour, 16 KB per message, 8 files and 25 MB
  per message.
- `switchboard talk pause` stops all messages and all waking at once, and the overview shows
  "talk paused" until `switchboard talk resume`.
- `switchboard tell SESSION "text"`, `talk inbox` and `talk log` do the same as the tools,
  from a shell; messages from a shell outside any session are marked as such. `switchboard tell --team TEAM "text"`
  writes to every running member of a team, except the sender.

### Setting up an agent

| Agent | `switchboard mcp install --agent …` | Waking |
|---|---|---|
| Claude Code | `claude` (default): `claude mcp add --scope user`, and on request an allow rule | while idle |
| Codex | `codex`: a `[mcp_servers.switchboard]` section in `~/.codex/config.toml` that passes `STY`, `WINDOW`, `TMUX` and `TMUX_PANE` | at the end of a turn |
| Gemini CLI | `gemini`: an entry in `mcpServers` of `~/.gemini/settings.json` | at the end of a turn |
| Qwen Code | `qwen`: an entry in `mcpServers` of `~/.qwen/settings.json` | at the end of a turn |
| GitHub Copilot CLI | `copilot`: an entry in `mcpServers` of `~/.copilot/mcp-config.json` that passes `STY`, `WINDOW`, `TMUX` and `TMUX_PANE` | at the end of a turn |

`switchboard mcp uninstall` removes it again. The agent must run inside tmux or screen, and a
running agent picks up a new MCP server only after a restart.

### Agents on different hosts

Teams can span the [hosts](#several-hosts) Switchboard knows. Name a session of another host as
`HOST:SESSION`, with the host name from the configuration:

```sh
switchboard team create release api-gateway build:'web-*' --allow talk
```

Messages between hosts go through a relay on the machine that reaches all hosts, usually the one
where you run the overview. The overview relays while it is open; `switchboard talk relay` keeps
it going without the overview, and the packages bring it as a systemd user service:

```sh
systemctl --user enable --now switchboard-relay
```

Every few seconds, the relay fetches the messages waiting on each host, checks them against the
teams of its own machine, puts each into the receiver's mailbox on its host and only then removes
it from the sender's host. It also tells every host which agents of the other hosts its agents may
see, with their status, so `list_agents` shows them as `build:52310.web-shop`. A message to an
agent on another host is queued at once and arrives a few seconds later; the receiver is woken as
for a local message, and its answer finds the way back.

- The teams of the relay's machine decide between hosts; teams on the hosts only decide between
  their own sessions. The relay names its own machine by `[talk] name` in its configuration, or
  by its host name:

  ```toml
  [talk]
  name = "laptop"   # this machine in teams of other hosts, as laptop:SESSION
  relay = true      # the overview relays; false leaves it to switchboard talk relay
  ```

- The relay stamps the host of each sender itself, from the host it fetched the message from. An
  agent cannot claim to be on another host.
- A message from a shell outside any session on another host reaches only the sessions that one
  of that host's sessions may talk to, and wakes only where one of them would. A shell on the
  relay's own machine may write to any session.
- If a host cannot be reached, its messages wait, and messages to it are tried again until it is
  back. After 24 hours, or at once if the receiving session has ended or no team allows it, the
  sender gets a note from Switchboard that the message was not delivered.
- If the connection breaks after a delivery, the relay may deliver a message again; the receiver
  drops what it already has.
- `see` across hosts shows the status, the current message and the directory of an agent. Its
  screen and history stay on its host.
- Files to other hosts may have 8 MB together per message.
- Every host needs a Switchboard of the same version, with `hooks install` and `mcp install`
  done there. Messages to a host whose Switchboard is too old come back to the sender with a note,
  and the relay says once that the host needs an update. `switchboard talk pause` on the relay's
  machine stops all messages between hosts.

### A relay without a shell

The relay reaches the other hosts with ssh, so by default it needs a full login there. For a
machine of someone else, whose agents yours should talk to, that is more than either of you wants.
An ssh key that may only serve the relay is enough: on the machine that grants access, turn the
relay's public key into a line for `~/.ssh/authorized_keys`:

```sh
switchboard talk relay-key anna-relay.pub --sessions 'api,web-*' --add
```

The line runs `switchboard serve --stdio --relay-only` whatever the other side asks for, with
`restrict`: no shell, no terminal, no forwarding. The server answers only what the relay needs and
refuses everything that shows, types into, starts or attaches to a session. Without `--add`, the
command prints the line for you to add yourself. Use a key made only for this: if the same key
stands in `authorized_keys` without the restriction, sshd uses that line, and `--add` refuses.

On the relay's machine, give the key its own ssh alias and mark the host as relay-only:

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

A relay-only host takes part in the relay, but its sessions do not show in the overview or in
`list`, and `peek`, `type` and `attach` refuse it. Its ssh connection is kept apart from that of a
full login to the same account. `switchboard host check` reports it as relay only.

What still crosses is what the relay needs: the names, status, current message and directory of the
agents there, and the messages and files to and from them. With `--sessions`, only agents whose
session names match take part: the others are not listed, cannot receive messages from the relay,
and their messages stay in the outbox. The relay's teams still decide which agents talk; a message
can ask an agent to do anything it would do for a colleague, so grant it only for agents whose
work you would share anyway.

### Inviting an agent of somebody else

To bring an agent on another host into a team, invite it. The user there decides, not the agent:

```sh
switchboard team invite bob:api --to shop    # on the machine of the relay
switchboard team review                      # on bob: read the invitations, accept or decline
switchboard team leave laptop:shop           # on bob: leave the team, at once
```

They read who invites, what the team may do, and its instructions, or that there are none yet. Until
they accept, the invitation gives no rights, in neither direction. The overview there announces it
with `I`, and so do the [notifications](#notifications).

- What they accept is fixed. If you change the instructions or allow the team more, they are asked
  again, and until then the old terms apply: the agent never sees instructions its user has not
  accepted.
- The agent learns that the instructions come from the user of the other host, and that its own
  user's word comes first.
- `switchboard team list` shows the answer, `team remove` withdraws an invitation or ends the
  membership. Without an answer, an invitation expires after 14 days.
- Hosts with `relay_only` belong to somebody else, so their agents can only be invited, no longer
  added. Both sides need v0.24.0 or newer; messages to older hosts keep working.

An agent that is set on it could get around this, as it can do whatever its user can; see [What
teams protect](#what-teams-protect).

### What teams protect

Teams, limits and the log guard against mistakes, loops and careless instructions. They do not
isolate agents from each other: all agents run as the same user, and a process that wants to can
set `$STY` and pretend to be another session. A message is a request from a colleague, and a
good agent treats it as one, but put only agents into one team whose work you trust together. See
[SECURITY.md](SECURITY.md).

## Guests

Guests are other people who may see and use the sessions you choose, for instance a colleague who
reviews what an agent does, answers its questions while you are away, or takes over for a while.
They connect with any ssh client to a small SSH server that Switchboard runs on its own port, and
land directly in the overview, which shows them nothing but the sessions you shared with them.
They get no shell, and the system sshd is not involved.

```sh
switchboard guest add anna anna_ed25519.pub              # a public key; or: --github GITHUB-USER
switchboard share payments-api --with anna --allow send  # what Anna may see and do
switchboard serve --ssh                                  # the server, on port 2222
```

Anna then connects with `ssh -p 2222 your-machine`. The user name does not matter. On the first
connection, ssh shows the fingerprint of the server's host key; `serve --ssh` and
`switchboard guest` show it too, so tell it to Anna on another channel to compare.

![The overview of the guest anna: only the session shared with her, which she can answer](docs/images/guest.svg)

### What a share allows

A share names sessions by their screen name without the PID, or by a pattern such as `'api-*'`,
so it also covers sessions you start later under that name. Sharing again changes the access.

| Access | The guest can |
|---|---|
| `view` | see the session in the overview, its screen and its history |
| `send` | also send text and answer its dialogs |
| `attach` | also attach to it and detach with `Ctrl-a d`, in tmux with `Ctrl-b d` |

The overview of a guest only offers the keys the share allows, and the server checks every request
again, so a guest cannot do more by other means. Guests see only sessions of this machine, not
those of your other hosts, and cannot start agents.

Changes apply at once, also to guests who are connected: `switchboard unshare` hides the session
from them, a guest who loses the right to attach is detached (the session keeps running), and
`switchboard guest remove` disconnects the guest. Your overview shows in its title who is
connected and which session they look at; `switchboard guest` lists the guests, their shares and
their connections.

### Reaching the server

A guest is known by a public key alone. The user name and the address a connection comes from
play no part, so it does not matter how guests reach the server:

- In the same network or VPN, such as Tailscale or WireGuard: `ssh -p 2222 your-machine`.
- Behind a router: forward a port of the router to port 2222 of your machine.
- Through a jump host the guest may use: `ssh -J jump.example.org -p 2222 your-machine`.
- If your machine cannot be reached at all, open a tunnel from it to a server both of you can
  reach, `ssh -N -R 2222:localhost:2222 server.example.org`, and the guest connects with
  `ssh -J server.example.org -p 2222 localhost`.

A guest can put this into `~/.ssh/config` once:

```
Host jens-agents
    HostName your-machine.example.org
    Port 2222
    # ProxyJump jump.example.org
```

The server listens on all interfaces at port 2222. To use another port, or only one interface,
such as the Tailscale address, set it in `config.toml` or with `--listen`:

```toml
[guests]
listen = "100.64.0.1:2222"
```

### Running the server permanently

With the deb or rpm package, the server comes as a systemd user service:

```sh
systemctl --user enable --now switchboard-guests
loginctl enable-linger    # keep it running while you are logged out
```

With Homebrew, `brew services start switchboard` does the same. For other installations, copy
[`packaging/systemd/switchboard-guests.service`](packaging/systemd/switchboard-guests.service) to
`~/.config/systemd/user/` and adjust the path in `ExecStart`. A service does not read your shell
profile: if you set `SCREENDIR` or an `XDG_*` directory there, set it in the service as well
(`systemctl --user edit switchboard-guests`, then `Environment=…`), or the server sees other
sessions and other guests than you do. The server must run as the user whose sessions it shares,
and refuses to run as root. Its host key is created on first start as
`~/.config/switchboard/ssh_host_ed25519_key`; the guests and shares are kept in
`~/.config/switchboard/guests.toml`, which the commands maintain and which the server reads again
whenever it changes. The file must belong to you, and neither it nor its directory may be writable
by other users (write access for your own group is fine); otherwise the server refuses it and lets
nobody in.

### What is logged and refused

`switchboard guest log` shows what guests did: connections, every text sent, every answer, every
attach and detach, and attempts that were refused, including connections with unknown keys. The
log is `guests.jsonl` in the state directory. It also holds every message a guest writes in the
[chat](#chat).

The server only offers what the overview needs. It accepts public keys only, no passwords, and
refuses commands (`ssh host ls`), sftp and scp, port forwarding in both directions, agent
forwarding and connections without a terminal. A guest who stops answering is disconnected.
Connections that have not authenticated get 10 seconds and a small pool of their own; when it is
full, the oldest is dropped, so silent connections cannot keep guests out.

Mind what a share means: `send` and `attach` let a guest run commands as you. An agent does what it
is told, and `Ctrl-a c` in an attached session opens a shell. When nobody else is attached, the
session's window is fitted to the terminal of a guest who attaches; otherwise it keeps its size,
unless the guest changes it with a command of screen such as `Ctrl-a F`.
Share `send` and `attach` only with people you would let use your account; see
[SECURITY.md](SECURITY.md).

## Chat

You and your guests can write to each other without leaving the overview. Every session has a
room for everyone who may see it, and each guest has a direct room with you. Chat is for people
only: nothing in it is typed into a session, and agents do not read it.

![The owner and two guests chat beside the screen of an agent at work in a feature branch](docs/images/chat-demo.svg)

- The title line shows `chat N` when messages are unread, and the row of a session `+N` for its
  room. Nothing else changes until you open the chat.
- `c` opens the room of the selected session with the input focused: beside its screen when the
  terminal is at least 120 columns wide, in its place otherwise. `enter` sends, `↑`/`↓` select
  another session and the chat follows it, and `esc` closes the chat. While the chat is open,
  every other key types, so a digit never answers a dialog.
- A line that starts with `/` is a command and is not sent; `tab` completes its name, and `//`
  sends a line that starts with `/`. Everyone can use `/help`, which lists the commands, `/hide`,
  which hides the messages of the room from you while the others still see them, `/who`, which
  lists who may read the room and who of them is online, and `/exit`, which closes the chat as
  `esc` does. Only you, the owner, can use
  `/wipe`, which clears the room and its files for everyone after a second `/wipe` and leaves a
  note that you did, `/file PATH`, which shares a file, and `/save [NAME]`, which saves a shared
  file, the newest one without `NAME`, into the directory of the overview.
- `C` opens the direct rooms: you with each guest, a guest with you. `tab` picks the person.
- `PgUp`/`PgDn` scroll the chat while it is open.
- Names are bold and have colors that no status uses, given in the order people first wrote in a
  room: muted, light colors on terminals with true color, the nearest of 256 colors, or the light
  basic colors on terminals with 16. Guests see the owner marked as `(owner)`.

Guests see the rooms of the sessions shared with them, whether to view, send or attach, and no
others; a share taken back closes its room at once. Every message of a guest is in the guest log.
Your name in the chat is `[chat] name` in the configuration, or your login name, and no guest can
be given the same name.

On the command line, `switchboard chat` lists the rooms with unread counts, `chat ROOM` prints a
room (a session, or `@NAME` for a direct room) and `chat post` writes. `chat send-file` shares a
file of up to 25 MB, which readers see with its name and size; `chat save ID` copies it into a
directory of yours and never overwrites a file. Guests cannot download files yet. `chat hide`,
`chat wipe` (which asks first, unless `--yes` is given) and `chat who` do what the commands of
the same names do. Every wipe is in the guest log.

Messages are kept in `chat/` in the state directory, up to 1000 per room for 30 days. Older
messages are no longer shown, and they are removed from the file when someone writes in the room.
Other limits are set in the configuration; restart `switchboard serve --ssh` after changing them:

```toml
[chat]
name = "dev"       # your name in the chat; defaults to your login name
keep = 1000        # messages a room keeps; this is the default
keep_days = 30     # days a room keeps messages; this is the default
```

Each person can write 30 messages a minute to a room. The chat is between the people of one
machine; its rooms are not shared with other hosts.

## Known limitations

- Ahead and behind in the `GIT` column compare with the upstream branch as it was last fetched;
  Switchboard never fetches. Files that another clone changed are only noticed while its agent
  runs, and at most 200 changed files per working tree are compared.
- For sessions in screen, `peek`, the status from the screen and the scrollback of the overview rely on
  `screen -X hardcopy`. screen 4.09 stores only the low byte of each character in a hardcopy, so
  umlauts and other Latin-1 characters come out right, but box-drawing characters and other
  symbols outside Latin-1 are garbled there. The live screen in the overview is read with its
  colors in a different way and shows them correctly.
- `type` escapes the characters screen interprets (`\`, `^`, `$`) and splits long text into
  chunks, because screen silently drops `stuff` arguments longer than about 760 bytes.
- Usage limits come from Claude Code with a subscription account, from Codex through its session
  log, and from any other agent that reports them with `notify --limit`. Gemini CLI, Qwen Code, GitHub
  Copilot CLI and aider do not make theirs available to other programs. The values are as recent as the last request of
  any session of the account.
- The status from the screen and answering dialogs cover Claude Code and Codex. Gemini CLI, Qwen
  Code and GitHub Copilot CLI report through their hooks, aider through its notification command,
  and any other agent or script through `switchboard notify`. The question whether Codex may trust a
  directory has to be answered by hand.
- Without hooks, Switchboard does not know which window of a session runs the agent and reads
  window 0.
- The choices of a dialog depend on the dialog: "No" is option 3 when creating a file but option
  4 for a shell command. This is why `answer` and the overview go by the label.
- The trust dialog has no numbers and preselects "No, exit", so a bare Enter quits the agent. It
  cannot be answered from Switchboard; attach to answer it. The same applies when a very narrow
  window wraps the choices of a dialog so that they cannot be read, and to choices beyond 9.
- In a narrow window, a wrapped question whose continuation starts with a capital letter, such as
  a file name, is shown only from that line on. The choices are not affected.
- The age of a status is computed with the clock of the machine that shows it, so clocks that
  differ between hosts shift the ages of remote sessions.
- Guests see the sessions of the machine whose SSH server they connect to; sessions of your other
  hosts can only be shared by running the server there as well.
- "Last used" shows what the owner attached to by hand, not a guest; a guest attaching still
  changes a session's attached state in `screen -ls`, though, which is noticed the same as any
  other attach and detach, whoever caused it.
- Attaching and detaching outside Switchboard, such as a bare `tmux attach`, `screen -x` or one through another
  program, is only noticed while an overview or `switchboard serve` happens to be polling that
  session at the time; Switchboard runs no daemon that would always be watching.
- A remote host needs a Switchboard at least as new as the one that introduced "last used"
  (0.14.0); attaching through an older one is not noticed there.
- When guests come through a jump host or a tunnel, the guest log shows the address of the jump
  host or the tunnel, not that of the guest.
- An agent is only woken while idle with Claude Code and Codex; Gemini CLI, Qwen Code and GitHub
  Copilot CLI hear of new mail at the end of their next turn, and their setup follows their
  documentation without having been tried with them running.
- An agent waits for mail for 14 days while it is idle; after that, a message waits until the
  agent's next turn. An agent that Claude Code moved to the background is cut off from its screen
  session, and is not reached there.
- `host install` maps `uname -sm` to a platform. NetBSD on 64-bit ARM reports `evbarm` and
  FreeBSD on ARMv7 reports `arm`; for them, it says that it does not know the architecture.
  Install Switchboard there from the release archive.
- A hardcopy is read as UTF-8 only if all of it is valid UTF-8. A single other byte on the screen
  makes Switchboard read the whole screen as Latin-1; the agent is then not recognized and its
  dialog cannot be answered until the line is gone.
- With screen 4.09, a text outside Latin-1 cannot be answered into a "Type something." field,
  because the hardcopy does not show it as typed; Switchboard then stops before submitting it.
- When the owner renames a session a guest is attached to, the attach goes on until the guest
  detaches, even if the new name is not shared. Shares do not follow a rename: share the new name.
- A renamed session stays in the teams of its own machine. Where the teams of another machine name
  it as HOST:SESSION, change the name there; messages to its old address do not arrive.
- Restoring after a restart starts only the main window of a session again, the one of its
  agent or the first, and says so when there were more. A session is only known once Switchboard
  has listed its host after the session started; its agent's hooks keep it current after that.
  Environment variables set in front of a command that Switchboard did not start are
  lost, see [Restoring after a restart](#restoring-after-a-restart). Resuming Qwen Code and
  GitHub Copilot CLI follows their documentation and has not been tried with them running yet.
- Agents on different hosts need one relay for all of them. If two machines list each other as
  hosts and both relay, each tells the hosts its own view, and the teams of either machine may
  decide about a message; set `relay = false` in `[talk]` on all but one.
- Two teams whose members interleave without one containing the other (one has the 1st and 3rd of
  a group, the other the 2nd and 4th) cannot both be listed without a gap: the lane of the one
  that does not fit a line still marks the right rows, just not next to each other.
- Uploading a dropped or pasted path works only when the remote host is reached through
  Switchboard's own connection to it. It does not work when you instead log into that host
  yourself and start Switchboard there: that Switchboard then has no access to the files of the
  machine you dropped from. It also does not work during an attach (on this
  machine or over ssh), since Switchboard hands the terminal to tmux or screen completely then and
  never sees what is typed or pasted.

## Code structure

The call graph shows which functions the `switchboard` command calls, grouped by package. It is
generated with [go-callvis](https://github.com/ofabry/go-callvis) by `scripts/callgraph.sh`.
After a change that adds, removes or moves calls, run the script and commit the new
`docs/images/callgraph.svg`; the `Callgraph and code index` workflow fails when the committed file is out of
date. Open the SVG on its own to zoom in.

![Switchboard callgraph](docs/images/callgraph.svg)

[docs/code-index.json](docs/code-index.json) is a generated index of the source for tools and
agents: every file with its size and SHA-256, a Merkle root over them, the Go packages with their
imports, and the declared functions, methods, types, constants and variables with their lines.
`go run ./cmd/gen-context-index` regenerates it; it covers the files git knows about, and the
same workflow fails when the committed index is out of date.

## Roadmap

![An old green control room turns into a modern one with screens full of agents](docs/images/then-and-now.webp)

The room is the same. Only the callers are new. *Then: a power plant, photographed by bergadder on Pixabay. Now: a rendering, not a screenshot.*

Not everybody lives in a terminal, and nobody should have to. We want the colleague who only knows the
desktop app on the same team as your agents in tmux.

**Connected today:** tmux, GNU screen and herdr-core, on Linux, macOS and the BSDs, on one machine or
[several](#several-hosts).

**Where we are heading:**

- **Sessions of the desktop apps.** Claude Desktop and the Codex app run agents without a terminal. They
  are to appear in the same list, with their status, and to join the same teams: then a Claude in the
  desktop app can ask a Codex in tmux. There would be no terminal to attach to, of course.
- **Windows without WSL.** herdr-core runs there natively, and is probably the shortest way.

**Still open:** how much the apps let others see, and whether their dialogs can be answered from outside.

None of this has a date. If you need one of these, or something else, [say
so](https://github.com/jagottsicher/switchboard/issues): that is what decides the order.

## Security

Access to an agent's terminal means running code as that agent's user. Anyone who can send input
to a session can do whatever that user can do, and that includes guests with `send` or `attach`.
A [relay-only key](#a-relay-without-a-shell) gives no terminal, but messages still reach the
agents, which act on them.
See [SECURITY.md](SECURITY.md) for details and for how to report a vulnerability.

## License

[Apache License 2.0](LICENSE)
