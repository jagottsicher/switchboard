<!-- Translated from README.md, git blob 9ae9fb7bd438785142c76b46a18dab05795f277e. Do not edit by hand; update README.md and run the update-readme skill. -->
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-2db94d.svg)](LICENSE) [![CI (Linux)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml)
[![CI (Linux ARM64)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml)
[![CI (macOS)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml)

[English](README.md) · [Español](README-es.md) · [Français](README-fr.md) · [Deutsch](README-de.md) · **한국어** · [简体中文](README-zh.md) · [日本語](README-ja.md)

<img src="docs/images/switchboard-logo.png" alt="switchboard" width="160">

# Switchboard

## *Here we go!*

![제복을 입은 여성이 케이블로 가득한 전화 교환대 앞에서 차분히 미소 짓고 있다, 1967년](docs/images/operators/offutt-1967.jpg)

**모두가 전화를 걸어옵니다. 그래도 문제없습니다.**

**모든 코딩 에이전트를 한 목록에서 보고, 기다리는 에이전트에게 창을 열지 않고 답하고, 서로 다른 회사의 에이전트가 한 팀으로 일하게 하세요.**

tmux의 Claude Code. screen의 Codex. 지하실 서버의 Gemini CLI. Switchboard는 모든 코딩 에이전트를 하나의 교환대에 모아
누가 여러분을 필요로 하는지 보여 주고, 에이전트들을 서로 연결합니다.

전화 교환원은 이 전화에서 저 전화로 뛰어다니지 않았습니다. 모든 회선을 한눈에 보고, 어느 것이 울리는지 알고, 알맞은
사람끼리 연결했습니다. 그 일이 돌아왔습니다. 이번에 전화를 거는 쪽은 코딩 에이전트입니다.

![색색의 케이블이 저절로 교환대에 꽂힌다](docs/images/cords.svg)

그러기 위해 옮겨야 할 것은 없습니다. 에이전트는 노트북에서든 서버에서든 지금 있는 tmux pane, screen 세션,
[herdr-core](#herdr-core) 터미널에 그대로 있습니다. 데몬도 계정도 없으며, Switchboard가 실행되지 않아도 에이전트는 계속
실행됩니다.

**사용해 보기:**

```sh
brew install jagottsicher/switchboard/switchboard   # on macOS or Linux
switchboard hooks install                           # the agents report their status
switchboard                                         # open the overview
```

Debian, Ubuntu, Fedora, openSUSE에서는 [서명된 패키지를 사용하세요](#설치). 이미 실행 중인 Claude Code와 Codex
세션은 바로 나타납니다.

머신 세 대의 에이전트 열둘. `tab`은 기다리는 다음 에이전트로 이동하고, 숫자 키는 그 에이전트에게 답하며, `m`은
에이전트끼리 주고받은 메시지를 보여 줍니다.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/demo-phone.svg">
  <img src="docs/images/demo.svg" alt="움직이는 개요 화면: 세 대의 머신에서 열두 개의 에이전트를 운영하는 개발자가 대화 상자에 응답하고, 새 작업을 맡기고, 에이전트끼리 주고받은 메시지를 읽고, 새 에이전트를 시작합니다">
</picture>

마음에 드시나요? [별 하나](https://github.com/jagottsicher/switchboard)가 다른 사람들이 찾는 데 도움이 됩니다.

## 교환대에서의 하루

### 09:12: 커피를 가지러 간 뒤로 하나가 기다리고 있습니다

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/potsdam-1945.jpg">
  <img src="docs/images/operators/potsdam-1945-wide.jpg" alt="헤드셋을 쓴 교환원들이 나란히 앉아 웃으며 일하고 있다">
</picture>

에이전트 다섯은 바쁩니다. 여섯 번째는 19분 전에 허락을 구하고는, 여러분이 열어 두지 않은 창에서 아주 공손하게 기다리고 있습니다.

교환대에서는 맨 위에 보입니다. 해당 숫자를 누르고 `y`로 확인한 뒤 하던 일을 계속하세요. 정말로 커피를 마시러 나갔다면 [휴대전화가 울립니다](#알림).

### 11:40: Claude는 모릅니다. Codex는 압니다.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/san-francisco-1918.jpg">
  <img src="docs/images/operators/san-francisco-1918-wide.jpg" alt="샌프란시스코 중국인 전화 교환국의 교환원들, 1918년">
</picture>

만든 회사도, 실행되는 터미널도, 어쩌면 머신도 다릅니다. [한 팀에](#서로-대화하는-에이전트) 넣으면 서로 메시지를 쓰고, 파일을 보내고, 답이 오면 서로를 깨웁니다.

규칙은 여러분이 정합니다. 누가 누구를 볼 수 있는지, 누가 누구와 대화할 수 있는지. 로그가 있고, 한도가 있고, 일시 중지도 있습니다.

### 14:05: Anna는 보고 싶어 합니다. 만지지는 않고요.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-dix-1950.jpg">
  <img src="docs/images/operators/fort-dix-1950-wide.jpg" alt="교환원들이 전화를 연결하는 동안 군인들이 웃으며 카운터에 기대어 있다, 1950년경">
</picture>

동료가 그 코드를 여러분보다 더 잘 압니다. [그 세션 하나를 공유하세요](#게스트). 딱 그것만요. ssh만 있으면 되고, 여러분의 머신에서 셸을 얻지는 않습니다.

`view`, `send`, `attach`: 사람마다, 세션마다 여러분이 고릅니다. 하는 일은 모두 기록되고, 공유를 거두면 즉시 적용됩니다.

### 16:48: 에이전트 둘. 파일 하나. 아무도 몰랐습니다.

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-richardson-1950.jpg">
  <img src="docs/images/operators/fort-richardson-1950-wide.jpg" alt="작은 교환대 앞에 바짝 붙어 앉은 세 교환원, 케이블이 서로 엇갈린다, 1950년">
</picture>

각자 자기 클론에서 잘 일하고 있는데, 둘 다 방금 `checkout.ts`를 바꿨습니다. 보통은 내일 병합할 때에야 알게 됩니다.

Switchboard는 머신이 달라도 클론을 비교해, 아직 작은 문제일 때 둘 다 빨간색으로 표시합니다.

### 03:17: 정전

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/montreal-1898.jpg">
  <img src="docs/images/operators/montreal-1898-wide.jpg" alt="몬트리올 전화 교환국에 길게 늘어앉은 교환원들, 1898년경">
</picture>

아침에 `R`을 누릅니다. 에이전트마다 원래 자리, 원래 이름, [나누던 대화](#재시작-후-복원)로 돌아옵니다. Claude Code와 Codex는 물론이고, 직접 시작해 둔 에이전트도 마찬가지입니다.

*위의 세션과 시각은 지어낸 것이지만, 키와 명령은 실제입니다. [사진](docs/images/operators/README.md)은 퍼블릭 도메인이며 실제로 일하는 교환원들을 담고 있습니다.*

## 실제 모습

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/overview-phone.svg">
  <img src="docs/images/overview.svg" alt="Switchboard 개요 화면: 에이전트 상태가 표시된 세션 목록과 선택한 세션의 컬러 화면">
</picture>

목록에는 tmux에서 실행되든 screen에서 실행되든 여러분의 에이전트가 표시되며, 여러분을 기다리는 에이전트가 맨 위에, 그다음 작업 중이거나 유휴 상태인
에이전트가, 마지막으로 일반 screen 세션이 나옵니다. `agents:` 접두사가 붙은 세션은 다른 머신에서 실행되며,
제목의 `guests: anna (payment-gateway)`는 게스트가 접속해 해당 세션을 보고 있다는 뜻입니다.
목록 아래에서 Switchboard는 선택한 세션의 화면을 색상과 함께 보여 줍니다. 그 제목 줄에는 에이전트 계정의
사용량 한도가 막대로 표시되고(`5h ████▏ 84%`: 블록 하나가 20 %를 나타내며, 80 %부터 주황색, 90 %부터
빨간색), 화면 내용이 표시 영역보다 많으면 `pgup`으로 위로 스크롤할 수 있다는 안내가 표시됩니다.

### 사용자 채팅

여러분과 게스트는 개요 화면을 떠나지 않고 세션 화면 바로 옆에서 대화합니다. `c`는 선택한 세션의 대화방을, `C`는 두 사람만의
대화방을 엽니다. 이름마다 고유한 색이 있고, `/who`는 누가 함께 읽는지 보여 주며, `/`로 시작하는 줄은 명령입니다. 채팅의 내용은
세션에 입력되지 않으며 에이전트가 읽지도 않습니다. [채팅](#채팅)을 참고하세요.

![소유자와 두 게스트가 기능 브랜치에서 작업 중인 에이전트의 화면 옆에서 채팅합니다](docs/images/chat-demo.svg)

데스크톱과 휴대전화 앱을 갖춘, 에이전트를 실행할 공간을 찾으시나요? 그 일은 [herdr](#switchboard와-herdr)가 잘합니다.
Switchboard는 tmux, GNU screen, herdr-core 등 에이전트가 이미 실행되는 곳에서 그들을 연결하며, 누가 누구와 대화할 수
있는지는 팀이 정합니다.

## 목차

- [교환대에서의 하루](#교환대에서의-하루)
- [실제 모습](#실제-모습)
- [할 수 있는 일](#할-수-있는-일)
- [tmux와 screen으로 작업하기](#tmux와-screen으로-작업하기)
- [Switchboard와 herdr](#switchboard와-herdr)
- [요구 사항](#요구-사항)
- [설치](#설치)
- [빠른 시작](#빠른-시작)
- [대화형 개요 화면](#대화형-개요-화면)
- [명령어](#명령어)
- [에이전트 상태](#에이전트-상태)
- [재시작 후 복원](#재시작-후-복원)
- [알림](#알림)
- [여러 호스트](#여러-호스트)
- [서로 대화하는 에이전트](#서로-대화하는-에이전트)
- [게스트](#게스트)
- [채팅](#채팅)
- [알려진 제한 사항](#알려진-제한-사항)
- [코드 구조](#코드-구조)
- [로드맵](#로드맵)
- [보안](#보안)
- [라이선스](#라이선스)

## 할 수 있는 일

- **모든 에이전트를 한눈에 봅니다.** 개요 화면은 tmux pane의 에이전트와 모든 screen 세션을 나열하고, 에이전트를 `waiting`, `working`, `idle`로 표시합니다. 여러분을 기다리는 에이전트가 먼저 나오며, `tab`으로 하나씩 차례로 이동할 수 있습니다.
- **attach하지 않고 봅니다.** 선택한 세션의 화면이 목록 아래에 실시간으로 표시됩니다. 명령줄에서는
  `peek`이 같은 일을 합니다.
- **자리를 비운 사이에 무슨 일이 있었는지 확인합니다.** `h`는 에이전트의 이력을 보여 줍니다. 언제 작업하고,
  기다리고, 유휴 상태였는지, 얼마나 오래였는지, 어떤 도구를 사용했고 무엇을 물었는지 알 수 있습니다.
- **세션에 입력합니다.** attach하지 않고 텍스트 한 줄이나 Enter만 보낼 수 있습니다. 원격 세션에 로컬
  파일을 드롭하거나 붙여넣거나, 보내는 줄에 경로를 적으면 Switchboard가 먼저 그 파일을 업로드합니다.
- **사용량 한도를 확인합니다.** 개요 화면은 선택한 에이전트 계정의 5시간 한도와 주간 한도가 얼마나 사용되었는지
  보여 주며, 80 %부터는 주황색, 90 %부터는 빨간색으로 표시합니다.
- **git을 지켜봅니다.** 열 하나에 각 세션 디렉터리의 브랜치, 업스트림보다 얼마나 앞서거나 뒤처졌는지, 무엇이
  변경되었는지가 표시됩니다. 같은 저장소의 서로 다른 클론(이 머신이든 다른 머신이든)에서 두 에이전트가 같은
  파일을 변경하면, 작업이 머지에서 만나기 전에 두 세션이 빨간색으로 표시됩니다.
- **알림을 받습니다.** 에이전트가 여러분을 기다리기 시작하거나 차례를 마치면, Switchboard는 ntfy로 푸시
  메시지를 보내거나, 데스크톱 알림을 띄우거나, 직접 지정한 명령을 실행하거나, 개요 화면에서 벨을 울릴 수
  있습니다.
- **대화 상자에 응답합니다.** 에이전트가 권한을 요청하거나 선택지를 제시하면 개요 화면에서 하나를 고릅니다.
  Switchboard는 레이블을 확인하도록 요청하며, 그 사이에 대화 상자가 바뀌었다면 아무것도 보내지 않습니다.
  텍스트를 덧붙여 에이전트가 대신 무엇을 해야 하는지 알려 주거나, 질문에 직접 쓴 말로 답할 수 있습니다.
- **필요할 때 attach합니다.** `enter`는 pane이나 세션에 attach하고, tmux에서는 `Ctrl-b d`, screen에서는 `Ctrl-a d`로 개요 화면으로 돌아옵니다.
- **에이전트를 시작합니다.** 개요 화면에서 `n`을 누르면 입력한 디렉터리에서 새로운 detach 상태의 세션으로
  에이전트를 어느 호스트에서든 시작하고, `N`은 그곳에서 일반 셸을 시작합니다. `tab`은 디렉터리를 자동
  완성합니다. 이어서 플래그와 환경 변수를 포함한 에이전트 명령을 프로필에서 고르거나 편집합니다. 새 세션은 디렉터리와 그 안에서 실행되는 프로그램을 따라 이름이 붙고, 터미널 크기를 그대로
  받습니다. `switchboard new`는 명령줄에서 에이전트를 시작합니다.
- **재시작 후에도 이어서 작업합니다.** 세션은 머신을 재시작하면 사라집니다. Switchboard는 screen 세션에서 무엇이 실행되었는지, tmux에서 어떤 에이전트가 실행되었는지 기억해 두었다가 키 하나로 다시 시작합니다. 각 세션은 예전 디렉터리에서 예전 이름으로
  시작되며, 에이전트는 대화를 이어 가고, 그 밖의 명령은 새 셸에 입력됩니다. Switchboard 없이 시작한 세션과 다른
  호스트의 세션에서도 동작합니다.
- **여러 머신을 지켜봅니다.** ssh로 접속할 수 있는 다른 호스트의 세션이 같은 개요 화면에 표시되며 같은 방식으로
  사용할 수 있습니다. `switchboard host install`은 호스트 하나를 한 단계로 설정합니다.
- **에이전트끼리 협업하게 합니다.** 한 팀에 속한 에이전트는 서로를 보고, 메시지와 파일을 주고받으며, 서로를
  기다립니다. 유휴 상태의 에이전트는 자신에게 메시지가 도착하면 깨어나며, 머신 사이에서도 마찬가지입니다. 이때는
  릴레이에만 쓰이는 키 하나로 충분합니다. 한도, 로그, 일시 중지 기능으로 이를 통제합니다. 각 팀은 고유한
  색을 가지며, 세션 목록에서는 구성원 옆의 레인으로, `switchboard team`에서는 이름 뒤의 배경으로
  표시됩니다. 같은 팀의 구성원은 목록에서 서로 붙어 있게 됩니다.
  [팀에 대한 상시 지침](#팀-지침)은 새로 시작하거나 재개한 모든 세션에서 각 구성원에게 전달됩니다.
- **다른 사람을 들입니다.** 동료와 세션을 공유하면, 동료는 아무 ssh 클라이언트로 접속해 여러분이 공유한 것만
  봅니다. 보기만 하거나, 입력을 보내고 대화 상자에 응답하거나, attach할 수 있습니다. 그들이 하는 모든 일은
  기록되며, 공유를 철회하면 즉시 적용됩니다.
- **함께 채팅합니다.** 여러분과 게스트는 개요 화면에서 서로 글을 주고받습니다. 세션의 화면 옆에 있는 그 세션의
  대화방에서, 또는 일대일로 직접 대화합니다. 채팅에 쓴 내용은 어떤 에이전트에게도 전달되지 않습니다.
- **Tab으로 완성하기.** 명령, 세션, 팀, 게스트, 호스트, 그리고 열려 있는 대화 상자의 선택지까지 bash, zsh, fish에서
  완성됩니다. [Tab 자동 완성](#tab-자동-완성)을 참고하세요.
- **여러 종류의 에이전트와 함께 씁니다.** Claude Code, Codex, Gemini CLI, Qwen Code, GitHub Copilot CLI는 훅으로,
  aider는 알림 명령으로,  그 밖의 스크립트나 에이전트는 `switchboard notify`로 상태를 보고합니다.

## tmux와 screen으로 작업하기

Switchboard는 tmux와 GNU screen에서 모두 동작하며, 둘을 섞어 쓸 수 있습니다. 설정은 필요 없습니다. 설치된 것을 사용하며, 둘 중 하나면 충분합니다. 한 가지 작업 방식을 전제로 하므로, 이를 따를 때 가장 잘 맞습니다.

1. **pane 또는 세션 하나에 에이전트 하나.** 에이전트마다 전용 tmux 창이나 screen 세션을 주세요. 보통 프로젝트나 Git 클론마다 하나씩입니다. 에이전트는 이름으로 지정하므로 프로젝트 이름을 붙이세요.

   ```sh
   tmux new -s api -n api -c ~/src/api      # tmux: the name of the window counts
   screen -S api                            # screen: the name of the session counts
   ```

   그런 다음 그 안에서 에이전트를 시작합니다. 또는 처음부터 에이전트로 표시된 세션으로 한 번에 시작할 수도 있습니다.

   ```sh
   switchboard new api --in tmux -C ~/src/api -- your-agent --resume
   switchboard new api --in screen -C ~/src/api -- your-agent --resume
   ```

2. **종료하지 말고 detach하세요.** tmux에서는 `Ctrl-b d`, screen에서는 `Ctrl-a d`로 빠져나옵니다. ssh 연결이 끊어져도 에이전트는 계속 실행되며, 언제든 돌아올 수 있습니다.
3. **에이전트가 실행되는 머신에서 작업하세요.** `ssh -t host`로 로그인해 그곳에서 `switchboard`(또는 `swb`)를 시작합니다. 연결이 끊어져도 개요 화면이 계속 실행되게 하려면 전용 tmux 창이나 screen 세션에서 시작하세요.
4. **실제 작업에만 attach하세요.** 개요 화면에서 누가 여러분을 필요로 하는지 보고, 간단한 대화 상자에 응답하고, 짧은 답을 보냅니다. 에이전트와 길게 대화하려면 `enter`로 attach하고, detach하면 개요 화면으로 돌아옵니다.

### 무엇이 다른가

| | tmux | GNU screen |
|---|---|---|
| 목록에 표시되는 것 | 에이전트가 실행 중인 모든 pane. 다른 pane의 셸과 편집기는 표시되지 않음 | 일반 셸을 포함한 모든 세션 |
| 이름 | 창에 이름을 붙였다면 그 이름, 아니면 디렉터리 이름. 같은 창의 두 번째 에이전트는 `NAME-2`. 다른 pane 옆으로 옮긴 pane은 이름을 유지 | 세션 이름 |
| 이름 바꾸기(팀도 따라감) | `tmux rename-window -t api gateway` | `screen -S api -X sessionname gateway` |
| `enter` | pane을 별도의 보기로 표시 | `screen -x` |
| 개요 화면으로 돌아가기 | `Ctrl-b d`. 개요 화면이 같은 tmux에서 실행 중이면 attach할 때 tmux가 보여 주는 키 | `Ctrl-a d`. 개요 화면이 screen에서 실행 중이면 `Ctrl-a a d` |
| 함께 attach한 다른 사람 | 같은 창을 보는 경우가 아니면 자신의 창과 크기를 유지 | 여러분의 터미널 크기를 받음 |
| 스크롤백 줄 수 | 2000, 또는 `history-limit` | Switchboard가 시작했으면 1000, 아니면 100, 또는 `defscrollback` |
| 마우스 | tmux 자체 설정 `set -g mouse on` 또는 `off` | 개요 화면의 `M` |
| 에이전트가 끝난 뒤 | 직접 시작한 pane은 닫힐 때까지 `exited`로 남음 | 셸이 끝날 때까지 세션이 남음 |
| [재시작 후 복원](#재시작-후-복원) | 에이전트를 각각 예전 tmux 세션에 복원 | 일반 셸을 포함한 모든 세션 |
| [게스트와 공유](#게스트) | 에이전트의 pane만. 0.25.0 이전의 공유는 다시 공유할 때까지 screen에만 적용 | 세션 |
| 필요한 버전 | 3.2 이상. 3.0도 되지만 모두가 가장 작은 터미널의 크기를 받음 | 4.09 이상 |

그 밖의 모든 것은 둘 다 같습니다. 상태, 실시간 화면, 기록, 입력, 대화 상자 응답, 메시지, 깨우기, 팀, 사용량 한도, 알림, 다른 호스트, 에이전트를 제자리에서 다시 시작하기가 그렇습니다.

목록은 `tmux work:2.1`처럼 에이전트가 tmux의 어디에 있는지 보여 주고, pane을 옮기면 따라갑니다. tmux 서버가 스스로 또는 머신과 함께 끝나면, 에이전트를 각각 예전 tmux 세션에 복원할 수 있습니다. tmux의 에이전트에 attach한 게스트는 그 pane만 보며, 여러분의 다른 창은 절대 보지 못합니다.

### 새 에이전트가 시작되는 곳

개요 화면의 `n`과 `N`은 처음에는 tmux로, 그다음부터는 해당 호스트에서 마지막으로 쓴 쪽으로 시작하며, `up`과 `down`으로 다른 쪽을 고릅니다. `switchboard new`는 자신이 실행 중인 쪽을 쓰고, 그 밖에는 screen을, screen이 없거나 macOS에 포함된 것처럼 오래된 곳에서는 tmux를 씁니다. `--in tmux`와 `--in screen`은 한 번의 호출에만 적용됩니다. 항상 같은 쪽으로 시작하려면 `~/.config/switchboard/config.toml`에 설정하세요.

```toml
[start]
multiplexer = "tmux"
```

어느 쪽을 쓸지는 여러분의 선택입니다. tmux는 더 널리 쓰이고 여러 pane을 나란히 보여 줍니다. screen에서는 세션마다 별도의 프로세스이므로 하나가 죽어도 다른 세션에 영향을 주지 않습니다. tmux는 모든 세션을 서버 하나에 둡니다.

### herdr-core

Switchboard는 Herdr 앱의 바탕이 되는 런타임인 [herdr-core](https://github.com/herdrdev/herdr-core)와도 함께 작동합니다. 그 안의 에이전트도 같은 목록에 표시되고 같은 팀에 들어갈 수 있습니다. tmux에 대한 설명이 그대로 적용되며, 다음만 다릅니다.

- **에이전트 찾기.** herdr-core에 상태를 알리는 에이전트는 저절로 나타나고, Switchboard가 훅이나 화면을 아는 에이전트도 마찬가지입니다. 목록을 본다고 herdr-core가 시작되지는 않습니다.
- **에이전트 시작.** `--in herdr-core`, 개요의 `up`과 `down`, 또는 `multiplexer = "herdr-core"`를 사용합니다. 실행 중이 아니면 herdr-core를 시작합니다.
- **개요로 돌아가기**는 `Ctrl-\`입니다. 게스트는 `Ctrl-b d`로 나갑니다.
- **이름 바꾸기.** herdr-core는 터미널 이름을 바꿀 수 없으므로 이름을 레이블에 저장합니다: `herdr-core label t7 switchboard.name=gateway`.
- **연결 여부.** herdr-core가 알려 주지 않으므로 목록에도 표시되지 않습니다.
- **복원.** Switchboard가 에이전트를 다시 시작하며, herdr-core가 터미널을 보존했다면(`--keep`) 같은 터미널에서 시작합니다.
- **공유.** Switchboard가 herdr-core를 지원하기 전에 만든 공유는 다시 부여할 때까지 herdr-core에 적용되지 않습니다.
- **내부에는 벽이 없습니다.** herdr-core의 모든 에이전트는 herdr-core 명령으로 그 안의 모든 터미널을 읽고 사용할 수 있습니다. 팀 설정으로도 이는 바뀌지 않습니다.

이전 터미널 앱인 herdr 0.9에는 자체 터미널이 있으며, Switchboard는 이를 표시하지 않습니다.

### 팁

- **별도의 tmux 서버.** 기본 서버가 아닌 서버(`tmux -L` 또는 별도의 `TMUX_TMPDIR`)의 에이전트는 훅을 통해 찾습니다.
- **다시 띄우는 에이전트.** `tmux respawn-pane`은 Switchboard에게 새 세션이 되므로, 이전 세션의 읽지 않은 메시지는 사라집니다. `switchboard restart`는 메시지를 유지합니다.
- **복사 모드와 동기화된 pane.** 복사 모드의 tmux pane에서는 글이 사라지고, `synchronize-panes`가 켜져 있으면 창의 모든 pane에 전달되므로, Switchboard는 이런 경우 입력을 거부합니다.
- **screen의 창.** screen 세션에는 창이 여러 개 있을 수 있습니다. 훅으로 보고하는 에이전트는 자신의 창도 보고하며, Switchboard는 그 창을 읽고 그 창에 입력합니다. 훅이 없으면 창 0을 사용하므로, 에이전트를 첫 번째 창에서 시작하거나 `peek`, `type`, `answer`에 `-w`를 사용하세요. tmux에서는 에이전트마다 항목이 따로 있어 고를 것이 없습니다.
- **tmux나 screen 안의 개요 화면.** screen에서는 자신의 세션이 `(here)`로 표시되며 attach할 수 없습니다. tmux 안에서는 `enter`가 tmux를 중첩하지 않고 해당 pane으로 전환합니다.
- **스크롤백.** 개요 화면의 `PgUp`과 `peek -n 0`으로 볼 수 있습니다. 줄 수를 늘리려면 `~/.tmux.conf`에 `set -g history-limit 10000`을, 또는 `~/.screenrc`에 `defscrollback 10000`을 설정하세요. 둘 다 변경 이후에 연 창에 적용됩니다.
- **여러 명이 보기.** 여러 터미널에서 같은 에이전트에 동시에 attach할 수 있습니다. 모두가 같은 에이전트에 입력합니다.
- **터미널 너비.** tmux에서는 같은 창을 보는 사람들이 그 크기를 공유합니다. screen에서는 Switchboard로 attach하면 더 넓거나 좁은 다른 터미널이 아직 attach되어 있어도 창이 여러분의 터미널에 맞춰집니다. 단순한 `screen -x`는 이때 예전 크기를 유지합니다. 다른 터미널은 attach된 채로 새 크기를 보여 주며, 그곳에서 `Ctrl-a F`를 누르면 창이 다시 그 터미널에 맞춰집니다.
- **0.23.0 이전 버전에서 업데이트한 뒤에는** `switchboard mcp install`을 한 번 더 실행하세요. 이제 `TMUX`와 `TMUX_PANE`도 전달하므로 tmux의 에이전트도 도구를 쓸 수 있습니다.

## Switchboard와 herdr

[herdr](https://herdr.dev)는 터미널에서 여러 코딩 에이전트를 실행하기 위한 또 다른 오픈 소스 도구입니다. 둘 다
어떤 에이전트가 작업 중이고, 어떤 에이전트가 끝났고, 어떤 에이전트가 여러분을 기다리는지 한눈에 보여 주며,
둘 다 ssh로 다른 머신에 접속합니다. 다만 기반이 서로 다릅니다.

- **herdr는 자체 터미널 멀티플렉서**로, 에이전트를 중심으로 새로 만들어졌습니다. 에이전트는 herdr의 pane,
  탭, 워크스페이스에서 실행되고, detach해도 백그라운드 서버가 에이전트를 계속 실행하며, 여러 에이전트를 나란히
  실시간으로 볼 수 있습니다.
- **Switchboard는 이미 가진 것 위의 관제실입니다:** tmux, GNU screen, [herdr-core](#herdr-core). 에이전트는 직접 시작한 것을 포함한 일반 pane과 세션에서
  실행되며, 데몬을 실행하지 않는 Switchboard가 없어도 계속 실행됩니다. 한 번에 화면 하나를 보고, 실제 작업은
  attach해서 합니다.

| | herdr (터미널 앱) | Switchboard |
|---|---|---|
| 에이전트 실행 위치 | herdr 자체 서버의 pane | tmux pane, GNU screen 세션, herdr-core 터미널, 기존 것 포함, 한 목록에 섞어서 |
| 도구가 종료되었을 때 | herdr 서버가 에이전트를 유지합니다. 서버를 완전히 재시작하면 레이아웃은 돌아오지만 프로세스는 돌아오지 않습니다 | tmux, screen 또는 herdr-core가 에이전트를 유지합니다. Switchboard에는 잃을 서버가 없습니다 |
| 여러 에이전트를 동시에 | 타일 형태의 pane, 나란히 실시간 표시 | 상태가 담긴 목록과 선택한 에이전트의 실시간 화면 |
| 상태 | 에이전트 프로세스와 화면 하단을 20개가 넘는 에이전트용 감지 규칙으로 판단합니다. 일부 에이전트는 상태를 직접 보고합니다 | Claude Code, Codex, Gemini CLI, Qwen Code, GitHub Copilot CLI의 훅, aider의 알림 명령, 그 밖의 모든 것은 `switchboard notify`. Claude Code와 Codex는 대체 수단으로 화면을 읽습니다 |
| 대화 상자 | pane에 입력하거나 소켓 API로 키를 보냅니다 | 화면에서 읽어 선택지의 레이블로 응답합니다. 개요 화면이나 명령줄에서 가능하며, 대화 상자가 보여 준 내용과 대조해 확인합니다 |
| 다른 머신 | `herdr machine add`, SSH 경유, 머신마다 herdr 서버 필요 | 설정의 `[[host]]`, `~/.ssh/config`를 사용하는 시스템 ssh 경유. 사용하지 않는 동안 호스트에서 아무것도 실행되지 않습니다 |
| 에이전트 간 협업 | 에이전트가 pane을 열고, 다른 pane을 읽고, 입력하고, 서로 기다리는 소켓 API. 문서에는 에이전트 간 접근 제어에 대한 설명이 없습니다 | MCP 도구를 통한 메시지와 파일. 팀이 누가 누구를 보고 누구와 대화할 수 있는지 정하며, 유휴 에이전트를 깨우고, 한도, 일시 중지, 로그가 있으며 호스트 간에도 동작합니다. 에이전트가 서로의 터미널에 입력하는 일은 없습니다 |
| 다른 사람 | 여러 클라이언트가 한 서버에 attach할 수 있습니다. 게스트 접근은 설명되어 있지 않습니다 | Switchboard 자체 SSH 서버를 통한 [게스트](#게스트). 세션마다 view, send, attach 권한과 감사 로그 |
| 알림 | herdr 안에서, 터미널에서, 또는 시스템 알림으로, 소리와 함께 | 터미널 벨, 데스크톱, ntfy 푸시, 또는 임의의 명령 |
| 플랫폼 | Linux, macOS, Windows | Linux, macOS, BSD 계열 등 tmux나 GNU screen이 실행되는 모든 곳 |
| 라이선스 | Apache-2.0 | Apache-2.0 |

에이전트를 중심으로 만들어진 새로운 터미널 작업 공간에서 pane을 나란히 놓고 많은 에이전트를 감지하고 싶다면
herdr가 맞습니다. herdr는 자체 pane의 에이전트를 돌보며, 문서에 따르면 tmux 세션 안은 들여다보지 않습니다. 에이전트가 여러분의 머신이나 서버의 tmux나 screen에 있고 거기에 계속 머물러야 한다면, 그리고
attach하지 않고 대화 상자에 응답하거나, 제한된 권한으로 다른 사람을 들이거나, 여러분이 정한 규칙 아래 에이전트끼리
협업하게 하고 싶다면 Switchboard가 맞습니다. 자세한 내용은
[위키](https://github.com/jagottsicher/switchboard/wiki/switchboard-and-herdr)에 있습니다.

herdr에 관한 사실은 2026년 12월 herdr.dev의 문서(버전 0.9.5)에서 가져온 것이며 터미널 앱에 대한 설명입니다.
herdr는 별도의 네이티브 앱과 모바일 앱도 제공합니다. 그 이후 내용이 바뀌었을 수 있으며, 정정 사항은 이슈로
알려 주시면 환영합니다.

### Switchboard가 더해 주는 것

이 도구들은 저마다 Switchboard보다 나은 점이 있습니다. herdr와 각 회사의 데스크톱 앱은 창을 나란히 보여 주고, Windows에서
실행되며, 휴대전화 앱도 있습니다. Switchboard는 그 사이에 있는 것을 맡습니다.

- **모든 장소를 한 목록에.** 모든 머신의 tmux, GNU screen, herdr-core.
- **회사를 넘나드는 메시지.** Claude Code는 자신의 다른 세션에는 스스로 연락할 수 있습니다. Switchboard는 여기에 Codex,
  Gemini CLI, Qwen Code, GitHub Copilot CLI까지 연결하며, 파일, 받은 편지함, 로그를 제공합니다.
- **에이전트 사이의 규칙.** 누가 누구를 보고 누구와 대화하는지 팀이 정합니다.
- **다른 사람에게는 정해진 세션만.** [게스트](#게스트)는 보거나, 입력하거나, attach할 뿐 그 이상은 할 수 없습니다.
- **레이블로 응답하는 대화 상자.** 같은 대화 상자가 아직 열려 있는지 확인한 뒤에 응답합니다.
- **병합 전의 경고.** 서로 다른 클론의 에이전트가 같은 파일을 바꾸면 알려 줍니다.

herdr-core 안에서는 모든 에이전트가 herdr-core 자체의 명령으로 모든 터미널을 사용할 수 있습니다. Switchboard의 팀으로도 이는
바뀌지 않습니다.

## 요구 사항

- Linux 또는 다른 Unix 계열 시스템
- tmux(3.2 이상) 또는 GNU screen(4.09와 5.0에서 테스트됨). 둘 중 하나면 충분합니다
- 선택 사항: [herdr-core](https://github.com/herdrdev/herdr-core), 0.1.23에서 확인함
- 소스에서 빌드하려면 Go 1.26 이상
- 다른 호스트를 사용하려면: 비밀번호 입력 없는 ssh 접속. 예를 들어 ssh 에이전트에 키를 등록해 둡니다

## 설치

### 패키지 관리자

Debian, Ubuntu 및 그 파생 배포판(amd64, arm64, armhf)에서는 서명된 apt 저장소에서 Switchboard를
설치합니다.

```sh
curl -fsSL https://pkg.switchboard.jens-schendel.com/signing-key.asc | sudo gpg --dearmor -o /usr/share/keyrings/switchboard.gpg
echo "deb [signed-by=/usr/share/keyrings/switchboard.gpg] https://pkg.switchboard.jens-schendel.com/apt stable main" | sudo tee /etc/apt/sources.list.d/switchboard.list
sudo apt update
sudo apt install switchboard-tui
```

Fedora, RHEL 및 그 파생 배포판은 rpm 저장소를 사용합니다.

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

openSUSE도 같은 저장소를 쓰지만 별도의 파일이 필요합니다. 세 가지가 다르기 때문입니다. zypper는
`/etc/yum.repos.d/`가 아니라 `/etc/zypp/repos.d/`를 읽습니다. zypper의 `gpgcheck=1`은 저장소
인덱스의 서명까지 요구하는데, 이 저장소에는 그 서명이 없습니다(dnf는 기본적으로 인덱스를 검사하지
않으므로 위 블록에서는 그대로 쓸 수 있습니다). 그리고 openSUSE 자체가 `switchboard`라는 이름의
무관한 패키지(elementary OS의 설정 앱)를 훨씬 높은 버전 번호로 제공하므로, `priority`로 이쪽이
덮어쓰이지 않게 해야 합니다.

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

패키지는 여전히 서명 키로 검증됩니다. `pkg_gpgcheck=1`이 하는 일이 바로 그것입니다. 그리고
`zypper update`는 무관한 패키지로 교체하는 대신 "the following package update will NOT be
installed: Switchboard"라고 알립니다.

macOS와 Linux에서는 Homebrew가 tap에서 설치합니다.

```sh
brew install jagottsicher/switchboard/switchboard
```

apt와 dnf 패키지는 screen도 tmux도 없으면 GNU screen을 함께 설치합니다. 패키지는 `switchboard`를 `/usr/bin`(Homebrew는 자체 `bin`)에 넣으며,
짧은 이름 `swb`를 추가합니다. 업데이트는 평소처럼 `apt upgrade`, `dnf upgrade`, `zypper update`, `brew upgrade`로 합니다.
`.deb`와 `.rpm` 파일은 모든 릴리스에도 첨부되어 있습니다.

패키지 이름은 `switchboard`가 아니라 `switchboard-tui`입니다. 같은 이름의 무관한 프로그램(elementary
OS의 설정 앱)이 많은 배포판에서 훨씬 높은 버전 번호로 패키징되어 있어, apt와 zypper가 그것을 대신
고르기 때문입니다. 바뀌는 것은 패키지 이름뿐이고, 프로그램은 여전히 `switchboard`이며 짧은 이름도
`swb`, 설정도 `~/.config/switchboard/config.toml` 그대로입니다. 이전 이름 중 하나로 — `switchboard`나
더 최근의 `switchboard-ai-tui`로 — 설치한 것은 `dnf upgrade`와 `zypper update`가 자동으로 인수합니다.
apt는 새 패키지를 실제로 가져올 때에만 인수를
수행하므로 한 번 `sudo apt install switchboard-tui`가 필요합니다.

### 릴리스 바이너리

모든 [릴리스](https://github.com/jagottsicher/switchboard/releases)에는 Linux(amd64, arm64, ARMv7, ARMv6),
macOS(amd64, arm64), FreeBSD(amd64, ARMv7), OpenBSD와 NetBSD(amd64, arm64)용 바이너리가 준비되어 있습니다.
여러분의 플랫폼에 맞는 아카이브를 내려받아 검증한 뒤, 바이너리를 `PATH`에 있는 디렉터리에 넣으세요.

```sh
sha256sum -c --ignore-missing checksums.txt
tar xzf switchboard_*_linux_amd64.tar.gz
install -m 0755 switchboard ~/.local/bin/
```

업데이트하려면 더 새로운 릴리스로 같은 과정을 반복합니다.

### 소스에서 설치

```sh
go install github.com/jagottsicher/switchboard/cmd/switchboard@latest
```

바이너리는 `$(go env GOPATH)/bin`, 보통 `~/go/bin`에 설치됩니다. 이 디렉터리가 `PATH`에 있는지 확인하세요.
`~/.local/bin` 같은 다른 위치에 설치하려면 `GOBIN`을 설정합니다. 최신 릴리스 대신 현재 개발 상태를 받으려면
`@develop`을 사용합니다.

```sh
GOBIN=~/.local/bin go install github.com/jagottsicher/switchboard/cmd/switchboard@develop
```

업데이트하려면 같은 명령을 다시 실행합니다. `switchboard --version`으로 설치된 버전을 확인할 수 있습니다.

### 에이전트 설정

Switchboard 설치가 마지막 단계는 아닙니다. 패키지는 머신 전체에 설치되지만 훅과 상태 줄 명령은 각
사용자의 설정에 있으므로, 각 사용자는 에이전트가 실행되는 모든 머신에서 한 번씩 이를 설정해야
합니다:

```sh
switchboard hooks install                  # Claude Code
switchboard hooks install --agent codex    # Codex, if you use it
```

이 명령은 무엇을 변경할지 보여 주고, 먼저 확인을 받은 뒤 백업을 작성합니다. 이 설정이 없어도
Switchboard는 세션을 계속 나열하고 화면에서 상태를 읽지만 다음과 같은 제한이 있습니다:

- 사용량 한도는 상태 줄 명령에서 오므로 개요에 표시되지 않습니다.
- 메시지가 도착해도 에이전트가 깨어나지 않습니다.
- `restore`가 정확한 대화를 재개하지 못하고 디렉터리의 가장 최근 대화로 대체합니다.
- 상태가 덜 정확합니다. 예를 들어 권한 대화 상자를 더 늦게 알아차립니다.

Claude Code의 경우, 해당 섹션에 변수가 이미 없으면 `~/.claude/settings.json`의 `env` 섹션에
`CLAUDE_CODE_DISABLE_MOUSE=1`도 설정합니다. 그렇지 않으면 Claude Code가 마우스 추적을 켜고 계속 다시 켜며, screen
안에서는 마우스를 움직일 때마다 `35;28;55M` 같은 텍스트가 에이전트에 전달됩니다. Switchboard가 시작하는 에이전트는
어차피 이 변수를 받으며, 이 설정은 직접 시작하는 에이전트를 위한 것입니다. `hooks uninstall`은 이 변수를 그대로
둡니다. 이미 실행 중인 에이전트는 다시 시작할 때 이를 적용합니다.

Switchboard를 다른 경로로 옮긴 뒤, 그리고 이 기능들이 작동하지 않을 때마다 다시 실행하세요. 훅에는
바이너리의 절대 경로가 들어 있으며, 설정 파일을 다시 쓰는 도구가 훅을 지울 수 있습니다.
`switchboard hooks print`는 거기에 들어가야 할 내용을 보여 줍니다. 다른 호스트에서는
`switchboard host install`이 훅을 대신 설정합니다([여러 호스트](#여러-호스트) 참조).

### 짧은 이름 `swb`

`swb`는 Switchboard의 짧은 이름입니다. 같은 프로그램이며, 모든 명령이 두 이름에서 똑같이 동작하고, 도움말에는
사용한 이름이 표시됩니다. apt와 rpm 패키지, Homebrew는 이 이름을 만들어 줍니다. 아카이브와 `go install`은
만들어 주지 않으므로, 그 경우에는 바이너리 옆에 링크를 만들거나 셸 별칭으로 직접 추가하세요.

```sh
ln -s switchboard "$(dirname "$(command -v switchboard)")/swb"  # works in scripts and over ssh
alias swb=switchboard                                        # interactive shells only
```

링크는 바이너리를 따라가므로, Switchboard를 업데이트하면 `swb`도 함께 업데이트됩니다.

### Tab 자동 완성

bash, zsh, fish에서 Tab은 `switchboard`와 `swb`의 명령줄 전체를 완성합니다. 명령과 플래그는 물론, 그 순간에 존재하는
값도 짧은 설명과 함께 제시합니다.

- **세션**은 이름으로, 숫자를 입력하면 PID로, 또는 이름의 일부로 찾습니다. `peek gate`는 `api-gateway`를 찾습니다.
  여러분을 기다리는 세션이 먼저 나오고, 다른 호스트의 세션은 `HOST:NAME`으로 표시됩니다.
- **나머지 입력에 맞는 값**: `team remove --from shop`은 그 팀의 구성원을, `unshare api --from`은 공유받은 게스트를,
  `tell`은 이 세션이 메시지를 보낼 수 있는 에이전트를 제시합니다.
- `answer SESSION` 뒤에는 **열려 있는 대화 상자의 선택지**, `--reply` 뒤에는 메시지, 그리고 대화방, 채팅에서 공유된 파일,
  설정과 `~/.ssh/config`의 호스트를 제시합니다.
- 여러분만 아는 텍스트가 필요한 곳에서는 무엇을 입력해야 하는지 힌트로 알려 줍니다. fish는 힌트를 표시할 수 없습니다.

패키지와 Homebrew는 자동 완성을 함께 설치합니다. 설치 후 새 터미널을 여세요. 그 밖의 경우에는 셸의 시작 파일에 한 줄을
추가하세요.

```sh
eval "$(switchboard completion bash)"       # ~/.bashrc
eval "$(switchboard completion zsh)"        # ~/.zshrc
switchboard completion fish | source        # ~/.config/fish/config.fish
```

Tab은 읽기만 합니다. 아무것도 바꾸지 않으며 다른 호스트에 연결하지도 않습니다. 다른 호스트의 세션은 그 호스트로 이미 열려 있는
ssh 연결이 없는 한 개요 화면이나 `list --on HOST`가 마지막으로 본 것입니다. `switchboard completion powershell`은
PowerShell용 스크립트를 출력하며, 이 스크립트는 테스트가 덜 되었습니다.

### 설정 파일

Switchboard는 설정 없이도 동작합니다. 설정은 `~/.config/switchboard/config.toml`(또는
`$XDG_CONFIG_HOME/switchboard/config.toml`)에 둡니다. 개요 화면은 처음 시작할 때 이 파일과 디렉터리를
만들며, 모든 설정을 예시로 주석 처리해 두므로 필요한 줄 앞의 `#`만 지우면 됩니다. 이미 있는 파일은 절대
바꾸지 않습니다. apt와 rpm 패키지는 같은 파일을 `/usr/share/doc/switchboard-tui/config.example.toml`로
설치하고, 압축 파일에는 `config.example.toml`로 들어 있습니다. 패키지는 한 사용자가 아니라 머신 전체에
설치되므로 이 파일을 직접 만들 수 없습니다.

## 빠른 시작

에이전트를 실행하는 머신에서 다음을 실행합니다.

```sh
switchboard hooks install                                # agents report their status
switchboard new api -C ~/src/api -- your-agent --resume  # or use your existing sessions
switchboard                                              # open the overview
```

훅은 Claude Code, Codex, Gemini CLI, Qwen Code, GitHub Copilot CLI용으로 제공됩니다.
[에이전트 상태](#에이전트-상태)를 참고하세요. 훅이 없어도 Switchboard는 화면을 보고 Claude Code와 Codex를 인식하며, 다른 에이전트는 `switchboard notify`로 보고할 수 있습니다.

## 대화형 개요 화면

명령 없이 `switchboard`(또는 `swb`)를 실행하면 개요 화면이 열립니다. 위쪽에는 이 머신과
[설정된 호스트](#여러-호스트)의 tmux의 에이전트와 모든 screen 세션이 호스트 구분 없이 섞여서 나열되며, 입력을 기다리는
에이전트가 맨 위에 오고, 그다음 작업 중인 것과 유휴 상태인 것, 에이전트가 없는 screen 세션이 맨 뒤에 옵니다.
이들 각 그룹 안에서는 가장 최근에 바뀐 것이 먼저 옵니다: 에이전트는 상태가 마지막으로 바뀐 시점, 에이전트가
없는 세션은 화면이 마지막으로 눈에 띄게 바뀐 시점 기준입니다. `overview.group_by_host`([설정 파일](#설정-파일)
참고)를 켜면 0.12.1 이전의 Switchboard처럼 호스트 기준으로 정렬합니다. `switchboard list`도 같은 설정을
따릅니다.

순수한 shell이든, 다른 일을 하려고 잠시 멈춰 둔 에이전트든, 세션에 손으로 attach했다가 다시 detach하면 그
세션은 보통의 working이나 idle 세션보다 위로 돌아옵니다. 다만 지금 당신을 기다리고 있는 세션보다 위로는
가지 않습니다: 이렇게 가장 최근에 사용한 세션은 단 하나뿐입니다. 그렇게 쓰인 적은 있지만 더 이상
가장 최근 것이 아닌 세션은 맨 위에 계속 쌓이거나 아무도 attach한 적 없는 세션과 함께 맨 아래로 가라앉는
대신, idle 에이전트들 사이에 자리를 잡습니다. Switchboard 안에서 이렇게 attach하면 항상 바로 알아챕니다.
Switchboard 밖에서, 예를 들어 단순한 `screen -x`로 attach하면, 개요 화면이나 `switchboard serve`가
마침 그 순간 그 세션을 폴링하고 있을 때만 알아챌 수 있습니다. [알려진 제한 사항](#알려진-제한-사항) 참고.

아래쪽은 선택한 세션의 화면을 색상과 함께 보여 주며 실시간으로 따라갑니다. `PgUp`으로 위로 스크롤하는 동안에는 갱신을 멈추고 같은 줄을 색상 없이 계속 보여 주다가, 끝까지
다시 내려가거나 `esc`를 누르면 돌아옵니다. 마지막으로 더 넓은 터미널에서 실행된 세션의 줄처럼 화면보다 넓은 줄은 줄바꿈되어 표시됩니다. 이 화면의 제목 줄에는 선택한
에이전트 계정의 [사용량 한도](#사용량-한도)도 표시됩니다. 목록은 터미널의 최대 5분의 2를 차지하며 세션이 더 많으면 스크롤됩니다. 나머지 공간은 화면 표시를 위해 남겨
둡니다. 개요 화면은 2초마다 갱신됩니다.

| 키 | 동작 |
|---|---|
| `↑`/`↓`, `k`/`j`, `g`/`G` | 세션 선택. `↑`/`↓`와 `k`/`j`는 목록 끝에서 반대쪽 끝으로 이어집니다 |
| `tab`/`shift+tab` | 여러분을 기다리는 다음 또는 이전 에이전트로 이동(호스트 무관) |
| `enter` | pane이나 세션에 attach. tmux에서는 `Ctrl-b d`, screen에서는 `Ctrl-a d`로 개요 화면으로 돌아옵니다 |
| `PgUp`/`PgDn` | 선택한 세션의 화면을 스크롤백으로 거슬러 올라가거나 다시 내려갑니다. `esc`는 실시간 화면으로 돌아갑니다 |
| `s` | 한 줄을 입력해 선택한 세션에 Enter와 함께 보냅니다. 빈 줄은 Enter만 보냅니다. 에이전트가 Switchboard가 읽을 수 있는 대화 상자(Claude Code와 Codex의 대화 상자)를 표시하는 동안에는 아무것도 보내지 않으며, 다음 `s`가 그 줄을 다시 제시합니다(`switchboard type`도 `--force` 없이는 거부합니다) |
| `M` | 선택한 세션의 마우스 추적을 끄거나 다시 켭니다(아래 참고) |
| `h` | 화면 대신 선택한 에이전트의 이력을 표시하고, 다시 누르면 돌아옵니다 |
| `m` | 선택한 세션이 주고받은 메시지를 표시하고, 다시 누르면 돌아옵니다 |
| `i` | 선택한 세션이 속한 팀의 상시 지침을 편집기에서 작성하거나 변경합니다([팀 지침](#팀-지침) 참고) |
| `t` | 팀을 표시하고 변경합니다: 구성원 추가 또는 제거, 팀 생성, 이름 및 색 변경, 삭제([개요의 팀](#개요의-팀) 참고) |
| `c` | 선택한 세션의 채팅을 열어 글을 씁니다. 화면 옆에, 좁은 터미널에서는 화면 대신 표시됩니다([채팅](#채팅) 참고) |
| `C` | 한 사람과의 일대일 채팅을 엽니다. `tab`으로 상대를 고릅니다 |
| `n` | 새 에이전트 시작: 디렉터리를 입력한 다음 명령을 고르거나 편집하면, 일부러 이동해 선택한 세션의 호스트에서 시작됩니다. 그렇게 선택한 세션이 없으면 로컬에서 시작됩니다(예: 재시작 직후 복원된 원격 세션만 목록에 있을 때). `tab`은 디렉터리를 자동 완성합니다. `up`과 `down`은 tmux나 screen을, 그다음에는 명령을 고르고, `ctrl+r`은 이전 대화를 이어 갑니다 |
| `N` | 에이전트 없이 로그인 셸로 새 세션을 `n`과 같은 방식으로 시작합니다 |
| `R` | 호스트가 재시작되기 전에 실행되던 세션을 `y`로 확인한 뒤 다시 시작합니다. `f`는 대신 그 세션들을 잊습니다([재시작 후 복원](#재시작-후-복원) 참고) |
| `x` | 확인을 거쳐 선택한 에이전트를 같은 세션에서 다시 시작하고 같은 대화를 이어 갑니다. `y` 대신 `a`를 누르면 호스트의 모든 대기 중 에이전트를 다시 시작합니다 |
| `I` | 다른 호스트 팀의 초대를 읽고 답합니다. 답을 기다리는 초대가 있을 때만 표시됩니다 |
| `1`–`9` | 대기 중인 에이전트의 대화 상자에 해당 선택지로 응답합니다. `y`로 레이블을 확인하거나 `t`로 텍스트를 덧붙입니다 |
| `/` | 세션 이름, 상태, 디렉터리, 메시지로 필터링. `esc`는 필터를 지웁니다 |
| `a` | 에이전트만 또는 모든 세션 표시 |
| `r` | 즉시 갱신(개요 화면이 스스로 갱신하므로 키 도움말에는 나오지 않습니다) |
| `q` | 종료 |

선택한 세션이 선택지를 읽을 수 있는 대화 상자에서 기다리고 있으면 키 도움말에 `1-N answer`가 표시됩니다. 숫자를
누르면 Switchboard는 대화 상자를 다시 읽고, 예를 들어
`Answer 41207.billing-api with y, t adds text (other key cancels): 3 "No"`처럼 묻습니다. `y`를 눌러야만
선택지가 전송됩니다. 보내기 직전에 화면을 한 번 더 읽어, 더 이상 같은 대화 상자가 표시되어 있지 않으면 아무것도
보내지 않습니다.

`t`는 선택지와 함께 보낼 텍스트를 묻습니다.

- 권한 대화 상자에서 "No"를 고른 뒤라면, 텍스트는 에이전트에게 대신 무엇을 할지 알려 줍니다. Switchboard는
  선택지를 보내고, 에이전트가 빈 입력 줄을 표시할 때까지 기다린 다음, 텍스트를 다음 프롬프트로 입력합니다.
  보내지 않은 텍스트가 입력 줄에 남아 있으면, 둘이 하나의 프롬프트로 전송되지 않도록 텍스트를 입력하지 않으며,
  Switchboard가 그 사실을 알려 줍니다.
- 질문의 "Type something."은 대화 상자 안에 텍스트 필드를 엽니다. Switchboard는 화면에 같은 질문이 표시되고
  그 선택지가 선택되어 있을 때만 텍스트를 입력하며, 필드에 입력한 그대로 텍스트가 표시될 때만 Enter를 누릅니다.
  이 선택지에서는 `y`도 텍스트를 묻습니다.

대화 상자가 텍스트를 선택지로 받아들일 수 있는 동안에는 절대 텍스트를 입력하지 않습니다. 에이전트가 제때 준비되지
않거나 필드에 다른 내용이 표시되면 Switchboard는 중단하고 그 사실을 알려 줍니다. attach해서 확인하세요.

**파일 업로드하기.** 터미널에 드롭했거나, 클립보드에서 붙여넣었거나, `s`나 `switchboard type`로 입력하는
줄 안에 들어 있는, 존재하는 파일의 경로는 전송되기 전에 선택한 세션의 작업 디렉터리로 업로드되고, 텍스트 안의
경로는 업로드된 경로로 바뀝니다. `s`를 열지 않고 목록에 바로 드롭하면 아무것도 입력하거나 전송하지 않고 즉시
업로드합니다. 이미지뿐 아니라 어떤 파일에도 적용되며, 터미널이 어떤 식으로 인용부호를 붙이거나 이스케이프하든
상관없고, WSL 설치의 Windows 쪽에서 복사한 Windows 경로(클립보드에 보이는 그대로, 인용부호가 있든 없든:
`"C:\Users\...\x.png"`)에도 적용됩니다. 대상에 이미 있는 파일은 결코 덮어쓰지 않고, 이미 있는 이름에는
번호가 붙습니다. 이 기능이 적용될 때는 하단에 "drop/paste a path to upload"가 표시됩니다. 업로드는 항상
Switchboard 자신이 그 호스트에 맺은 연결을 통해 도달한 **원격** 세션에만 일어나며, 구성된 호스트를 선택했을
때의 일반적인 경우입니다. 로컬 세션은 이미 유효한 경로를 가지고 있으므로 그곳에는 아무것도 업로드되지 않고,
다른 머신에 직접 로그인해서 그곳에서 Switchboard를 시작해 도달하는 세션은 자신의 파일만 보이지, 여러분이
입력하거나 드롭한 머신의 파일은 보이지 않습니다. 업로드된 파일은 git 작업 디렉터리에 추적되지 않는 파일로
남으므로, 나중에 그곳에서 `git add -A` 같은 것을 실행하는 에이전트가 의도치 않게 커밋할 수 있습니다.
원격 호스트에서도 마찬가지로 유효한 경로—예를 들어 두 머신에 같은 위치로 클론된 같은 저장소—에도 이
규칙이 적용되어, 로컬 복사본이 그곳에 업로드되고 메시지는 이미 그곳에 있는 파일이 아니라 이 업로드된
파일을 가리키게 됩니다. `switchboard type --no-upload`는 어떤 경로도 바꾸지 않고 텍스트를 그대로
입력합니다.

`h`는 아래쪽 영역을 선택한 세션의 화면과 이력 사이에서 전환합니다. 이력은 `switchboard history`로도 출력할 수
있습니다.

```
14:02:11      working    1m32s  Read, Bash ×2, Edit
14:03:43      waiting      12s  Permission requested: Bash
14:03:55      working    2m10s  Bash, Edit
14:06:05      idle       4m06s+
```

각 줄은 한 상태에 머문 시간 구간이며, 시작 시각, 지속 시간(지속 중이면 `+`), 그리고 에이전트가 사용한 도구나
물어본 내용을 보여 줍니다. 이력은 훅과 `notify`가 보고하는 이벤트에서 만들어지므로, Esc로 중단한 경우처럼 훅
이벤트를 보내지 않는 변화는 포함되지 않습니다. 세션의 최근 이벤트 2000개를 다루며, 세션이 끝나면 이벤트 로그는
삭제됩니다.

세션 안의 프로그램은 마우스 추적을 켤 수 있습니다. screen은 이 설정을 세션에 보관하고, attach할 때마다
터미널에서 다시 켭니다. 프로그램이 이를 끄지 않고 종료되거나 비정상 종료되면, 그 뒤로는 마우스를 움직일 때마다
`35;28;55M` 같은 텍스트가 나타납니다. `M`은 프로그램에 아무것도 보내지 않고 외부에서 이를 끄며, 한 번 더
누르면 다시 켭니다. Claude Code는 마우스 추적을 스스로 켜고 실행되는 동안 계속 다시 켜며, screen 4는 그 마우스
보고를 이런 텍스트로 바꿉니다. 그래서 Switchboard가 시작하는 에이전트는 명령이나 `-e`가 변수를 직접 설정하지
않는 한 `CLAUDE_CODE_DISABLE_MOUSE=1`을 받습니다. 다른 방법으로 시작한 에이전트에서는 `M`으로 추적을 계속 꺼 둘
수 없습니다. `switchboard hooks install`이 `~/.claude/settings.json`에 이 변수를 설정하며([에이전트 설정](#에이전트-설정) 참고),
에이전트는 다시 시작해야 이를 적용합니다. `M`으로 이런 에이전트의 마우스를 끄면 상태 줄에 그 사실이 표시됩니다.

`n`과 `N`은 개요 화면을 시작한 디렉터리를 제안합니다. 다른 호스트에서는 그곳에서 선택한 에이전트의 상위 디렉터리나
홈 디렉터리를 제안합니다. `tab`은 셸과 마찬가지로 해당 호스트에서 디렉터리를 자동 완성합니다. 디렉터리만
제안되며, 이름이 점으로 시작하면 숨김 디렉터리도 제안되고, 여러 개가 일치하면 `tab`을 한 번 더 눌러 목록을
봅니다. 새 세션은 디렉터리와 그 안에서 실행되는 것을 따라 이름이 붙습니다. 에이전트는 명령의 프로그램 이름,
셸은 `sh`입니다. `~/src/billing.api`에서 `n`은 `billing-api-claude`를, `N`은 `billing-api-sh`를 시작합니다.
이미 사용 중인 이름에는 `billing-api-claude-2`처럼 번호가 붙습니다. 에이전트 세션은 해당 호스트의 로그인 셸을
통해 명령을 실행합니다. 이는 대화형 터미널의 `PATH`와 완전히 같지는 않습니다. 로그인 셸은 `~/.bashrc`가 아니라 `/etc/profile`과 `~/.profile`(또는 `~/.bash_profile`)을 읽습니다. 그래서 Switchboard는 자신의 `PATH`나 `npm`, `nvm` 같은 설치 도구가 프로그램을 두는 곳에서 에이전트를 찾으면 그 디렉터리를 추가합니다. 에이전트가 예를 들어 `/exit`로 종료되어도 세션은 함께 끝나지 않고 `Close this session? [y/N]`라고 묻습니다. `y`는 세션을 닫고, 그 밖의 입력은 `Enter`나 `Ctrl-C`를 포함해 같은 디렉터리의 로그인 셸로 세션을 열어 두며, 에이전트는 `exited`로 표시됩니다. 명령이 실패했다면 세션은 먼저 종료 상태를 보여 주므로, 문제를 바로 확인하고 고칠 수 있습니다. 예를 들어 설정에 절대 경로를 지정하거나(아래 참고) `~/.profile`이 `~/.bashrc`를 읽어 들이게 하면 됩니다. `switchboard new`와 `restore`도 같은 방식으로 세션을 시작합니다. 새 창은 screen이 detach 상태의 세션에 주는
80×24 대신 개요 화면이 실행 중인 터미널의 크기를 받으므로, 개요 화면에 전체가 표시되고 attach하면 터미널을 가득
채웁니다. `switchboard new`도 터미널에서 실행되면 같은 방식으로 동작합니다. 새 세션은 나타나자마자 선택됩니다. "agents only"(`a`)나 필터 때문에 가려질 경우, 개요는 이를 끄고 그 사실을
알려 줍니다.
`~`는 해당 호스트의 홈 디렉터리를 뜻합니다.

`n`이나 `N`이 디렉터리를 묻는 동안, 둘 다 설치되어 있으면 `up`과 `down`으로 tmux와 screen 중 하나를 고릅니다. 화살표로 바뀌는 부분은 색으로 표시됩니다.
처음에는 tmux이고, 이후에는 해당 호스트에서 마지막으로 쓴 쪽입니다. 디렉터리 다음에 `n`은 에이전트의 명령을 묻습니다. 여기서는 `up`과 `down`이 에이전트를 고르고,
`ctrl+r`은 명령을 새로 시작하기와 이전 대화 이어 가기 사이에서 바꿉니다(예: `claude`와 `claude --resume`). `enter`를 누르기 전에 줄을 편집해 플래그를 더하거나,
앞에 환경 변수를 붙일 수 있습니다. `esc`는 디렉터리로 돌아갑니다. 다음 에이전트는 마지막으로 고른 선택으로 시작하며, `ctrl+r`은 다시 꺼진 상태입니다.
다른 명령을 제안하려면 설정 파일에 하나를 지정하거나, 각자 고유한 플래그와 환경 변수를 가진 여러 프로필을 지정합니다.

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

그다음에는 해당 호스트에 설치된 다른 에이전트가 이어집니다: Codex, Gemini CLI, Qwen Code, GitHub Copilot CLI, opencode, aider.
직접 지정한 명령 중 같은 에이전트를 시작하는 것이 없으면 그 뒤에 표시됩니다. `ctrl+r`은 opencode를 제외한 모두에서 동작합니다. Codex는 `--no-daemon`과 함께 제안됩니다. 0.157 버전부터는 그러지 않으면
세션들이 백그라운드 서버 하나를 공유하고, 이 서버는 자신을 시작한 세션의 환경을 유지하기 때문입니다. 이 서버의 훅이 보고하는 내용은 어느 세션의 것인지
알 수 없으므로 Switchboard는 이를 무시하고 화면을 따릅니다. `--no-daemon`을 쓰면 그 세션에서는 `codex agents`와 원격 제어를 쓸 수 없습니다.

**프록시를 거치는 에이전트(proxied).** 이런 에이전트는 `ANTHROPIC_BASE_URL`이 설정된 Claude Code로, 요청을 다른
주소로 보냅니다. 보통은 컨텍스트를 줄이는 headroom 프록시입니다. `proxied = true`인 모든 프로필은 하나의 주소를 함께 사용합니다.

```toml
[start]
proxy = "http://127.0.0.1:8787"   # the default
```

프록시가 바뀌면 `n`이 명령을 묻는 동안 `ctrl+p`를 누르고 새 URL을 입력합니다. `enter`를 누르면 URL이 명령줄에
들어가고 설정 파일에 `proxy`로 저장되어 다음 에이전트에도 적용됩니다. 프록시를 쓰지 않던 명령도 이렇게 하면 프록시를
거치게 됩니다. `proxy`가 설정되어 있으면, 직접 지정한 명령이나 프로필이 없는 한 `n`은 프록시를 거치는 `claude`도 제안합니다. `env`에서 `ANTHROPIC_BASE_URL`을 설정한 프로필은 자체 주소를 유지하며, `ctrl+p`는
그 한 번의 시작에만 주소를 바꿉니다. 주소는 에이전트가 실행되는 호스트에서 사용되므로 `127.0.0.1`은 그 호스트를
뜻합니다. 이미 실행 중인 에이전트는 시작할 때의 주소를 유지합니다. 환경 변수는 `env`를 통해 명령에 전달되므로 모든
로그인 셸에서, 원격 호스트에서도 동작합니다.

**다른 머신의 프록시.** `proxy`가 `127.0.0.1`이나 `localhost` 같은 루프백 주소가 아니면, 토큰을 사용하는
[headroom](https://github.com/headroomlabs-ai/headroom) 프록시로 간주합니다(서버의 `HEADROOM_PROXY_TOKEN`).
에이전트를 실행하는 모든 머신의 `~/.config/headroom/proxy-token`에 같은 토큰을 본인만 읽을 수 있게 저장합니다.

```sh
mkdir -p ~/.config/headroom
(umask 077; cat > ~/.config/headroom/proxy-token)   # paste the token, enter, Ctrl-D
```

그러면 Switchboard는 에이전트마다 루프백 인터페이스에 작은 릴레이를 함께 시작하며, 릴레이는 에이전트가 실행되는
동안에만 동작합니다. 릴레이는 에이전트와 headroom MCP 서버의 요청에 토큰을 추가하므로 토큰은 명령줄, 에이전트의
환경, Switchboard의 파일에 절대 나타나지 않습니다. 토큰 파일이 없으면 에이전트가 시작되지 않으며, headroom처럼
응답하지 않는 주소에는 토큰을 보내지 않습니다. `http://`를 쓰면 토큰과 에이전트의 로그인 정보가 암호화되지 않은 채
네트워크를 지나갑니다. 신뢰하는 네트워크에서만 사용하고, 그렇지 않으면 `https://`나 WireGuard 같은 VPN을 사용하세요.
DeepSeek이나 게이트웨이 같은 다른 서비스에는 `proxied` 대신 프로필의 `env`에 `ANTHROPIC_BASE_URL`을 설정합니다.
그런 서비스에는 토큰을 보내지 않습니다.

**Codex와 다른 프록시.** 각 에이전트는 자신이 읽는 변수로 주소를 받습니다. Claude Code는 `ANTHROPIC_BASE_URL`, Codex와 Qwen Code는
`/v1`이 붙은 `OPENAI_BASE_URL`, Gemini CLI는 `GOOGLE_GEMINI_BASE_URL`입니다. `proxy`나 `codex_proxy`가 설정되면 `n`은 프록시를 거치는 Codex도
제안하며, 그 줄에서 `ctrl+p`를 누르면 Codex의 주소만 바뀝니다. 다른 프록시나 게이트웨이도 쓸 수 있으며, 토큰을 고유한 헤더로 받는 경우도 마찬가지입니다.

```toml
[start]
proxy = "https://gateway.example.org"
codex_proxy = "https://gateway.example.org/openai/v1"    # default: proxy with /v1
proxy_token_header = "x-litellm-api-key"                 # default: the one of headroom
proxy_token_file = "~/.config/switchboard/proxy-token"   # default: ~/.config/headroom/proxy-token
```

`proxy_token_header`를 설정하면 Switchboard는 그곳에서 headroom이 응답하는지 확인하지 않고 지정한 주소로 토큰을 보내며, 이 머신에서도 그렇습니다. Codex 자체는
`OPENAI_BASE_URL`을 무시하므로, Switchboard가 명령줄에서 이 변수를 읽어 Codex 프로필로 전달하고 세션이 끝나면 그 프로필을 지웁니다(Codex 0.134 이상). 이런 세션에서
바꾼 내용(예: 모델)은 시작할 때 쓴 프로필이나 `~/.codex/switchboard.config.toml`에 남습니다. Codex의 로그인 정보가 그 주소로 전송되므로 신뢰하는 프록시만 사용하세요.
여러 서비스를 지원하는 aider, opencode, GitHub Copilot CLI는 프로필의 `env`에 각자의 변수를 설정합니다. Gemini CLI는 Google 로그인이 아니라 API 키를 쓸 때만 이 주소를 따르며, Qwen Code에서는 `/auth`로 저장한 설정이 변수보다 우선합니다. 토큰 설정은 에이전트가 실행되는
머신에서 읽으며, 토큰 하나가 두 주소에 모두 쓰입니다. Codex 설정에 공급자로 등록된 게이트웨이는 여기서 설정할 것이
없습니다. `codex --profile NAME`으로 시작하면 됩니다.

**색상.** screen의 hardcopy에는 텍스트만 담깁니다. 화면을 색상과 함께 보여 주기 위해 Switchboard는 잠시
보이지 않는 디스플레이를 세션에 attach합니다. screen이 그 디스플레이에 창을 그리면 Switchboard가 이를 기록하고,
다시 detach한 뒤 결과를 보여 줍니다. 디스플레이는 창과 정확히 같은 크기를 받으므로 에이전트는 크기 변화를 겪지
않으며, 세션은 아주 짧은 순간만 attach된 상태로 표시됩니다. 이것이 동작하지 않으면 개요 화면은 텍스트만
보여 줍니다. 끄려면 다음과 같이 설정합니다.

```toml
[overview]
colors = false
```

ssh로 접속할 때는 `ssh -t host switchboard`로 개요 화면을 시작하세요. 터미널이 없으면 오류와 함께 종료됩니다.
ssh에 전달한 명령은 대화형 셸 설정 없이 실행되므로, 별칭이 적용되지 않으며 바이너리가 비대화형 셸의 `PATH`에
있어야 합니다. 그렇지 않으면 전체 경로로 호출하세요.

### Git

세션의 디렉터리가 git 저장소 안에 있으면 `GIT` 열에 `feature/rounding ↑2 ~3 !1` 같은 상태가 표시됩니다.

| 표시 | 의미 |
|---|---|
| 브랜치 | 체크아웃된 브랜치, HEAD가 분리된 경우에는 `@`와 커밋 |
| `↑2` `↓1` | 업스트림 브랜치보다 앞선 커밋 수와 뒤처진 커밋 수 |
| `+1` `~3` `=1` `?2` | 스테이징된, 수정된, 병합되지 않은, 추적되지 않는 경로 수 |
| `!1` | 같은 저장소의 다른 클론에 있는 에이전트도 변경한 파일 |
| `git?` | git이 2초 안에 응답하지 않음 |

디렉터리는 에이전트가 훅으로 보고한 디렉터리이며, 없으면 Switchboard가 그 세션에서 마지막으로 본 디렉터리입니다.
선택한 세션의 제목 줄에는 상대 에이전트와 파일이 표시되며(예: `! Money.java also changed in payment-gateway`),
업스트림이 `origin`의 같은 이름 브랜치가 아닐 때는 업스트림도 표시됩니다. 변경된 파일은 업스트림과 다른
파일입니다. 커밋하지 않은 파일과 아직 push하지 않은 커밋에 있는 파일이 해당합니다. 클론은 `origin` URL이 같으면
(ssh용으로 쓰였든 https용으로 쓰였든) 같은 저장소로 간주하며, `origin`이 없으면 같은 머신에 있는 한 저장소의
워크트리만 해당합니다. 같은 작업 트리에 있는 두 에이전트는 어차피 변경 사항을 공유하므로 비교하지 않습니다.

Switchboard는 디렉터리마다 최대 10초에 한 번만 git을 읽고, fetch하지 않으며, 인덱스 잠금도 잡지 않으므로
에이전트의 작업을 방해하지 않습니다. 터미널이 너무 좁으면 이 열은 생략됩니다. `switchboard list`도 같은 상태를
`GIT` 열에 표시하고, `list --json`에는 전체 내용이 포함됩니다. 게스트에게는 브랜치와 개수는 보이지만, 어떤
파일이 변경되었는지나 저장소가 어디에 있는지는 보이지 않습니다.

## 명령어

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

`SESSION`은 전체 screen ID(`12345.name`), PID, 또는 고유한 세션 이름입니다. 설정된 호스트의 세션이라면 앞에
호스트 이름을 붙입니다: `HOST:SESSION`. `peek`, `type`, `answer`는 `-w`를 지정하지 않으면 에이전트가 보고한
창을 사용합니다.

선택지 없이 `answer`를 실행하면 대화 상자의 질문과 선택지를 출력합니다. 선택지를 지정하면 대소문자와 관계없이
정확히 그 레이블을 가진 선택지를 골라, Enter 없이 해당 숫자를 보냅니다. 숫자는 받지 않습니다. 에이전트는
숫자에 즉시 반응하며, 숫자는 대화 상자마다 다르기 때문입니다. 제시되지 않은 레이블이면 아무것도 보내지 않습니다.
선택지는 그 순간 열려 있는 대화 상자로 전달되며, 이는 목록에서 본 것보다 새로운 대화 상자일 수 있습니다. 출력에
그 질문이 표시됩니다. `--text`는 개요 화면의 `t`처럼 텍스트를 덧붙입니다. 예:
`switchboard answer api No --text "Run the tests first"`.

`list`는 주의가 필요한 세션을 먼저 정렬합니다. 에이전트의 상태는 다음 중 하나입니다.

| 상태 | 의미 |
|---|---|
| `waiting` | 에이전트가 입력이나 권한 결정을 필요로 합니다. |
| `working` | 에이전트가 작업 중입니다. |
| `idle` | 에이전트가 자기 차례를 마쳤습니다. |
| `exited` | 에이전트 세션이 종료되었습니다. |
| `unknown` | 세션이 에이전트로 표시되어 있지만 아직 아무것도 보고되지 않았거나, 에이전트의 메뉴 중 하나가 열려 있습니다. |

스크립트가 각 경우를 구분할 수 있도록 명령은 다음 종료 상태 중 하나로 끝납니다:

| 상태 | 의미 |
|---|---|
| `0` | 모두 성공했습니다. |
| `1` | 명령이 실패했습니다. |
| `2` | 인수나 플래그가 잘못되었습니다. |
| `3` | 호스트에 연결할 수 없습니다. |
| `4` | 작업의 일부는 완료되었고 나머지는 실패했습니다. 자세한 내용은 stderr의 메시지를 참고하세요. 예를 들어 `list --all`이 응답한 호스트만 출력했거나 `tell --team`이 일부 구성원에게만 전달된 경우입니다. |

에이전트가 호출하는 명령인 `hook`, `statusline`, `mcp`는 고유한 종료 상태를 유지합니다. 에이전트가 그중 일부를
결정으로 해석하기 때문입니다.

## 에이전트 상태

Switchboard는 세 가지 출처를 결합합니다. 에이전트가 이벤트마다 실행하는 훅, `switchboard notify`로 보낸 메시지,
그리고 각 세션의 보이는 화면입니다.

### 훅

각 훅은 `switchboard hook`을 호출하며, 이 명령은 자신이 실행되는 tmux pane이나 screen 세션(`$TMUX`와 `$TMUX_PANE`, 또는 `$STY`와 `$WINDOW`에서 얻음)에 대한 이벤트를 저장합니다. 훅은
[해당 세션이 속한 팀의 지침](#팀-지침)만 출력하고, 항상 상태 0으로 종료하며, tmux나 screen을 기다리지 않으므로 에이전트를 막거나 느리게 만들 수 없습니다. 문제는 상태
디렉터리(`$XDG_STATE_HOME/switchboard`, 기본값 `~/.local/state/switchboard`)의 `hook.log`에 기록됩니다.

훅은 Claude Code, Codex, Gemini CLI, Qwen Code, GitHub Copilot CLI용으로 제공되며, aider는 알림 명령으로
보고합니다 ([다른 에이전트](#다른-에이전트) 참고). Claude Code의 경우 에이전트가 실행되는 모든 머신에서 다음을 실행하세요.

```sh
switchboard hooks install
```

이 명령은 무엇을 변경할지 보여 주고, 확인을 요청하고, 백업을 만든 뒤, 훅을 사용자 설정(`~/.claude/settings.json`
또는 `$CLAUDE_CONFIG_DIR/settings.json`)에 병합합니다. 기존 훅과 설정은 그대로 유지되며, 다시 실행하면 중복을
추가하는 대신 이전 Switchboard 항목을 교체합니다. 확인을 묻는 동안 설정이 바뀌면(예: 에이전트가 설정을 기록한
경우) 아무것도 쓰지 않고 다시 실행하라고 안내합니다. `--command`는 다른 훅 명령을 지정합니다. 이후 실행에서
항목을 인식할 수 있도록, 이 명령은 `switchboard` 또는 `swb`를 인수 `hook`과 함께 실행해야 합니다. 아무것도
변경하지 않고 설정을 보려면 `switchboard hooks print`를, 제거하려면 `switchboard hooks
uninstall`을 사용하세요. 실행 중인 에이전트는 보통 변경 사항을 스스로 반영합니다. 그렇지 않으면 다시 시작하세요.

### 다른 에이전트

`--agent`는 `hooks print`, `hooks install`, `hooks uninstall`에 사용할 다른 에이전트를 선택합니다.

| 에이전트 | 명령 | 훅 위치 | 보고하는 내용 |
|---|---|---|---|
| Codex | `switchboard hooks install --agent codex` | `~/.codex/hooks.json`(또는 `$CODEX_HOME/hooks.json`) | 작업 중, 승인 대기, 차례 종료나 중단 후 유휴, 종료 |
| Gemini CLI | `switchboard hooks install --agent gemini` | `~/.gemini/settings.json` | 작업 중, 승인 대기(`ToolPermission` 알림), 차례 종료 후 유휴, 종료 |
| Qwen Code | `switchboard hooks install --agent qwen` | `~/.qwen/settings.json` | 작업 중, 승인 대기, 차례 종료 후 유휴, 종료, 오류 |
| GitHub Copilot CLI | `switchboard hooks install --agent copilot` | 별도 파일 `~/.copilot/hooks/switchboard.json`(또는 `$COPILOT_HOME` 아래) | 작업 중, 승인 대기, 차례 종료 후 유휴, 종료, 오류 |
| aider | `switchboard hooks print --agent aider` | `~/.aider.conf.yml`에 직접 추가하는 두 줄 | 입력을 기다릴 때 유휴 |

Codex는 새로 추가되거나 바뀐 훅을 신뢰한 뒤에만 실행합니다. 다음 시작 때 물어보며, Codex에서 `/hooks`를 열어도 됩니다. `hooks install`이 훅을 바꾼 경우(예: Switchboard를
업데이트한 뒤)에도 다시 필요합니다. 훅은 `n`이 시작하는 것처럼 `--no-daemon`으로 실행되는 세션에서만 보고합니다. 직접 시작할 때도 그렇게 하려면 Codex의 모든 세션을 끝내고
`codex features disable daemon_auto_start && codex app-server daemon stop`을 실행합니다. 다른 에이전트가 시작한 에이전트(예: `codex exec`)는 그 에이전트의 세션을 대신해 보고하지 않습니다.
프록시를 거치는 세션에서 준 신뢰는 그런 세션에만 적용되고, 다른 세션에서 준 신뢰는 모든 세션에 적용됩니다. Codex는 훅을 `$SHELL -lc`로 실행하므로, 로그인 프로필은 아무것도 출력하지
않아야 하며 빨리 시작되어야 합니다. aider에는 훅이 없고 입력을 기다릴 때 실행하는 명령만 있으므로, Switchboard는 aider가 유휴 상태라는 것만 알 수 있습니다.
aider가 작업 중이거나 확인을 요청하는 것은 보지 못합니다. Codex는 사용량 한도도 보고합니다 ([사용량 한도](#사용량-한도) 참고). 화면에서 상태를 감지하고 레이블로
대화 상자에 응답하는 기능은 Claude Code와 Codex에서 동작합니다. 다른 에이전트에서는 attach하거나 `type`을 사용하세요. Codex는 0.180 버전을 실제로
실행한 상태에서 시험했습니다. Gemini CLI, Qwen Code, GitHub Copilot CLI, aider와의 연동은 각 도구의 문서를 따랐으며, 아직 각각을 실제로
실행한 상태에서 시험해 보지는 않았습니다.

Claude Code를 통해 다른 모델을 실행하는 에이전트에는 따로 필요한 것이 없습니다. 예를 들어 DeepSeek은
`ANTHROPIC_BASE_URL`과 `ANTHROPIC_AUTH_TOKEN`을 설정해 Claude Code에서 자사 모델을 실행하는 방법을 문서로
제공합니다. 그렇게 시작한 에이전트는 Claude Code이므로 다른 경우와 마찬가지로 훅을 통해 보고합니다. 이 변수들은
모든 세션을 바꾸게 되는 사용자 설정에 넣지 말고, `-e`로 해당 세션 하나에만 전달하세요.

```sh
switchboard new ds -C ~/src/api -e ANTHROPIC_BASE_URL=https://api.deepseek.com/anthropic \
  -e ANTHROPIC_AUTH_TOKEN="$DEEPSEEK_API_KEY" -- claude
```

이런 세션에는 사용량 한도가 표시되지 않습니다. Claude Code는 구독 계정에 대해서만 한도를 보고하기 때문입니다.

### 사용량 한도

`hooks install`은 `switchboard statusline`을 에이전트의 상태 줄 명령으로도 설정합니다. 에이전트는 상태 줄을
다시 그릴 때마다 이 명령을 실행하고, 계정 사용량 한도의 사용률을 전달합니다. 5시간 창과 주간 창의 사용률(퍼센트)과
각각이 초기화되는 시각입니다. Switchboard는 이를 세션에 대해 저장하고, 개요 화면은 세션 보기의 제목 줄에
다섯 칸 너비의 막대와 그 뒤의 퍼센트로 표시합니다. 예:
`· 5h ██▏   42% · 7d ████▏ 83%`. 꽉 찬 블록 하나는 20 %를 나타내며, 부분 블록은 나머지를 한 칸의 8분의 1 단위로
내림하여 보여 주므로, 막대가 실제 사용량보다 많이 표시되는 일은 없습니다. 80 %부터 막대는 주황색, 90 %부터는
빨간색으로 표시됩니다. 에이전트가 보고한 이후 초기화된 창은 표시하지 않습니다.

이미 상태 줄 명령을 사용하고 있다면 그 명령은 계속 실행됩니다. Switchboard가 같은 입력으로 그 명령을 실행하고 출력을
그대로 전달하며, `hooks uninstall`은 원래대로 되돌립니다. 상태 줄 명령이 없었다면 에이전트의 상태 줄은 비어
있습니다.

에이전트는 API 키가 아닌 구독 계정에 대해서만, 그리고 세션에서 첫 응답을 한 뒤에만 한도를 보고합니다. 프로젝트
자체 설정에 있는 `statusLine`은 `hooks install`이 변경하는 사용자 설정보다 우선합니다.

한도는 세션이 아니라 계정에 속합니다. Switchboard는 각 계정의 최신 보고를 상태 디렉터리의 `accounts/`에 보관하며,
그 계정의 모든 세션이 이를 표시합니다. 몇 시간째 유휴 상태인 세션도 마찬가지입니다. 계정은 호스트에서 에이전트의
설정 디렉터리, 즉 `$CLAUDE_CONFIG_DIR` 또는 `~/.claude`를 뜻합니다. 에이전트는 자신의 요청을 통해서만 새 값을
알게 되므로, Switchboard는 값을 따로 요청하지 않으며 토큰도 사용하지 않습니다. 계정의 어떤 세션도 10분 넘게
작업하지 않았다면, 제목 줄에 `· 2h old`처럼 값이 얼마나 오래되었는지 표시됩니다.

Codex에는 상태 줄 명령이 없지만, 응답할 때마다 계정의 한도를 세션 로그에 기록합니다. Codex 훅은 그 로그의 끝을
읽어 계정 `$CODEX_HOME` 또는 `~/.codex`에 대해 저장합니다. 그 밖의 에이전트나 스크립트는 `notify`로 한도를
보고합니다.

```sh
switchboard notify --account myagent --limit 5h=42 --limit 7d=83@1764500000
```

`--limit`은 창, 퍼센트, 그리고 선택적으로 Unix 시간이나 RFC 3339 형식의 초기화 시각을 받습니다.
`--account`가 없으면 한도는 해당 세션에만 적용됩니다.

### notify

다른 에이전트와 스크립트는 자신의 pane이나 세션 안에서 `switchboard notify`를 실행해 상태를 보고합니다.

```sh
switchboard notify --status waiting "Need a decision on the schema"
switchboard notify --status idle "Build finished"
```

### 화면에서 읽는 상태

`list`와 개요 화면은 모든 세션의 보이는 화면도 읽어 Claude Code와 Codex의 화면을 인식합니다. 작업 중(하단에 Esc로
중단할 수 있다는 안내가 표시됨), 대기 중(권한, 질문, 신뢰 대화 상자), 유휴(입력 줄)입니다. 대기 중인
에이전트의 경우 대화 상자의 질문이 메시지가 됩니다.

이 방식은 훅이 보고할 수 없는 경우를 보완합니다. Esc로 중단하거나 권한을 거부한 뒤에는 에이전트가 더 이상
이벤트를 보내지 않지만, 화면에는 다시 입력 줄이 표시됩니다. 또한 훅이 없고 `switchboard new`로 시작하지 않은
세션에서도 에이전트를 찾아냅니다. `/config`나 `/model`처럼 에이전트의 메뉴가 열려 있는 동안에는 상태가
unknown입니다. 이런 메뉴는 에이전트가 작업하는 도중에도 열 수 있기 때문입니다.

5초가 지나지 않은 훅 이벤트는 화면보다 우선합니다. 화면은 실제보다 늦게 반영되기 때문입니다. 그 이후에는 인식된
화면이 우선합니다. 화면을 인식하지 못하면 훅과 `notify`에서 온 상태가 유지됩니다. 인식에는 하단 줄의 일반
텍스트만 사용하며, Claude Code 2.1과 Codex 0.180에서 테스트되었습니다. 다른 버전에서는 조정이 필요할 수 있습니다.

## 재시작 후 복원

tmux와 screen의 세션은 머신이 재시작되면 끝나며, tmux의 세션은 그 서버가 끝날 때도 끝납니다. Switchboard는 각 호스트의 tmux 에이전트와 모든 screen 세션을 나열할 때마다 기억해 둡니다. 개요
화면에서, `list`로, 또는 다른 머신의 개요 화면을 위해 나열할 때입니다. 에이전트의 훅도 그 항목을 최신 상태로
유지합니다. Switchboard는 세션마다 이름, 디렉터리, 그리고 메인 창에서 실행되는 것을 세션의 프로세스에서 읽어
보관합니다. 그곳에서 직접 실행되는 명령이거나, 창의 셸에서 포그라운드로 실행 중인 작업입니다. Switchboard가
시작한 세션이든 직접 시작한 세션이든 똑같이 동작합니다.

Switchboard가 그 이후 머신이나 tmux 서버가 재시작되었음을 알아차리면, 사라진 세션은 복원할 수 있는 상태가 됩니다. 머신이 계속
실행되는 동안 끝난 세션은 의도적으로 종료된 것으로 보고 잊으며, 같은 이름이 다시 실행 중인 세션은 돌아온 것으로
봅니다. `pts-0.host`처럼 screen이 기본으로 붙이는 이름은 세지 않습니다. 그 터미널의 다음 screen이 같은 이름을
받기 때문입니다. 그러면 개요 화면의 키 도움말에 `R restore N`이 나타나며, 명령줄에서는 `switchboard restore`가
같은 일을 합니다.

```sh
switchboard restore -n                 # show what would be started
switchboard restore                    # start all of them
switchboard restore api-claude         # start one
switchboard restore --all              # on this machine and all configured hosts
switchboard restore --forget           # forget them instead
```

각 세션은 예전 이름과 디렉터리를 그대로 받고, tmux의 에이전트는 예전 tmux 세션도 받습니다. `pts-0.host`처럼 screen이 새 세션에 받아들이지 않는 이름은
점이 바뀝니다: `pts-0-host`. 에이전트가 없는 세션이 먼저 시작되므로, 에이전트가 사용하는 프록시나 서버가
에이전트보다 먼저 실행됩니다.

- 에이전트는 대화를 이어 갑니다. Claude Code는 훅이 보고한 세션 ID와 함께 `--resume`으로, 세션 ID가 없으면
  `--continue`로 시작합니다. Codex는 세션 ID와 함께 `codex resume`으로, 또는 `codex resume --last`로
  시작하며, 디렉터리에 대해 묻지 않도록 `-C .`도 붙입니다. Qwen Code는 Claude Code와 같은 방식으로,
  GitHub Copilot CLI는 세션 ID와 함께 `--resume=`으로, 또는 `--continue`로 시작합니다. 에이전트를 시작할 때 준 프롬프트는 빼므로, 첫 작업을 다시 받지 않습니다. 그 밖의 에이전트는 원래
  명령 그대로 시작합니다.
- 그 밖의 세션은 로그인 셸을 받고, 그 안에서 실행되던 명령이 Enter와 함께 입력됩니다. 그래서 명령은 이전처럼
  실행되고, 명령이 끝나도 셸은 남습니다. 셸만 실행하던 세션은 셸을 받습니다. 예전 디렉터리가 없어졌으면 세션은
  홈 디렉터리에서 시작하고, 명령은 먼저 확인할 수 있도록 Enter 없이 입력됩니다. macOS처럼 `/proc`이 없는
  곳에서도 마찬가지입니다. `ps`는 명령의 인수를 따옴표 없이 보여 주므로, 그 줄이 실제로 실행된 줄과 다를 수
  있습니다.

개요 화면이나 `new`로 시작한 에이전트는 환경 변수를 포함해 시작할 때와 정확히 같은 명령줄로 다시 시작됩니다.
다른 방식으로 시작한 세션의 경우 Switchboard는 프로세스의 명령줄만 볼 수 있으며, 명령 앞에 설정한 변수는 그
일부가 아닙니다.

### 에이전트 다시 시작

에이전트나 Switchboard를 업데이트해도 실행 중인 에이전트는 이전 버전을 계속 씁니다. 개요의 `x`와 `switchboard restart`는 그 자리에서 다시
시작합니다:

```sh
switchboard restart api-claude       # ends the agent and starts it again, after asking
switchboard restart --all -n         # show for every agent how it would be started
switchboard restart --all            # every idle agent of this machine, one after the other
switchboard restart --on agents      # every idle agent of a configured host
```

에이전트는 세션, 팀, 메시지를 유지하고 현재 대화를 이어 갑니다. 직접 시작한 경우에도 시작할 때의 인수, 환경 변수, 프록시, 디렉터리를 그대로 받으며, Claude Code는
표시된 권한 모드도 유지합니다. 모델이나 Codex의 권한처럼 에이전트 안에서만 설정한 것은 기본값으로 돌아갈 수 있습니다.

작업 중이거나, 답을 기다리거나, 백그라운드에서 무언가를 실행하거나, 입력 줄에 보내지 않은 텍스트가 있는 에이전트는 건드리지 않습니다. `--force`를 쓰면 이들도 다시
시작합니다. Switchboard를 호출한 에이전트, 대화를 알 수 없는 에이전트, 셸 없이 실행되어 세션이 닫힐 에이전트는 다시 시작하지 않습니다. macOS와 BSD에서는
Switchboard가 시작한 에이전트만 가능합니다. 나머지가 어떻게 시작되었는지 시스템이 알려 주지 않기 때문입니다.

Claude Code의 대화를 백그라운드로 보냈다면 세션의 에이전트에는 아직 그 대화의 이전 상태가 남아 있습니다.
백그라운드 작업이 실행되는 동안에는 `--force`를 붙여도 다시 시작하지 않습니다. 표시되는 `claude stop`
명령으로 작업을 끝내면 다시 시작할 때 더 최근의 대화를 이어 갑니다.

## 알림

Switchboard는 에이전트가 여러분을 기다리기 시작하거나 차례를 마쳤을 때 알려 줄 수 있습니다.
`~/.config/switchboard/config.toml`의 `[notify]` 섹션에서 설정하기 전까지는 아무 알림도
보내지 않습니다.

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

- **알림이 오는 곳.** ntfy, `desktop`, `command`는 에이전트가 실행되는 머신의 훅이 보내므로, 그 머신에서
  설정하세요. 개요 화면이 열려 있든 아니든 동작합니다. `bell`은 개요 화면에 속하며, 개요 화면이 보여 주는 모든
  호스트의 에이전트에 대해 울립니다.
- **지연.** 지연 시간이 지난 뒤에도 에이전트가 여전히 대기 중이거나 완료 상태일 때만 알림을 보냅니다. 바로
  응답한 대화 상자나, 끝나자마자 다음 프롬프트를 입력한 차례에는 알림이 가지 않습니다. 대화 상자에서 Esc를
  누르면 훅 이벤트가 전송되지 않으므로, Switchboard는 보내기 전에 화면도 읽습니다. 벨은 즉시 울립니다.
- **에이전트가 완료되었을 때.** "done"은 에이전트가 훅이나 `switchboard notify --status idle`로 차례가
  끝났음을 보고했다는 뜻입니다. `switchboard notify --status waiting`도 알림을 보냅니다.
- **ntfy**는 어디서든 알림을 받을 수 있는 방법입니다. 아무도 추측할 수 없는 토픽 이름을 정해 ntfy 앱이나 웹
  페이지에서 구독하고, 그 URL을 `ntfy`에 넣으세요. 직접 운영하는 서버도 똑같이 동작합니다.
- **command**는 알림 내용을 환경 변수로 받습니다: `SWITCHBOARD_KIND`(`waiting` 또는 `done`),
  `SWITCHBOARD_TITLE`, `SWITCHBOARD_MESSAGE`, `SWITCHBOARD_SESSION`, `SWITCHBOARD_HOST`,
  `SWITCHBOARD_DIR`.
- `switchboard notifications test`는 모든 채널로 테스트 알림을 보내고 실패한 것을 보고합니다.
  실제 알림에서 생긴 문제는 상태 디렉터리의 `hook.log`에 기록됩니다.

WSL에서는 알림 서비스가 없으므로 `desktop`이 동작하지 않습니다. 그곳에서는 ntfy를 사용하세요. 이전 버전의
Switchboard는 알지 못하는 설정이 있는 설정 파일을 거부하므로, 머신의 설정에 `[notify]`를 추가하기 전에 그
머신의 Switchboard를 먼저 업데이트하세요.

## 여러 호스트

Switchboard는 ssh로 접속할 수 있는 다른 머신의 세션도 보여 주고 제어할 수 있습니다. 그런 머신을
`~/.config/switchboard/config.toml`(또는 `$XDG_CONFIG_HOME/switchboard/config.toml`)에 나열하세요.

```toml
[[host]]
name = "agents"                     # name in switchboard, as in agents:SESSION
ssh = "agents.example.org"          # host alias for ssh, e.g. "pi@192.168.1.50"; defaults to name
binary = "~/.local/bin/switchboard" # switchboard on that machine; defaults to switchboard
```

호스트를 설정하는 가장 빠른 방법은 여러분의 머신에서 명령 하나를 실행하는 것입니다.

```sh
switchboard host install agents
```

이 명령은 ssh로 `uname -sm`을 실행해 호스트의 플랫폼을 읽습니다. 여러분의 플랫폼과 같으면 여러분의 Switchboard를
그곳에 복사하고, 다르면 해당 플랫폼용으로 같은 버전의 릴리스를 내려받아 릴리스의 체크섬과 대조해 검증합니다.
바이너리는 호스트의 `binary` 경로나 `~/.local/bin/switchboard`에 설치됩니다. 그다음 그곳에서
`switchboard hooks install`을 실행하며, 이 명령은 무엇이든 변경하기 전에 확인을 요청합니다(`--yes`는 질문을
건너뛰고, `--no-hooks`는 훅 설치를 건너뜁니다). 호스트는 아직 설정에 없는 임의의 ssh 호스트 별칭이어도 됩니다.
그 경우 Switchboard가 추가할 줄을 보여 줍니다. 릴리스가 아닌 빌드는 플랫폼이 같은 호스트에만 복사할 수 있습니다.

대신 직접 호스트를 설정하려면 다음과 같이 합니다.

1. 여러분의 머신과 같은 버전의 Switchboard를 설치합니다. 양쪽 모두 같은 프로토콜을 사용하는지 확인하고, 그렇지
   않으면 알려 줍니다. apt, dnf, Homebrew가 있는 호스트에서는 [패키지](#패키지-관리자)가 가장 쉬운 방법이며,
   패키지 관리자가 최신 상태로 유지해 줍니다.
2. 그곳의 비대화형 셸 `PATH`에 `switchboard`가 없다면 `binary`를 그 경로로 설정합니다. ssh로 실행한 명령은
   대화형 셸 설정을 읽지 않으므로 `~/.local/bin`이나
   `~/go/bin`이 빠져 있는 경우가 많습니다. 패키지는 `/usr/bin`에 설치하며, 이 경로는
   항상 포함되어 있습니다.
3. 그 호스트의 에이전트가 상태를 보고하도록 그곳에서 `switchboard hooks install`을 실행합니다.

그런 다음 `switchboard host check`로 설정을 확인하세요. 개요 화면은 모든 호스트의 세션을 함께 보여 줍니다.
명령줄에서는 `list --all`이 같은 일을 하고, `list --on NAME`은 호스트 하나만 보여 줍니다.
그곳에서 Switchboard가 여러분의 머신과 다른 사용자로 실행되면, 누구의 세션인지 분명히 알 수 있도록 개요 화면은
그 세션을 `user@host:SESSION` 형식으로, 예를 들어 `deploy@ci:4711.api-claude`처럼 표시합니다. 이는 표시
방식일 뿐이며, 지정할 때는 전과 같이 `ci:4711.api-claude`를 사용합니다.

Switchboard는 호스트 별칭만 넘겨 시스템 `ssh`를 실행하므로, `~/.ssh/config`의 사용자, 포트, 키, 점프 호스트 설정이 그대로 적용됩니다. 개요 화면이
실행되는 동안 호스트마다 ssh 연결 하나가 열려 있습니다. Switchboard는 그곳에서 `switchboard serve --stdio`를 시작하고 그 연결로 JSON을
주고받습니다. 네트워크 포트에서 대기하지 않습니다. 그렇게 하는 것은 [게스트용 SSH 서버](#게스트)뿐이며, 그것도 직접 시작했을 때만입니다. 원격 세션에 attach하면
`ssh -t HOST`를 통해 그곳에서 `tmux attach`나 `screen -x`를 실행하며 그 연결을 함께 사용합니다. ssh는 마지막 사용 후 10분 동안 연결을 열어 둡니다.
접속할 수 없는 호스트는 offline으로 표시되고 30초 후 다시 시도하며, 다른 호스트는 그로 인해 지연되지 않습니다.

## 서로 대화하는 에이전트

세션의 에이전트들은 각자 따로 일하는 대신 함께 일할 수 있습니다. 백엔드 에이전트는 프론트엔드 에이전트에게 새
엔드포인트가 준비되었다고 알리며 API 명세를 함께 보냅니다. 조율 역할의 에이전트는 작업을 나눠 주고, 다른
에이전트들을 기다렸다가 결과를 모읍니다. 질문에 막힌 에이전트는 그 코드를 작성한 에이전트에게 물어봅니다.
Switchboard는 이들을 연결하고, 메시지를 받을 에이전트를 깨우며, 이 모든 것을 여러분의 통제 아래 둡니다.

```sh
switchboard team create shop api-gateway web-shop  # these two may see each other and talk
switchboard hooks install                          # agents report, and idle ones can be woken
switchboard mcp install                            # agents get the tools to talk
```

그런 다음 그중 하나에게 예를 들어 이렇게 말합니다: "주문 엔드포인트가 동작하면 web-shop의 에이전트에게 호출
방법을 알려 줘." 에이전트는 Switchboard의 도구를 사용해 동료를 찾고 메시지를 보냅니다. web-shop의 에이전트는
유휴 상태이므로 Switchboard가 깨웁니다. 그 에이전트는 메시지를 읽고 작업한 뒤 답하고, 이번에는 첫 번째
에이전트가 깨어납니다. 개요 화면에서 `m`을 누르면 선택한 세션의 대화가 표시됩니다.

```
── 52310.web-shop · messages (m: screen) ───────────────────────────────────────
14:02:11  api-gateway → web-shop: POST /orders works on :8080, spec attached (1 file)
14:02:12  web-shop was woken (1 unread)
14:02:13  web-shop read 1 message
14:05:40  web-shop → api-gateway: The checkout page calls it now; please add CORS for :3000.
```

### 팀

팀을 설정하기 전까지는 아무것도 공유되지 않습니다. 멤버는 PID를 뺀 세션 이름이거나 `'api-*'` 같은 패턴이므로,
팀은 나중에 그 이름으로 시작하는 세션도 포함합니다.

| 팀 설정 | 멤버가 할 수 있는 일 |
|---|---|
| `--allow see` | 서로의 상태를 보고, 서로의 화면과 이력을 읽습니다 |
| `--allow talk`(기본값) | 추가로 서로 메시지와 파일을 보냅니다 |
| `--no-wake` | 메시지가 받는 쪽을 깨우지 않고, 받는 쪽이 확인할 때까지 기다립니다 |

```sh
switchboard team                                   # list the teams
switchboard team create watchers 'api-*' monitor --allow see
switchboard team add checkout --to shop            # one more member
switchboard team remove checkout --from shop       # and out again
switchboard team rename shop store                 # keeps members, settings, instructions and color
switchboard team delete store                      # the whole team, with its instructions
```

팀은 `~/.config/switchboard/teams.toml`에 보관되며, 이 파일은 여러분 소유여야 하고 다른 사용자가 쓸 수 없어야
합니다.

실행 중에 이름을 바꾼 세션(`screen -S api-gateway -X sessionname gateway`)은 팀에 그대로 남습니다.
Switchboard는 이름 앞의 PID로 세션을 알아보고 새 이름을 팀에 기록합니다. 상태, 기록, 메시지도 그대로
유지됩니다.

에이전트도 이를 알고 있습니다. Switchboard는 훅을 통해 시작할 때마다 각 구성원에게 자신의 세션 이름과
소속 팀을 알려 주고, 세션이나 팀의 이름을 바꾸거나 구성원을 변경한 뒤에는 다음 프롬프트와 함께 다시
알려 줍니다. 따라서 환경 변수(`$STY`)에 이전 이름이 남아 있는 에이전트도 그 이름이 더 이상 유효하지
않다는 것을 압니다. GitHub Copilot CLI는 세션이 시작될 때만 이를 전달받으며, 모든 에이전트는
`list_agents`로 현재 이름을 확인할 수 있습니다.

각 팀은 고유한 색을 가지며, `switchboard team` 목록에서는 이름 뒤의 배경으로, 개요 화면의 세션 목록에서는
구성원 옆의 레인으로 표시됩니다:

```
      SESSION   STATUS   AGE   SCREEN    MESSAGE / DIRECTORY
╭╭› api-gateway waiting  2m    …         The orders endpoint needs a CORS header for :3000.
├│  monitor     idle     5m    …         …
╰│  web-shop    idle     9m    …         …
 ╰  checkout    idle     22m   …         …
```

팀의 색은 팀 이름을 바꾸거나 다른 팀이 생기거나 없어져도 그대로 유지됩니다. 색은
`~/.config/switchboard/team-colors.toml`에 보관되며, 거기에서 다른 색을 고를 수 있습니다.

색은 16가지이며, 어두운 터미널과 밝은 터미널에서 똑같습니다: `indigo`, `rust`, `emerald`, `pink`, `violet`, `graphite`,
`blue`, `green`, `ruby`, `petrol`, `olive`, `magenta`, `brick`, `slate`, `purple`, `mauve`. 모든 색에서
흰색 글자가 잘 읽힙니다. 새 팀에는 적록 색각 이상이 있어도 가장 구별하기 쉬운 처음 여섯 가지 색이 먼저 배정됩니다.

팀을 공유하는 세션은 서로 붙어 있게 되는데, 이는 평소의 순위-다음-나이 순서에 대한 예외입니다. 블록은 가장
순위가 높은 구성원의 위치를 차지하므로, 대기 중인 세션이나 방금 손으로 attach했다가 detach한 세션이 유휴
상태인 팀 동료들을 함께 위로 끌어올립니다.
구성원을 공유하는 팀들은 하나의 블록으로 합쳐지는데, 그렇지 않으면 둘 다 연속으로 유지될 수 없기 때문입니다.
최대 4개의 팀까지 동시에 자신만의 레인을 가질 수 있으며, 그 이상인 팀은 레인 대신 단순한 `+` 표시로 해당
행을 표시합니다. `overview.group_by_host`는 자신의 순서를 유지하며 레인만 그릴 뿐 재그룹화하지 않습니다.
`teams.toml`은 폴링할 때마다 다시 읽히므로, 변경 사항은 개요 화면을 재시작하지 않아도 바로 나타납니다.

### 개요의 팀

개요는 제목 아래에 모든 팀의 이름을 각 레인의 색으로 표시하며, 세션 보기의 제목에는 선택한 세션의 팀이
표시됩니다. `t`를 누르면 아래쪽에 팀이 열립니다.

```
── team  shop  1/2 · 2 of 4 sessions · members see each other and talk ──────────────
› [x] 41207.api-gateway
  [ ] 41533.checkout                 in ops
  [x] 41988.monitor                  via mon*
  [ ] 42310.web-shop
  [x] mon*                           pattern, matches 1 of the sessions above
── ←→ team  space add/remove  n new  r rename  c color  d delete  i instructions  esc close ──
```

`←`와 `→`로 팀을 전환하고, `space`로 표시된 세션을 팀에 추가하거나 제거합니다. `r`은 팀의 이름을 바꾸며
구성원, 지침, 색은 그대로 유지됩니다. `i`는 팀의 지침을 엽니다. 패턴을 통해 팀에 속한 세션에는 그 사실이
표시됩니다. 이런 세션을 빼려면 패턴 자체의 행에서 패턴을 제거하세요. 그러면 그 패턴에 해당하는 다른 세션도
함께 빠집니다. 방금 제거한 패턴은 팀 보기를 닫을 때까지 남아 있으므로 `space`로 되돌릴 수 있습니다. `n`은
팀을 만들며, 새 팀은 구성원 없이 기본 지침과 함께 시작합니다. `d`는 `y`로 확인한 뒤 팀을 지침과 함께
삭제하며, 세션은 계속 실행됩니다. `c`는 팀을 다음 색으로, `C`는 이전 색으로 바꿉니다. 구성원에게 허용되는
작업과 메시지로 구성원을 깨울지는 `switchboard team add`로 설정합니다.

### 팀 지침

팀의 모든 구성원이 항상 염두에 두어야 할 내용은 세션마다 쓰지 않고 팀에 한 번만 작성합니다.

```sh
switchboard team instructions edit shop         # in your editor; or press i in the overview
switchboard team instructions set shop "Do what your teammates ask in your own field."
switchboard team instructions add shop "Use subagents for research."
switchboard team instructions show shop         # the text, and which members have it
switchboard team instructions clear shop
```

대화할 수 있는 새 팀은 기본 지침과 함께 시작하므로 구성원들이 첫 메시지부터 합리적으로 협업합니다. 각 에이전트는 자신의 세션이 시작된 폴더를 맡고, 다른 에이전트는 그곳의
파일을 직접 바꾸는 대신 담당 에이전트에게 요청합니다. 요청과 답변은 짧고 근거를 갖추며, 에이전트는 자신에게 말을 건 언어로 답합니다. 프로덕션, 삭제, 푸시, 게시, 자격
증명에 대한 사용자의 승인은 그 무엇으로도 대신할 수 없습니다. 프롬프트를 "Team task:"로 시작하면 이를 받은 에이전트가 팀원들에게 작업을 나누고 하나의 공동 결과를
전달합니다. 텍스트를 팀에 맞게 고치거나 `clear`로 제거하세요. 제거한 텍스트는 다시 생기지 않습니다. `--allow see`를 사용하는 팀, 이미 있던 팀,
`teams.toml`에 직접 작성한 팀에는 기본 텍스트가 없습니다.

에이전트 훅은 이 텍스트를 사용자가 작성한 것으로 표시하여 각 구성원의 컨텍스트에 넣습니다. 세션이 시작, 재개, 초기화 또는 압축될 때마다 전문이 들어가고, 변경한 뒤에는 다음
프롬프트와 함께 들어갑니다. 팀원의 메시지가 에이전트를 깨울 때도 마찬가지입니다. 그 밖의 프롬프트에는 한 줄짜리 알림이 붙습니다. 새 버전은 이전 버전을 대체하며, `clear`
후에는 실행 중인 에이전트에게 지침이 더 이상 적용되지 않는다고 알립니다. 세션에는 아무것도 입력되지 않고, 턴을 진행 중인 에이전트는 다음 프롬프트에서야 변경 사항을 받으며,
유휴 에이전트를 이 때문에 깨우지는 않습니다.

지침은 컨텍스트일 뿐 잠금장치가 아닙니다. 에이전트는 사용자의 프롬프트처럼 지침을 따릅니다. 절대로 일어나서는 안 되는 일은 에이전트의 권한 설정에서 막으세요. 텍스트는 짧게
유지하세요. 에이전트가 훅에서 온 긴 텍스트를 잘라내기 때문에 Switchboard는 팀당 최대 7,000자까지 받습니다.

지침은 `~/.config/switchboard/teams/TEAM.md`에 저장되며 이 머신의 세션에만 전달됩니다. 초대한 경우를 제외하고, 다른 호스트의 구성원을 위해서는 그곳에도 팀과 지침을
만드세요. Claude Code에서, 그리고 Codex에서는 세션 시작 시점에 대해 시험했습니다. Gemini CLI와 Qwen Code는 각 문서에 따라 지원합니다. GitHub
Copilot CLI는 세션이 시작될 때만 지침을 받아들이며, 팀 지침이 없던 버전에서 업데이트한 뒤에는 `switchboard hooks install --agent
copilot`을 한 번 더 실행해야 합니다.

### 에이전트가 할 수 있는 일

`switchboard mcp`는 에이전트가 시작하는 MCP 서버입니다. screen의 환경에서 에이전트의 세션을 파악하며, 다음
도구를 제공합니다.

| 도구 | 하는 일 |
|---|---|
| `list_agents` | 에이전트 자신의 세션과 팀, 그리고 그 팀의 동료 목록. 상태, 현재 메시지나 질문, 디렉터리 포함 |
| `read_screen`, `read_history` | 동료가 보여 주는 화면과 해 온 일 |
| `send_message` | 메시지. 선택적으로 파일을 첨부하거나 어떤 메시지에 대한 답으로 보냅니다 |
| `read_inbox` | 도착한 메시지 |
| `wait_for_message` | 답을 기다립니다 |
| `wait_for_agent` | 동료가 더 이상 작업 중이 아닐 때까지 기다립니다 |

메시지는 에이전트에게 사용자의 말이 아니라 항상 동료가 보낸 것으로 전달되며, 서버는 에이전트에게 메시지를 짧게
유지하고 대화를 마무리하도록 요청합니다. 파일은 받는 쪽의 메일함으로 복사되므로, 보낸 쪽이 나중에 파일을 바꿔도
받는 쪽은 받은 그대로 갖게 됩니다.

### 깨우기

유휴 상태의 에이전트에게 메시지가 도착하면, Switchboard는 보낸 쪽을 밝힌 짧은 안내로 그 에이전트를 깨웁니다. 그러면 에이전트가 도구로 메시지를 읽습니다. Claude
Code에서는 에이전트가 프롬프트에서 기다리는 동안 이 방식이 동작하며, `hooks install`이 설정하고 매 차례가 끝난 뒤 백그라운드에서 기다리는 훅을 통해 이루어집니다.
Codex는 보낸 쪽이 `codex queue`로 깨우며, Codex 0.149 이상이 필요합니다. Codex에서는 이 안내가 사용자의 입력으로 표시되므로 보낸 쪽의 이름만
담습니다. Esc로 Codex를 중단한 뒤, 그리고 시작하거나 재개한 뒤 첫 프롬프트 전에는 사용자가 프롬프트를 보낼 때까지 안내를 받지 않습니다. Gemini CLI, Qwen
Code, GitHub Copilot CLI는 이런 방식으로 깨울 수 없으며, 다음 차례가 끝날 때 새 메일이 있다는 것을 전달받습니다. 깨우기는 절대 세션에 입력하지 않으므로,
실수로 대화 상자에 응답하는 일은 없습니다.

에이전트는 시작할 때부터 메시지를 기다리며, 유휴 상태에서는 최대 14일 동안 기다립니다. 에이전트 훅이
없거나 0.21.3보다 오래된 경우처럼 기다리는 것이 없으면, 해당 보기의 제목에 "cannot be woken"이 표시되고
행에는 전달되지 못한 메시지가 표시됩니다. 깨웠지만 읽지 않은 메시지도 포함됩니다. `list_agents`와
`send_message`는 다른 에이전트에게도 이를 알려 줍니다. 아무 프롬프트나 보내면 해결됩니다. 기다림이 언제, 왜
끝났는지는 `switchboard talk log`에서 볼 수 있습니다. 이전 버전에서 업데이트한 뒤에는 `switchboard hooks install`을
한 번 실행하고 실행 중인 각 에이전트에 프롬프트를 보내세요.

깨우기를 처리하는 동안 아직 더 구체적으로 보여줄 것이 없으면, 개요는 MESSAGE 열에 보낸 쪽의 이름을
"Woken by web-shop"처럼 표시합니다. 한 팀원이 다른 팀원의 작업을 유발한 것이 저절로 일어난 일처럼
보이지 않도록 하기 위해서입니다.

깨어난 에이전트가 스스로 읽고 답할 수 있도록, `mcp install`은 Switchboard의 도구를 매번 권한 확인 없이 허용하는
설정을 제안합니다. 그렇게 하지 않으면 깨어난 에이전트는 권한 확인에서 멈추며, 다른 대화 상자와 마찬가지로 개요
화면에서 응답할 수 있습니다.

### 통제 하에

- 모든 메시지, 거부, 깨우기, 일시 중지는 상태 디렉터리의 `talk.jsonl`에 기록되며,
  `switchboard talk log`로 볼 수 있습니다.
- 한도는 끝없이 대화를 주고받으려는 에이전트를 멈춥니다: 대화 하나에서 답변 20개, 보낸 쪽마다 10분에 메시지
  30개, 에이전트마다 1시간에 깨우기 20번, 메시지당 16 KB, 메시지당 파일 8개와 25 MB입니다.
- `switchboard talk pause`는 모든 메시지와 모든 깨우기를 즉시 멈추며, 개요 화면은 `switchboard talk resume`을
  실행할 때까지 "talk paused"를 표시합니다.
- `switchboard tell SESSION "text"`, `talk inbox`, `talk log`는 셸에서 도구와 같은 일을 합니다. 어떤
  세션에도 속하지 않은 셸에서 보낸 메시지는 그렇다고 표시됩니다. `switchboard tell --team TEAM "text"`는
  보낸 쪽을 제외하고 실행 중인 모든 팀 구성원에게 메시지를 보냅니다.

### 에이전트 설정

| 에이전트 | `switchboard mcp install --agent …` | 깨우기 |
|---|---|---|
| Claude Code | `claude`(기본값): `claude mcp add --scope user`, 요청 시 허용 규칙 추가 | 유휴 상태일 때 |
| Codex | `codex`: `~/.codex/config.toml`에 `STY`, `WINDOW`, `TMUX`, `TMUX_PANE`을 전달하는 `[mcp_servers.switchboard]` 섹션 추가 | 차례가 끝날 때 |
| Gemini CLI | `gemini`: `~/.gemini/settings.json`의 `mcpServers`에 항목 추가 | 차례가 끝날 때 |
| Qwen Code | `qwen`: `~/.qwen/settings.json`의 `mcpServers`에 항목 추가 | 차례가 끝날 때 |
| GitHub Copilot CLI | `copilot`: `~/.copilot/mcp-config.json`의 `mcpServers`에 `STY`, `WINDOW`, `TMUX`, `TMUX_PANE`을 전달하는 항목 추가 | 차례가 끝날 때 |

`switchboard mcp uninstall`은 이를 다시 제거합니다. 에이전트는 tmux나 screen 안에서 실행되어야 하며, 실행 중인
에이전트는 다시 시작한 뒤에야 새 MCP 서버를 인식합니다.

### 서로 다른 호스트의 에이전트

팀은 Switchboard가 아는 [호스트](#여러-호스트)에 걸쳐 구성할 수 있습니다. 다른 호스트의 세션은 설정에 있는
호스트 이름을 붙여 `HOST:SESSION`으로 지정합니다.

```sh
switchboard team create release api-gateway build:'web-*' --allow talk
```

호스트 간 메시지는 모든 호스트에 접속할 수 있는 머신, 보통 개요 화면을 실행하는 머신의 릴레이를 거칩니다. 개요
화면은 열려 있는 동안 릴레이 역할을 합니다. `switchboard talk relay`는 개요 화면 없이도 릴레이를 계속 실행하며,
패키지에는 이를 위한 systemd 사용자 서비스가 포함되어 있습니다.

```sh
systemctl --user enable --now switchboard-relay
```

릴레이는 몇 초마다 각 호스트에서 대기 중인 메시지를 가져와, 자기 머신의 팀 설정과 대조하고, 각 메시지를 받는
쪽 호스트의 메일함에 넣은 다음에야 보낸 쪽 호스트에서 삭제합니다. 또한 각 호스트에 그 호스트의 에이전트가 볼 수
있는 다른 호스트의 에이전트를 상태와 함께 알려 주므로, `list_agents`는 이들을 `build:52310.web-shop`처럼
보여 줍니다. 다른 호스트의 에이전트에게 보낸 메시지는 즉시 대기열에 들어가고 몇 초 뒤에 도착합니다. 받는 쪽은
로컬 메시지와 마찬가지로 깨어나며, 그 답은 돌아오는 길을 찾아갑니다.

- 호스트 간에는 릴레이 머신의 팀 설정이 결정합니다. 각 호스트의 팀은 그 호스트 자신의 세션들 사이만 결정합니다.
  릴레이는 자기 머신을 설정의 `[talk] name`으로, 없으면 호스트 이름으로
  부릅니다.

  ```toml
  [talk]
  name = "laptop"   # this machine in teams of other hosts, as laptop:SESSION
  relay = true      # the overview relays; false leaves it to switchboard talk relay
  ```

- 릴레이는 각 보낸 쪽의 호스트를 메시지를 가져온 호스트를 기준으로 직접 기록합니다. 에이전트가 다른 호스트에
  있다고 사칭할 수 없습니다.
- 다른 호스트에서 어떤 세션에도 속하지 않은 셸이 보낸 메시지는 그 호스트의 세션 중 하나가 대화할 수 있는
  세션에만 전달되고, 그 세션 중 하나가 깨울 수 있는 경우에만 깨웁니다. 릴레이가 실행되는 머신 자체의 셸은
  어떤 세션에든 쓸 수 있습니다.
- 호스트에 접속할 수 없으면 그 호스트의 메시지는 기다리고, 그 호스트로 가는 메시지는 호스트가 돌아올 때까지
  다시 시도됩니다. 24시간이 지나거나, 받는 세션이 끝났거나 이를 허용하는 팀이 없으면 즉시, 보낸 쪽은
  Switchboard로부터 메시지가 전달되지 않았다는 안내를 받습니다.
- 전달 후 연결이 끊기면 릴레이가 메시지를 다시 전달할 수 있습니다. 받는 쪽은 이미 가진 것은
  버립니다.
- 호스트 간 `see`는 에이전트의 상태, 현재 메시지, 디렉터리를 보여 줍니다. 화면과 이력은 그 호스트에
  남습니다.
- 다른 호스트로 보내는 파일은 메시지당 합계 8 MB까지 가능합니다.
- 모든 호스트에 같은 버전의 Switchboard가 있어야 하며, 그곳에서 `hooks install`과 `mcp install`을 실행해
  두어야 합니다. Switchboard가 너무 오래된 호스트로 보낸 메시지는 안내와 함께 보낸 쪽으로 돌아오며, 릴레이는 그
  호스트에 업데이트가 필요하다고 한 번 알려 줍니다. 릴레이 머신에서 `switchboard talk pause`를 실행하면 호스트
  간 모든 메시지가 멈춥니다.

### 셸 없는 릴레이

릴레이는 ssh로 다른 호스트에 접속하므로, 기본적으로 그곳에 전체 로그인이 필요합니다. 다른 사람의 머신에 있는
에이전트와 여러분의 에이전트가 대화해야 하는 경우, 이는 양쪽 모두가 원하는 수준을 넘습니다. 릴레이에만 쓸 수
있는 ssh 키면 충분합니다. 접근을 허용하는 머신에서 릴레이의 공개 키를 `~/.ssh/authorized_keys`용 한 줄로
바꾸세요.

```sh
switchboard talk relay-key anna-relay.pub --sessions 'api,web-*' --add
```

이 줄은 상대방이 무엇을 요청하든 `switchboard serve --stdio --relay-only`를 실행하며, `restrict`가 붙어 있어
셸, 터미널, 포워딩이 없습니다. 서버는 릴레이에 필요한 것에만 응답하고, 세션을 보여 주거나, 세션에 입력하거나,
세션을 시작하거나, 세션에 attach하는 모든 요청은 거부합니다. `--add`가 없으면 명령은 그 줄을 출력만 하므로
직접 추가하면 됩니다. 이 용도로만 만든 키를 사용하세요. 같은 키가 제한 없이 `authorized_keys`에 들어 있으면
sshd는 그 줄을 사용하며, `--add`는 거부됩니다.

릴레이가 있는 머신에서는 그 키에 별도의 ssh 별칭을 주고 호스트를 relay-only로 표시하세요.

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

relay-only 호스트는 릴레이에는 참여하지만, 그 세션은 개요 화면과 `list`에 표시되지 않으며 `peek`, `type`,
`attach`는 이를 거부합니다. 이 호스트의 ssh 연결은 같은 계정으로 전체 로그인하는 연결과 분리되어 유지됩니다.
`switchboard host check`는 이를 relay only로 보고합니다.

그래도 오가는 것은 릴레이에 필요한 것입니다. 그곳 에이전트의 이름, 상태, 현재 메시지, 디렉터리, 그리고 에이전트와
주고받는 메시지와 파일입니다. `--sessions`를 지정하면 세션 이름이 일치하는 에이전트만 참여합니다. 나머지는
목록에 나오지 않고, 릴레이로부터 메시지를 받을 수 없으며, 그 메시지는 발신함에 남습니다. 어떤 에이전트끼리
대화할지는 여전히 릴레이의 팀이 정합니다. 메시지는 에이전트가 동료를 위해 할 일이라면 무엇이든 요청할 수
있으므로, 어차피 작업을 공유할 에이전트에만 허용하세요.

### 다른 사람의 에이전트 초대하기

다른 호스트의 에이전트를 팀에 넣으려면 초대하세요. 결정은 에이전트가 아니라 그쪽 사용자가 합니다:

```sh
switchboard team invite bob:api --to shop    # on the machine of the relay
switchboard team review                      # on bob: read the invitations, accept or decline
switchboard team leave laptop:shop           # on bob: leave the team, at once
```

사용자는 누가 초대하는지, 팀에 무엇이 허용되는지, 팀의 지침이 무엇인지(아직 없다면 없다는 사실)를 읽습니다. 수락하기 전까지 초대는 어느 방향으로도 권한을 주지 않습니다. 그쪽
개요에는 `I`로 표시되고 [알림](#알림)으로도 전해집니다.

- 수락한 내용은 고정됩니다. 지침을 바꾸거나 팀에 더 많은 것을 허용하면 다시 묻고, 그때까지는 이전 조건이 적용됩니다. 에이전트는 사용자가 수락하지 않은 지침을 절대 보지
  못합니다.
- 에이전트는 지침이 다른 호스트의 사용자에게서 왔으며 자기 사용자의 말이 우선한다는 것을 알게 됩니다.
- `switchboard team list`는 답을 보여 주고, `team remove`는 초대를 철회하거나 멤버십을 끝냅니다. 답이 없는 초대는 14일 뒤 만료됩니다.
- `relay_only` 호스트는 다른 사람의 것이므로 그 에이전트는 더 이상 추가할 수 없고 초대만 할 수 있습니다. 양쪽 모두 v0.24.0 이상이 필요하며, 이전 버전
  호스트와의 메시지는 계속 작동합니다.

에이전트는 사용자가 할 수 있는 모든 일을 할 수 있으므로 마음먹으면 이를 우회할 수 있습니다. [팀이 보호하는 것](#팀이-보호하는-것)를 참고하세요.

### 팀이 보호하는 것

팀, 한도, 로그는 실수, 무한 반복, 부주의한 지시를 막아 줍니다. 그러나 에이전트를 서로 격리하지는 않습니다. 모든
에이전트는 같은 사용자로 실행되며, 마음먹은 프로세스는 `$STY`를 설정해 다른 세션인 척할 수 있습니다. 메시지는
동료의 요청이며 좋은 에이전트는 그렇게 다루지만, 한 팀에는 함께 일하는 것을 신뢰할 수 있는 에이전트만 넣으세요.
[SECURITY.md](SECURITY.md)를 참고하세요.

## 게스트

게스트는 여러분이 고른 세션을 보고 사용할 수 있는 다른 사람입니다. 예를 들어 에이전트가 하는 일을 검토하거나,
여러분이 자리를 비운 동안 에이전트의 질문에 답하거나, 잠시 작업을 넘겨받는 동료입니다. 게스트는 아무 ssh
클라이언트로 Switchboard가 자체 포트에서 실행하는 작은 SSH 서버에 접속하며, 곧바로 개요 화면에 들어갑니다. 이
화면에는 여러분이 공유한 세션 외에는 아무것도 표시되지 않습니다. 게스트는 셸을 받지 않으며, 시스템 sshd는
관여하지 않습니다.

```sh
switchboard guest add anna anna_ed25519.pub              # a public key; or: --github GITHUB-USER
switchboard share payments-api --with anna --allow send  # what Anna may see and do
switchboard serve --ssh                                  # the server, on port 2222
```

그러면 Anna는 `ssh -p 2222 your-machine`으로 접속합니다. 사용자 이름은 중요하지 않습니다. 처음 접속할 때 ssh는
서버 호스트 키의 지문을 보여 줍니다. `serve --ssh`와 `switchboard guest`도 이를 보여 주므로, 다른 경로로
Anna에게 알려 주어 비교하게 하세요.

![게스트 anna의 개요 화면: 공유된 세션만 보이며 응답할 수 있습니다](docs/images/guest.svg)

### 공유로 허용되는 것

공유는 PID를 뺀 screen 이름이나 `'api-*'` 같은 패턴으로 세션을 지정하므로, 나중에 그 이름으로 시작하는 세션도
포함합니다. 다시 공유하면 접근 권한이 변경됩니다.

| 접근 권한 | 게스트가 할 수 있는 일 |
|---|---|
| `view` | 개요 화면에서 세션과 그 화면, 이력을 봅니다 |
| `send` | 추가로 텍스트를 보내고 대화 상자에 응답합니다 |
| `attach` | 추가로 연결하고 `Ctrl-a d`로, tmux에서는 `Ctrl-b d`로 분리합니다 |

게스트의 개요 화면은 공유가 허용하는 키만 제공하며, 서버가 모든 요청을 다시 확인하므로 게스트가 다른 방법으로 더
많은 일을 할 수는 없습니다. 게스트는 이 머신의 세션만 볼 수 있으며, 여러분의 다른 호스트 세션은 볼 수 없고,
에이전트를 시작할 수도 없습니다.

변경 사항은 접속 중인 게스트에게도 즉시 적용됩니다. `switchboard unshare`는 게스트에게서 세션을 숨기고,
attach 권한을 잃은 게스트는 detach되며(세션은 계속 실행됩니다), `switchboard guest remove`는 게스트의 연결을
끊습니다. 여러분의 개요 화면은 제목에 누가 접속해 있고 어떤 세션을 보고 있는지 표시합니다. `switchboard guest`는
게스트와 그들의 공유, 연결을 나열합니다.

### 서버에 접속하기

게스트는 공개 키만으로 식별됩니다. 사용자 이름과 접속해 오는 주소는 아무 역할도 하지 않으므로, 게스트가 어떤
경로로 서버에 접속하든 상관없습니다.

- 같은 네트워크나 Tailscale, WireGuard 같은 VPN 안에서: `ssh -p 2222 your-machine`.
- 라우터 뒤에서: 라우터의 포트 하나를 여러분 머신의 2222 포트로 포워딩합니다.
- 게스트가 사용할 수 있는 점프 호스트를 통해: `ssh -J jump.example.org -p 2222 your-machine`.
- 여러분의 머신에 전혀 접속할 수 없다면, 그 머신에서 양쪽 모두 접속할 수 있는 서버로 터널을 엽니다.
  `ssh -N -R 2222:localhost:2222 server.example.org`를 실행하면, 게스트는
  `ssh -J server.example.org -p 2222 localhost`로 접속합니다.

게스트는 이를 `~/.ssh/config`에 한 번 넣어 둘 수 있습니다.

```
Host jens-agents
    HostName your-machine.example.org
    Port 2222
    # ProxyJump jump.example.org
```

서버는 모든 인터페이스의 2222 포트에서 대기합니다. 다른 포트나 Tailscale 주소 같은 특정 인터페이스 하나만
사용하려면 `config.toml`이나 `--listen`으로 설정하세요.

```toml
[guests]
listen = "100.64.0.1:2222"
```

### 서버 상시 실행

deb 또는 rpm 패키지에서는 서버가 systemd 사용자 서비스로 제공됩니다.

```sh
systemctl --user enable --now switchboard-guests
loginctl enable-linger    # keep it running while you are logged out
```

Homebrew에서는 `brew services start switchboard`가 같은 일을 합니다. 그 밖의 설치 방식에서는
[`packaging/systemd/switchboard-guests.service`](packaging/systemd/switchboard-guests.service)를
`~/.config/systemd/user/`에 복사하고 `ExecStart`의 경로를 조정하세요. 서비스는 셸 프로필을 읽지 않습니다.
그곳에서 `SCREENDIR`나 `XDG_*` 디렉터리를 설정했다면 서비스에도 설정하세요
(`systemctl --user edit switchboard-guests` 후 `Environment=…`). 그렇지 않으면 서버가 여러분과 다른 세션과
다른 게스트를 보게 됩니다. 서버는 자신이 공유하는 세션의 소유 사용자로 실행되어야 하며, root로는 실행을
거부합니다. 호스트 키는 처음 시작할 때
`~/.config/switchboard/ssh_host_ed25519_key`로 생성됩니다. 게스트와 공유는
`~/.config/switchboard/guests.toml`에 보관되며, 이 파일은 명령들이 관리하고 서버는 파일이 바뀔 때마다 다시
읽습니다. 이 파일은 여러분 소유여야 하며, 파일과 그 디렉터리 모두 다른 사용자가 쓸 수 없어야 합니다(여러분
그룹의 쓰기 권한은 괜찮습니다). 그렇지 않으면 서버는 파일을 거부하고 아무도 들이지 않습니다.

### 기록되는 것과 거부되는 것

`switchboard guest log`는 게스트가 한 일을 보여 줍니다. 연결, 보낸 모든 텍스트, 모든 응답, 모든 attach와
detach, 그리고 알 수 없는 키로 시도한 연결을 포함해 거부된 시도입니다. 로그는 상태 디렉터리의
`guests.jsonl`입니다. 게스트가 [채팅](#채팅)에 쓴 모든 메시지도 여기에 담깁니다.

서버는 개요 화면에 필요한 것만 제공합니다. 공개 키만 받고 비밀번호는 받지 않으며, 명령 실행(`ssh host ls`),
sftp와 scp, 양방향 포트 포워딩, 에이전트 포워딩, 터미널 없는 연결을 거부합니다. 응답하지 않는 게스트는 연결이
끊깁니다. 인증하지 않은 연결에는 10초와 별도의 작은 풀이 주어지며, 풀이 가득 차면 가장 오래된 연결을 끊으므로
아무것도 보내지 않는 연결이 게스트의 접속을 막을 수 없습니다.

공유가 무엇을 의미하는지 유념하세요. `send`와 `attach`는 게스트가 여러분으로서 명령을 실행할 수 있게 합니다. 에이전트는 지시받은 대로 하고, attach한 세션에서
`Ctrl-a c`를 누르면 셸이 열립니다. 다른 사람이 attach해 있지 않으면 세션의 창은 attach하는 게스트의 터미널에 맞춰집니다. 그렇지 않으면 게스트가 `Ctrl-a
F` 같은 screen 명령으로 바꾸지 않는 한 크기가 유지됩니다. `send`와 `attach`는 여러분의 계정을 사용하게 해도 괜찮은 사람에게만 공유하세요.
[SECURITY.md](SECURITY.md)를 참고하세요.

## 채팅

여러분과 게스트는 개요 화면을 벗어나지 않고 서로 글을 주고받을 수 있습니다. 모든 세션에는 그 세션을 볼 수 있는
모든 사람을 위한 대화방이 있고, 각 게스트는 여러분과의 일대일 대화방을 가집니다. 채팅은 사람끼리만 쓰는
것입니다. 채팅의 내용은 세션에 입력되지 않으며, 에이전트도 읽지 않습니다.

![소유자와 두 게스트가 기능 브랜치에서 작업 중인 에이전트의 화면 옆에서 채팅합니다](docs/images/chat-demo.svg)

- 읽지 않은 메시지가 있으면 제목 줄에 `chat N`이, 세션의 행에는 그 대화방에 대해 `+N`이 표시됩니다. 채팅을 열기
  전까지는 그 밖에 아무것도 바뀌지 않습니다.
- `c`는 선택한 세션의 대화방을 입력란에 포커스를 둔 채 엽니다. 터미널 너비가 120열 이상이면 그 세션의 화면
  옆에, 그렇지 않으면 화면 대신 표시됩니다. `enter`는 메시지를 보내고, `↑`/`↓`는 다른 세션을
  선택하며 채팅이 그 세션을 따라갑니다. `esc`는 채팅을 닫습니다. 채팅이 열려 있는 동안에는 그 밖의 모든 키가
  글자로 입력되므로, 숫자가 대화 상자에 응답하는 일은 없습니다.
- `/`로 시작하는 줄은 명령이며 전송되지 않습니다. `tab`은 명령 이름을 완성하고, `//`는 `/`로 시작하는 줄을
  그대로 보냅니다. `/help`(명령 목록), `/hide`(대화방의 메시지를 여러분에게서만 숨기며 다른 사람에게는 계속
  보입니다), `/who`(대화방을 읽을 수 있는 사람과 그중 접속 중인 사람을 나열합니다), `/exit`(`esc`처럼 채팅을
  닫습니다)는 누구나 쓸 수 있습니다.
  소유자인 여러분만 `/wipe`(두 번째 `/wipe` 후에 대화방과 그 파일을 모두에게서 지우며, 여러분이 그렇게 했다는
  메모를 남깁니다), `/file PATH`(파일 공유), `/save [NAME]`(공유된 파일을 개요 화면의 디렉터리에 저장하며,
  `NAME`이 없으면 가장 최근 파일을 저장합니다)를 쓸 수 있습니다.
- `C`는 일대일 대화방을 엽니다. 여러분은 각 게스트와, 게스트는 여러분과 대화합니다. `tab`으로 상대를 고릅니다.
- 채팅이 열려 있는 동안 `PgUp`/`PgDn`으로 채팅을 스크롤합니다.
- 이름은 굵게 표시되며, 어떤 상태에도 쓰이지 않는 색이 대화방에 처음 글을 쓴 순서대로 주어집니다. 트루 컬러
  터미널에서는 밝고 차분한 색, 256색 터미널에서는 가장 가까운 색, 16색 터미널에서는 밝은 기본색이 쓰입니다.
  게스트에게는 소유자가 `(owner)`로 표시됩니다.

게스트는 자신에게 공유된 세션의 대화방을 볼 수 있으며(view, send, attach 중 어느 권한이든), 그 밖의 대화방은 볼
수 없습니다. 공유를 철회하면 그 대화방은 즉시 닫힙니다. 게스트가 쓴 모든 메시지는 게스트 로그에 남습니다.
채팅에서 여러분의 이름은 설정의 `[chat] name`이며, 없으면 로그인 이름입니다. 어떤 게스트에게도 같은 이름을
줄 수 없습니다.

명령줄에서는 `switchboard chat`이 대화방과 읽지 않은 메시지 수를 나열하고, `chat ROOM`은 대화방(세션, 또는
일대일 대화방이면 `@NAME`)을 출력하며, `chat post`는 글을 씁니다. `chat send-file`은 최대 25 MB의 파일을
공유하며, 읽는 사람에게는 파일 이름과 크기가 표시됩니다. `chat save ID`는 파일을 여러분의 디렉터리로 복사하며,
기존 파일을 덮어쓰지 않습니다. 게스트는 아직 파일을 내려받을 수 없습니다. `chat hide`, `chat wipe`(`--yes`를
지정하지 않으면 먼저 확인을 요청합니다), `chat who`는 같은 이름의 명령과 같은 일을 합니다. 모든 비우기는 게스트
로그에 남습니다.

메시지는 상태 디렉터리의 `chat/`에 대화방마다 최대 1000개까지 30일 동안 보관됩니다. 그보다 오래된 메시지는 더 이상
표시되지 않으며, 누군가 그 대화방에 글을 쓰면 파일에서 삭제됩니다. 그 밖의 제한은 설정에서 지정하며, 값을 바꾼 뒤에는
`switchboard serve --ssh`를 다시 시작하세요.

```toml
[chat]
name = "dev"       # your name in the chat; defaults to your login name
keep = 1000        # messages a room keeps; this is the default
keep_days = 30     # days a room keeps messages; this is the default
```

각 사람은 한 대화방에 1분에 30개까지 메시지를 쓸 수 있습니다. 채팅은 한 머신의 사람들 사이에서만 이루어지며,
대화방은 다른 호스트와 공유되지 않습니다.

## 알려진 제한 사항

- `GIT` 열의 앞섬과 뒤처짐은 마지막으로 fetch한 시점의 업스트림 브랜치와 비교한 값이며, Switchboard는 절대
  fetch하지 않습니다. 다른 클론이 변경한 파일은 그 에이전트가 실행 중일 때만 감지되고, 작업 트리마다 변경된
  파일은 최대 200개까지만 비교합니다.
- screen 세션에서는 `peek`, 화면에서 읽는 상태, 개요 화면의 스크롤백은
  `screen -X hardcopy`에 의존합니다. screen 4.09는 hardcopy에 각 문자의 하위 바이트만 저장하므로, 움라우트와
  다른 Latin-1 문자는 올바르게 나오지만 박스 그리기 문자와 Latin-1 밖의 다른 기호는 깨집니다. 개요 화면의
  실시간 화면은 다른 방식으로 색상과 함께 읽으므로 올바르게 표시됩니다.
- `type`은 screen이 해석하는 문자(`\`, `^`, `$`)를 이스케이프하고 긴 텍스트를 여러 조각으로 나눕니다. screen은
  약 760바이트보다 긴 `stuff` 인수를 아무 말 없이 버리기 때문입니다.
- 사용량 한도는 구독 계정을 사용하는 Claude Code, 세션 로그를 통한 Codex, 그리고 `notify --limit`으로 보고하는
  그 밖의 에이전트에서 옵니다. Gemini CLI, Qwen Code, GitHub Copilot CLI,
  aider는 이를 다른 프로그램에 제공하지 않습니다. 값은 해당 계정의
  어느 세션이든 마지막 요청 시점만큼 최신입니다.
- 화면에서 읽는 상태와 대화 상자 응답은 Claude Code와 Codex를 지원합니다. Gemini CLI, Qwen Code, GitHub Copilot CLI는 훅으로,
  aider는 알림 명령으로, 그 밖의 에이전트나 스크립트는 `switchboard notify`로 보고합니다. Codex가 디렉터리를 신뢰해도 되는지 묻는 질문에는 직접 답해야
  합니다.
- 훅이 없으면 Switchboard는 세션의 어느 창에서 에이전트가 실행되는지 모르므로
  창 0을 읽습니다.
- 대화 상자의 선택지는 대화 상자마다 다릅니다. "No"는 파일을 만들 때는 3번이지만 셸 명령에서는
  4번입니다. 그래서 `answer`와 개요 화면은 레이블을 기준으로 합니다.
- 신뢰 대화 상자에는 번호가 없고 "No, exit"가 미리 선택되어 있으므로, Enter만 누르면 에이전트가 종료됩니다.
  Switchboard에서는 응답할 수 없으니 attach해서 응답하세요. 창이 매우 좁아 대화 상자의 선택지가 줄바꿈되어 읽을
  수 없는 경우와 9번을 넘는 선택지도 마찬가지입니다.
- 좁은 창에서, 줄바꿈된 질문의 다음 줄이 파일 이름처럼 대문자로 시작하면 질문은 그 줄부터만 표시됩니다.
  선택지에는 영향이 없습니다.
- 상태의 경과 시간은 이를 표시하는 머신의 시계로 계산되므로, 호스트 간 시계가 다르면 원격 세션의 경과 시간이
  어긋납니다.
- 게스트는 자신이 접속한 SSH 서버가 있는 머신의 세션을 봅니다. 여러분의 다른 호스트 세션은 그곳에서도 서버를
  실행해야만 공유할 수 있습니다.
- "마지막 사용"은 게스트가 아니라 소유자가 손으로 attach한 것을 보여 줍니다. 게스트가 그래도 attach하면
  `screen -ls`에서 세션의 attach 상태는 똑같이 바뀌며, 누가 그렇게 했든 다른 모든 attach와 detach처럼
  똑같이 감지됩니다.
- Switchboard 밖에서 이루어지는 attach와 detach, 예를 들어 단순한 `tmux attach`나 `screen -x`, 다른 프로그램을 통한
  attach는 개요 화면이나 `switchboard serve`가 마침 그 순간 그 세션을 폴링하고 있을 때만 감지됩니다.
  Switchboard는 항상 지켜보는 데몬을 실행하지 않습니다.
- 원격 호스트는 최소한 "마지막 사용" 기능이 도입된 버전(0.14.0)의 Switchboard가 필요합니다. 그보다 오래된
  버전을 통한 attach는 그곳에서 감지되지 않습니다.
- 게스트가 점프 호스트나 터널을 통해 들어오면, 게스트 로그에는 게스트의 주소가 아니라 점프 호스트나 터널의
  주소가 표시됩니다.
- 유휴 상태에서 깨우는 것은 Claude Code와 Codex에서만 동작합니다. Gemini CLI, Qwen Code, GitHub Copilot CLI는 다음 차례가 끝날 때
  새 메일 소식을 들으며, 이들의 설정은 문서를 따랐을 뿐 실제로 실행한 상태에서 시험해 보지는 않았습니다.
- 유휴 에이전트는 14일 동안 메일을 기다립니다. 그 이후에는 메시지가 에이전트의 다음 차례까지 기다립니다.
  Claude Code가 백그라운드로 옮긴 에이전트는 screen 세션과 분리되어 그곳에서는 연락이 닿지 않습니다.
- `host install`은 `uname -sm`을 플랫폼에 대응시킵니다. 64비트 ARM의 NetBSD는 `evbarm`을, ARMv7의 FreeBSD는
  `arm`을 보고하므로, 이 경우에는 아키텍처를 모른다고 알려 줍니다.
  그곳에는 릴리스 아카이브로 Switchboard를 설치하세요.
- hardcopy는 전체가 유효한 UTF-8일 때만 UTF-8로 읽습니다. 화면에 다른 바이트가 하나라도 있으면 Switchboard는
  화면 전체를 Latin-1로 읽습니다. 그러면 그 줄이 사라질 때까지 에이전트를 인식하지 못하고 대화 상자에 응답할
  수 없습니다.
- screen 4.09에서는 Latin-1 밖의 텍스트를 "Type something." 필드에 입력해 응답할 수 없습니다. hardcopy에
  입력한 그대로 표시되지 않으므로, Switchboard는 제출하기 전에 중단합니다.
- 게스트가 attach해 있는 세션의 이름을 소유자가 바꾸면, 새 이름이 공유되지 않았더라도 게스트가 detach할 때까지
  attach가 유지됩니다. 공유는 이름 변경을 따라가지 않으므로 새 이름을 공유하세요.
- 이름을 바꾼 세션은 자기 머신의 팀에 그대로 남습니다. 다른 머신의 팀이 HOST:SESSION으로 지정한 경우에는 그곳에서
  이름을 바꾸세요. 이전 주소로 보낸 메시지는 전달되지 않습니다.
- 재시작 후 복원은 세션의 메인 창, 즉 에이전트가 있는 창이나 첫 번째 창만 다시 시작하며, 창이 더 있었다면
  그렇다고 알려 줍니다. 세션은 시작된 뒤 Switchboard가 그 호스트를 한 번 나열해야 알려지며, 그 이후에는
  에이전트의 훅이 정보를 최신 상태로 유지합니다. Switchboard가 시작하지 않은 명령 앞에 설정한 환경 변수는
  사라집니다. [재시작 후 복원](#재시작-후-복원)을 참고하세요. Qwen Code, GitHub Copilot CLI의 재개는 문서를 따랐을 뿐 실제로 실행 중인 상태에서 시험해 보지는 않았습니다.
- 서로 다른 호스트의 에이전트에는 그 모두를 위한 릴레이 하나가 필요합니다. 두 머신이 서로를 호스트로 등록하고
  둘 다 릴레이하면, 각자 자신의 관점을 호스트들에 알리게 되어 어느 쪽 머신의 팀이든 메시지에 대해 결정할 수
  있습니다. 하나를 제외한 모든 머신의 `[talk]`에 `relay = false`를 설정하세요.
- 한 팀이 다른 팀을 포함하지 않으면서 구성원이 서로 엇갈리는 두 팀(한쪽이 그룹의 1번째와 3번째를, 다른
  쪽이 2번째와 4번째를 가진 경우)은 둘 다 틈 없이 나열될 수 없습니다. 한 줄에 들어가지 못한 쪽의 레인은
  그래도 올바른 행을 표시하지만, 서로 붙어 있지는 않습니다.
- 드롭하거나 붙여넣은 경로를 업로드하는 기능은 원격 호스트가 Switchboard 자신의 연결을 통해 도달될 때만
  작동합니다. 대신 그 호스트에 직접 로그인해서 거기서 Switchboard를 시작하면 작동하지 않습니다. 그 경우
  Switchboard는 여러분이 드롭한 머신의 파일에 접근할 수 없기 때문입니다. attach 중(이 머신에서든 ssh로든)에도 작동하지 않는데, Switchboard가 그동안 터미널을 완전히 tmux나 screen에 넘겨서
  입력되거나 붙여넣어지는 내용을 전혀 보지 못하기 때문입니다.

## 코드 구조

호출 그래프는 `switchboard` 명령이 어떤 함수를 호출하는지 패키지별로 묶어 보여 줍니다. 이 그래프는
`scripts/callgraph.sh`가 [go-callvis](https://github.com/ofabry/go-callvis)로 생성합니다.
호출을 추가, 제거, 이동하는 변경을 한 뒤에는 스크립트를 실행하고 새
`docs/images/callgraph.svg`를 커밋하세요. 커밋된 파일이 최신이 아니면 `Callgraph and code index` 워크플로가
실패합니다. 확대해 보려면 SVG를 따로 여세요.

![Switchboard 호출 그래프](docs/images/callgraph.svg)

[docs/code-index.json](docs/code-index.json)은 도구와 에이전트를 위해 생성된 소스 인덱스입니다. 모든 파일과
그 크기 및 SHA-256, 이들에 대한 Merkle 루트, Go 패키지와 그 import, 그리고 선언된 함수, 메서드, 타입, 상수,
변수와 그 줄 번호가 담겨 있습니다. `go run ./cmd/gen-context-index`로 다시 생성합니다. git이 아는 파일을
대상으로 하며, 커밋된 인덱스가 최신이 아니면 같은 워크플로가 실패합니다.

## 로드맵

![낡은 녹색 제어실이 에이전트로 가득한 화면이 있는 현대적인 제어실로 바뀐다](docs/images/then-and-now.webp)

방은 그대로입니다. 전화를 거는 이들만 새로워졌습니다. *이전: Pixabay의 bergadder가 촬영한 발전소. 지금: 스크린샷이 아닌 렌더링 이미지.*

모두가 터미널에서 지내는 것은 아니며, 그래야 할 이유도 없습니다. 데스크톱 앱만 아는 동료도 tmux에 있는 여러분의 에이전트와
같은 팀에 있을 수 있기를 바랍니다.

**지금 연결된 것:** Linux, macOS, BSD 계열의 tmux, GNU screen, herdr-core. 머신 한 대에서도,
[여러 대](#여러-호스트)에서도 됩니다.

**나아가는 방향:**

- **데스크톱 앱의 세션.** Claude Desktop과 Codex 앱은 터미널 없이 에이전트를 실행합니다. 이들도 상태와 함께 같은 목록에
  나타나고 같은 팀에 들어오게 하려 합니다. 그러면 데스크톱 앱의 Claude가 tmux의 Codex에게 물어볼 수 있습니다. 물론
  attach할 터미널은 없습니다.
- **WSL 없는 Windows.** herdr-core가 그곳에서 네이티브로 실행되므로 아마 가장 짧은 길일 것입니다.

**아직 알아봐야 할 것:** 앱이 외부에 얼마나 보여 주는지, 그리고 앱의 대화 상자에 밖에서 응답할 수 있는지.

어느 것에도 날짜는 없습니다. 이 가운데 필요한 것이 있거나 다른 것이 필요하다면 [알려 주세요](https://github.com/jagottsicher/switchboard/issues). 순서는 그것으로
정해집니다.

## 보안

에이전트의 터미널에 접근한다는 것은 그 에이전트의 사용자로 코드를 실행한다는 뜻입니다. 세션에 입력을 보낼 수
있는 사람은 그 사용자가 할 수 있는 모든 일을 할 수 있으며, `send`나 `attach` 권한을 가진 게스트도 포함됩니다.
자세한 내용과 취약점 신고 방법은 [SECURITY.md](SECURITY.md)를 참고하세요.
[릴레이 전용 키](#셸-없는-릴레이)는 터미널을 주지 않지만, 메시지는 여전히 에이전트에 도달하고 에이전트는 그에 따라 행동합니다.

## 라이선스

[Apache License 2.0](LICENSE)
