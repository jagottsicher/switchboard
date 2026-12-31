# Security

## Reporting a vulnerability

Please report vulnerabilities privately. Do not describe them in a public issue.

If the **Security** tab of this repository offers **Report a vulnerability**, use it. Otherwise
open an issue that only asks for a private way to report a security problem, without any
details, and you will be given one.

Include what you found, how to reproduce it, and which version or commit you used. You will get
an answer as soon as possible; fixes go into the next release.

## What switchboard protects, and what it does not

switchboard controls terminals in which coding agents run. Keep these points in mind:

- **Access to a session is access to its user.** Whoever can type into an agent's session, attach
  to it or answer its dialogs can run any command as the user the agent runs as. switchboard
  does not add any isolation on top of that.
- **Remote hosts are reached through your own ssh.** switchboard runs the system `ssh` with the
  host alias from its configuration, so your `~/.ssh/config`, keys and known hosts decide whom you
  connect to. On the remote side, `switchboard serve --stdio` only talks over the standard input
  and output of that ssh session. It does not listen on a network port; only the SSH server for
  guests does, if you start it (see below).
- **Answering dialogs is guarded, not safe.** switchboard picks a choice by its label and sends it
  only if the screen still shows the dialog the choice was made for. Approving a permission
  request from the overview still approves what the agent asked for, so read the request first.
- **Hooks run with the agent's rights.** `switchboard hook` stores status information in the
  state directory of the user (`$XDG_STATE_HOME/switchboard`, mode 0700). It never prints to the
  agent and always exits with status 0.

## Guests

`switchboard serve --ssh` is the one part of switchboard that listens on a network port. It lets
guests reach the sessions you share with them. What it does and does not protect:

- **A share is trust, not isolation.** A guest with `send` can tell an agent what to do and
  approve its requests, and a guest with `attach` has the terminal itself, where `Ctrl-a c` opens a
  shell. Both amount to running commands as you. Only `view` is read-only, and it still shows
  whatever is on the screen, including secrets. Real isolation needs separate users or
  containers; share `send` and `attach` only with people you would let use your account.
- **Guests are known by their public keys.** The server accepts public key authentication only,
  with the keys in `~/.config/switchboard/guests.toml`. It refuses that file unless it belongs to
  you and neither it nor its directory is writable by other users (your own group is fine), and it
  lets nobody in while the file cannot be read. The user name and the address of a connection play
  no part.
- **The server offers the overview and nothing else.** Commands, subsystems such as sftp, port
  forwarding, agent forwarding, environment variables from the client and connections without a
  terminal are refused. Every request of a guest is checked against the shares at the time it is
  made, so taking a share back applies at once: the session disappears for the guest, a running
  attach ends, and a removed guest is disconnected. Connections that have not authenticated have 10
  seconds and a small pool of their own, so that they cannot keep guests out.
- **Everything is recorded.** Connections, rejected keys, refused requests, every text sent,
  every answer and every attach go to `guests.jsonl` in the state directory (mode 0600), shown by
  `switchboard guest log`. Refusals are recorded too,
  also those the overview makes itself. If the log cannot be written, the server says so in its
  own log.
- **The host key is yours to vouch for.** It is created on first start
  (`~/.config/switchboard/ssh_host_ed25519_key`, mode 0600). Guests should compare its fingerprint
  with the one you tell them on another channel before they trust it.
- **Run it as yourself, never as root.** The server gives access to the sessions of the user it
  runs as, and refuses to run as root. Expose its port only as far as needed, for example only
  on a VPN address with `listen` in the `[guests]` section of the configuration.

## Agents that talk to each other

Agents in a team see each other and exchange messages and files through `switchboard mcp`.

- **Teams are guardrails, not walls.** Teams, limits and the log protect against mistakes, loops
  and careless instructions. They do not isolate agents: all agents run as the same user, and a
  process can set `$STY` and pretend to be another session. Put only agents into one team whose
  work you trust together.
- **Messages are requests from colleagues.** They reach an agent framed as coming from another
  agent or from a shell outside any session, never as words of the user, and the note that wakes
  an agent names only the sender. A message can still contain instructions, so a receiving agent
  can be misled like by any other text it reads.
- **Allowing the tools.** `switchboard mcp install` offers to allow the tools of switchboard
  without a permission prompt, so that woken agents can act on their own. The tools reach only
  the sessions of the agent's teams; what the agent does after reading a message is subject to its
  normal permissions.
- **Limits and a stop.** Answers per conversation, messages per sender, wakes per agent and the
  size of messages and files are limited. `switchboard talk pause` stops all messages and wakes.
  Everything is recorded in `talk.jsonl` in the state directory (mode 0600).
- **Files** are copied into the receiver's mailbox in the state directory; only regular files are
  accepted, no links.
- **Across hosts**, the relay decides with the teams of its own machine and stamps the host of
  each sender from the connection it fetched the message from, so an agent cannot claim another
  host. Within a host, the same limits as above apply: anything running as the user on a host
  can put messages into that host's outbox in the name of any of its sessions, and the relay
  delivers what the teams allow for that session. A message from a shell outside any session on
  another host is held to the same rule: it reaches only the sessions that one of that host's
  sessions may talk to, and wakes only where one of them would. A host whose user account is
  compromised can therefore reach every agent that its sessions may talk to, and no other. Only a
  shell on the relay's own machine may write to any session. File names from other hosts are
  reduced to a safe base name before they are written.
- **Invitations** (`switchboard team invite`) let the user of the other host decide before an agent
  there joins a team. That host checks what it is sent, shows it without control characters, and
  keeps what its user accepted: other instructions do not reach the agent, and once the user has left,
  messages that come by the invitation are refused there. Which rights apply between the hosts is
  decided on the relay's machine, which caps them at what was accepted; its owner could change that
  program. The name of the inviting host is the one it gives itself. Accepting needs a terminal and is
  refused below an agent, which guards against an agent that was talked into it, not against one that
  is set on it: it runs as the same user.
- **A relay-only key** (`switchboard talk relay-key`) stands in `authorized_keys` with `restrict`
  and the forced command `switchboard serve --stdio --relay-only`: no shell, no terminal, no
  forwarding, whatever the client asks for. The server answers only the relay's operations, from
  an allowlist, and refuses all others, also ones added later. Its list of sessions is built anew
  with only the agents' names, status, message and directory, so that no other field reaches the
  relay by accident. With `--sessions`, agents outside the patterns are not listed, cannot receive
  messages and do not send any. The relay's owner can still write to the listed agents as their
  teams allow, and the agents act on what they read; the key limits access to the machine, not
  what the agents do with a message. If the same key also stands in `authorized_keys` without the
  restriction, sshd may use that line instead, which is why `relay-key --add` refuses such a key.
