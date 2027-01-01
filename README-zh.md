<!-- Translated from README.md, git blob 9ae9fb7bd438785142c76b46a18dab05795f277e. Do not edit by hand; update README.md and run the update-readme skill. -->
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-2db94d.svg)](LICENSE) [![CI (Linux)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml)
[![CI (Linux ARM64)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml)
[![CI (macOS)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml)

[English](README.md) · [Español](README-es.md) · [Français](README-fr.md) · [Deutsch](README-de.md) · [한국어](README-ko.md) · **简体中文** · [日本語](README-ja.md)

<img src="docs/images/switchboard-logo.png" alt="switchboard" width="160">

# Switchboard

## *Here we go!*

![一位身穿制服的女性在布满线缆的电话交换台前从容微笑，1967 年](docs/images/operators/offutt-1967.jpg)

**所有人都在呼叫。你应付得来。**

**在一个列表里看到所有编程智能体，不打开窗口就能回答正在等待的那个，并让不同厂商的智能体组队工作。**

tmux 里的 Claude Code，screen 里的 Codex，地下室服务器上的 Gemini CLI。Switchboard 把你所有的编程智能体接到同一个交换台上，告诉你谁需要你，并让它们彼此接通。

电话接线员从不在一部部电话之间奔跑。她能同时看到所有线路，知道哪一条在响，并把对的人接到一起。这份工作回来了，只是这一次，打来电话的是编程智能体。

![彩色线缆自动插入交换台](docs/images/cords.svg)

为此什么都不用搬。无论在笔记本还是服务器上，你的智能体都留在原来的 tmux 窗格、screen 会话和 [herdr-core](#herdr-core) 终端里。没有守护进程，也不需要账号；即使 Switchboard 没有运行，智能体也会继续运行。

**试试看：**

```sh
brew install jagottsicher/switchboard/switchboard   # on macOS or Linux
switchboard hooks install                           # the agents report their status
switchboard                                         # open the overview
```

在 Debian、Ubuntu、Fedora 或 openSUSE 上，请[使用已签名的软件包](#安装)。已经在运行的 Claude Code 和 Codex 会话会立即出现。

三台机器上的十二个智能体：`tab` 跳到下一个正在等待的，数字键回答它，`m` 显示智能体之间的消息。

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/demo-phone.svg">
  <img src="docs/images/demo.svg" alt="动态总览：一位开发者在三台机器上运行十二个智能体，回答它们的对话框，给它们分配新任务，查看它们之间的消息，并启动一个新智能体">
</picture>

喜欢吗？[点一颗星](https://github.com/jagottsicher/switchboard)，帮助更多人找到它。

## 交换台前的一天

### 09:12：从你去倒咖啡起，就有一个在等

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/potsdam-1945.jpg">
  <img src="docs/images/operators/potsdam-1945-wide.jpg" alt="一排戴着耳机的接线员并肩工作，面带微笑">
</picture>

五个智能体正忙着。第六个在十九分钟前请求许可，之后就一直很有礼貌地等在一个你没有打开的窗口里。

在交换台上，它排在最上面。按下对应的数字，用 `y` 确认，然后继续做你手头的事。如果你真的去喝咖啡了，[手机会响](#通知)。

### 11:40：Claude 不知道，Codex 知道。

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/san-francisco-1918.jpg">
  <img src="docs/images/operators/san-francisco-1918-wide.jpg" alt="旧金山华人电话局的接线员坐在交换台前，1918 年">
</picture>

它们来自不同的公司，运行在不同的终端里，也许还在不同的机器上。把它们放进[同一个团队](#相互对话的智能体)，它们就会互相写消息、传文件，并在答案到来时唤醒对方。

规则由你定：谁能看到谁，谁能和谁说话。有日志，有限额，也可以暂停。

### 14:05：Anna 想看看，但不动手。

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-dix-1950.jpg">
  <img src="docs/images/operators/fort-dix-1950-wide.jpg" alt="士兵们笑着靠在柜台边，接线员正为他们接通电话，约 1950 年">
</picture>

你的同事比你更熟悉那段代码。[把那一个会话共享给她](#访客)，而且只共享那一个。她只需要 ssh，也不会得到你机器上的 shell。

`view`、`send` 或 `attach`：针对每个人、每个会话，都由你选择。她做的一切都会被记录，收回权限立即生效。

### 16:48：两个智能体，一个文件，没人发现。

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-richardson-1950.jpg">
  <img src="docs/images/operators/fort-richardson-1950-wide.jpg" alt="三位接线员紧挨着坐在一台小交换台前，线缆彼此交错，1950 年">
</picture>

它们各自在自己的克隆里工作，都很顺利，却都刚刚改了 `checkout.ts`。通常你要到明天合并时才会发现。

Switchboard 会比较这些克隆，跨机器也可以，并在问题还小的时候就把两边都标成红色。

### 03:17：停电了

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/montreal-1898.jpg">
  <img src="docs/images/operators/montreal-1898-wide.jpg" alt="蒙特利尔电话局里长长的几排接线员，约 1898 年">
</picture>

早上你按下 `R`。每个智能体都回到原来的位置、原来的名字，以及[它当时所在的对话](#重启后恢复)。Claude Code 和 Codex 如此，你手动启动的智能体也一样。

*上文的会话和时间是虚构的，按键和命令是真实的。[照片](docs/images/operators/README.md)属于公有领域，拍的是真正在工作的接线员。*

## 实际的样子

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/overview-phone.svg">
  <img src="docs/images/overview.svg" alt="Switchboard 概览：会话及其智能体的状态，以及所选会话的彩色屏幕">
</picture>

列表显示你的智能体，无论它们运行在 tmux 还是 screen 中：等待你的智能体排在最前，其次是正在工作或空闲的智能体，普通的 screen 会话排在最后。带有 `agents:` 前缀的会话运行在另一台机器上，标题中的 `guests: anna (payment-gateway)` 表示有一位访客已连接，正在查看该会话。列表下方，Switchboard 会带颜色地显示所选会话的屏幕。它的标题行以条形图显示该智能体账户的用量限额（`5h ████▏ 84%`：每个方块代表 20 %；从 80 % 起为橙色，从 90 % 起为红色），并且当屏幕内容超出可显示范围时，提示可以用 `pgup` 向回滚动。

### 用户聊天

你和你的访客可以就在会话屏幕旁边交谈，无需离开概览：`c` 打开所选会话的房间，`C` 打开两人之间的私聊房间。每个名字都有自己的颜色，`/who` 显示谁在一起阅读，以 `/` 开头的行是命令。聊天中的内容永远不会输入到会话中，也不会被智能体读取。参见[聊天](#聊天)。

![所有者和两位访客在一个正在功能分支中工作的代理的屏幕旁边聊天](docs/images/chat-demo.svg)

想找一个运行智能体的地方，还带桌面和手机应用？[herdr](#switchboard-与-herdr) 在这方面做得很好。Switchboard 则在智能体已经运行的地方（tmux、GNU screen 和 herdr-core）把它们连接起来，并由团队决定谁可以和谁说话。

## 目录

- [交换台前的一天](#交换台前的一天)
- [实际的样子](#实际的样子)
- [你能做什么](#你能做什么)
- [使用 tmux 和 screen](#使用-tmux-和-screen)
- [Switchboard 与 herdr](#switchboard-与-herdr)
- [系统要求](#系统要求)
- [安装](#安装)
- [快速开始](#快速开始)
- [交互式总览](#交互式总览)
- [命令](#命令)
- [智能体状态](#智能体状态)
- [重启后恢复](#重启后恢复)
- [通知](#通知)
- [多台主机](#多台主机)
- [相互对话的智能体](#相互对话的智能体)
- [访客](#访客)
- [聊天](#聊天)
- [已知限制](#已知限制)
- [代码结构](#代码结构)
- [路线图](#路线图)
- [安全](#安全)
- [许可证](#许可证)

## 你能做什么

- **一眼看清所有智能体。** 总览列出你 tmux 窗格中的智能体和所有 screen 会话，并把智能体标记为 `waiting`、`working` 或 `idle`。等待你的排在最前，`tab` 可以在它们之间逐个跳转。
- **不 attach 也能查看。** 所选会话的屏幕会实时显示在列表下方。`peek` 在命令行上做同样的事。
- **了解你离开期间发生了什么。** `h` 显示智能体的历史：它何时在工作、何时在等待、何时空闲，各持续了多久，用了哪些工具，以及问了什么。
- **向会话中输入。** 无需 attach，即可发送一行文字，或者只发送 Enter。把本地文件拖放或粘贴到远程会话上，或者在发送的那一行里写出它的路径，Switchboard 会先把它上传过去。
- **关注用量限额。** 总览显示所选智能体账户的五小时用量限额和每周用量限额已用掉多少，从 80 % 起显示为橙色，从 90 % 起显示为红色。
- **留意 git。** 一列显示每个会话所在目录的分支、它领先或落后上游多少，以及有哪些改动。当两个智能体在同一仓库的不同克隆中（无论在本机还是其他主机上）修改了同一个文件时，两者都会被标红，提醒你在它们的工作于合并中相遇之前处理。
- **接收提醒。** 当智能体开始等待你或结束了它的一轮工作时，Switchboard 可以通过 ntfy 发送推送消息、显示桌面通知、运行你自己的命令，或在总览中响铃。
- **回答对话框。** 当智能体请求权限或给出选项时，直接在总览中选择一个。Switchboard 会让你确认选项的标签，如果对话框在此期间发生了变化，则什么也不发送。你还可以附加一段文字，告诉智能体应该改做什么，或者用自己的话回答问题。
- **需要时再 attach。** `enter` attach 到窗格或会话；tmux 中的 `Ctrl-b d` 和 screen 中的 `Ctrl-a d` 带你回到总览。
- **启动智能体。** 在总览中按 `n`，会在你输入的目录中、在任意主机上的一个新的 detached 会话里启动智能体；
  `N` 则在那里启动一个普通 shell；`tab` 可补全目录；随后从配置档中选择智能体的命令（含参数和环境变量），或直接编辑。新会话以目录和其中运行的程序命名，并采用你终端的尺寸。
  `switchboard new` 在命令行上启动智能体。
- **重启后接着干。** 会话无法在机器重启后存活。Switchboard 会记住你的 screen 会话中运行过什么、tmux 中运行过哪些智能体，并用一个按键重新启动它们：每个会话都在原来的目录中、以原来的名称启动，智能体恢复它们的对话，其他命令则被输入到一个新的 shell 中。这同样适用于不是用 Switchboard 启动的会话以及其他主机上的会话。
- **监控多台机器。** 你通过 ssh 可达的其他主机上的会话会出现在同一个总览中，用法完全一样。
  `switchboard host install` 一步即可完成一台主机的设置。
- **让智能体协同工作。** 同一团队中的智能体能看到彼此、交换消息和文件，并相互等待；当有发给空闲智能体的消息到达时，它会被唤醒，跨机器也是如此，此时一把只为中继服务的密钥就足够了。限额、日志和暂停功能让这一切处于可控之中。每个团队都有自己的颜色，在会话列表中显示为成员旁边的一条轨迹，在 `switchboard team` 中显示为名字后面的背景色；同一团队的成员在列表中会排在一起。[团队的长期指令](#团队指令)会在每个新建或恢复的会话中送达每位成员。
- **让其他人进来。** 与同事共享会话，他们用任意 ssh 客户端连接，只能看到你共享的内容：可以只看、可以发送输入并回答对话框，或者可以 attach。他们的一切操作都会被记录，收回共享立即生效。
- **与他们聊天。** 你和你的访客可以在总览中互相写消息：在某个会话的房间里、在它的屏幕旁边，或者直接私聊。聊天中的任何内容都不会传给智能体。
- **用 Tab 补全。** 命令、会话、团队、访客、主机，甚至已打开对话框的选项，都可以在 bash、zsh 和 fish 中补全，参见 [Tab 补全](#tab-补全)。
- **支持多种智能体。** Claude Code、Codex、Gemini CLI、Qwen Code 和 GitHub Copilot CLI 通过 hooks 报告状态，aider 通过其通知命令报告，任何脚本或其他智能体则可使用 `switchboard notify`。

## 使用 tmux 和 screen

Switchboard 既支持 tmux，也支持 GNU screen，并且可以混用。无需任何设置：装了什么就用什么，二者有其一即可。它假定一种工作方式，遵循这种方式时最为合适：

1. **每个窗格或会话一个智能体。** 给每个智能体单独的 tmux 窗口或 screen 会话，通常每个项目或 Git 克隆一个。用项目名来命名，因为你是按名称来指定智能体的：

   ```sh
   tmux new -s api -n api -c ~/src/api      # tmux: the name of the window counts
   screen -S api                            # screen: the name of the session counts
   ```

   然后在其中启动智能体。也可以一步完成，会话从一开始就被标记为智能体：

   ```sh
   switchboard new api --in tmux -C ~/src/api -- your-agent --resume
   switchboard new api --in screen -C ~/src/api -- your-agent --resume
   ```

2. **detach，绝不退出。** 在 tmux 中用 `Ctrl-b d`，在 screen 中用 `Ctrl-a d` 离开。即使 ssh 连接断开，智能体也会继续运行，你可以随时回来。
3. **在运行智能体的机器上工作。** 用 `ssh -t host` 登录，在那里启动 `switchboard`（或 `swb`）。要让总览本身在断线后继续运行，就在单独的 tmux 窗口或 screen 会话中启动它。
4. **只在真正干活时才 attach。** 用总览查看谁需要你，回答简单的对话框，发送简短的回复。想和智能体长谈时用 `enter` attach，detach 后回到总览。

### 有何不同

| | tmux | GNU screen |
|---|---|---|
| 列出的内容 | 每个运行着智能体的窗格；其他窗格中的 shell 和编辑器不列出 | 每个会话，包括普通 shell |
| 名称 | 如果你给窗口起了名，就用窗口名，否则用其目录名；同一窗口中的第二个智能体叫 `NAME-2`；移到其他窗格旁边的窗格保留其名称 | 会话的名称 |
| 重命名（团队会跟随） | `tmux rename-window -t api gateway` | `screen -S api -X sessionname gateway` |
| `enter` | 在单独的视图中显示该窗格 | `screen -x` |
| 回到总览 | `Ctrl-b d`；如果总览运行在同一个 tmux 中，则按 attach 时 tmux 显示的键 | `Ctrl-a d`；如果总览运行在 screen 中，则按 `Ctrl-a a d` |
| 同时 attach 的其他人 | 保留自己的窗口及其大小，除非他们看的是同一个窗口 | 变为你的终端大小 |
| 可回滚的行数 | 2000，或由 `history-limit` 决定 | 由 Switchboard 启动时为 1000，否则为 100，或由 `defscrollback` 决定 |
| 鼠标 | tmux 有自己的开关：`set -g mouse on` 或 `off` | 总览中的 `M` |
| 智能体结束后 | 你手动启动的窗格会以 `exited` 保留在列表中，直到它关闭 | 会话保留到其 shell 结束 |
| [重启后恢复](#重启后恢复) | 智能体，各自回到原来的 tmux 会话 | 每个会话，包括普通 shell |
| [与访客共享](#访客) | 仅智能体所在的窗格；0.25.0 之前的共享只涵盖 screen，直到你重新共享 | 整个会话 |
| 所需版本 | 3.2 或更新；3.0 也可用，但所有人都会得到最小终端的大小 | 4.09 或更新 |

除此之外，两者完全相同：状态、实时屏幕、历史、输入、回答对话框、消息、唤醒、团队、用量限额、通知、其他主机，以及就地重启智能体。

列表会显示智能体在 tmux 中的位置，例如 `tmux work:2.1`，并在你移动其窗格时跟随它。当 tmux 服务器自行结束或随机器一起结束时，其智能体可以恢复，各自回到原来的 tmux 会话。attach 到 tmux 中某个智能体的访客只能看到它的窗格，绝不会看到你的其他窗口。

### 新智能体在哪里启动

总览中的 `n` 和 `N` 最初使用 tmux，之后使用你在该主机上次使用的那个；用 `up` 和 `down` 选择另一个。`switchboard new` 使用它自身所在的那个，否则使用 screen；没有安装 screen，或 screen 像 macOS 自带的那样过旧时，使用 tmux；`--in tmux` 和 `--in screen` 只对一次调用有效。要始终以同一个为默认，请在 `~/.config/switchboard/config.toml` 中设置：

```toml
[start]
multiplexer = "tmux"
```

用哪一个由你决定。tmux 更常见，并能并排显示多个窗格。使用 screen 时，每个会话都是独立的进程，因此一个崩溃不会连累其他会话；tmux 则把所有会话放在一个服务器中。

### herdr-core

Switchboard 也支持 [herdr-core](https://github.com/herdrdev/herdr-core)，即 Herdr 应用底层的运行时。其中的智能体显示在同一个列表里，也可以加入同样的团队。适用于 tmux 的内容同样适用于它，只有以下几点不同：

- **发现智能体。** 向 herdr-core 报告状态的智能体会自动出现，Switchboard 能通过钩子或屏幕识别的智能体也是如此。查看列表绝不会启动 herdr-core。
- **启动智能体。** 使用 `--in herdr-core`、总览中的 `up` 和 `down`，或 `multiplexer = "herdr-core"`。如果 herdr-core 没有运行，会将其启动。
- **返回总览**用 `Ctrl-\`。访客用 `Ctrl-b d` 离开。
- **重命名。** herdr-core 无法重命名终端，因此名称保存在标签中：`herdr-core label t7 switchboard.name=gateway`。
- **是否有人连接。** herdr-core 不提供这一信息，所以列表中不显示。
- **恢复。** Switchboard 会重新启动智能体；如果 herdr-core 保留了终端（`--keep`），就在同一个终端中启动。
- **共享。** 在 Switchboard 支持 herdr-core 之前创建的共享不包含它，需要重新授予。
- **内部没有隔离。** herdr-core 中的每个智能体都能用 herdr-core 的命令读取和使用其中所有终端。团队设置不会改变这一点。

较早的终端应用 herdr 0.9 有自己的终端，Switchboard 不显示它们。

### 提示

- **单独的 tmux 服务器。** 不在默认服务器上的智能体（`tmux -L`，或单独的 `TMUX_TMPDIR`）通过其 hooks 被找到。
- **重新拉起的智能体。** 对 Switchboard 来说，`tmux respawn-pane` 会开始一个新会话：旧会话中未读的消息会丢失。`switchboard restart` 则会保留它们。
- **复制模式与同步窗格。** 在复制模式下的 tmux 窗格中文字会丢失，而 `synchronize-panes` 开启时文字会到达窗口的每个窗格，因此 Switchboard 在这些情况下拒绝输入。
- **screen 的窗口。** 一个 screen 会话可以有多个窗口。通过 hooks 报告的智能体也会报告自己的窗口，Switchboard 就读取该窗口并向其输入。没有 hooks 时它使用窗口 0，因此请在第一个窗口中启动智能体，或在 `peek`、`type` 和 `answer` 中使用 `-w`。在 tmux 中，每个智能体都有自己的条目，无需选择。
- **在 tmux 或 screen 中运行总览。** 在 screen 中，它自己的会话标有 `(here)`，无法 attach。在 tmux 中，`enter` 会切换到该窗格，而不是把一个 tmux 嵌套在另一个里。
- **回滚。** 总览中的 `PgUp` 和 `peek -n 0` 可以显示回滚内容。要保留更多行，在 `~/.tmux.conf` 中设置 `set -g history-limit 10000`，或在 `~/.screenrc` 中设置 `defscrollback 10000`；两者都对更改之后打开的窗口生效。
- **多人查看。** 你可以从多个终端同时 attach 到同一个智能体。所有人都向同一个智能体输入。
- **终端的宽度。** 在 tmux 中，查看同一窗口的人共享其大小。在 screen 中，通过 Switchboard attach 会让窗口适应你的终端，即使别处还 attach 着更宽或更窄的终端也是如此；直接使用 `screen -x` 则会保留旧的大小。另一个终端保持 attach 并显示新的大小；在那里按 `Ctrl-a F` 可让窗口重新适应它。
- **从 0.23.0 之前的版本更新后**，请再运行一次 `switchboard mcp install`：它现在还会传递 `TMUX` 和 `TMUX_PANE`，让 tmux 中的智能体也能使用这些工具。

## Switchboard 与 herdr

[herdr](https://herdr.dev) 是另一个用于在终端中运行大量编程智能体的开源工具。两者都能让你一眼看出哪个智能体在工作、哪个已完成、哪个在等你，也都能通过 ssh 访问其他机器。它们建立在不同的基础之上：

- **herdr 本身就是一个终端复用器**，围绕智能体重新构建。智能体运行在它的 pane、tab 和 workspace 中，一个后台服务器在你 detach 时让它们继续运行，你还可以把多个智能体实时并排查看。
- **Switchboard 是构建在你已有工具之上的控制室：** tmux、GNU screen 和 [herdr-core](#herdr-core)。 智能体运行在普通的窗格和会话中，包括你手动启动的，即使没有 Switchboard 也会继续运行，因为 Switchboard 不运行任何守护进程。你一次查看一个屏幕，真正干活时attach。

| | herdr（终端应用） | Switchboard |
|---|---|---|
| 智能体运行在 | herdr 自有服务器的 pane 中 | 你的 tmux 窗格、GNU screen 会话和 herdr-core 终端中，包括已有的，混在一个列表里 |
| 工具不在时 | herdr 服务器保留它们；服务器完全重启后，布局会恢复，进程不会 | tmux、screen 或 herdr-core 保留它们；Switchboard 没有可丢失的服务器 |
| 同时运行多个智能体 | 平铺的 pane，实时并排显示 | 带状态的列表，外加所选智能体的实时屏幕 |
| 状态 | 根据智能体的进程和其屏幕底部，借助针对 20 多种智能体的检测规则；部分智能体会自行报告状态 | Claude Code、Codex、Gemini CLI、Qwen Code 和 GitHub Copilot CLI 的 hooks，aider 的通知命令，其他一切则用 `switchboard notify`；对 Claude Code 和 Codex 还可读取屏幕作为后备 |
| 对话框 | 在 pane 中输入，或通过 socket API 发送按键 | 从屏幕读取，并按选项标签作答，可在总览或命令行中进行，并与对话框所显示的内容进行核对 |
| 其他机器 | `herdr machine add`，通过 SSH，每台机器上都运行一个 herdr 服务器 | 在配置中写 `[[host]]`，通过系统 ssh 并使用 `~/.ssh/config`；两次使用之间主机上不运行任何东西 |
| 智能体协同工作 | 一个 socket API，智能体可以通过它打开 pane、读取其他 pane、向其中输入并相互等待；其文档未描述智能体之间的访问控制 | 通过 MCP 工具传递消息和文件；由团队决定谁可以看到谁、与谁对话，空闲的智能体会被唤醒，并有限额、暂停和日志，也可跨主机；智能体从不向彼此的终端输入 |
| 其他人 | 多个客户端可以 attach 到同一个服务器；未描述访客访问 | 通过 Switchboard 自带的 SSH 服务器提供[访客](#访客)访问，按会话授予 view、send 或 attach 权限，并有审计日志 |
| 通知 | 在 herdr 内、在终端中或以系统通知形式，带声音 | 终端响铃、桌面通知、ntfy 推送，或任意命令 |
| 平台 | Linux、macOS、Windows | Linux、macOS 和各 BSD，凡是 tmux 或 GNU screen 能运行的地方 |
| 许可证 | Apache-2.0 | Apache-2.0 |

如果你想要一个围绕智能体构建的全新终端工作区，有并排的 pane 并能检测众多智能体，herdr 适合你。它照看自己窗格中的智能体；根据其文档，它不会查看 tmux 会话内部。如果你的智能体运行在 tmux 或 screen 中，无论在你的机器上还是在服务器上，并且应当留在那里，而你又希望无需 attach
就能回答它们的对话框、以受限的权限让其他人进来，或让智能体在你制定的规则下协同工作，那么 Switchboard 适合你。
[wiki](https://github.com/jagottsicher/switchboard/wiki/switchboard-and-herdr) 中有详细说明。

关于 herdr 的事实取自 2026 年 12 月 herdr.dev 上的文档（版本 0.9.5），描述的是它的终端应用；herdr 另外还提供原生应用和移动应用。这些信息此后可能已有变化；欢迎通过 issue 提出更正。

### Switchboard 带来了什么

这些工具各有胜过 Switchboard 的地方：herdr 和各厂商的桌面应用可以并排显示窗口，能在 Windows 上运行，还有手机应用。Switchboard 负责的是它们之间的部分：

- **所有地方都在一个列表里。** 你所有机器上的 tmux、GNU screen 和 herdr-core。
- **跨厂商的消息。** Claude Code 自己就能联系到它的其他会话。Switchboard 还把它与 Codex、Gemini CLI、Qwen Code 和 GitHub Copilot CLI 连接起来，并提供文件传递、收件箱和日志。
- **智能体之间的规则。** 由团队决定谁能看到谁、谁能和谁说话。
- **其他人只能进入指定的会话。** [访客](#访客)可以查看、输入或 attach，仅此而已。
- **按标签回答对话框**，并且会先确认打开的仍是同一个对话框。
- **合并之前就发出警告**，当不同克隆里的智能体修改了同一个文件时。

在 herdr-core 内部，每个智能体都能用 herdr-core 自己的命令使用所有终端。Switchboard 的团队不会改变这一点。

## 系统要求

- Linux 或其他类 Unix 系统
- tmux（3.2 或更新）或 GNU screen（已在 4.09 和 5.0 上测试）；二者有其一即可
- 可选：[herdr-core](https://github.com/herdrdev/herdr-core)，已用 0.1.23 试过
- 从源码构建需要 Go 1.26 或更高版本
- 对于其他主机：无需输入密码的 ssh 访问，例如使用 ssh agent 中的密钥

## 安装

### 包管理器

Debian、Ubuntu 及其衍生版（amd64、arm64、armhf）可以从 Switchboard 带签名的 apt 仓库安装：

```sh
curl -fsSL https://pkg.switchboard.jens-schendel.com/signing-key.asc | sudo gpg --dearmor -o /usr/share/keyrings/switchboard.gpg
echo "deb [signed-by=/usr/share/keyrings/switchboard.gpg] https://pkg.switchboard.jens-schendel.com/apt stable main" | sudo tee /etc/apt/sources.list.d/switchboard.list
sudo apt update
sudo apt install switchboard-tui
```

Fedora、RHEL 及其衍生发行版使用 rpm 仓库：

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

openSUSE 使用同一个仓库，但需要自己的配置文件，因为那里有三处不同：zypper 读取的是
`/etc/zypp/repos.d/`，而不是 `/etc/yum.repos.d/`；它的 `gpgcheck=1` 还会要求仓库索引本身带有签名，
而本仓库并没有（dnf 默认不校验索引，所以上面那段可以直接用）；而且 openSUSE 自带一个同名但毫无关系的
`switchboard` 软件包——elementary OS 的设置应用——版本号高得多，因此需要用 `priority` 防止这个被它覆盖：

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

每个软件包仍然会用签名密钥校验——这正是 `pkg_gpgcheck=1` 的作用——并且 `zypper update` 之后会报告
“the following package update will NOT be installed: Switchboard”，而不是把它替换成那个无关的包。

在 macOS 和 Linux 上，Homebrew 可以从其 tap 安装：

```sh
brew install jagottsicher/switchboard/switchboard
```

如果 screen 和 tmux 都不存在，apt 和 dnf 的安装包会一并安装 GNU screen。安装包会把 `switchboard` 放到 `/usr/bin`（Homebrew：放到它自己的 `bin`），并添加简称 `swb`。更新通过常规的 `apt upgrade`、`dnf upgrade`、`zypper update` 或 `brew upgrade` 完成。每个 release 也都附带了 `.deb` 和 `.rpm` 文件。

软件包名为 `switchboard-tui` 而不是 `switchboard`：同名但毫无关系的程序（elementary OS 的设置应用）在许多发行版中以高得多的版本号打包，apt 和 zypper 会转而选择那个。改变的只是软件包名称，程序本身仍叫 `switchboard`，简称仍是 `swb`，配置仍在 `~/.config/switchboard/config.toml`。以旧名——`switchboard` 或更近的 `switchboard-ai-tui`——安装的会被 `dnf upgrade` 和 `zypper update` 自动接管；apt 只在新包真正被安装时才执行接管，因此需要执行一次 `sudo apt install switchboard-tui`。

### 发布版二进制文件

每个 [release](https://github.com/jagottsicher/switchboard/releases) 都提供现成的二进制文件，适用于
Linux（amd64、arm64、ARMv7、ARMv6）、macOS（amd64、arm64）、FreeBSD（amd64、ARMv7）、OpenBSD 和
NetBSD（amd64、arm64）。下载适合你平台的压缩包，校验后把二进制文件放到 `PATH` 中的某个目录：

```sh
sha256sum -c --ignore-missing checksums.txt
tar xzf switchboard_*_linux_amd64.tar.gz
install -m 0755 switchboard ~/.local/bin/
```

更新时，用更新的 release 重复同样的步骤。

### 从源码构建

```sh
go install github.com/jagottsicher/switchboard/cmd/switchboard@latest
```

二进制文件会被放到 `$(go env GOPATH)/bin`，通常是 `~/go/bin`。请确保该目录在你的 `PATH` 中。如果想安装到其他位置，比如 `~/.local/bin`，请设置 `GOBIN`。如果想获取当前开发状态而不是最新 release，请使用 `@develop`：

```sh
GOBIN=~/.local/bin go install github.com/jagottsicher/switchboard/cmd/switchboard@develop
```

再次运行同一命令即可更新。`switchboard --version` 显示你当前的版本。

### 设置智能体

安装 Switchboard 并不是最后一步。软件包是为整台机器安装的，但钩子和状态栏命令保存在每个用户自己的设置中，因此每个用户都要在每台运行智能体的机器上设置一次：

```sh
switchboard hooks install                  # Claude Code
switchboard hooks install --agent codex    # Codex, if you use it
```

它会显示将要更改的内容，先征求确认，并写入备份。如果不设置，Switchboard 仍会列出你的会话并从屏幕读取状态，但是：

- 概览不显示用量限制，因为这些数据来自状态栏命令；
- 有消息到达时，智能体不会被唤醒；
- `restore` 无法恢复确切的对话，只能退而使用该目录中最近的一次对话；
- 状态不够精确，例如权限对话框会被较晚发现。

对于 Claude Code，它还会在 `~/.claude/settings.json` 的 `env` 部分设置 `CLAUDE_CODE_DISABLE_MOUSE=1`，除非该部分已经写有这个变量。否则 Claude Code 会打开鼠标跟踪并不断重新打开，在 screen 中每次移动鼠标都会以 `35;28;55M` 这样的文本到达智能体。Switchboard 启动的智能体本来就会得到该变量；这项设置针对的是你自己启动的智能体。`hooks uninstall` 会保留它。已在运行的智能体在你重新启动它们时生效。

将 Switchboard 移动到其他路径后，以及这些功能失效时，请再次运行它：钩子中包含二进制文件的绝对路径，而重写设置文件的工具可能会把它们删掉。`switchboard hooks print` 会显示应当写入的内容。对于其他主机，`switchboard host install` 会替你设置钩子（参见[多台主机](#多台主机)）。

### 简称 `swb`

`swb` 是 Switchboard 的简称。它是同一个程序：每条命令在两个名称下的行为完全相同，帮助信息会显示你所使用的名称。
apt 和 rpm 安装包以及 Homebrew 会创建它。压缩包和 `go install` 不会，因此在这些情况下需要你自己添加简称，可以在二进制文件旁边建一个链接，或者设置一个 shell 别名：

```sh
ln -s switchboard "$(dirname "$(command -v switchboard)")/swb"  # works in scripts and over ssh
alias swb=switchboard                                        # interactive shells only
```

链接跟随二进制文件，因此更新 Switchboard 时 `swb` 也会一起更新。

### Tab 补全

在 bash、zsh 和 fish 中，Tab 可以补全 `switchboard` 和 `swb` 的整条命令行：命令和选项，以及当时实际存在的值，每个值都带有简短说明。

- **会话**可以按名称查找，输入数字时按 PID 查找，也可以按名称的一部分查找：`peek gate` 会找到 `api-gateway`。正在等待你的会话排在最前面，其他主机的会话显示为 `HOST:NAME`。
- **与命令行其余部分相符的值**：`team remove --from shop` 提供该团队的成员，`unshare api --from` 提供拥有该共享的访客，`tell` 提供此会话可以写信的智能体。
- `answer SESSION` 之后是**已打开对话框的选项**，`--reply` 之后是消息，此外还有聊天房间、聊天中共享的文件，以及来自你的配置和 `~/.ssh/config` 的主机。
- 在只有你知道内容的地方，会有提示说明需要输入什么。fish 无法显示该提示。

软件包和 Homebrew 会一并安装补全；安装后请打开一个新终端。否则，请在 shell 的启动文件中添加一行：

```sh
eval "$(switchboard completion bash)"       # ~/.bashrc
eval "$(switchboard completion zsh)"        # ~/.zshrc
switchboard completion fish | source        # ~/.config/fish/config.fish
```

Tab 只读取：它不会更改任何内容，也从不连接其他主机。其他主机的会话是总览或 `list --on HOST` 上次看到的那些，除非已经有一条到该主机的 ssh 连接。`switchboard completion powershell` 会输出 PowerShell 的脚本，它经过的测试较少。

### 配置文件

Switchboard 无需任何配置即可工作。它的设置放在 `~/.config/switchboard/config.toml`（或 `$XDG_CONFIG_HOME/switchboard/config.toml`）中。总览第一次启动时会创建这个文件及其目录，所有设置都以注释形式作为示例写在里面，你只需删掉所需设置前面的 `#`。已有的文件它绝不会修改。apt 和 rpm 软件包会把同一个文件安装为 `/usr/share/doc/switchboard-tui/config.example.toml`，压缩包中则以 `config.example.toml` 提供。软件包无法自行创建这个文件，因为它是为整台机器安装的，而不是为某个用户。

## 快速开始

在运行智能体的机器上：

```sh
switchboard hooks install                                # agents report their status
switchboard new api -C ~/src/api -- your-agent --resume  # or use your existing sessions
switchboard                                              # open the overview
```

目前为 Claude Code、Codex、Gemini CLI、Qwen Code 和 GitHub Copilot CLI 提供了 hooks；参见[智能体状态](#智能体状态)。即使没有 hooks，Switchboard 仍然能从屏幕上识别 Claude Code 和 Codex，其他智能体则可以通过 `switchboard notify` 报告状态。

## 交互式总览

不带命令运行 `switchboard`（或 `swb`）即可打开总览。上半部分列出本机以及[已配置主机](#多台主机)上 tmux 中的智能体和所有 screen 会话，不分主机混在一起，等待输入的智能体排在最上面，然后是正在工作和空闲的，没有智能体的 screen 会话排在最后。在这些分组内部，最近变化的排在前面：对智能体来说是状态上次变化的时间，对没有智能体的会话来说是屏幕上次可见变化的时间。`overview.group_by_host`（见[配置文件](#配置文件)）改为按主机排序，就像 0.12.1 之前的 Switchboard 那样；`switchboard list` 遵循同一设置。

手动 attach 到一个会话——无论是一个普通 shell，还是一个暂停下来去忙别的事情的智能体——再 detach 出来，会让它回到普通工作中或空闲会话的上方，但永远不会排到此刻正在等你处理的会话之上：它是以这种方式最近使用过的那一个会话。某个会话在更早的时候曾这样用过，但不再是最近的那一个了，就会归入空闲智能体那一类，而不会永远堆在最顶端，也不会和那些从来没人 attach 过的会话一起沉到最底部。在 Switchboard 内部这样 attach 总是会立刻被注意到；在 Switchboard 之外 attach，比如直接执行一个普通的 `screen -x`，就只有在总览或 `switchboard serve` 恰好在那个时刻轮询该会话时才会被注意到，参见[已知限制](#已知限制)。

下半部分带颜色地显示所选会话的屏幕，并实时跟随。当你用 `PgUp` 向回滚动时，它会暂停，不带颜色地一直显示同样的行，直到你再次滚动到底部或按下 `esc`。如果会话上次是在更宽的终端中运行，比视图更宽的行会自动换行。视图的标题行还会显示所选智能体账户的[用量限额](#用量限额)。列表最多占终端的五分之二，会话更多时可以滚动；其余空间留给屏幕显示。总览每两秒刷新一次。

| 按键 | 操作 |
|---|---|
| `↑`/`↓`、`k`/`j`、`g`/`G` | 选择会话；`↑`/`↓` 和 `k`/`j` 在列表两端循环 |
| `tab`/`shift+tab` | 跳到下一个或上一个等待你的智能体，不限主机 |
| `enter` | attach 到窗格或会话；tmux 中用 `Ctrl-b d`，screen 中用 `Ctrl-a d` 回到总览 |
| `PgUp`/`PgDn` | 将所选会话的屏幕向回滚动到其回滚缓冲区中，再向前滚动；`esc` 返回实时屏幕 |
| `s` | 输入一行文字，并连同 Enter 一起发送到所选会话；空行则只发送 Enter。智能体显示 Switchboard 能读取的对话框（即 Claude Code 和 Codex 的对话框）时不会发送任何内容，下一次按 `s` 会重新提供这一行（`switchboard type` 同样会拒绝，除非加上 `--force`） |
| `M` | 关闭所选会话的鼠标跟踪，或重新打开（见下文） |
| `h` | 显示所选智能体的历史以代替其屏幕，再按一次切换回来 |
| `m` | 显示所选会话发送和接收的消息，再按一次切换回来 |
| `i` | 在编辑器中编写或修改所选会话所属团队的长期指令（参见[团队指令](#团队指令)） |
| `t` | 显示并更改团队：添加或移除成员、创建、重命名、更换颜色或删除团队（参见[概览中的团队](#概览中的团队)） |
| `c` | 打开所选会话的聊天并在其中写消息，显示在它的屏幕旁边；终端较窄时则代替屏幕显示（参见[聊天](#聊天)） |
| `C` | 直接打开与某个人的聊天；`tab` 选择这个人 |
| `n` | 启动新智能体：输入其目录，再选择或编辑其命令，它会在特意移动选中的会话所在主机上启动；若未特意选择任何会话（例如重启后列表中只有已恢复的远程会话），则在本地启动；`tab` 可补全目录；`up` 和 `down` 先选择 tmux 或 screen，再选择命令，`ctrl+r` 接着先前的对话 |
| `N` | 以与 `n` 相同的方式启动一个只有登录 shell、没有智能体的新会话 |
| `R` | 重新启动主机重启前运行过的会话，需先用 `y` 确认；按 `f` 则改为忘掉它们（见[重启后恢复](#重启后恢复)） |
| `x` | 确认后在原会话中重启所选智能体，并继续同一对话；按 `a` 而不是 `y` 则重启该主机上所有空闲的智能体 |
| `I` | 阅读并答复其他主机团队的邀请；仅在有邀请等待时显示 |
| `1`–`9` | 用该选项回答等待中的智能体的对话框，需先用 `y` 确认其标签，或用 `t` 附加一段文字 |
| `/` | 按会话名、状态、目录或消息筛选；`esc` 清除筛选 |
| `a` | 只显示智能体，或显示所有会话 |
| `r` | 立即刷新（按键帮助中不显示它，因为总览会自行刷新） |
| `q` | 退出 |

当所选会话正停在一个可以读出选项的对话框中时，按键帮助会显示 `1-N answer`。按下数字后，Switchboard 会重新读取对话框并询问，例如 `Answer 41207.billing-api with y, t adds text (other key cancels): 3 "No"`。只有 `y` 才会发送该选项。在发送前的那一刻，屏幕会再被读取一次，如果它显示的已不再是同一个对话框，则什么也不发送。

`t` 会要求输入一段随选项一起发送的文字：

- 在权限对话框中选择 "No" 之后，这段文字告诉智能体应该改做什么。Switchboard 先发送选项，等到智能体显示出空的输入行，再把文字作为下一条提示词输入。如果输入行中还有你之前未发送的文字，则不会输入这段文字，以免两者被合并成一条提示词发出；
  Switchboard 会对此给出提示。
- 问题中的 "Type something." 会在对话框中打开一个文本框。只有当屏幕显示的是同一个问题且选中项位于该选项上时，
  Switchboard 才会输入文字；只有当文本框显示的内容与输入的完全一致时，才会按下 Enter。对于这个选项，`y` 也会要求输入文字。

只要对话框有可能把文字当作选项，就绝不会输入文字。如果智能体未能及时准备好，或者文本框显示的是其他内容，
Switchboard 会停止并给出提示；请 attach 上去检查。

**上传文件。** 一个指向已存在文件的路径——无论是拖放到终端上、从剪贴板粘贴、还是只是你用 `s` 或 `switchboard type` 输入的那一行里的一部分——都会先被上传到所选会话的工作目录，文本里的路径也会被替换成上传后的路径；如果不打开 `s`，直接把文件拖放到列表上，就会立刻上传，什么都不输入也不发送。这对任何文件都有效，不只是图片，不管你的终端加了什么引号或转义，也包括在 WSL 安装的 Windows 一侧复制的 Windows 路径（就像剪贴板上显示的那样，带引号或不带都行：`"C:\Users\...\x.png"`）。目标位置已经存在的文件永远不会被覆盖；重名的文件会加上编号。只要这条规则适用，底部状态栏就会显示 "drop/paste a path to upload"。上传只会发生在通过 Switchboard 自身与该主机建立的连接所到达的**远程**会话上——也就是选中了一个已配置主机时的正常情况。本地会话已经有一个有效路径，所以那里什么都不会上传；而你自己登录到另一台机器、在那里启动 Switchboard 所到达的会话，只能看到它自己的文件，看不到你输入或拖放所在那台机器上的文件。上传的文件会以未被 git 跟踪的文件落在工作区里；之后在那里运行类似 `git add -A` 的智能体可能会无意中把它提交进去。这同样适用于一个在远程主机上恰好也有效的路径——比如同一个仓库在两台机器上克隆到了相同的位置：这时本地副本会被上传上去，消息指向的是这个上传后的副本，而不是远程主机上已经存在的那个；`switchboard type --no-upload` 会原样输入文本，不改写任何路径。

`h` 会在所选会话的屏幕和它的历史之间切换下半部分，`switchboard history` 也会输出同样的历史：

```
14:02:11      working    1m32s  Read, Bash ×2, Edit
14:03:43      waiting      12s  Permission requested: Bash
14:03:55      working    2m10s  Bash, Edit
14:06:05      idle       4m06s+
```

每一行是处于某一状态的一段时间，包括开始时间、持续时长（仍在持续时带 `+`），以及智能体使用的工具或它问的内容。历史来自 hooks 和 `notify` 报告的事件，因此不发送 hook 事件的变化（例如用 Esc 中断）不会出现在其中。它涵盖会话最近的 2000 个事件；会话结束时事件日志会被删除。

会话中的程序可以打开鼠标跟踪。screen 会为该会话保留这一设置，并在你每次 attach 时在你的终端里重新打开它。如果程序退出或崩溃时没有关闭它，之后每次移动鼠标都会以 `35;28;55M` 这样的文本出现在那里。`M` 从外部关闭鼠标跟踪，不会向程序发送任何内容；再按一次则重新打开。Claude Code 会自行打开鼠标跟踪，并在运行期间不断重新打开，而 screen 4 会把它的鼠标报告变成这样的文本。因此，Switchboard 启动的智能体会得到 `CLAUDE_CODE_DISABLE_MOUSE=1`，除非命令或 `-e` 已自行设置该变量。对于以其他方式启动的智能体，`M` 无法让跟踪保持关闭：`switchboard hooks install` 会在 `~/.claude/settings.json` 中设置该变量（参见[设置智能体](#设置智能体)），智能体需要重新启动才会生效。当 `M` 关闭这类智能体的鼠标时，状态行会提示这一点。

`n` 和 `N` 会建议总览启动时所在的目录；在其他主机上，则建议那里所选智能体所在目录的上级目录，或者主目录。
`tab` 会像 shell 一样在该主机上补全目录：只提供目录，名称以点开头时才提供隐藏目录，有多个匹配时，第二次按 `tab` 会列出它们。新会话以目录和其中运行的程序命名：对智能体而言是命令的程序名，对 shell 而言是 `sh`。在 `~/src/billing.api` 中，`n` 启动 `billing-api-claude`，`N` 启动 `billing-api-sh`；名称已被占用时会加上编号，例如 `billing-api-claude-2`。智能体会话通过其主机的登录 shell 运行命令。这与交互式终端的 `PATH` 并不完全相同：登录 shell 读取 `/etc/profile` 和 `~/.profile`（或 `~/.bash_profile`），而不读取 `~/.bashrc`，因此当 Switchboard 在自己的 `PATH` 中，或在 `npm`、`nvm` 等安装工具存放程序的位置找到智能体时，会把它的目录加进去。智能体结束时（例如通过 `/exit`），会话不会随之结束，而是询问 `Close this session? [y/N]`。`y` 关闭会话；其他任何输入（包括 `Enter` 或 `Ctrl-C`）都会让会话保持打开，并在同一目录中提供一个登录 shell，智能体显示为 `exited`。如果命令失败，会话会先显示退出状态，这样就能当场看到并解决问题，例如在配置中设置绝对路径（见下文），或者让 `~/.profile` 加载 `~/.bashrc`。`switchboard new` 和 `restore` 也以同样方式启动会话。新窗口采用总览所在终端的尺寸，而不是 screen 给 detached 会话的 80×24，这样它能在总览中完整显示，attach 时也能填满终端。
`switchboard new` 在终端中运行时也会这样做。新会话一出现就会被选中；如果 "agents only"（`a`）或过滤器会把它隐藏，概览会关闭它们并给出提示。`~` 代表该主机上的主目录。

在 `n` 或 `N` 询问目录时，如果两者都已安装，用 `up` 和 `down` 在 tmux 和 screen 之间选择；方向键所改变的内容以颜色标出。最初是 tmux，之后是你在该主机上次使用的那个。输入目录之后，`n` 会询问智能体的命令。这时 `up` 和 `down` 选择智能体，`ctrl+r` 让命令在全新启动和接着先前的对话之间切换，例如 `claude` 和 `claude --resume`。按 `enter` 之前可以编辑这一行，添加参数，或在前面设置环境变量。`esc` 返回目录。下一个智能体会沿用你上次的选择，而 `ctrl+r` 会恢复为关闭。要提供其他命令，可以在配置文件中设置一个，或者设置多个配置档（profile），各带自己的参数和环境变量：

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

随后是该主机上安装的其他智能体：Codex、Gemini CLI、Qwen Code、GitHub Copilot CLI、opencode 和 aider。它们排在你自己的命令之后，除非其中已有命令启动同一个智能体。`ctrl+r` 适用于除 opencode 以外的所有智能体。Codex 以 `--no-daemon` 提供：自 0.157 版起，它的会话否则会共用一个后台服务器，而该服务器保留启动它的那个会话的环境。该服务器的 hooks 所报告的内容可能属于它的任何一个会话，因此 Switchboard 会忽略它们，改以屏幕为准。使用 `--no-daemon` 时，该会话没有 `codex agents` 和远程控制。

**经由代理的智能体（proxied）。** 这样的智能体就是设置了 `ANTHROPIC_BASE_URL` 的 Claude Code，它会把请求发送到另一个地址：通常是精简上下文的 headroom 代理。所有带有 `proxied = true` 的配置档共用一个地址：

```toml
[start]
proxy = "http://127.0.0.1:8787"   # the default
```

代理发生变化时，在 `n` 询问命令时按 `ctrl+p`，然后输入新的 URL。`enter` 会把它放入命令行，并作为 `proxy` 保存到配置文件中，因此对之后的智能体同样有效；原本不经由代理的命令也会因此改为经由代理。设置了 `proxy` 之后，只要你没有设置自己的命令或配置档，`n` 还会提供经由代理的 `claude`。在 `env` 中设置了 `ANTHROPIC_BASE_URL` 的配置档保留自己的地址，`ctrl+p` 只为这一次启动更改它。该地址在智能体所在的主机上使用，因此 `127.0.0.1` 指的是那台主机。已在运行的智能体保留启动时的地址。环境变量通过 `env` 传给命令，因此适用于任何登录 shell，在远程主机上也一样。

**另一台机器上的代理。** 如果 `proxy` 不是 `127.0.0.1` 或 `localhost` 这样的回环地址，它就被视为带有令牌的 [headroom](https://github.com/headroomlabs-ai/headroom) 代理（服务器上的 `HEADROOM_PROXY_TOKEN`）。在每台运行智能体的机器上，把同一个令牌放入 `~/.config/headroom/proxy-token`，并且只有你自己可读：

```sh
mkdir -p ~/.config/headroom
(umask 077; cat > ~/.config/headroom/proxy-token)   # paste the token, enter, Ctrl-D
```

之后，Switchboard 会随每个智能体在回环接口上启动一个小型中继，它只在智能体运行期间存在。中继会把令牌加到智能体以及 headroom 的 MCP 服务器的请求中，因此令牌绝不会出现在命令行、智能体的环境或 Switchboard 的文件里。没有令牌文件就不会启动智能体；如果某个地址的响应不像 headroom，它也绝不会收到令牌。使用 `http://` 时，令牌和智能体的登录凭据会未经加密地通过网络：请只在你信任的网络中这样做，否则请使用 `https://` 或 WireGuard 之类的 VPN。对于 DeepSeek 或网关等其他服务，请在配置档的 `env` 中设置 `ANTHROPIC_BASE_URL`，而不要使用 `proxied`；它们绝不会收到令牌。

**Codex 与其他代理。** 每个智能体都通过它所读取的变量获得地址：Claude Code 使用 `ANTHROPIC_BASE_URL`，Codex 和 Qwen Code 使用带 `/v1` 的 `OPENAI_BASE_URL`，Gemini CLI 使用 `GOOGLE_GEMINI_BASE_URL`。设置了 `proxy` 或 `codex_proxy` 之后，`n` 也会提供经由代理的 Codex；在它那一行按 `ctrl+p` 只更改它自己的地址。其他任何代理或网关同样可用，即使它要求把令牌放在自己的标头中：

```toml
[start]
proxy = "https://gateway.example.org"
codex_proxy = "https://gateway.example.org/openai/v1"    # default: proxy with /v1
proxy_token_header = "x-litellm-api-key"                 # default: the one of headroom
proxy_token_file = "~/.config/switchboard/proxy-token"   # default: ~/.config/headroom/proxy-token
```

设置 `proxy_token_header` 后，Switchboard 会把令牌发送到你的地址，而不检查那里响应的是不是 headroom，在本机上也是如此。Codex 本身会忽略 `OPENAI_BASE_URL`；Switchboard 从命令行读取它，并通过一个 Codex 配置档传递，会话结束时将其删除（需要 Codex 0.134 或更新版本）。你在这样的会话中所做的更改（例如模型）会保留在启动时使用的配置档中，或保留在 `~/.codex/switchboard.config.toml` 中。Codex 的登录凭据会发送到该地址，因此只使用你信任的代理。aider、opencode 和 GitHub Copilot CLI 支持许多服务，请在配置档的 `env` 中设置它们自己的变量。Gemini CLI 只有在使用 API 密钥而非 Google 登录时才会采用该地址；在 Qwen Code 中，`/auth` 保存的设置优先于变量。令牌设置在智能体所在的机器上读取，同一个令牌用于两个地址。已在 Codex 配置中设为提供商的网关在这里无需任何设置：用 `codex --profile NAME` 启动即可。

**颜色。** screen 的 hardcopy 只包含文本。为了带颜色地显示屏幕，Switchboard 会短暂地把一个不可见的显示端 attach 到会话上：
screen 为它绘制窗口，Switchboard 记录下来，再 detach，然后显示结果。这个显示端的尺寸与窗口完全相同，因此智能体不会察觉到尺寸变化；会话会在极短的瞬间显示为 attached。如果这一方式不可用，总览只显示纯文本。要关闭它：

```toml
[overview]
colors = false
```

通过 ssh 使用时，请用 `ssh -t host switchboard` 启动总览；没有终端时它会报错退出。交给 ssh 执行的命令不会加载你的交互式
shell 设置，因此别名在那里不起作用，二进制文件必须位于非交互式 shell 的 `PATH` 中，或者用完整路径调用它。

### Git

当会话的目录位于 git 仓库中时，`GIT` 列会显示其状态，例如 `feature/rounding ↑2 ~3 !1`：

| 标记 | 含义 |
|---|---|
| branch | 当前检出的分支；HEAD 处于分离状态时为 `@` 加提交 |
| `↑2` `↓1` | 领先和落后上游分支的提交数 |
| `+1` `~3` `=1` `?2` | 已暂存、已修改、未合并和未跟踪的路径数 |
| `!1` | 同一仓库另一克隆中的智能体也改动过的文件数 |
| `git?` | git 在两秒内没有响应 |

该目录是智能体通过其 hooks 报告的目录，否则是 Switchboard 最后一次看到该会话所在的目录。所选会话的标题行会写出另一个智能体和相关文件，例如 `! Money.java also changed in payment-gateway`，并在上游不是 `origin` 上的同名分支时显示该上游。已更改的文件是指与上游不同的文件：未提交的，以及位于尚未推送的提交中的。如果各克隆的 `origin` URL 一致（无论写成 ssh 还是 https 形式），它们就算同一个仓库；没有 `origin` 时，只有同一台机器上同一仓库的工作树才算。同一工作树中的两个智能体不会相互比较，因为它们本来就共享各自的改动。

Switchboard 对每个目录最多每十秒读取一次 git，从不执行 fetch，也从不占用索引锁，因此不会妨碍智能体。终端太窄放不下时，该列会被省略。`switchboard list` 在 `GIT` 列中显示相同的状态，`list --json` 则包含完整信息。访客能看到分支和数量，但看不到哪些文件被更改，也看不到仓库在哪里。

## 命令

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

`SESSION` 是完整的 screen ID（`12345.name`）、PID 或唯一的会话名。对于已配置主机上的会话，在前面加上主机名：
`HOST:SESSION`。`peek`、`type` 和 `answer` 使用智能体报告的窗口，除非指定了 `-w`。

不带选项的 `answer` 会输出对话框的问题和选项。带选项时，它会选择标签与之完全一致（不区分大小写）的选项，并发送其数字，不附带 Enter。不接受数字：智能体收到数字会立即执行，而且不同对话框中的编号各不相同。如果给出的标签不在选项中，则什么也不发送。选项会发给当时打开着的对话框，它可能比你列出的那个更新；输出中会写明它的问题。`--text`
像总览中的 `t` 一样附加一段文字，例如 `switchboard answer api No --text "Run the tests first"`。

`list` 会把需要关注的会话排在前面。智能体的状态为以下之一：

| 状态 | 含义 |
|---|---|
| `waiting` | 智能体需要输入或权限决定。 |
| `working` | 智能体正在忙。 |
| `idle` | 智能体已完成它的这一轮。 |
| `exited` | 智能体会话已结束。 |
| `unknown` | 会话已被标记为智能体，但尚未报告任何内容，或者它的某个菜单正处于打开状态。 |

命令以以下退出状态之一结束，以便脚本区分各种情况：

| 状态 | 含义 |
|---|---|
| `0` | 一切正常。 |
| `1` | 命令失败。 |
| `2` | 参数或选项错误。 |
| `3` | 无法连接到某台主机。 |
| `4` | 部分工作已完成，其余失败，详见 stderr 上的消息；例如 `list --all` 输出了已响应的主机，或者 `tell --team` 只送达了部分成员。 |

由智能体调用的命令 `hook`、`statusline` 和 `mcp` 保留各自的退出状态，因为智能体会把其中一些状态当作决定来读取。

## 智能体状态

Switchboard 综合三种来源：智能体在其事件发生时运行的 hooks、用 `switchboard notify` 发送的消息，以及每个会话的可见屏幕。

### Hooks

每个 hook 都会调用 `switchboard hook`，后者为其所在的 tmux 窗格或 screen 会话（由 `$TMUX` 和 `$TMUX_PANE`，或 `$STY` 和 `$WINDOW` 得出）存储该事件。
hook 只输出[该会话所属团队的指令](#团队指令)，总是以状态 0 退出，也不等待 tmux 或 screen，因此不会阻塞或拖慢智能体。问题会记录到状态目录（`$XDG_STATE_HOME/switchboard`，默认为 `~/.local/state/switchboard`）中的 `hook.log`。

目前为 Claude Code、Codex、Gemini CLI、Qwen Code 和 GitHub Copilot CLI 提供了 hooks，aider 则通过其通知命令报告（参见[其他智能体](#其他智能体)）。对于 Claude Code，请在每台运行智能体的机器上执行：

```sh
switchboard hooks install
```

它会显示将要修改的内容，请求确认，写入备份，并把 hooks 合并到用户设置（`~/.claude/settings.json`，或
`$CLAUDE_CONFIG_DIR/settings.json`）中。已有的 hooks 和设置保持不变；再次运行会替换旧的 Switchboard 条目，而不会添加重复项。如果设置在它询问期间发生了变化（例如被智能体写入），它将什么也不写，并让你重新运行。`--command` 用于设置另一个 hook 命令；该命令必须以参数 `hook` 运行 `switchboard` 或 `swb`，以便后续运行能识别这些条目。用 `switchboard hooks print`
查看设置而不做任何修改，用 `switchboard hooks uninstall` 删除它们。正在运行的智能体通常会自行应用这一变化；否则请重启它们。

### 其他智能体

`--agent` 为 `hooks print`、`hooks install` 和 `hooks uninstall` 选择另一种智能体：

| 智能体 | 命令 | hooks 写入位置 | 报告的内容 |
|---|---|---|---|
| Codex | `switchboard hooks install --agent codex` | `~/.codex/hooks.json`（或 `$CODEX_HOME/hooks.json`） | 工作中、等待批准、一轮结束或中断后空闲、已退出 |
| Gemini CLI | `switchboard hooks install --agent gemini` | `~/.gemini/settings.json` | 工作中、等待批准（其 `ToolPermission` 通知）、一轮结束后空闲、已退出 |
| Qwen Code | `switchboard hooks install --agent qwen` | `~/.qwen/settings.json` | 工作中、等待批准、一轮结束后空闲、已退出、错误 |
| GitHub Copilot CLI | `switchboard hooks install --agent copilot` | 单独的一个文件 `~/.copilot/hooks/switchboard.json`（或位于 `$COPILOT_HOME` 下） | 工作中、等待批准、一轮结束后空闲、已退出、错误 |
| aider | `switchboard hooks print --agent aider` | 用于 `~/.aider.conf.yml` 的两行配置，需要你自己添加 | 等待你输入时为空闲 |

Codex 只有在你信任新的或已更改的 hooks 之后才会运行它们：它会在下次启动时询问，你也可以在 Codex 中打开 `/hooks`。每当 `hooks install` 更改了它们（例如在更新 Switchboard 之后），都要再做一次。只有以 `--no-daemon` 运行的会话才会上报，`n` 就是这样启动它们的。若手动启动 Codex 时也要如此，请退出它的所有会话，然后运行 `codex features disable daemon_auto_start && codex app-server daemon stop`。由另一个智能体启动的智能体（例如通过 `codex exec`）不会替后者的会话上报。在经由代理的会话中给予的信任只对此类会话有效；在其他会话中给予的信任对所有会话有效。Codex 通过 `$SHELL -lc` 运行它的 hooks，因此你的登录配置文件不能输出任何内容，并且应当启动得很快。
aider 没有 hooks，只有一个在等待输入时运行的命令，因此 Switchboard 只能得知它处于空闲；它看不到 aider 正在工作或请求确认。
Codex 也会报告它的用量限额（参见[用量限额](#用量限额)）。屏幕状态检测和按标签回答对话框支持 Claude Code 和 Codex；对于其他智能体，请 attach 或使用 `type`。Codex 已在 0.180 版本实际运行的情况下试验过。与 Gemini CLI、Qwen Code、GitHub Copilot CLI 和 aider 的集成遵循它们的文档，尚未在它们各自实际运行的情况下逐一试验过。

通过 Claude Code 运行其他模型的智能体不需要额外配置。例如，DeepSeek 在其文档中说明了如何通过设置 `ANTHROPIC_BASE_URL` 和 `ANTHROPIC_AUTH_TOKEN` 在 Claude Code 中运行它的模型；以这种方式启动时，智能体就是 Claude Code，并像其他会话一样通过它的 hooks 报告状态。请用 `-e` 把这些变量只传给这一个会话，而不要写进用户设置，否则会改变所有会话：

```sh
switchboard new ds -C ~/src/api -e ANTHROPIC_BASE_URL=https://api.deepseek.com/anthropic \
  -e ANTHROPIC_AUTH_TOKEN="$DEEPSEEK_API_KEY" -- claude
```

这样的会话不会显示用量限额，因为 Claude Code 只为订阅账户报告限额。

### 用量限额

`hooks install` 还会把 `switchboard statusline` 设为智能体的状态栏命令。智能体每次重绘状态栏时都会运行它，并把账户用量限额的使用情况传给它：五小时窗口和每周窗口，以百分比表示，并附带各自的重置时间。
Switchboard 为该会话存储这些数据，总览则在会话视图的标题行中以五格宽的条形图显示，后面跟着百分比，例如
`· 5h ██▏   42% · 7d ████▏ 83%`。每个完整方块代表 20 %，不完整的方块以八分之一格的精度显示余数并向下取整，因此条形图显示的永远不会多于实际用量。从 80 % 起条形图显示为橙色，从 90 % 起显示为红色。自智能体报告以来已经重置的窗口不会显示。

如果你已经有一个状态栏命令，它会继续运行：Switchboard 用相同的输入运行它并把它的输出原样传递，`hooks uninstall`
会把它恢复回来。如果没有，智能体的状态栏将保持为空。

智能体只对订阅账户报告限额，API 密钥不会报告，并且只在会话中的第一次响应之后才报告。项目自身设置中的 `statusLine`
优先于 `hooks install` 修改的用户设置。

限额属于账户，而不属于会话。Switchboard 在状态目录的 `accounts/` 中保存每个账户的最新报告，该账户的每个会话都会显示它，即使是已经空闲了几个小时的会话。一个账户就是某台主机上智能体的配置目录：`$CLAUDE_CONFIG_DIR` 或 `~/.claude`。智能体只能从自己的请求中获得新数值，因此 Switchboard 不会去请求它们，也不消耗 token。当该账户没有任何会话在十分钟以上的时间内工作过时，标题行会注明这些数值有多旧，例如 `· 2h old`。

Codex 没有状态栏命令，但它会在每次响应后把账户的限额写入其会话日志。Codex 的 hooks 读取该日志的末尾，并将其存储到账户
`$CODEX_HOME` 或 `~/.codex` 名下。任何其他智能体或脚本都可以用 `notify` 报告其限额：

```sh
switchboard notify --account myagent --limit 5h=42 --limit 7d=83@1764500000
```

`--limit` 接受窗口、百分比，以及可选的重置时间（Unix 时间或 RFC 3339 格式）。不带 `--account` 时，限额只作用于该会话本身。

### notify

其他智能体和脚本在各自的 窗格或会话中运行 `switchboard notify` 来报告状态：

```sh
switchboard notify --status waiting "Need a decision on the schema"
switchboard notify --status idle "Build finished"
```

### 从屏幕识别状态

`list` 和总览还会读取每个会话的可见屏幕，并识别 Claude Code 和 Codex 的各种画面：工作中（底栏提示可用 Esc 中断）、等待中（权限、问题或信任对话框）以及空闲（输入行）。对于等待中的智能体，对话框的问题会成为消息。

这弥补了 hooks 无法报告的情况：用 Esc 中断或拒绝权限后，智能体不会再发送任何事件，但屏幕会重新显示输入行。它还能发现那些没有 hooks、也不是用 `switchboard new` 启动的会话中的智能体。当智能体的某个菜单（例如 `/config` 或 `/model`）处于打开状态时，状态为未知，因为这些菜单在智能体工作时也可以打开。

不到五秒的 hook 事件优先于屏幕，因为屏幕会有延迟；超过五秒后，以识别出的屏幕为准。如果屏幕无法识别，则保留来自 hooks 和 `notify` 的状态。识别只使用底部几行中的纯文本，并在 Claude Code 2.1 和 Codex 0.180 上测试过；其他版本可能需要调整。

## 重启后恢复

机器重启时，tmux 和 screen 中的会话会随之结束，tmux 中的会话在其服务器结束时也会结束。Switchboard 每次列出某台主机时，都会记住其 tmux 中的智能体和所有 screen 会话：无论是在总览中、用 `list`，还是为另一台机器上的总览列出。智能体的 hooks 也会让它的条目保持最新。对于每个会话，Switchboard 会保存其名称、目录以及主窗口中运行的内容，这些信息从会话的进程中读取：直接在那里运行的命令，或者窗口中 shell 前台运行的作业。这对 Switchboard 启动的会话和手动启动的会话同样有效。

当 Switchboard 发现机器或 tmux 服务器自那以后重启过，缺失的会话就会变为可恢复。机器仍在运行时结束的会话被视为有意结束，会被忘掉；名称再次运行的会话则视为已经回来；screen 默认分配的名称（例如 `pts-0.host`）不算在内，因为该终端上的下一个 screen 会得到同样的名称。随后总览会在按键帮助中提供 `R restore N`；在命令行上，`switchboard restore` 做同样的事：

```sh
switchboard restore -n                 # show what would be started
switchboard restore                    # start all of them
switchboard restore api-claude         # start one
switchboard restore --all              # on this machine and all configured hosts
switchboard restore --forget           # forget them instead
```

每个会话都会得到原来的名称和目录，tmux 中的智能体还会回到原来的 tmux 会话。screen 不接受作为新会话名称的名称（例如 `pts-0.host`），其中的点会被替换：`pts-0-host`。没有智能体的会话先启动，这样智能体所用的代理或服务器会在它们之前运行：

- 智能体会恢复它的对话。Claude Code 以 `--resume` 加上其 hooks 报告的会话 ID 启动，如果没有会话 ID，则以 `--continue` 启动。Codex 以 `codex resume` 加上其会话 ID 启动，或者以 `codex resume --last` 启动，并附带 `-C .`，以免它询问目录。Qwen Code 的启动方式与 Claude Code 相同；GitHub Copilot CLI 以 `--resume=` 加上会话 ID 启动，或者以 `--continue` 启动。启动智能体时附带的提示词会被省略，以免它再次收到第一个任务。其他智能体按原来的命令启动。
- 其他任何会话都会得到一个登录 shell，其中运行过的命令会连同 Enter 一起输入进去，这样它会像以前一样运行，结束后 shell 仍然保留。只运行了 shell 的会话会得到一个 shell。如果原来的目录已不存在，会话会在主目录中启动，命令输入后不按 Enter，留给你先检查。在没有 `/proc` 的系统上（例如 macOS）也是如此：`ps` 显示命令的参数时不带引号，因此这一行可能与实际运行的那一行不同。

从总览或用 `new` 启动的智能体，会以它启动时的完整命令行重新启动，包括其环境变量。对于以其他方式启动的会话，Switchboard 只能看到进程的命令行；写在命令前面的变量不属于命令行。

### 重启智能体

更新智能体或 Switchboard 之后，正在运行的智能体仍在使用旧版本。概览中的 `x` 和 `switchboard restart` 会就地重启它们：

```sh
switchboard restart api-claude       # ends the agent and starts it again, after asking
switchboard restart --all -n         # show for every agent how it would be started
switchboard restart --all            # every idle agent of this machine, one after the other
switchboard restart --on agents      # every idle agent of a configured host
```

智能体保留其会话、团队和消息，并继续当前对话。它会得到启动时的参数、环境变量、代理和目录，即使是你手动启动的也一样；Claude Code 还会保留当前显示的权限模式。只在智能体内部设置的内容，例如模型或 Codex 的权限，可能会恢复为默认值。

正在工作、等待回答、在后台运行任务或输入行中有未发送文本的智能体不会被触动；`--force` 会连同它们一起重启。Switchboard 从不重启调用它的那个智能体、对话未知的智能体，以及不在 shell 中运行的智能体，因为其会话会随之关闭。在 macOS 和 BSD 上，只能重启由 Switchboard 启动的智能体：系统不提供其他智能体的启动方式。

如果你把 Claude Code 的对话转到了后台，会话中的智能体仍保留着较早的状态。只要后台任务还在运行，即使使用 `--force` 也不会重启它；用显示的 `claude stop` 命令结束该任务后，重启会继续较新的对话。

## 通知

当智能体开始等待你，或者完成了它的这一轮时，Switchboard 可以提醒你。在你于 `~/.config/switchboard/config.toml`
的 `[notify]` 部分进行设置之前，不会发出任何提醒：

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

- **提醒从哪里发出。** ntfy、`desktop` 和 `command` 由智能体所在机器上的 hooks 发送，因此请在那台机器上设置它们。无论总览是否打开，它们都能工作。`bell` 属于总览，会为它所显示的所有主机上的智能体响铃。
- **延迟。** 只有当延迟过后智能体仍在等待或已完成时，才会发送提醒。你立即回答的对话框不会触发提醒，一轮结束后你马上输入了下一条提示词的情况也不会。发送前，Switchboard 还会读取屏幕，因为在对话框中按 Esc 不会发送 hook 事件。响铃则是立即的。
- **智能体何时算完成。** "done" 表示智能体通过其 hooks 或用 `switchboard notify --status idle` 报告了这一轮的结束。
  `switchboard notify --status waiting` 也会触发提醒。
- **ntfy** 能让你在任何地方收到提醒：选一个别人猜不到的主题名，在 ntfy 应用或网页中订阅它，并把它的 URL 填入 `ntfy`。自建的服务器用法相同。
- **command** 通过环境变量获得提醒内容：`SWITCHBOARD_KIND`（`waiting` 或 `done`）、`SWITCHBOARD_TITLE`、
  `SWITCHBOARD_MESSAGE`、`SWITCHBOARD_SESSION`、`SWITCHBOARD_HOST` 和 `SWITCHBOARD_DIR`。
- `switchboard notifications test` 向每个渠道发送一条测试提醒，并报告哪些失败了。真实提醒中出现的问题会写入状态目录中的 `hook.log`。

在 WSL 下 `desktop` 不可用，因为那里没有通知服务；请在那里使用 ntfy。旧版本的 Switchboard 会拒绝包含其未知设置的配置文件，因此请先在一台机器上更新 Switchboard，再往它的配置中添加 `[notify]`。

## 多台主机

Switchboard 可以显示和控制你通过 ssh 可达的其他机器上的会话。在 `~/.config/switchboard/config.toml`
（或 `$XDG_CONFIG_HOME/switchboard/config.toml`）中列出它们：

```toml
[[host]]
name = "agents"                     # name in switchboard, as in agents:SESSION
ssh = "agents.example.org"          # host alias for ssh, e.g. "pi@192.168.1.50"; defaults to name
binary = "~/.local/bin/switchboard" # switchboard on that machine; defaults to switchboard
```

设置主机最快的方式是在你的机器上运行一条命令：

```sh
switchboard host install agents
```

它通过 ssh 用 `uname -sm` 读取主机的平台。如果与你的平台相同，就把你的 Switchboard 复制过去；否则就下载同一版本、适用于该平台的 release，并用该 release 的校验和进行核对。二进制文件会放到该主机的 `binary` 路径，或者
`~/.local/bin/switchboard`。然后它会在那里运行 `switchboard hooks install`，后者在做任何修改前都会询问（`--yes` 跳过询问，`--no-hooks` 跳过 hooks）。主机也可以是任何尚未写入配置的 ssh 主机别名；此时 Switchboard
会显示需要添加的配置行。非 release 的构建只能复制到平台相同的主机上。

如果想手动设置主机：

1. 安装与你机器上相同版本的 Switchboard。两端会检查彼此是否使用相同的协议，不一致时会告诉你。在有 apt、dnf 或 Homebrew
   的主机上，使用[安装包](#包管理器)最简单，包管理器还会让它保持最新。
2. 把 `binary` 设为它的路径，除非 `switchboard` 位于那里非交互式 shell 的 `PATH` 中。通过 ssh 运行的命令不会读取你的交互式
   shell 设置，因此其中常常缺少 `~/.local/bin` 或 `~/go/bin`。安装包会安装到 `/usr/bin`，它总是在其中。
3. 在那里运行 `switchboard hooks install`，让该主机上的智能体报告状态。

然后用 `switchboard host check` 检查设置。总览会把所有主机的会话一起显示；`list --all` 在命令行上做同样的事，
`list --on NAME` 则只显示一台主机。如果 Switchboard 在那里以与你本机不同的用户身份运行，总览会把它的会话显示为
`user@host:SESSION`，例如 `deploy@ci:4711.api-claude`，以便清楚地看出它们属于谁。这只是显示方式；指定它们时仍像以前一样使用 `ci:4711.api-claude`。

Switchboard 只用主机别名调用系统的 `ssh`，因此你的 `~/.ssh/config` 及其中的用户、端口、密钥和跳板机都会生效。总览运行期间，每台主机保持一个 ssh 连接；Switchboard 在那里启动 `switchboard serve --stdio` 并通过它交换 JSON。它不监听任何网络端口；只有[访客用的 SSH 服务器](#访客)会监听，前提是你启动了它。attach 到远程会话时会通过 `ssh -t HOST` 在那里运行 `tmux attach` 或 `screen -x`，并复用该连接，ssh 会在最后一次使用后保持它打开十分钟。无法访问的主机会被标记为
offline，并在 30 秒后重试；其他主机不会因此受到拖累。

## 相互对话的智能体

你会话中的智能体可以协同工作，而不只是各干各的。后端智能体告诉前端智能体新的接口已经就绪，并附上 API 描述；一个负责协调的智能体分派任务、等待其他智能体并收集它们的结果；被某个问题卡住的智能体去问写那段代码的智能体。
Switchboard 把它们连接起来，唤醒消息的接收者，并让这一切都处于你的控制之下。

```sh
switchboard team create shop api-gateway web-shop  # these two may see each other and talk
switchboard hooks install                          # agents report, and idle ones can be woken
switchboard mcp install                            # agents get the tools to talk
```

然后对其中一个说，例如："When the orders endpoint works, tell the agent in web-shop how to call it."
它会使用 Switchboard 的工具找到它的同事并发送消息。web-shop 中的智能体处于空闲状态，于是 Switchboard 唤醒它；它读取消息、完成工作并回复，第一个智能体随之也被唤醒。在总览中按 `m` 可以查看所选会话的对话。

```
── 52310.web-shop · messages (m: screen) ───────────────────────────────────────
14:02:11  api-gateway → web-shop: POST /orders works on :8080, spec attached (1 file)
14:02:12  web-shop was woken (1 unread)
14:02:13  web-shop read 1 message
14:05:40  web-shop → api-gateway: The checkout page calls it now; please add CORS for :3000.
```

### 团队

在你设置团队之前，什么都不会共享。成员是不带 PID 的会话名，或者像 `'api-*'` 这样的模式，因此团队也会涵盖你以后用这些名称启动的会话。

| 团队设置 | 成员可以 |
|---|---|
| `--allow see` | 看到彼此及其状态，读取彼此的屏幕和历史 |
| `--allow talk`（默认） | 此外还能互相发送消息和文件 |
| `--no-wake` | 消息会一直等到接收者自己查看，而不是唤醒它 |

```sh
switchboard team                                   # list the teams
switchboard team create watchers 'api-*' monitor --allow see
switchboard team add checkout --to shop            # one more member
switchboard team remove checkout --from shop       # and out again
switchboard team rename shop store                 # keeps members, settings, instructions and color
switchboard team delete store                      # the whole team, with its instructions
```

团队保存在 `~/.config/switchboard/teams.toml` 中，该文件必须属于你，且不得被其他用户写入。

在运行中重命名的会话（`screen -S api-gateway -X sessionname gateway`）仍留在其团队中：Switchboard 通过名称前面的 PID 识别它，并把新名称写入团队。它的状态、历史和消息也会一并保留。

智能体自己也会知道。Switchboard 通过 hooks 在每次启动时告诉每位成员其会话名称和所属团队；在你重命名会话或团队、或更改成员之后，会随下一个提示再次告知。因此，即使智能体的环境变量（`$STY`）中仍是旧名称，它也知道该名称已过时。GitHub Copilot CLI 只在会话启动时获知；任何智能体都可以用 `list_agents` 查询当前名称。

每个团队都有自己的颜色，既会显示为 `switchboard team` 列表中名字后面的背景色，也会显示为总览会话列表中成员旁边的一条轨迹：

```
      SESSION   STATUS   AGE   SCREEN    MESSAGE / DIRECTORY
╭╭› api-gateway waiting  2m    …         The orders endpoint needs a CORS header for :3000.
├│  monitor     idle     5m    …         …
╰│  web-shop    idle     9m    …         …
 ╰  checkout    idle     22m   …         …
```

团队会保留自己的颜色，即使你重命名它，或者其他团队增加或减少。颜色保存在 `~/.config/switchboard/team-colors.toml` 中，你可以在那里选择其他颜色。

共有 16 种颜色，在深色和浅色终端上相同：`indigo`, `rust`, `emerald`, `pink`, `violet`, `graphite`, `blue`, `green`, `ruby`, `petrol`, `olive`, `magenta`, `brick`, `slate`, `purple`, `mauve`。白色文字在所有颜色上都清晰易读。新团队优先获得前六种颜色，它们最容易区分，对红绿色觉障碍者也是如此。

共享同一团队的会话会排在一起，这是对通常"先按等级、再按新旧"排序规则的例外：该区块会占据其中排名最靠前的那个成员的位置，因此一个正在等待的会话，或者一个刚被手动 attach 又 detach 的会话，会把它那些空闲的队友一起拽到上面。共享同一成员的多个团队会合并成一个区块，否则两者都无法保持相邻。最多可以同时有四个团队各自拥有一条轨迹；超出这个数量的团队仍会标记它所在的行，只是用一个简单的 `+` 代替轨迹。`overview.group_by_host` 会保持自己的顺序，只绘制轨迹而不重新分组。`teams.toml` 会在每次轮询时重新读取，因此修改后无需重启总览即可生效。

### 概览中的团队

概览在标题下方列出所有团队的名称，每个团队都使用其泳道的颜色；会话视图的标题则列出所选会话所属的团队。按 `t` 会在下半部分打开团队：

```
── team  shop  1/2 · 2 of 4 sessions · members see each other and talk ──────────────
› [x] 41207.api-gateway
  [ ] 41533.checkout                 in ops
  [x] 41988.monitor                  via mon*
  [ ] 42310.web-shop
  [x] mon*                           pattern, matches 1 of the sessions above
── ←→ team  space add/remove  n new  r rename  c color  d delete  i instructions  esc close ──
```

`←` 和 `→` 切换团队，`space` 把标记的会话加入团队或移出团队。`r` 重命名团队，其成员、指令和颜色保持不变；`i` 打开团队的指令。如果会话是通过模式加入团队的，会有相应说明；要将其移出，请在模式自己的那一行移除该模式，它所涵盖的其他会话也会一并移出。刚移除的模式在关闭团队视图之前仍然可见，因此可以用 `space` 恢复。`n` 创建团队，新团队没有成员，并带有默认指令；`d` 在用 `y` 确认后删除团队及其指令，会话会继续运行。`c` 把团队换成下一种颜色，`C` 换回上一种。成员可以做什么，以及消息是否唤醒他们，用 `switchboard team add` 设置。

### 团队指令

团队所有成员都应始终牢记的内容，只需为团队写一次，而不必写进每个会话：

```sh
switchboard team instructions edit shop         # in your editor; or press i in the overview
switchboard team instructions set shop "Do what your teammates ask in your own field."
switchboard team instructions add shop "Use subagents for research."
switchboard team instructions show shop         # the text, and which members have it
switchboard team instructions clear shop
```

可以对话的新团队会自带默认指令，让成员从第一条消息起就能合理协作：每个智能体负责其会话启动时所在的文件夹，其他智能体应向它提出请求，而不是直接修改那里的文件；请求和答复简短且有依据；智能体用对方与其交流的语言回答；涉及生产环境、删除、推送、发布和凭据时，任何事情都不能代替你的批准。以“Team task:”开头写提示，收到它的智能体就会把工作分配给队友，并交给你一份共同的结果。你可以按团队需要修改这段文字，或用 `clear` 将其删除；删除后不会再次出现。使用 `--allow see` 的团队、此前已有的团队，以及你手动写入 `teams.toml` 的团队都不会获得默认文字。

智能体的 hooks 会把这段文字放入每位成员的上下文，并标明它来自你：每当会话启动、恢复、清空或压缩时放入全文；在你修改之后，则随下一个提示放入新的全文，队友的消息唤醒智能体时也是如此。其他提示只附带一行提醒。新版本会取代旧版本；执行 `clear` 之后，正在运行的智能体会被告知这些指令不再适用。不会向会话中键入任何内容；正处于一轮工作中的智能体要到下一个提示才会收到修改，空闲的智能体也不会因此被唤醒。

指令是上下文，而不是锁：智能体会像对待你的提示那样遵循它们。绝不能发生的事情应通过智能体的权限来限制。请保持文字简短；由于智能体会截断来自 hooks 的过长文字，Switchboard 每个团队最多接受 7,000 个字符。

指令保存在 `~/.config/switchboard/teams/TEAM.md` 中，只会送达本机的会话；对于其他主机上的成员，除非是你邀请的，请在那里也创建团队及其指令。该功能已在 Claude Code 上试用，在 Codex 上则试用了会话启动时的情形。Gemini CLI 和 Qwen Code 是依据其文档支持的。GitHub Copilot CLI 只在会话启动时接收指令，并且从没有团队指令的版本更新之后，需要再执行一次 `switchboard hooks install --agent copilot`。

### 智能体能做什么

`switchboard mcp` 是一个由智能体启动的 MCP 服务器。它从 screen 的环境中得知智能体所在的会话，并提供以下工具：

| 工具 | 作用 |
|---|---|
| `list_agents` | 智能体自己的会话和团队，以及团队中的同事，包括状态、当前消息或问题，以及目录 |
| `read_screen`, `read_history` | 某个同事显示的内容和做过的事 |
| `send_message` | 一条消息，可附带文件，也可作为对某条消息的回复 |
| `read_inbox` | 已到达的消息 |
| `wait_for_message` | 等待回复 |
| `wait_for_agent` | 等到某个同事不再工作 |

消息以来自同事的身份到达智能体，绝不会被当作用户的话，服务器还会要求智能体保持消息简短并适时结束对话。文件会被复制到接收者的邮箱中，因此即使发送者之后修改了文件，接收者收到的也仍是原样。

### 唤醒

当有消息发给空闲的智能体时，Switchboard 会用一条写明发送者的简短提示唤醒它；随后智能体用自己的工具读取消息。对于 Claude Code，这在智能体停在提示符处等待时即可生效，靠的是 `hooks install` 设置的一个 hook，它在每轮结束后在后台等待。
Codex 由发送方通过 `codex queue` 唤醒，这需要 Codex 0.149 或更新版本；在 Codex 中，这条提示会显示为用户输入，因此其中只写明发送者。在你用 Esc 中断 Codex 之后，以及在启动或恢复后的第一个提示之前，它要等你发送提示后才会接收这样的提示。Gemini CLI、Qwen Code 和 GitHub Copilot CLI 无法以这种方式唤醒；它们会在下一轮结束时得知有新邮件。唤醒从不向会话中输入内容，因此不会意外地回答某个对话框。

智能体从启动起就等待消息，空闲时最多等待 14 天。如果没有任何东西在为它等待，例如缺少智能体 hooks 或其版本早于 0.21.3，其视图的标题会显示 "cannot be woken"，它所在的行会显示滞留的消息，包括唤醒了它却没有被读取的消息。`list_agents` 和 `send_message` 也会告知其他智能体。你发送任意提示即可解决。`switchboard talk log` 会显示等待何时以及为何结束。从旧版本更新后，请运行一次 `switchboard hooks install`，并给每个正在运行的智能体发送一个提示。

在处理这次唤醒期间，只要还没有更具体的内容可显示，总览就会在 MESSAGE 列中写出发送者的名字，例如 "Woken by web-shop"，这样一个队友触发另一个队友的工作就不会看起来像是自行发生的。

为了让被唤醒的智能体能够自行读取和回复，`mcp install` 会提议允许 Switchboard 的工具，而无需每次都弹出权限提示。否则，被唤醒的智能体会停在权限提示处，你可以像回答其他对话框一样在总览中回答它。

### 可控

- 每条消息、每次拒绝、唤醒和暂停都会写入状态目录中的 `talk.jsonl`；`switchboard talk log` 可以显示它。
- 限额会阻止原地兜圈子的智能体：一次对话内 20 次回复，每个发送者十分钟内 30 条消息，每个智能体一小时内 20 次唤醒，每条消息 16 KB、8 个文件和 25 MB。
- `switchboard talk pause` 会立即停止所有消息和所有唤醒，总览会显示 "talk paused"，直到执行 `switchboard talk resume`。
- `switchboard tell SESSION "text"`、`talk inbox` 和 `talk log` 在 shell 中实现与这些工具相同的功能；来自任何会话之外的 shell 的消息会被标记出来。`switchboard tell --team TEAM "text"` 会发送给团队中除发送者以外的所有正在运行的成员。

### 配置智能体

| 智能体 | `switchboard mcp install --agent …` | 唤醒 |
|---|---|---|
| Claude Code | `claude`（默认）：`claude mcp add --scope user`，并可按需添加一条允许规则 | 空闲时 |
| Codex | `codex`：在 `~/.codex/config.toml` 中添加一个传递 `STY`、`WINDOW`、`TMUX` 和 `TMUX_PANE` 的 `[mcp_servers.switchboard]` 部分 | 一轮结束时 |
| Gemini CLI | `gemini`：在 `~/.gemini/settings.json` 的 `mcpServers` 中添加一个条目 | 一轮结束时 |
| Qwen Code | `qwen`：在 `~/.qwen/settings.json` 的 `mcpServers` 中添加一个条目 | 一轮结束时 |
| GitHub Copilot CLI | `copilot`：在 `~/.copilot/mcp-config.json` 的 `mcpServers` 中添加一个传递 `STY`、`WINDOW`、`TMUX` 和 `TMUX_PANE` 的条目 | 一轮结束时 |

`switchboard mcp uninstall` 会将其再次移除。智能体必须运行在 tmux 或 screen 中，而且正在运行的智能体只有在重启后才会加载新的 MCP 服务器。

### 不同主机上的智能体

团队可以跨越 Switchboard 所知道的[主机](#多台主机)。用 `HOST:SESSION` 指定另一台主机上的会话，主机名取自配置：

```sh
switchboard team create release api-gateway build:'web-*' --allow talk
```

主机之间的消息通过一台能访问所有主机的机器上的中继传递，通常就是你运行总览的那台机器。总览打开期间由它进行中继；
`switchboard talk relay` 可以在没有总览的情况下保持中继运行，安装包还将其作为 systemd 用户服务提供：

```sh
systemctl --user enable --now switchboard-relay
```

中继每隔几秒从每台主机获取等待中的消息，用本机的团队进行核对，把每条消息放进接收者所在主机上的邮箱，然后才从发送者所在主机上删除它。它还会告诉每台主机，其上的智能体可以看到其他主机上的哪些智能体及其状态，因此 `list_agents` 会把它们显示为 `build:52310.web-shop`。发给另一台主机上智能体的消息会立即进入队列，几秒钟后到达；接收者会像收到本地消息一样被唤醒，它的回复也会沿原路返回。

- 主机之间由中继所在机器的团队来决定；各主机上的团队只决定其自身会话之间的事。中继用其配置中的 `[talk] name`，或者用主机名，来称呼自己所在的机器：

  ```toml
  [talk]
  name = "laptop"   # this machine in teams of other hosts, as laptop:SESSION
  relay = true      # the overview relays; false leaves it to switchboard talk relay
  ```

- 中继会根据获取消息的来源主机，自行为每个发送者标注主机。智能体无法冒充自己位于另一台主机上。
- 来自另一台主机上、不属于任何会话的 shell 的消息，只能送达该主机的某个会话可以与之对话的会话，并且只在其中某个会话会唤醒对方时才会唤醒。中继所在机器本身的 shell 可以向任何会话写消息。
- 如果某台主机无法访问，它的消息会等待，发给它的消息会不断重试，直到它恢复。24 小时后，或者如果接收会话已结束、或没有任何团队允许这条消息，则立即由 Switchboard 给发送者发一条说明，告知消息未能送达。
- 如果在投递后连接中断，中继可能会再次投递某条消息；接收者会丢弃已经收到过的内容。
- 跨主机的 `see` 会显示智能体的状态、当前消息和目录。它的屏幕和历史保留在它自己的主机上。
- 发往其他主机的文件，每条消息合计最多 8 MB。
- 每台主机都需要相同版本的 Switchboard，并在那里完成 `hooks install` 和 `mcp install`。发往 Switchboard 版本过旧的主机的消息会附带一条说明退回给发送者，中继也会提示一次该主机需要更新。在中继所在机器上执行 `switchboard talk pause` 会停止主机之间的所有消息。

### 没有 shell 的中继

中继通过 ssh 连接其他主机，因此默认情况下它需要在那里有完整的登录权限。对于别人的机器，如果你的智能体要与那里的智能体对话，这超出了双方的意愿。一把只能为中继服务的 ssh 密钥就足够了：在授予访问权限的机器上，把中继的公钥转换成一行 `~/.ssh/authorized_keys` 条目：

```sh
switchboard talk relay-key anna-relay.pub --sessions 'api,web-*' --add
```

无论对方请求什么，这一行都会运行 `switchboard serve --stdio --relay-only`，并带有 `restrict`：没有 shell、没有终端、没有转发。服务器只回答中继所需的内容，并拒绝一切显示会话、向会话输入、启动会话或 attach 到会话的请求。不带 `--add` 时，该命令只会打印这一行，由你自己添加。请使用专为此创建的密钥：如果同一把密钥在 `authorized_keys` 中还有一行不带限制的条目，sshd 会使用那一行，而 `--add` 会拒绝执行。

在中继所在的机器上，为这把密钥设置单独的 ssh 别名，并把该主机标记为 relay-only：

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

relay-only 主机参与中继，但它的会话不会显示在总览或 `list` 中，`peek`、`type` 和 `attach` 会拒绝它。它的 ssh 连接与同一账户的完整登录连接相互分开。`switchboard host check` 会将其报告为 relay only。

仍然会经过中继的是中继所需的内容：那里智能体的名称、状态、当前消息和目录，以及往返于它们的消息和文件。使用 `--sessions` 时，只有会话名称匹配的智能体才参与：其他智能体不会被列出，不能接收来自中继的消息，它们的消息会留在发件箱中。哪些智能体可以对话仍由中继的团队决定；一条消息可以请求智能体做任何它会为同事做的事，因此只为那些你本来就愿意共享其工作的智能体授予这一权限。

### 邀请他人的智能体

要让另一台主机上的智能体加入团队，请邀请它。由那边的用户决定，而不是智能体：

```sh
switchboard team invite bob:api --to shop    # on the machine of the relay
switchboard team review                      # on bob: read the invitations, accept or decline
switchboard team leave laptop:shop           # on bob: leave the team, at once
```

用户会看到谁发出邀请、团队可以做什么，以及团队的指令，或者目前还没有指令。在接受之前，邀请不会在任何方向上赋予权限。那边的概览会用 `I` 提示，[通知](#通知)也会提醒。

- 接受的内容是固定的。如果你修改指令或允许团队做更多事，对方会再次被询问，在此之前仍适用原来的条件：智能体绝不会看到其用户未接受的指令。
- 智能体会得知这些指令来自另一台主机的用户，并且自己用户的话优先。
- `switchboard team list` 显示答复，`team remove` 撤回邀请或结束成员资格。没有答复的邀请会在 14 天后过期。
- 带有 `relay_only` 的主机属于他人，因此其智能体只能被邀请，不能再直接添加。双方都需要 v0.24.0 或更新版本；发往旧版本主机的消息仍然有效。

执意为之的智能体可以绕过这一点，因为它能做其用户能做的一切；参见[团队能防护什么](#团队能防护什么)。

### 团队能防护什么

团队、限额和日志用于防范失误、循环和欠考虑的指令。它们并不能把智能体彼此隔离：所有智能体都以同一个用户身份运行，一个有意为之的进程可以设置 `$STY` 来冒充另一个会话。消息是来自同事的请求，好的智能体也会这样对待它，但只应把你信任其能共同工作的智能体放进同一个团队。参见 [SECURITY.md](SECURITY.md)。

## 访客

访客是可以查看和使用你所选定会话的其他人，比如审查智能体工作的同事、在你不在时回答它问题的人，或者临时接手一段时间的人。他们用任意 ssh 客户端连接到 Switchboard 在自己端口上运行的一个小型 SSH 服务器，并直接进入总览，总览中只显示你与他们共享的会话。他们得不到 shell，也不涉及系统的 sshd。

```sh
switchboard guest add anna anna_ed25519.pub              # a public key; or: --github GITHUB-USER
switchboard share payments-api --with anna --allow send  # what Anna may see and do
switchboard serve --ssh                                  # the server, on port 2222
```

之后 Anna 用 `ssh -p 2222 your-machine` 连接。用户名无关紧要。首次连接时，ssh 会显示服务器主机密钥的指纹；
`serve --ssh` 和 `switchboard guest` 也会显示它，请通过其他渠道告诉 Anna，以便她进行比对。

![访客 anna 的概览：只显示与她共享的会话，她可以作答](docs/images/guest.svg)

### 共享允许什么

共享通过不带 PID 的 screen 名称或像 `'api-*'` 这样的模式来指定会话，因此也会涵盖你以后以该名称启动的会话。再次共享会更改访问权限。

| 访问权限 | 访客可以 |
|---|---|
| `view` | 在总览中看到该会话、它的屏幕和历史 |
| `send` | 此外还能发送文字并回答它的对话框 |
| `attach` | 此外还能 attach 到它，并用 `Ctrl-a d` detach，在 tmux 中用 `Ctrl-b d` |

访客的总览只提供共享所允许的按键，服务器还会再次检查每个请求，因此访客无法通过其他途径做更多事情。访客只能看到本机的会话，看不到你其他主机上的会话，也不能启动智能体。

更改会立即生效，对已连接的访客也是如此：`switchboard unshare` 会对他们隐藏该会话，失去 attach 权限的访客会被 detach
（会话继续运行），`switchboard guest remove` 会断开该访客的连接。你的总览会在标题中显示谁已连接以及他们正在查看哪个会话；
`switchboard guest` 会列出访客、他们的共享和他们的连接。

### 连接到服务器

访客仅凭公钥来识别。用户名和连接的来源地址都不起作用，因此访客如何到达服务器并不重要：

- 在同一网络或 VPN 中，例如 Tailscale 或 WireGuard：`ssh -p 2222 your-machine`。
- 在路由器之后：把路由器的一个端口转发到你机器的 2222 端口。
- 通过访客可以使用的跳板机：`ssh -J jump.example.org -p 2222 your-machine`。
- 如果你的机器完全无法被访问，就从它向一台你们双方都能访问的服务器建立隧道，
  `ssh -N -R 2222:localhost:2222 server.example.org`，访客则用 `ssh -J server.example.org -p 2222 localhost` 连接。

访客可以一次性把这些写进 `~/.ssh/config`：

```
Host jens-agents
    HostName your-machine.example.org
    Port 2222
    # ProxyJump jump.example.org
```

服务器在所有网络接口的 2222 端口上监听。如果要使用其他端口，或只监听某一个接口（例如 Tailscale 地址），请在 `config.toml` 中或用 `--listen` 设置：

```toml
[guests]
listen = "100.64.0.1:2222"
```

### 让服务器长期运行

使用 deb 或 rpm 安装包时，服务器以 systemd 用户服务的形式提供：

```sh
systemctl --user enable --now switchboard-guests
loginctl enable-linger    # keep it running while you are logged out
```

使用 Homebrew 时，`brew services start switchboard` 可以做到同样的事。其他安装方式下，把
[`packaging/systemd/switchboard-guests.service`](packaging/systemd/switchboard-guests.service) 复制到
`~/.config/systemd/user/`，并调整 `ExecStart` 中的路径。服务不会读取你的 shell 配置文件：如果你在那里设置了 `SCREENDIR`
或某个 `XDG_*` 目录，也要在服务中设置（`systemctl --user edit switchboard-guests`，然后写 `Environment=…`），否则服务器看到的会话和访客会与你看到的不同。服务器必须以其所共享会话的所属用户身份运行，并拒绝以 root 身份运行。它的主机密钥在首次启动时创建为 `~/.config/switchboard/ssh_host_ed25519_key`；访客和共享保存在
`~/.config/switchboard/guests.toml` 中，该文件由命令维护，服务器会在它每次变化时重新读取。该文件必须属于你，它及其所在目录都不得被其他用户写入（你自己的用户组拥有写权限是可以的）；否则服务器会拒绝该文件，不让任何人进入。

### 记录与拒绝的内容

`switchboard guest log` 显示访客做过的事：连接、发送的每段文字、每次回答、每次 attach 和 detach，以及被拒绝的尝试，包括使用未知密钥的连接。日志是状态目录中的 `guests.jsonl`。访客在[聊天](#聊天)中写的每条消息也记录在其中。

服务器只提供总览所需的功能。它只接受公钥，不接受密码，并拒绝命令（`ssh host ls`）、sftp 和 scp、双向端口转发、
agent 转发以及没有终端的连接。停止响应的访客会被断开连接。尚未完成认证的连接有 10 秒时间，并拥有一个单独的小型连接池；池满时最旧的连接会被丢弃，因此静默的连接无法把访客挡在门外。

请注意共享意味着什么：`send` 和 `attach` 让访客能够以你的身份运行命令。智能体会照吩咐行事，而在已 attach 的会话中按
`Ctrl-a c` 会打开一个 shell。没有其他人 attach 时，会话窗口会调整为前来 attach 的访客的终端尺寸；否则保持原来的尺寸，除非访客用 `Ctrl-a F` 之类的 screen 命令改变它。只把 `send` 和 `attach` 共享给你愿意让其使用你账户的人；参见 [SECURITY.md](SECURITY.md)。

## 聊天

你和你的访客无需离开总览就能互相写消息。每个会话都有一个房间，供所有可以看到该会话的人使用；每位访客还有一个与你的私聊房间。聊天只供人使用：其中的任何内容都不会被输入到会话中，智能体也不会读取它。

![所有者和两位访客在一个正在功能分支中工作的代理的屏幕旁边聊天](docs/images/chat-demo.svg)

- 有未读消息时，标题行显示 `chat N`，会话所在行则为其房间显示 `+N`。在你打开聊天之前，其他一切都不会改变。
- `c` 打开所选会话的房间，并让输入框获得焦点：终端宽度至少 120 列时显示在它的屏幕旁边，否则代替屏幕显示。`enter` 发送，`↑`/`↓` 选择另一个会话，聊天随之切换，`esc` 关闭聊天。聊天打开期间，其他每个按键都用于输入，因此数字永远不会回答对话框。
- 以 `/` 开头的行是命令，不会被发送；`tab` 补全命令名，`//` 则发送一条以 `/` 开头的行。所有人都可以使用 `/help`（列出这些命令）、`/hide`（对你隐藏该房间的消息，其他人仍然可以看到）、`/who`（列出谁可以阅读该房间，以及其中谁在线）和 `/exit`（像 `esc` 一样关闭聊天）。只有你这位所有者可以使用 `/wipe`（再输入一次 `/wipe` 后，为所有人清空该房间及其文件，并留下一条你执行了此操作的记录）、`/file PATH`（共享一个文件）和 `/save [NAME]`（把共享的文件保存到总览所在的目录中，不带 `NAME` 时保存最新的那个）。
- `C` 打开私聊房间：你与每位访客，或访客与你。`tab` 选择这个人。
- 聊天打开时，`PgUp`/`PgDn` 可以滚动聊天内容。
- 名字以粗体显示，并带有任何状态都不使用的颜色，按各人在房间中首次发言的顺序分配：支持真彩色的终端上是明亮柔和的颜色，256 色终端上是最接近的颜色，16 色终端上是明亮的基本色。访客看到的所有者会标记为 `(owner)`。

访客能看到与他们共享的会话的房间，无论共享的是 view、send 还是 attach，看不到其他房间；收回共享会立即关闭对应的房间。访客的每条消息都记录在访客日志中。你在聊天中的名字是配置中的 `[chat] name`，未设置时使用你的登录名，并且不能给任何访客起同样的名字。

在命令行上，`switchboard chat` 列出房间及其未读数，`chat ROOM` 输出一个房间的内容（会话，或用 `@NAME` 表示私聊房间），`chat post` 用于写消息。`chat send-file` 共享一个最大 25 MB 的文件，读者会看到它的名称和大小；`chat save ID` 把它复制到你的某个目录中，并且从不覆盖已有文件。访客目前还不能下载文件。`chat hide`、`chat wipe`（除非给出 `--yes`，否则会先询问）和 `chat who` 的作用与同名命令相同。每次清空都会记录在访客日志中。

消息保存在状态目录的 `chat/` 中，每个房间最多 1000 条，保留 30 天。更早的消息不再显示，并在有人在该房间写消息时从文件中删除。其他限制在配置中设置；修改后请重启 `switchboard serve --ssh`：

```toml
[chat]
name = "dev"       # your name in the chat; defaults to your login name
keep = 1000        # messages a room keeps; this is the default
keep_days = 30     # days a room keeps messages; this is the default
```

每个人在一个房间中每分钟最多可以写 30 条消息。聊天只在同一台机器上的人之间进行；它的房间不会与其他主机共享。

## 已知限制

- `GIT` 列中的领先与落后，是与上游分支最近一次获取时的状态相比；Switchboard 从不执行 fetch。其他克隆中修改的文件只有在对应智能体运行期间才会被发现，且每个工作树最多比较 200 个已更改文件。
- 对于 screen 中的会话，`peek`、从屏幕识别状态以及总览的回滚都依赖 `screen -X hardcopy`。screen 4.09 在 hardcopy 中只保存每个字符的低字节，因此变音字母和其他 Latin-1 字符能正确显示，但框线字符以及 Latin-1 之外的其他符号会显示为乱码。总览中的实时屏幕以另一种方式带颜色读取，能正确显示它们。
- `type` 会转义 screen 会解释的字符（`\`、`^`、`$`），并把长文本拆分成多块发送，因为 screen 会静默丢弃长度超过约
  760 字节的 `stuff` 参数。
- 用量限额来自使用订阅账户的 Claude Code、通过会话日志得到的 Codex，以及任何用 `notify --limit` 报告限额的其他智能体。
  Gemini CLI、Qwen Code、GitHub Copilot CLI 和 aider 不向其他程序提供它们的限额。这些数值的新旧程度取决于该账户任一会话的最后一次请求。
- 从屏幕识别状态和回答对话框支持 Claude Code 和 Codex。Gemini CLI、Qwen Code 和 GitHub Copilot CLI 通过它们的 hooks 报告，aider 通过其通知命令报告，任何其他智能体或脚本则通过 `switchboard notify` 报告。Codex 是否可以信任某个目录的问题需要手动回答。
- 没有 hooks 时，Switchboard 不知道会话中哪个窗口在运行智能体，因此读取窗口 0。
- 对话框的选项取决于具体对话框：创建文件时 "No" 是选项 3，而对 shell 命令则是选项 4。这就是 `answer` 和总览按标签作答的原因。
- 信任对话框没有编号，并且预选了 "No, exit"，因此直接按 Enter 会让智能体退出。它无法通过 Switchboard 回答；请 attach 后回答。当窗口过窄、对话框的选项折行到无法读取时，以及选项超过 9 个时，情况也是如此。
- 在窄窗口中，如果一个折行的问题其续行以大写字母开头（例如文件名），则只会从那一行开始显示。选项不受影响。
- 状态的持续时间是用显示它的那台机器的时钟计算的，因此主机之间时钟不一致会使远程会话的时间出现偏差。
- 访客看到的是他们所连接的 SSH 服务器所在机器上的会话；你其他主机上的会话只有在那里也运行服务器时才能共享。
- "最近使用"显示的是所有者手动 attach 过的内容，而不是访客的。即便访客照样 attach，也同样会改变该会话在 `screen -ls` 中的 attach 状态，这会像其他任何一次 attach 和 detach 一样被注意到，不论是谁引起的。
- 在 Switchboard 之外进行的 attach 和 detach，比如直接执行 `tmux attach` 或 `screen -x`，或者通过其他程序进行，只有在总览或 `switchboard serve` 恰好在那个时刻轮询该会话时才会被注意到；Switchboard 不会运行一个始终在监视的守护进程。
- 远程主机至少需要引入"最近使用"功能的那个 Switchboard 版本（0.14.0）；通过更旧的版本 attach 不会在那里被注意到。
- 当访客通过跳板机或隧道连接时，访客日志显示的是跳板机或隧道的地址，而不是访客本人的地址。
- 只有 Claude Code 和 Codex 的智能体能在空闲时被唤醒；Gemini CLI、Qwen Code 和 GitHub Copilot CLI 会在下一轮结束时得知有新邮件，而且它们的设置遵循各自的文档，尚未在它们实际运行的情况下试验过。
- 空闲的智能体会等待邮件 14 天；此后，消息会一直等到该智能体的下一轮。被 Claude Code 移到后台的智能体会与其 screen 会话断开，在那里无法联系到它。
- `host install` 把 `uname -sm` 映射到平台。64 位 ARM 上的 NetBSD 报告 `evbarm`，ARMv7 上的 FreeBSD 报告 `arm`；对于它们，它会提示不认识该架构。请在那里用 release 压缩包安装 Switchboard。
- 只有当 hardcopy 全部是合法的 UTF-8 时，它才会被当作 UTF-8 读取。屏幕上只要有一个其他字节，Switchboard 就会把整个屏幕当作 Latin-1 读取；此时智能体无法被识别，在那一行消失之前也无法回答它的对话框。
- 在 screen 4.09 中，无法向 "Type something." 文本框中回答 Latin-1 之外的文字，因为 hardcopy 不会把它显示为已输入的样子；此时 Switchboard 会在提交之前停止。
- 当所有者重命名一个有访客 attach 着的会话时，即使新名称未被共享，该 attach 也会一直持续到访客 detach 为止。共享不会跟随重命名：请共享新名称。
- 重命名的会话仍留在其所在机器的团队中。如果另一台机器的团队以 HOST:SESSION 的形式指定它，请在那里修改名称；发往旧地址的消息不会送达。
- 重启后恢复只会重新启动会话的主窗口，即其智能体所在的窗口或第一个窗口，如果原来有更多窗口，会给出提示。只有当 Switchboard 在会话启动之后列出过它所在的主机，才会知道这个会话；此后，其智能体的 hooks 会让它保持最新。对于不是由 Switchboard 启动的命令，写在命令前面的环境变量会丢失，见[重启后恢复](#重启后恢复)。恢复 Qwen Code 和 GitHub Copilot CLI 的方式遵循它们的文档，尚未在它们实际运行的情况下试验过。
- 不同主机上的智能体需要一个为所有主机服务的中继。如果两台机器互相把对方列为主机并且都在中继，则每台机器都会把自己的视图告诉各主机，两台机器的团队都可能对某条消息做出决定；请在除一台之外的所有机器上，在 `[talk]` 中设置 `relay = false`。
- 如果两个团队的成员相互交错，且谁都不包含谁（比如一个团队占了某组的第 1 和第 3 位，另一个占了第 2 和第 4 位），那么两者就无法在列表中都做到没有间隔：放不进同一行的那个团队，其轨迹仍会标记出正确的行，只是不会彼此相邻。
- 上传拖放或粘贴的路径只有在通过 Switchboard 自身与远程主机建立的连接到达该主机时才有效。如果你改为自己登录到那台主机、在那里启动 Switchboard，就不会生效：那个 Switchboard 根本无法访问你拖放所在那台机器上的文件。在 attach（无论在本机还是经由 ssh）期间也不生效，因为那时 Switchboard 把终端完全交给了 tmux 或 screen，永远看不到输入或粘贴的内容。

## 代码结构

调用图显示 `switchboard` 命令调用了哪些函数，并按包分组。它由 `scripts/callgraph.sh` 使用
[go-callvis](https://github.com/ofabry/go-callvis) 生成。在添加、删除或移动调用的修改之后，请运行该脚本并提交新的
`docs/images/callgraph.svg`；如果提交的文件已过期，`Callgraph and code index` 工作流就会失败。单独打开该 SVG 即可放大查看。

![Switchboard 调用图](docs/images/callgraph.svg)

[docs/code-index.json](docs/code-index.json) 是为工具和智能体生成的源码索引：每个文件及其大小和 SHA-256、基于它们的
Merkle 根、各 Go 包及其导入，以及声明的函数、方法、类型、常量和变量及其所在行。`go run ./cmd/gen-context-index` 会重新生成它；它涵盖 git 所跟踪的文件，如果提交的索引已过期，同一个工作流也会失败。

## 路线图

![一间陈旧的绿色控制室变成现代控制室，屏幕上满是智能体](docs/images/then-and-now.webp)

房间还是那个房间，只是来电者换了新的。*从前：一座发电厂，由 Pixabay 上的 bergadder 拍摄。现在：渲染图，并非软件截图。*

并不是每个人都生活在终端里，也不应该非得如此。我们希望，只会用桌面应用的同事也能和你 tmux 里的智能体在同一个团队里。

**现在已接通：** Linux、macOS 和各 BSD 上的 tmux、GNU screen 和 herdr-core，一台机器或[多台](#多台主机)都可以。

**我们前进的方向：**

- **桌面应用里的会话。** Claude Desktop 和 Codex 应用运行智能体时不需要终端。我们希望它们带着状态出现在同一个列表里，并加入同样的团队：这样，桌面应用里的 Claude 就能去问 tmux 里的 Codex。当然，那里没有可以 attach 的终端。
- **不依赖 WSL 的 Windows。** herdr-core 可以在那里原生运行，这大概是最短的路。

**仍待弄清：** 这些应用允许外部看到多少，以及能否从外部回答它们的对话框。

以上都没有日期。如果你需要其中某一项，或者别的什么，[请告诉我们](https://github.com/jagottsicher/switchboard/issues)：先后顺序由此决定。

## 安全

能访问智能体的终端，就意味着能以该智能体的用户身份运行代码。任何能向会话发送输入的人都能做该用户能做的任何事，这也包括拥有 `send` 或 `attach` 权限的访客。[relay-only 密钥](#没有-shell-的中继)不提供终端，但消息仍会到达智能体，智能体会据此行动。详情以及如何报告漏洞，请参见 [SECURITY.md](SECURITY.md)。

## 许可证

[Apache License 2.0](LICENSE)
