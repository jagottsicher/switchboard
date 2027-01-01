<!-- Translated from README.md, git blob 9ae9fb7bd438785142c76b46a18dab05795f277e. Do not edit by hand; update README.md and run the update-readme skill. -->
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-2db94d.svg)](LICENSE) [![CI (Linux)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux.yml)
[![CI (Linux ARM64)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-linux-arm.yml)
[![CI (macOS)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml/badge.svg)](https://github.com/jagottsicher/switchboard/actions/workflows/test-macos.yml)

[English](README.md) · [Español](README-es.md) · [Français](README-fr.md) · [Deutsch](README-de.md) · [한국어](README-ko.md) · [简体中文](README-zh.md) · **日本語**

<img src="docs/images/switchboard-logo.png" alt="switchboard" width="160">

# Switchboard

## *Here we go!*

![ケーブルでいっぱいの電話交換台の前で、制服姿の女性が落ち着いてほほ笑んでいる、1967 年](docs/images/operators/offutt-1967.jpg)

**みんなが一斉に呼んでいる。でも、大丈夫。**

**すべてのコーディングエージェントを 1 つの一覧で見て、待っている相手にはウィンドウを開かずに答え、異なる会社のエージェントをチームとして働かせましょう。**

tmux の Claude Code。screen の Codex。地下室のサーバーの Gemini CLI。Switchboard は、すべてのコーディングエージェントを 1 つの交換台に集め、誰があなたを必要としているかを示し、エージェント同士をつなぎます。

電話交換手は、電話から電話へ走り回ったりはしませんでした。すべての回線を一度に見渡し、どれが鳴っているかを知り、つなぐべき人同士をつなぎました。その仕事が帰ってきました。今度の呼び手は、コーディングエージェントです。

![色とりどりのケーブルがひとりでに交換台へ差し込まれる](docs/images/cords.svg)

そのために何かを移す必要はありません。ノートパソコンでもサーバーでも、エージェントは今いる tmux のペイン、screen セッション、[herdr-core](#herdr-core) のターミナルにそのまま残ります。デーモンもアカウントも不要で、Switchboard が動いていなくてもエージェントは動き続けます。

**試してみる:**

```sh
brew install jagottsicher/switchboard/switchboard   # on macOS or Linux
switchboard hooks install                           # the agents report their status
switchboard                                         # open the overview
```

Debian、Ubuntu、Fedora、openSUSE では[署名付きパッケージをお使いください](#インストール)。すでに動いている Claude Code と Codex のセッションは、すぐに表示されます。

3 台のマシンで動く 12 体のエージェント。`tab` で待っている次のエージェントへ移り、数字キーで答え、`m` でエージェント同士のやり取りを表示します。

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/demo-phone.svg">
  <img src="docs/images/demo.svg" alt="動作中のオーバービュー: 3 台のマシンで 12 のエージェントを動かす開発者が、ダイアログに答え、新しいタスクを渡し、エージェント同士のメッセージを読み、新しいエージェントを起動します">
</picture>

気に入りましたか？[スター](https://github.com/jagottsicher/switchboard)を付けていただくと、ほかの人が見つけやすくなります。

## 交換台の一日

### 09:12: コーヒーを取りに行ってから、ずっと待っている 1 体がいる

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/potsdam-1945.jpg">
  <img src="docs/images/operators/potsdam-1945-wide.jpg" alt="ヘッドセットを着けた交換手たちが並んで、笑顔で働いている">
</picture>

5 体のエージェントは作業中です。6 体目は 19 分前に許可を求め、それからずっと、開いていないウィンドウの中でとても礼儀正しく待っています。

交換台では一番上に表示されます。番号を押し、`y` で確認して、やっていたことに戻れます。本当にコーヒーを飲みに出ているときは、[スマートフォンが鳴ります](#通知)。

### 11:40: Claude は知らない。Codex は知っている。

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/san-francisco-1918.jpg">
  <img src="docs/images/operators/san-francisco-1918-wide.jpg" alt="サンフランシスコの中国人電話交換局の交換手たち、1918 年">
</picture>

作った会社も、動いているターミナルも、もしかするとマシンも違います。[同じチームに](#互いに会話するエージェント)入れれば、互いにメッセージを書き、ファイルを送り、答えが届くと相手を起こします。

ルールを決めるのはあなたです。誰が誰を見てよいか、誰が誰と話してよいか。ログがあり、上限があり、一時停止もできます。

### 14:05: Anna は見たいだけ。触りはしない。

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-dix-1950.jpg">
  <img src="docs/images/operators/fort-dix-1950-wide.jpg" alt="交換手が電話をつなぐ間、カウンターに寄りかかって笑う兵士たち、1950 年ごろ">
</picture>

そのコードは、同僚のほうがあなたより詳しい。[そのセッションだけを共有しましょう](#ゲスト)。必要なのは ssh だけで、あなたのマシンのシェルは渡りません。

`view`、`send`、`attach`。人ごと、セッションごとにあなたが選びます。操作はすべて記録され、共有を取り消せばすぐに反映されます。

### 16:48: エージェント 2 体。ファイル 1 つ。誰も気づいていない。

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/fort-richardson-1950.jpg">
  <img src="docs/images/operators/fort-richardson-1950-wide.jpg" alt="小さな交換台の前に寄り添って座る 3 人の交換手、ケーブルが交差している、1950 年">
</picture>

それぞれが自分のクローンで順調に作業し、どちらもたった今 `checkout.ts` を変更しました。普段なら、気づくのは明日のマージのときです。

Switchboard はマシンをまたいでクローンを比べ、まだ小さな問題のうちに両方を赤で示します。

### 03:17: 停電

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/operators/montreal-1898.jpg">
  <img src="docs/images/operators/montreal-1898-wide.jpg" alt="モントリオール電話交換局にずらりと並ぶ交換手たち、1898 年ごろ">
</picture>

朝、`R` を押します。どのエージェントも元の場所に、元の名前で、[そのときの会話](#再起動後の復元)に戻ります。Claude Code と Codex はもちろん、手動で起動していたエージェントも同じです。

*上のセッションと時刻は架空のものですが、キーとコマンドは本物です。[写真](docs/images/operators/README.md)はパブリックドメインで、実際に働く交換手たちを写しています。*

## 実際の画面

<picture>
  <source media="(max-width: 767px)" srcset="docs/images/overview-phone.svg">
  <img src="docs/images/overview.svg" alt="Switchboard の概要画面: エージェントのステータス付きのセッション一覧と、選択したセッションのカラー画面">
</picture>

リストには、tmux で動いていても screen で動いていても、あなたのエージェントが表示されます。あなたを待っているエージェントが先頭に、続いて作業中またはアイドルのエージェント、最後に通常の screen セッションが並びます。`agents:` プレフィックスの付いたセッションは別のマシンで動いています。タイトルの `guests: anna (payment-gateway)` は、ゲストが接続してそのセッションを見ていることを示します。リストの下には、選択したセッションの画面が色付きで表示されます。そのタイトル行には、エージェントのアカウントの使用量上限がバーで表示されます(`5h ████▏ 84%`: ブロック 1 つが 20 % に相当し、80 % からオレンジ、90 % から赤になります)。画面に収まりきらない内容があるときは、`pgup` で遡れることを示すヒントも表示されます。

### ユーザー同士のチャット

あなたとゲストは、オーバービューを離れずにセッションの画面のすぐ横で話せます。`c` で選択中のセッションのルームを、`C` で 2 人だけの直接のルームを開きます。名前にはそれぞれ固有の色が付き、`/who` で一緒に読んでいる人がわかり、`/` で始まる行はコマンドになります。チャットの内容がセッションに入力されたり、エージェントに読まれたりすることはありません。[チャット](#チャット)を参照してください。

![フィーチャーブランチで作業中のエージェントの画面の横で、オーナーと 2 人のゲストがチャットしています](docs/images/chat-demo.svg)

デスクトップとスマートフォンのアプリを備えた、エージェントを動かす場所をお探しですか？それなら [herdr](#switchboard-と-herdr) が得意です。Switchboard は、tmux、GNU screen、herdr-core など、エージェントがすでに動いている場所で互いをつなぎ、誰が誰と話してよいかをチームで決めます。

## 目次

- [交換台の一日](#交換台の一日)
- [実際の画面](#実際の画面)
- [できること](#できること)
- [tmux と screen で作業する](#tmux-と-screen-で作業する)
- [Switchboard と herdr](#switchboard-と-herdr)
- [動作要件](#動作要件)
- [インストール](#インストール)
- [クイックスタート](#クイックスタート)
- [対話型オーバービュー](#対話型オーバービュー)
- [コマンド](#コマンド)
- [エージェントのステータス](#エージェントのステータス)
- [再起動後の復元](#再起動後の復元)
- [通知](#通知)
- [複数のホスト](#複数のホスト)
- [互いに会話するエージェント](#互いに会話するエージェント)
- [ゲスト](#ゲスト)
- [チャット](#チャット)
- [既知の制限](#既知の制限)
- [コード構成](#コード構成)
- [ロードマップ](#ロードマップ)
- [セキュリティ](#セキュリティ)
- [ライセンス](#ライセンス)

## できること

- **すべてのエージェントをひと目で確認。** オーバービューは tmux ペインのエージェントとすべての screen セッションを一覧表示し、エージェントに `waiting`、`working`、`idle` の印を付けます。あなたを待っているものが先頭に来て、`tab` で次々と移動できます。
- **アタッチせずに確認。** 選択したセッションの画面が、リストの下にライブで表示されます。コマンドラインでは `peek` が同じことを行います。
- **離席中に起きたことを確認。** `h` はエージェントの履歴を表示します。いつ作業し、待機し、アイドルだったのか、それがどれだけ続いたのか、どのツールを使い、何を尋ねたのかがわかります。
- **セッションに入力。** アタッチせずに、1 行のテキストや Enter だけを送れます。ローカルのファイルをリモートのセッションにドラッグ&ドロップまたは貼り付けするか、送るメッセージの中にパスを書くと、Switchboard が先にそれをアップロードします。
- **使用量上限を監視。** オーバービューは、選択したエージェントのアカウントについて 5 時間と週単位の使用量上限がどれだけ使われているかを表示します。80 % からはオレンジ、90 % からは赤で表示されます。
- **git に目を配る。** 1 列に、各セッションのディレクトリのブランチ、上流ブランチに対して何コミット進んでいる・遅れているか、何が変更されているかが表示されます。同じリポジトリの別々のクローン(このマシン上でも他のマシン上でも)で 2 つのエージェントが同じファイルを変更すると、作業がマージでぶつかる前に、両方が赤で表示されます。
- **アラートを受け取る。** エージェントがあなたを待ち始めたとき、またはターンを終えたときに、Switchboard は ntfy 経由のプッシュメッセージ送信、デスクトップ通知の表示、任意のコマンドの実行、オーバービューでのベル鳴動を行えます。
- **ダイアログに回答。** エージェントが許可を求めたり選択肢を提示したりしたら、オーバービューから選択できます。Switchboard はラベルの確認を求め、その間にダイアログが変わっていた場合は何も送信しません。テキストを添えて、エージェントが代わりにすべきことを伝えたり、質問に自分の言葉で答えたりすることもできます。
- **必要なときにアタッチ。** `enter` でペインまたはセッションにアタッチし、tmux では `Ctrl-b d`、screen では `Ctrl-a d` でオーバービューに戻ります。
- **エージェントを起動。** オーバービューで `n` を押すと、入力したディレクトリで新しいデタッチ状態のセッションにエージェントを起動します。どのホストでも可能で、`N` なら同じ場所で通常のシェルを起動します。`tab` でディレクトリを補完できます。続いて、フラグや環境変数を含むエージェントのコマンドをプロファイルから選ぶか、編集します。新しいセッションにはディレクトリと実行内容にちなんだ名前が付き、ターミナルのサイズが適用されます。コマンドラインでは `switchboard new` でエージェントを起動します。
- **再起動後も作業を再開。** セッションはマシンの再起動を越えて残りません。Switchboard はscreen セッションで動いていたものと tmux で動いていたエージェントを記憶し、キー 1 つで再び起動します。それぞれ元のディレクトリで元の名前のまま、エージェントは会話を再開し、その他のコマンドは新しいシェルに入力されます。Switchboard を使わずに起動したセッションや、他のホストのセッションでも機能します。
- **複数のマシンを監視。** ssh で接続できる他のホストのセッションも同じオーバービューに表示され、同じように操作できます。`switchboard host install` でホストを 1 ステップでセットアップできます。
- **エージェント同士を協調させる。** チーム内のエージェントは互いを認識し、メッセージやファイルをやり取りし、互いを待つことができます。アイドル中のエージェントは、宛てたメッセージが届くと起こされます。これはマシンをまたいでも機能し、その場合はリレーだけに使える鍵があれば足ります。上限、ログ、一時停止によって全体を制御下に置けます。各チームには専用の色が割り当てられ、セッション一覧ではメンバーの横のレーンとして、`switchboard team` では名前の背景として表示されます。また、同じチームのメンバーは一覧の中で隣り合って並びます。[チームへの常設の指示](#チームへの指示)は、新規または再開したすべてのセッションで各メンバーに届きます。
- **他の人を招き入れる。** セッションを同僚と共有できます。同僚は任意の ssh クライアントで接続し、共有されたものだけを見られます。共有の範囲は、閲覧、入力の送信とダイアログへの回答、アタッチのいずれかです。同僚の操作はすべて記録され、共有の取り消しは即座に反映されます。
- **チャットする。** あなたとゲストは、オーバービューの中で互いにメッセージを書けます。セッションのルームで画面の横に書くことも、相手に直接書くこともできます。チャットの内容がエージェントに届くことはありません。
- **Tab で補完。** コマンド、セッション、チーム、ゲスト、ホスト、さらに開いているダイアログの選択肢まで、bash、zsh、fish で補完できます。[Tab 補完](#tab-補完) を参照してください。
- **複数のエージェントに対応。** Claude Code、Codex、Gemini CLI、Qwen Code、GitHub Copilot CLI はフック経由で、aider は通知コマンド経由で、その他のスクリプトやエージェントは `switchboard notify` でステータスを報告します。

## tmux と screen で作業する

Switchboard は tmux でも GNU screen でも動き、両方を混ぜて使えます。設定は不要です。インストールされているものが使われ、どちらか一方で十分です。ある 1 つの作業スタイルを前提としており、それに従うと最も力を発揮します。

1. **ペインまたはセッションごとにエージェント 1 つ。** エージェントごとに専用の tmux ウィンドウか screen セッションを用意します。通常はプロジェクトまたは Git クローンごとに 1 つです。エージェントは名前で指定するので、プロジェクト名を付けます。

   ```sh
   tmux new -s api -n api -c ~/src/api      # tmux: the name of the window counts
   screen -S api                            # screen: the name of the session counts
   ```

   そのあと、その中でエージェントを起動します。最初からエージェントとして印が付いたセッションを、1 ステップで用意することもできます。

   ```sh
   switchboard new api --in tmux -C ~/src/api -- your-agent --resume
   switchboard new api --in screen -C ~/src/api -- your-agent --resume
   ```

2. **終了せず、デタッチする。** tmux では `Ctrl-b d`、screen では `Ctrl-a d` で離れます。ssh 接続が切れてもエージェントは動き続け、いつでも戻れます。
3. **エージェントが動くマシンで作業する。** `ssh -t host` でログインし、そこで `switchboard`(または `swb`)を起動します。切断後もオーバービュー自体を動かし続けるには、専用の tmux ウィンドウか screen セッションで起動します。
4. **本格的な作業のときだけアタッチする。** オーバービューで誰があなたを必要としているかを確認し、簡単なダイアログに答え、短い返信を送ります。エージェントとじっくり話したいときは `enter` でアタッチし、デタッチしてオーバービューに戻ります。

### 何が違うか

| | tmux | GNU screen |
|---|---|---|
| 一覧に出るもの | エージェントが動いているすべてのペイン。他のペインのシェルやエディターは出ない | 通常のシェルも含むすべてのセッション |
| 名前 | ウィンドウに名前を付けていればその名前、なければディレクトリ名。同じウィンドウの 2 つ目のエージェントは `NAME-2`。他のペインの隣に移したペインは名前を保つ | セッションの名前 |
| 名前の変更(チームも追従) | `tmux rename-window -t api gateway` | `screen -S api -X sessionname gateway` |
| `enter` | ペインを専用のビューで表示 | `screen -x` |
| オーバービューに戻る | `Ctrl-b d`。オーバービューが同じ tmux で動いていれば、アタッチ時に tmux が表示するキー | `Ctrl-a d`。オーバービューが screen で動いていれば `Ctrl-a a d` |
| アタッチしている他の人 | 同じウィンドウを見ていない限り、自分のウィンドウとそのサイズを保つ | あなたのターミナルのサイズになる |
| さかのぼれる行数 | 2000、または `history-limit` | Switchboard が起動したものは 1000、それ以外は 100、または `defscrollback` |
| マウス | tmux 自身の設定 `set -g mouse on` または `off` | オーバービューの `M` |
| エージェントの終了後 | 手動で起動したペインは、閉じるまで `exited` として残る | シェルが終わるまでセッションが残る |
| [再起動後の復元](#再起動後の復元) | エージェントを、それぞれ元の tmux セッションに復元 | 通常のシェルも含むすべてのセッション |
| [ゲストとの共有](#ゲスト) | エージェントのペインのみ。0.25.0 より前の共有は、共有し直すまで screen だけが対象 | セッション |
| 必要なバージョン | 3.2 以降。3.0 でも動くが、全員が最も小さいターミナルのサイズになる | 4.09 以降 |

それ以外はどちらも同じです。ステータス、ライブ画面、履歴、入力、ダイアログへの回答、メッセージ、起こすこと、チーム、使用量上限、通知、他のホスト、エージェントのその場での再起動がこれに当たります。

一覧には `tmux work:2.1` のように、エージェントが tmux のどこにいるかが表示され、ペインを移動しても追従します。tmux サーバーが自ら、あるいはマシンとともに終了した場合、そのエージェントはそれぞれ元の tmux セッションに復元できます。tmux のエージェントにアタッチしたゲストに見えるのはそのペインだけで、他のウィンドウが見えることはありません。

### 新しいエージェントが起動する場所

オーバービューの `n` と `N` は、最初は tmux、その後はそのホストで最後に使った方から始まります。もう一方は `up` と `down` で選べます。`switchboard new` は自身が動いている方を使い、それ以外では screen を、screen がない環境や、macOS 付属のもののように screen が古い環境では tmux を使います。`--in tmux` と `--in screen` は 1 回の呼び出しにだけ効きます。常に同じ方から始めるには、`~/.config/switchboard/config.toml` で設定します。

```toml
[start]
multiplexer = "tmux"
```

どちらを使うかはあなた次第です。tmux はより広く使われていて、複数のペインを並べて表示できます。screen ではセッションごとに独立したプロセスなので、1 つがクラッシュしても他を巻き込みません。tmux はすべてを 1 つのサーバーで保持します。

### herdr-core

Switchboard は、Herdr アプリの土台となるランタイム [herdr-core](https://github.com/herdrdev/herdr-core) とも連携します。その中のエージェントも同じ一覧に表示され、同じチームに入れます。tmux についての説明がそのまま当てはまりますが、次の点が異なります。

- **エージェントの検出。** herdr-core に状態を報告するエージェントは自動的に表示されます。Switchboard がフックや画面から認識できるエージェントも同様です。一覧を見ただけで herdr-core が起動することはありません。
- **エージェントの起動。** `--in herdr-core`、オーバービューの `up` と `down`、または `multiplexer = "herdr-core"` を使います。herdr-core が動いていなければ起動します。
- **オーバービューに戻る**には `Ctrl-\` を押します。ゲストは `Ctrl-b d` で抜けます。
- **名前の変更。** herdr-core はターミナルの名前を変更できないため、名前はラベルに保存します：`herdr-core label t7 switchboard.name=gateway`。
- **アタッチの有無。** herdr-core からは分からないため、一覧には表示されません。
- **復元。** Switchboard がエージェントを再び起動します。herdr-core がターミナルを残していれば（`--keep`）、同じターミナルで起動します。
- **共有。** Switchboard が herdr-core に対応する前に作成した共有は、もう一度付与するまで herdr-core には適用されません。
- **内部に壁はありません。** herdr-core 内のどのエージェントも、herdr-core のコマンドで、その中のすべてのターミナルを読み取り、操作できます。チームを設定してもこれは変わりません。

以前のターミナルアプリ herdr 0.9 は独自のターミナルを持っており、Switchboard には表示されません。

### ヒント

- **専用の tmux サーバー。** デフォルト以外のサーバー(`tmux -L`、または独自の `TMUX_TMPDIR`)にいるエージェントは、フックを通じて見つかります。
- **起動し直すエージェント。** `tmux respawn-pane` は Switchboard にとって新しいセッションの始まりになり、古いセッションの未読メッセージは失われます。`switchboard restart` なら保たれます。
- **コピーモードと同期ペイン。** コピーモードの tmux ペインではテキストが失われ、`synchronize-panes` がオンの間はウィンドウのすべてのペインに届いてしまうため、Switchboard はこれらの場合に入力を拒否します。
- **screen のウィンドウ。** screen セッションには複数のウィンドウがあり得ます。フックで報告するエージェントは自分のウィンドウも報告し、Switchboard はそのウィンドウを読み取り、そこに入力します。フックがなければウィンドウ 0 を使うので、エージェントは最初のウィンドウで起動するか、`peek`、`type`、`answer` に `-w` を付けてください。tmux ではエージェントごとに独自の項目があるので、選ぶ必要はありません。
- **tmux や screen の中のオーバービュー。** screen では自身のセッションに `(here)` が付き、アタッチできません。tmux の中では、`enter` は tmux を入れ子にせず、そのペインに切り替えます。
- **スクロールバック。** オーバービューの `PgUp` と `peek -n 0` で表示できます。行数を増やすには `~/.tmux.conf` に `set -g history-limit 10000`、または `~/.screenrc` に `defscrollback 10000` を設定します。どちらも変更後に開いたウィンドウに適用されます。
- **複数人での閲覧。** 複数のターミナルから同じエージェントに同時にアタッチできます。全員が同じエージェントに入力します。
- **ターミナルの幅。** tmux では、同じウィンドウを見ている人がそのサイズを共有します。screen では、Switchboard 経由でアタッチすると、もっと広い、あるいは狭いターミナルがまだどこかでアタッチされていても、ウィンドウがあなたのターミナルに合わせられます。素の `screen -x` ではその場合、古いサイズのままです。もう一方のターミナルはアタッチされたまま新しいサイズを表示します。そこで `Ctrl-a F` を押すと、ウィンドウが再びそちらに合わせられます。
- **0.23.0 より前のバージョンから更新した後**は、`switchboard mcp install` をもう一度実行してください。`TMUX` と `TMUX_PANE` も渡すようになり、tmux のエージェントもツールを使えます。

## Switchboard と herdr

[herdr](https://herdr.dev) は、ターミナルで多数のコーディングエージェントを動かすための、もうひとつのオープンソースツールです。どちらも、どのエージェントが作業中で、どれが完了し、どれがあなたを待っているかをひと目で示し、どちらも ssh で他のマシンにアクセスできます。ただし、土台が異なります。

- **herdr は独自のターミナルマルチプレクサーで**、エージェントを中心に作り直されています。エージェントは herdr のペイン、タブ、ワークスペースで動き、デタッチしてもバックグラウンドのサーバーがそれらを動かし続け、複数のエージェントを並べてライブで見られます。
- **Switchboard は、すでにあるものの上に載ったコントロールルームです。** tmux、GNU screen、そして [herdr-core](#herdr-core)。 エージェントは手動で起動したものも含め通常のペインやセッションで動き、デーモンを持たない Switchboard がなくても動き続けます。一度に見る画面は 1 つで、本格的な作業には アタッチします。

| | herdr(ターミナルアプリ) | Switchboard |
|---|---|---|
| エージェントが動く場所 | herdr 独自のサーバーのペイン | tmux のペイン、GNU screen セッション、herdr-core のターミナル(既存のものも可)を 1 つの一覧に混在 |
| ツールが落ちたとき | herdr サーバーがエージェントを保持する。サーバーを完全に再起動するとレイアウトは戻るが、プロセスは戻らない | tmux、screen または herdr-core がエージェントを保持する。Switchboard には失われるサーバーがない |
| 複数のエージェントを同時に | タイル状のペインを並べてライブ表示 | ステータス付きのリストと、選択したエージェントのライブ画面 |
| ステータス | エージェントのプロセスと画面下部を、20 以上のエージェント向けの検出ルールで判定。一部のエージェントは自ら状態を報告する | Claude Code、Codex、Gemini CLI、Qwen Code、GitHub Copilot CLI のフック、aider の通知コマンド、それ以外は `switchboard notify`。Claude Code と Codex では画面の読み取りをフォールバックとして使用 |
| ダイアログ | ペインに入力するか、ソケット API 経由でキーを送る | 画面から読み取り、選択肢のラベルで回答する。オーバービューからでもコマンドラインからでも可能で、ダイアログの表示内容と照合して確認する |
| 他のマシン | `herdr machine add`、SSH 経由、各マシンに herdr サーバーが必要 | 設定の `[[host]]`、システムの ssh と `~/.ssh/config` を使用。利用していない間はホスト上で何も動かない |
| エージェント同士の協調 | エージェントがペインを開き、他のペインを読み、入力し、互いを待つためのソケット API。ドキュメントにはエージェント間のアクセス制御の記述がない | MCP ツールによるメッセージとファイル。誰が誰を見て誰と話せるかはチームで決まり、アイドル中のエージェントは起こされる。上限、一時停止、ログがあり、ホストをまたいでも機能する。エージェントが互いのターミナルに入力することはない |
| 他の人 | 複数のクライアントが 1 つのサーバーにアタッチできる。ゲストアクセスについての記述はない | Switchboard 独自の SSH サーバーを通じた[ゲスト](#ゲスト)。セッションごとに閲覧、送信、アタッチを設定でき、監査ログもある |
| 通知 | herdr 内で、ターミナルまたはシステム通知として、サウンド付き | ターミナルベル、デスクトップ、ntfy プッシュ、または任意のコマンド |
| プラットフォーム | Linux、macOS、Windows | Linux、macOS、BSD 系。tmux または GNU screen が動く場所ならどこでも |
| ライセンス | Apache-2.0 | Apache-2.0 |

エージェントを中心に作られた新しいターミナルワークスペースで、ペインを並べ、多数のエージェントを検出したいなら herdr が向いています。herdr が面倒を見るのは自身のペインのエージェントで、ドキュメントによれば tmux セッションの中は見ません。エージェントが手元のマシンやサーバーの tmux や screen で動いていて、今後もそうあるべきで、アタッチせずにダイアログに答えたい、権限を絞って他の人を招き入れたい、あるいは自分で決めたルールの下でエージェントを協調させたいなら、Switchboard が向いています。詳細は [wiki](https://github.com/jagottsicher/switchboard/wiki/switchboard-and-herdr) にあります。

herdr に関する記述は、2026 年 12 月時点の herdr.dev のドキュメント(バージョン 0.9.5)に基づいており、そのターミナルアプリについてのものです。herdr には別途ネイティブアプリとモバイルアプリもあります。内容はその後変わっている可能性があります。訂正は issue で歓迎します。

### Switchboard が加えるもの

これらのツールには、それぞれ Switchboard より優れた点があります。herdr と各社のデスクトップアプリは、ウィンドウを並べて表示でき、Windows で動き、スマートフォン用のアプリもあります。Switchboard が受け持つのは、その間にあるものです。

- **すべての場所を 1 つの一覧に。** すべてのマシンの tmux、GNU screen、herdr-core。
- **会社の垣根を越えるメッセージ。** Claude Code は、自分のほかのセッションには自力で連絡できます。Switchboard はさらに Codex、Gemini CLI、Qwen Code、GitHub Copilot CLI とつなぎ、ファイル、受信箱、ログを備えています。
- **エージェント間のルール。** 誰が誰を見て、誰と話すかをチームが決めます。
- **ほかの人には、決めたセッションだけ。** [ゲスト](#ゲスト)にできるのは、見る、入力する、アタッチすることだけです。
- **ラベルで答えるダイアログ。** 同じダイアログがまだ開いていることを確かめてから答えます。
- **マージ前の警告。** 別々のクローンのエージェントが同じファイルを変更すると知らせます。

herdr-core の中では、どのエージェントも herdr-core 自身のコマンドですべてのターミナルを使えます。Switchboard のチームを設定しても、これは変わりません。

## 動作要件

- Linux またはその他の Unix 系システム
- tmux(3.2 以降)または GNU screen(4.09 と 5.0 でテスト済み)。どちらか一方で十分です
- 任意：[herdr-core](https://github.com/herdrdev/herdr-core)（0.1.23 で確認）
- ソースからビルドする場合は Go 1.26 以降
- 他のホストを使う場合: パスワード入力なしの ssh アクセス(例: ssh エージェントに登録した鍵)

## インストール

### パッケージマネージャー

Debian、Ubuntu およびその派生ディストリビューション(amd64、arm64、armhf)では、署名付きの apt リポジトリから Switchboard をインストールします。

```sh
curl -fsSL https://pkg.switchboard.jens-schendel.com/signing-key.asc | sudo gpg --dearmor -o /usr/share/keyrings/switchboard.gpg
echo "deb [signed-by=/usr/share/keyrings/switchboard.gpg] https://pkg.switchboard.jens-schendel.com/apt stable main" | sudo tee /etc/apt/sources.list.d/switchboard.list
sudo apt update
sudo apt install switchboard-tui
```

Fedora、RHEL とその派生ディストリビューションでは rpm リポジトリを使います。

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

openSUSE も同じリポジトリを使いますが、専用のファイルが必要です。三つの点が異なるためです。zypper が読むのは `/etc/yum.repos.d/` ではなく `/etc/zypp/repos.d/` であること。zypper の `gpgcheck=1` はリポジトリインデックスの署名も要求しますが、このリポジトリはそれを持たないこと(dnf は既定でインデックスを検証しないため、上のブロックではそのまま使えます)。そして openSUSE 自身が `switchboard` という名前の無関係なパッケージ(elementary OS の設定アプリ)をはるかに高いバージョン番号で提供しているため、`priority` でこちらが上書きされないようにする必要があること。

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

各パッケージは引き続き署名鍵で検証されます。それが `pkg_gpgcheck=1` の役割です。また `zypper update` は無関係なパッケージで置き換える代わりに「the following package update will NOT be installed: Switchboard」と報告します。

macOS と Linux では、Homebrew が tap からインストールします。

```sh
brew install jagottsicher/switchboard/switchboard
```

apt と dnf のパッケージは、screen も tmux もない場合に GNU screen を一緒にインストールします。パッケージは`switchboard` を `/usr/bin`(Homebrew では独自の `bin`)に配置し、短縮名 `swb` を追加します。更新はいつもの `apt upgrade`、`dnf upgrade`、`zypper update`、`brew upgrade` で行えます。`.deb` と `.rpm` ファイルは各リリースにも添付されています。

パッケージ名は `switchboard` ではなく `switchboard-tui` です。同名の無関係なプログラム(elementary OS の設定アプリ)が多くのディストリビューションではるかに高いバージョン番号で提供されており、apt や zypper が代わりにそちらを選んでしまうためです。変わるのはパッケージ名だけで、プログラム自体は引き続き `switchboard`、短縮名も `swb`、設定も `~/.config/switchboard/config.toml` のままです。旧名――`switchboard`、またはその後の `switchboard-ai-tui`――でのインストールは `dnf upgrade` と `zypper update` が自動的に引き継ぎます。apt は新しいパッケージが実際に導入されたときにのみ引き継ぎを行うため、一度だけ `sudo apt install switchboard-tui` が必要です。

### リリースバイナリ

各 [リリース](https://github.com/jagottsicher/switchboard/releases) には、Linux(amd64、arm64、ARMv7、ARMv6)、macOS(amd64、arm64)、FreeBSD(amd64、ARMv7)、OpenBSD と NetBSD(amd64、arm64)向けのビルド済みバイナリがあります。お使いのプラットフォーム用のアーカイブをダウンロードして検証し、バイナリを `PATH` に含まれるディレクトリに置いてください。

```sh
sha256sum -c --ignore-missing checksums.txt
tar xzf switchboard_*_linux_amd64.tar.gz
install -m 0755 switchboard ~/.local/bin/
```

更新するには、新しいリリースで同じ手順を行います。

### ソースから

```sh
go install github.com/jagottsicher/switchboard/cmd/switchboard@latest
```

バイナリは `$(go env GOPATH)/bin`、通常は `~/go/bin` に置かれます。このディレクトリが `PATH` に含まれていることを確認してください。`~/.local/bin` など別の場所にインストールするには `GOBIN` を設定します。最新リリースではなく現在の開発版を使うには `@develop` を指定します。

```sh
GOBIN=~/.local/bin go install github.com/jagottsicher/switchboard/cmd/switchboard@develop
```

更新するには同じコマンドをもう一度実行します。`switchboard --version` で現在のバージョンを確認できます。

### エージェントの設定

Switchboard のインストールで終わりではありません。パッケージはマシン全体にインストールされますが、フックとステータスライン用コマンドは各ユーザーの設定に入るため、各ユーザーがエージェントを動かすすべてのマシンで一度ずつ設定します。

```sh
switchboard hooks install                  # Claude Code
switchboard hooks install --agent codex    # Codex, if you use it
```

このコマンドは変更内容を表示し、先に確認を求め、バックアップを書き出します。設定しなくても Switchboard はセッションを一覧表示し、画面から状態を読み取りますが、次の制限があります。

- 使用量の上限はステータスライン用コマンドから得るため、概要に表示されません。
- メッセージが届いてもエージェントは起こされません。
- `restore` は正確な会話を再開できず、そのディレクトリの最新の会話で代用します。
- 状態の精度が下がります。たとえば権限ダイアログに気づくのが遅れます。

Claude Code の場合は、`~/.claude/settings.json` の `env` セクションに `CLAUDE_CODE_DISABLE_MOUSE=1` も設定します（そのセクションにすでにこの変数がある場合を除く）。設定しないと Claude Code はマウストラッキングをオンにし、何度もオンに戻すため、screen の中ではマウスを動かすたびに `35;28;55M` のようなテキストがエージェントに届きます。Switchboard が起動するエージェントにはもともとこの変数が渡されるので、この設定は自分で起動するエージェントのためのものです。`hooks uninstall` はこの変数を残します。すでに動いているエージェントは、再起動したときに反映します。

Switchboard を別のパスに移動した後や、これらの機能が動かなくなったときは、もう一度実行してください。フックにはバイナリの絶対パスが含まれており、設定ファイルを書き直すツールによってフックが消されることがあります。`switchboard hooks print` で、そこに入るべき内容を確認できます。ほかのホストでは `switchboard host install` がフックを設定します（[複数のホスト](#複数のホスト)を参照）。

### 短縮名 `swb`

`swb` は Switchboard の短縮名です。同じプログラムなので、どのコマンドもどちらの名前でも同じように動作し、ヘルプには使った名前が表示されます。apt と rpm のパッケージ、および Homebrew はこれを作成します。アーカイブと `go install` は作成しないので、その場合はバイナリの隣にリンクを作るか、シェルのエイリアスとして、自分で短縮名を追加してください。

```sh
ln -s switchboard "$(dirname "$(command -v switchboard)")/swb"  # works in scripts and over ssh
alias swb=switchboard                                        # interactive shells only
```

リンクはバイナリを指すので、Switchboard を更新すると `swb` も更新されます。

### Tab 補完

bash、zsh、fish では、Tab が `switchboard` と `swb` のコマンドライン全体を補完します。コマンドとフラグだけでなく、その時点で実際に存在する値も、短い説明付きで候補になります。

- **セッション**は、名前、数字を入力した場合は PID、または名前の一部で見つかります。`peek gate` は `api-gateway` を見つけます。あなたを待っているセッションが先頭に並び、他のホストのセッションは `HOST:NAME` と表示されます。
- **行の残りに合う値**：`team remove --from shop` はそのチームのメンバー、`unshare api --from` は共有を受けているゲスト、`tell` はこのセッションが書き込めるエージェントを候補にします。
- `answer SESSION` の後には**開いているダイアログの選択肢**、`--reply` の後にはメッセージ、そのほかチャットルーム、チャットで共有されたファイル、設定と `~/.ssh/config` のホストが候補になります。
- あなたにしかわからないテキストが必要な場所では、何を入力すべきかをヒントで示します。fish はヒントを表示できません。

パッケージと Homebrew は補完も一緒にインストールします。インストール後に新しいターミナルを開いてください。それ以外の場合は、シェルの起動ファイルに 1 行追加してください。

```sh
eval "$(switchboard completion bash)"       # ~/.bashrc
eval "$(switchboard completion zsh)"        # ~/.zshrc
switchboard completion fish | source        # ~/.config/fish/config.fish
```

Tab は読み取るだけです。何も変更せず、他のホストに接続することもありません。他のホストのセッションは、そのホストへの ssh 接続がすでに開いている場合を除き、オーバービューまたは `list --on HOST` が最後に見たものです。`switchboard completion powershell` は PowerShell 用のスクリプトを出力しますが、テストは比較的少なめです。

### 設定ファイル

Switchboard は設定なしでも動作します。設定は `~/.config/switchboard/config.toml`（または `$XDG_CONFIG_HOME/switchboard/config.toml`）に書きます。オーバービューは初回起動時にこのファイルとディレクトリを作成し、すべての設定を例としてコメントアウトした状態で書き込みます。必要な行の先頭の `#` を消すだけで使えます。既存のファイルを変更することはありません。apt と rpm のパッケージは同じファイルを `/usr/share/doc/switchboard-tui/config.example.toml` としてインストールし、アーカイブには `config.example.toml` として含まれています。パッケージはユーザーごとではなくマシン全体にインストールされるため、このファイルを自分で作成することはできません。

## クイックスタート

エージェントを動かしているマシン上で次を実行します。

```sh
switchboard hooks install                                # agents report their status
switchboard new api -C ~/src/api -- your-agent --resume  # or use your existing sessions
switchboard                                              # open the overview
```

フックは Claude Code、Codex、Gemini CLI、Qwen Code、GitHub Copilot CLI 向けに提供されています。[エージェントのステータス](#エージェントのステータス) を参照してください。フックがなくても Switchboard は画面から Claude Code と Codex を認識でき、他のエージェントは `switchboard notify` で報告できます。

## 対話型オーバービュー

コマンドを付けずに `switchboard`(または `swb`)を実行すると、オーバービューが開きます。上部には、このマシンと[設定済みのホスト](#複数のホスト)の tmux のエージェントとすべての screen セッションが、ホストの区別なく混ざり合って一覧表示され、入力を待っているエージェントが先頭に来て、次に作業中、アイドルの順になり、エージェントのいない screen セッションは最後です。これらの各グループの中では、最も最近変化したものが先頭に来ます。エージェントの場合はステータスが最後に変わった時刻、エージェントのいないセッションの場合は画面が最後に見た目で変化した時刻です。`overview.group_by_host`([設定ファイル](#設定ファイル)参照)を設定すると、0.12.1 より前の Switchboard と同じように、代わりにホストでソートします。`switchboard list` も同じ設定に従います。

セッションに手で attach し、それが素の shell であれ、ほかの作業のために一時停止したエージェントであれ、そのあと detach すると、そのセッションは通常の working や idle のセッションより上に戻ってきます。ただし、今まさにあなたを待っているセッションより上に来ることはありません。その方法で最も最近使われたたった一つのセッションです。以前のどこかの時点でそのように使われたものの、もう最も最近のものではないセッションは、ずっと最上部に積み上がり続けることも、誰も attach したことのないセッションと一緒に最下部に沈むこともなく、代わりに idle のエージェントの間に収まります。Switchboard の中でこのように attach した場合は常にすぐ気づかれます。Switchboard の外で、たとえば素の `screen -x` で attach した場合は、オーバービューか `switchboard serve` がちょうどそのときそのセッションをポーリングしている間だけ気づかれます。[既知の制限](#既知の制限)を参照してください。

下部には、選択したセッションの画面が色付きで表示され、ライブで追従します。`PgUp` で遡っている間は追従が一時停止し、最後までスクロールし直すか `esc` を押すまで、同じ行を色なしで表示し続けます。最後により広いターミナルで動いていたセッションの、ビューより幅の広い行は折り返されます。ビューのタイトル行には、選択したエージェントのアカウントの[使用量上限](#使用量の上限)も表示されます。リストはターミナルの最大 5 分の 2 を占め、セッションがそれより多いときはスクロールします。残りは画面表示のために空けておかれます。オーバービューは 2 秒ごとに更新されます。

| キー | 操作 |
|---|---|
| `↑`/`↓`, `k`/`j`, `g`/`G` | セッションを選択。`↑`/`↓` と `k`/`j` はリストの端で反対側に回り込みます |
| `tab`/`shift+tab` | あなたを待っている次または前のエージェントへ移動(どのホストでも) |
| `enter` | ペインまたはセッションにアタッチ。tmux では `Ctrl-b d`、screen では `Ctrl-a d` でオーバービューに戻る |
| `PgUp`/`PgDn` | 選択したセッションの画面をスクロールバックへ遡り、また進める。`esc` でライブ画面に戻る |
| `s` | 1 行入力し、Enter 付きで選択したセッションに送る。空行なら Enter だけを送る。エージェントが Switchboard の読み取れるダイアログ(Claude Code と Codex のもの)を表示している間は何も送らず、次の `s` でその行をもう一度提示する(`switchboard type` も `--force` なしでは拒否する) |
| `M` | 選択したセッションのマウストラッキングをオフにする、または再びオンにする(下記参照) |
| `h` | 選択したエージェントの画面の代わりに履歴を表示、もう一度押すと戻る |
| `m` | 選択したセッションが送受信したメッセージを表示、もう一度押すと戻る |
| `i` | 選択したセッションのチームへの常設の指示を、エディタで書くか変更する([チームへの指示](#チームへの指示) を参照) |
| `t` | チームを表示して変更する：メンバーの追加と削除、チームの作成、名前や色の変更、削除（[オーバービューでのチーム](#オーバービューでのチーム) を参照） |
| `c` | 選択したセッションのチャットを開いて書き込む。画面の横に、幅の狭いターミナルでは画面の代わりに表示される([チャット](#チャット)を参照) |
| `C` | 1 人の相手との直接のチャットを開く。`tab` で相手を選ぶ |
| `n` | 新しいエージェントを起動: ディレクトリを入力し、次にコマンドを選ぶか編集すると、意図的に移動したセッションのホストで起動する。意図的に選んだセッションがなければローカルで起動する(たとえば再起動直後、復元されたリモートセッションしか一覧にない場合)。`tab` でディレクトリを補完。`up` と `down` で tmux か screen を、次にコマンドを選び、`ctrl+r` で以前の会話を再開 |
| `N` | `n` と同じ方法で、エージェントなしのログインシェルを持つ新しいセッションを起動 |
| `R` | ホストの再起動前に動いていたセッションを、`y` で確認した後に再び起動。`f` なら代わりにそれらを忘れる([再起動後の復元](#再起動後の復元)を参照) |
| `x` | 確認のうえ、選択したエージェントをそのセッションで再起動し、同じ会話を続けます。`y` の代わりに `a` を押すと、そのホストの待機中のエージェントすべてが対象です |
| `I` | ほかのホストのチームへの招待を読み、回答します。未回答の招待がある間だけ表示されます |
| `1`–`9` | 待機中エージェントのダイアログにその選択肢で回答。`y` でラベルを確認するか、`t` でテキストを添える |
| `/` | セッション名、ステータス、ディレクトリ、メッセージで絞り込み。`esc` で絞り込みを解除 |
| `a` | エージェントのみ、またはすべてのセッションを表示 |
| `r` | 今すぐ更新(オーバービューは自動で更新されるため、キーヘルプには表示されない) |
| `q` | 終了 |

選択したセッションが、選択肢を読み取れるダイアログで待機しているとき、キーヘルプに `1-N answer` が表示されます。数字を押すと、Switchboard はダイアログを読み直し、たとえば `Answer 41207.billing-api with y, t adds text (other key cancels): 3 "No"` のように尋ねます。選択肢を送るのは `y` だけです。送信の直前にもう一度画面を読み取り、同じダイアログが表示されていなければ何も送りません。

`t` は、選択肢に添えるテキストを尋ねます。

- 許可ダイアログで "No" を選んだ後は、テキストでエージェントが代わりにすべきことを伝えます。Switchboard は選択肢を送り、エージェントが空の入力行を表示するまで待ってから、テキストを次のプロンプトとして入力します。入力行に未送信のテキストが残っている場合は、両者が 1 つのプロンプトとして送られないよう、テキストを入力せずにその旨を知らせます。
- 質問ダイアログの "Type something." は、ダイアログ内にテキストフィールドを開きます。Switchboard は、画面に同じ質問が表示され、その選択肢が選択されている場合にのみテキストを入力し、フィールドに入力どおりのテキストが表示されている場合にのみ Enter を押します。この選択肢では、`y` でもテキストを尋ねます。

ダイアログがテキストを選択肢として受け取る可能性がある間は、テキストを入力することはありません。エージェントの準備が時間内に整わない場合や、フィールドに別の内容が表示されている場合、Switchboard は処理を止めてその旨を知らせます。アタッチして確認してください。

**ファイルのアップロード。** 既存のファイルへのパス――ターミナルにドロップしたもの、クリップボードから貼り付けたもの、あるいは `s` や `switchboard type` で入力する行の一部であるもの――は、送信される前に選択したセッションの作業ディレクトリにアップロードされ、テキスト中のパスはアップロード後のパスに置き換えられます。`s` を開かずにリストに直接ドロップすると、何も入力・送信せずにすぐアップロードされます。これは画像だけでなくどんなファイルにも使え、ターミナルがどんな引用符やエスケープを付けても構わず、WSL 環境の Windows 側でコピーした Windows のパス（クリップボード上の見た目のまま、引用符があってもなくても構いません: `"C:\Users\...\x.png"`)にも対応します。保存先に同名のファイルが既にあっても上書きされることはなく、番号が付けられます。これが当てはまる場合、フッターに "drop/paste a path to upload" と表示されます。アップロードされるのは、Switchboard 自身がそのホストに持つ接続を通じて到達する**リモート**セッションに対してだけで、設定済みのホストを選んでいるときの通常の場合です。ローカルのセッションは既に有効なパスを持っているため、そこには何もアップロードされません。また、別のマシンに自分でログインしてそこで Switchboard を起動して到達するセッションは、自分自身のファイルしか見えず、入力やドロップを行ったマシンのファイルは見えません。アップロードしたファイルは git の作業ツリーの中で未追跡のファイルとして残るため、後でそこで `git add -A` のようなコマンドを実行するエージェントが、意図せずそれをコミットしてしまうことがあります。これは、リモートホスト側でもたまたま有効なパス——たとえば同じリポジトリが両方のマシンで同じ場所にクローンされている場合——にも当てはまります。その場合、ローカルのコピーがそこにアップロードされ、メッセージはすでにそこにあるファイルではなく、アップロードされた方を指すようになります。`switchboard type --no-upload` を使うと、パスを書き換えずにテキストをそのまま入力します。

`h` は下部の表示を、選択したセッションの画面とその履歴との間で切り替えます。履歴は `switchboard history` でも出力できます。

```
14:02:11      working    1m32s  Read, Bash ×2, Edit
14:03:43      waiting      12s  Permission requested: Bash
14:03:55      working    2m10s  Bash, Edit
14:06:05      idle       4m06s+
```

各行は 1 つのステータスにあった期間を表し、開始時刻、継続時間(継続中は `+`)、エージェントが使ったツールまたは尋ねた内容を示します。履歴はフックと `notify` が報告するイベントから作られるので、Esc による中断のようにフックイベントを送らない変化は含まれません。セッションの最新 2000 件のイベントが対象で、イベントログはセッションの終了時に削除されます。

セッション内のプログラムはマウストラッキングをオンにできます。screen はその設定をセッションごとに保持し、アタッチするたびに端末でもオンにします。プログラムがオフにしないまま終了またはクラッシュすると、以後マウスを動かすたびに `35;28;55M` のようなテキストが表示されます。`M` はプログラムに何も送らずに外部からこれをオフにし、もう一度押すと再びオンにします。Claude Code は自分でマウストラッキングをオンにし、動作中は何度もオンに戻します。screen 4 はそのマウスレポートをこのようなテキストに変えてしまいます。そのため、Switchboard が起動するエージェントには、コマンドや `-e` が変数を自分で設定していない限り `CLAUDE_CODE_DISABLE_MOUSE=1` が渡されます。別の方法で起動したエージェントでは、`M` でトラッキングをオフのまま保つことはできません。`switchboard hooks install` が `~/.claude/settings.json` にこの変数を設定します（[エージェントの設定](#エージェントの設定)を参照）。エージェントは再起動するとこれを反映します。`M` でこのようなエージェントのマウスをオフにすると、ステータス行にその旨が表示されます。

`n` と `N` は、オーバービューを起動したディレクトリを提案します。別のホストでは、そこで選択しているエージェントの親ディレクトリ、またはホームディレクトリを提案します。`tab` は、そのホスト上でシェルと同じようにディレクトリを補完します。候補はディレクトリだけで、名前がドットで始まる場合は隠しディレクトリも含まれ、複数が一致するときは 2 回目の `tab` で一覧を表示します。新しいセッションには、ディレクトリと実行内容にちなんだ名前が付きます。エージェントならコマンドのプログラム名、シェルなら `sh` です。`~/src/billing.api` では、`n` は `billing-api-claude` を、`N` は `billing-api-sh` を起動します。名前がすでに使われている場合は、`billing-api-claude-2` のように番号が付きます。エージェントのセッションは、ホストのログインシェルを通じてコマンドを実行します。これは対話型ターミナルの `PATH` と完全に同じではありません。ログインシェルは `~/.bashrc` ではなく `/etc/profile` と `~/.profile`（または `~/.bash_profile`）を読みます。そのため Switchboard は、自身の `PATH` か、`npm` や `nvm` などのインストーラーがプログラムを置く場所でエージェントを見つけると、そのディレクトリを追加します。エージェントが `/exit` などで終了しても、セッションは一緒には終了せず、`Close this session? [y/N]` と尋ねます。`y` でセッションを閉じ、それ以外の入力（`Enter` や `Ctrl-C` も含む）では同じディレクトリのログインシェルでセッションを開いたままにし、エージェントは `exited` と表示されます。コマンドが失敗した場合は、先に終了ステータスを表示するので、問題をすぐに確認して直せます。たとえば設定で絶対パスを指定するか（後述）、`~/.profile` から `~/.bashrc` を読み込むようにします。`switchboard new` と `restore` も同じ方法でセッションを起動します。新しいウィンドウには、screen がデタッチ状態のセッションに与える 80×24 ではなく、オーバービューが動いているターミナルのサイズが適用されます。そのため、オーバービューで全体が表示され、アタッチしたときにはターミナル全体を使えます。`switchboard new` もターミナルで実行されたときは同じように動作します。新しいセッションは表示されるとすぐに選択されます。"agents only"（`a`）やフィルターで隠れてしまう場合、オーバービューはそれらをオフにしてその旨を表示します。`~` はそのホストのホームディレクトリを表します。

`n` または `N` がディレクトリを尋ねている間、両方がインストールされていれば、`up` と `down` で tmux と screen を選べます。矢印で変わる部分は色付きで表示されます。最初は tmux、その後はそのホストで最後に使った方です。ディレクトリの次に、`n` はエージェントのコマンドを尋ねます。ここでは `up` と `down` でエージェントを選び、`ctrl+r` でコマンドを新規開始と以前の会話の再開との間で切り替えます(例: `claude` と `claude --resume`)。`enter` を押す前に行を編集して、フラグを追加したり、前に環境変数を置いたりできます。`esc` でディレクトリに戻ります。次のエージェントは前回の選択で起動し、`ctrl+r` はオフに戻ります。別のコマンドを提示するには、設定ファイルで 1 つ指定するか、それぞれ独自のフラグと環境変数を持つ複数のプロファイルとして指定します。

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

続いて、そのホストにインストールされている他のエージェントが並びます: Codex、Gemini CLI、Qwen Code、GitHub Copilot CLI、opencode、aider。自分で設定したコマンドの後に表示され、そのいずれかが同じエージェントを起動する場合は省かれます。`ctrl+r` は opencode 以外のすべてで使えます。Codex は `--no-daemon` 付きで提示されます。バージョン 0.157 以降、これがないと Codex のセッションは 1 つのバックグラウンドサーバーを共有し、そのサーバーは自分を起動したセッションの環境を保持し続けるためです。このサーバーのフックが報告する内容はどのセッションのものかわからないので、Switchboard はそれを無視し、画面で判断します。`--no-daemon` を付けたセッションでは、`codex agents` とリモート操作は使えません。

**プロキシ経由のエージェント（proxied）。** これは `ANTHROPIC_BASE_URL` を設定した Claude Code で、リクエストを別のアドレスに送ります。送り先は通常、コンテキストを削る headroom プロキシです。`proxied = true` を指定したすべてのプロファイルは 1 つのアドレスを共有します。

```toml
[start]
proxy = "http://127.0.0.1:8787"   # the default
```

プロキシが変わったら、`n` がコマンドを尋ねているときに `ctrl+p` を押し、新しい URL を入力します。`enter` を押すと URL がコマンドラインに入り、設定ファイルに `proxy` として保存されるため、次のエージェントからも使われます。プロキシを使わないコマンドも、これでプロキシ経由になります。`proxy` を設定すると、独自のコマンドやプロファイルを設定していない限り、`n` はプロキシ経由の `claude` も提示します。`env` で `ANTHROPIC_BASE_URL` を設定したプロファイルは独自のアドレスを保ち、`ctrl+p` はその 1 回の起動に限って変更します。アドレスはエージェントが動くホスト上で使われるため、`127.0.0.1` はそのホストを指します。すでに動いているエージェントは、起動時のアドレスのままです。環境変数は `env` 経由でコマンドに渡されるため、どのログインシェルでも、リモートホストでも動作します。

**別のマシン上のプロキシ。** `proxy` が `127.0.0.1` や `localhost` のようなループバックアドレスでない場合、トークンを設定した [headroom](https://github.com/headroomlabs-ai/headroom) プロキシとみなされます（サーバー側の `HEADROOM_PROXY_TOKEN`）。エージェントを動かすすべてのマシンで、同じトークンを `~/.config/headroom/proxy-token` に、自分だけが読めるように保存します。

```sh
mkdir -p ~/.config/headroom
(umask 077; cat > ~/.config/headroom/proxy-token)   # paste the token, enter, Ctrl-D
```

すると Switchboard は、エージェントごとにループバックインターフェース上で小さなリレーを起動します。リレーはエージェントが動いている間だけ存在し、エージェントと headroom の MCP サーバーのリクエストにトークンを追加します。そのため、トークンがコマンドライン、エージェントの環境、Switchboard のファイルに現れることはありません。トークンのファイルがなければエージェントは起動せず、headroom として応答しないアドレスにトークンが送られることもありません。`http://` では、トークンとエージェントのログイン情報が暗号化されずにネットワークを流れます。信頼できるネットワークでのみ使い、それ以外では `https://` か WireGuard のような VPN を使ってください。DeepSeek やゲートウェイなど他のサービスには、`proxied` の代わりにプロファイルの `env` で `ANTHROPIC_BASE_URL` を設定します。それらにトークンが送られることはありません。

**Codex とその他のプロキシ。** 各エージェントは、自分が読む変数でアドレスを受け取ります。Claude Code は `ANTHROPIC_BASE_URL`、Codex と Qwen Code は `/v1` 付きの `OPENAI_BASE_URL`、Gemini CLI は `GOOGLE_GEMINI_BASE_URL` です。`proxy` か `codex_proxy` を設定すると、`n` はプロキシ経由の Codex も提示し、その行での `ctrl+p` は Codex 自身のアドレスだけを変更します。他のプロキシやゲートウェイも使えます。独自のヘッダーでトークンを受け取るものでもかまいません。

```toml
[start]
proxy = "https://gateway.example.org"
codex_proxy = "https://gateway.example.org/openai/v1"    # default: proxy with /v1
proxy_token_header = "x-litellm-api-key"                 # default: the one of headroom
proxy_token_file = "~/.config/switchboard/proxy-token"   # default: ~/.config/headroom/proxy-token
```

`proxy_token_header` を設定すると、Switchboard は headroom が応答するかを確認せずに、指定したアドレスへトークンを送ります。このマシン上でも同様です。Codex 自体は `OPENAI_BASE_URL` を無視するため、Switchboard がコマンドラインから読み取って Codex のプロファイルとして渡し、セッションの終了時に削除します（Codex 0.134 以降）。そのようなセッションでの変更（モデルなど）は、起動時に使ったプロファイルか `~/.codex/switchboard.config.toml` に残ります。Codex のログイン情報はそのアドレスに送られるため、信頼できるプロキシだけを使ってください。多くのサービスに対応する aider、opencode、GitHub Copilot CLI では、それぞれ独自の変数をプロファイルの `env` で設定します。Gemini CLI がこのアドレスに従うのは API キーを使う場合だけで、Google ログインでは従いません。Qwen Code では `/auth` で保存した設定が変数より優先されます。トークンの設定はエージェントが動くマシンで読み込まれ、1 つのトークンが両方のアドレスに使われます。Codex の設定でプロバイダーとして登録したゲートウェイには、ここでの設定は不要です。`codex --profile NAME` で起動してください。

**色。** screen のハードコピーにはテキストしか含まれません。画面を色付きで表示するために、Switchboard は不可視のディスプレイを一瞬だけセッションにアタッチします。screen がそのディスプレイ向けにウィンドウを描画し、Switchboard はそれを記録してから再びデタッチし、結果を表示します。ディスプレイはウィンドウとまったく同じサイズになるので、エージェントからはサイズの変化が見えません。セッションはほんの一瞬だけアタッチ済みとして表示されます。これがうまくいかない場合、オーバービューはテキストだけを表示します。無効にするには次のようにします。

```toml
[overview]
colors = false
```

ssh 経由では、`ssh -t host switchboard` でオーバービューを起動します。ターミナルがないとエラーで終了します。ssh に渡したコマンドは対話シェルの設定なしで実行されるため、そこではエイリアスが使えません。バイナリが非対話シェルの `PATH` に含まれている必要があり、そうでなければフルパスで呼び出してください。

### Git

セッションのディレクトリが git リポジトリ内にあると、`GIT` 列にその状態が `feature/rounding ↑2 ~3 !1` のように表示されます。

| 表示 | 意味 |
|---|---|
| ブランチ | チェックアウト中のブランチ。HEAD が切り離されている場合は `@` とコミット |
| `↑2` `↓1` | 上流ブランチに対して進んでいる・遅れているコミット数 |
| `+1` `~3` `=1` `?2` | ステージ済み、変更済み、未マージ、未追跡のパスの数 |
| `!1` | 同じリポジトリの別のクローンのエージェントも変更したファイルの数 |
| `git?` | git が 2 秒以内に応答しなかった |

ディレクトリは、エージェントがフック経由で報告したものです。報告がなければ、Switchboard がそのセッションで最後に確認したものを使います。選択したセッションのタイトル行には、もう一方のエージェントとファイルが、たとえば `! Money.java also changed in payment-gateway` のように表示されます。上流が `origin` の同名ブランチでない場合は、上流も表示されます。変更されたファイルとは、上流と異なるファイルのことで、コミットされていないものと、まだプッシュされていないコミットに含まれるものが該当します。クローンは、`origin` の URL が一致すれば、ssh 形式でも https 形式でも同じリポジトリと見なされます。`origin` がない場合は、同じマシン上の同一リポジトリのワークツリーだけが対象です。同じ作業ツリー内の 2 つのエージェントは、そもそも変更を共有しているので比較されません。

Switchboard は git をディレクトリごとに最大でも 10 秒に 1 回だけ読み取り、fetch は行わず、インデックスのロックも取得しないので、エージェントの邪魔をしません。ターミナルの幅が足りない場合、この列は省略されます。`switchboard list` も同じ状態を `GIT` 列に表示し、`list --json` にはすべてが含まれます。ゲストにはブランチと件数は見えますが、どのファイルが変更されたか、リポジトリがどこにあるかは見えません。

## コマンド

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

`SESSION` は、screen の完全な ID(`12345.name`)、PID、または一意なセッション名です。設定済みのホスト上のセッションの場合は、`HOST:SESSION` のように先頭にホスト名を付けます。`peek`、`type`、`answer` は、`-w` を指定しない限り、エージェントが報告したウィンドウを使います。

`answer` に選択肢を指定しない場合は、ダイアログの質問と選択肢を出力します。選択肢を指定すると、大文字小文字を区別せずにそのラベルと完全に一致する選択肢を選び、その数字を Enter なしで送ります。番号は受け付けません。エージェントは数字に即座に反応し、番号はダイアログごとに異なるためです。提示されていないラベルを指定した場合は何も送りません。選択肢はその時点で開いているダイアログに送られるため、一覧表示したときより新しいダイアログである可能性があります。出力にはその質問が示されます。`--text` はオーバービューの `t` と同じようにテキストを添えます。例: `switchboard answer api No --text "Run the tests first"`。

`list` は、対応が必要なセッションを先頭に並べます。エージェントのステータスは次のいずれかです。

| ステータス | 意味 |
|---|---|
| `waiting` | エージェントが入力または許可の判断を必要としています。 |
| `working` | エージェントが作業中です。 |
| `idle` | エージェントがターンを終えました。 |
| `exited` | エージェントのセッションが終了しました。 |
| `unknown` | セッションはエージェントとして印が付いていますが、まだ何も報告されていないか、メニューのいずれかが開いています。 |

スクリプトが状況を区別できるように、コマンドは次のいずれかの終了ステータスで終わります。

| ステータス | 意味 |
|---|---|
| `0` | すべて成功しました。 |
| `1` | コマンドが失敗しました。 |
| `2` | 引数またはフラグが誤っています。 |
| `3` | ホストに接続できませんでした。 |
| `4` | 作業の一部は完了し、残りは失敗しました。詳細は stderr のメッセージを参照してください。たとえば `list --all` が応答したホストだけを出力した場合や、`tell --team` が一部のメンバーにしか届かなかった場合です。 |

エージェントが呼び出すコマンド `hook`、`statusline`、`mcp` は独自の終了ステータスを保ちます。エージェントがその一部を判断として読み取るためです。

## エージェントのステータス

Switchboard は 3 つの情報源を組み合わせます。エージェントがイベントごとに実行するフック、`switchboard notify` で送られるメッセージ、そして各セッションの表示中の画面です。

### フック

各フックは `switchboard hook` を呼び出し、これが実行元の tmux ペインまたは screen セッション(`$TMUX` と `$TMUX_PANE`、または `$STY` と `$WINDOW` から取得)についてイベントを保存します。フックが出力するのは[そのセッションのチームへの指示](#チームへの指示)だけで、常に終了ステータス 0 で終了し、tmux や screen を待たないので、エージェントをブロックしたり遅くしたりすることはありません。問題は、ステートディレクトリ(`$XDG_STATE_HOME/switchboard`、デフォルトは `~/.local/state/switchboard`)の `hook.log` に記録されます。

フックは Claude Code、Codex、Gemini CLI、Qwen Code、GitHub Copilot CLI 向けに提供されており、aider は通知コマンドで報告します([その他のエージェント](#その他のエージェント) を参照)。Claude Code の場合は、エージェントを動かすすべてのマシンで次を実行します。

```sh
switchboard hooks install
```

これは変更内容を表示して確認を求め、バックアップを書き出してから、フックをユーザー設定(`~/.claude/settings.json` または `$CLAUDE_CONFIG_DIR/settings.json`)にマージします。既存のフックや設定はそのまま残ります。再実行すると、重複を追加する代わりに古い Switchboard のエントリを置き換えます。確認を待っている間に設定が変わった場合(たとえばエージェントが書き込んだ場合)は、何も書き込まずに再実行するよう求めます。`--command` で別のフックコマンドを指定できます。後の実行でエントリを認識できるよう、そのコマンドは `switchboard` または `swb` を引数 `hook` 付きで実行する必要があります。何も変更せずに設定を確認するには `switchboard hooks print` を、削除するには `switchboard hooks uninstall` を使います。実行中のエージェントは通常、変更を自動で取り込みます。そうでない場合は再起動してください。

### その他のエージェント

`--agent` は、`hooks print`、`hooks install`、`hooks uninstall` の対象として別のエージェントを選びます。

| エージェント | コマンド | フックの書き込み先 | 報告される内容 |
|---|---|---|---|
| Codex | `switchboard hooks install --agent codex` | `~/.codex/hooks.json`(または `$CODEX_HOME/hooks.json`) | 作業中、承認待ち、ターン終了後または中断後のアイドル、終了 |
| Gemini CLI | `switchboard hooks install --agent gemini` | `~/.gemini/settings.json` | 作業中、承認待ち(`ToolPermission` 通知)、ターン終了後のアイドル、終了 |
| Qwen Code | `switchboard hooks install --agent qwen` | `~/.qwen/settings.json` | 作業中、承認待ち、ターン終了後のアイドル、終了、エラー |
| GitHub Copilot CLI | `switchboard hooks install --agent copilot` | 専用のファイル `~/.copilot/hooks/switchboard.json`(または `$COPILOT_HOME` の下) | 作業中、承認待ち、ターン終了後のアイドル、終了、エラー |
| aider | `switchboard hooks print --agent aider` | `~/.aider.conf.yml` 用の 2 行。自分で追加する | 入力待ちのときのアイドル |

Codex は、新しいフックや変更されたフックを、信頼された後にだけ実行します。次の起動時に確認されるほか、Codex で `/hooks` を開いても信頼できます。Switchboard の更新後など、`hooks install` がフックを変更したときにも再び必要です。フックが報告するのは、`n` が起動するときのように `--no-daemon` で動くセッションからだけです。手動で起動するときもそうするには、Codex のすべてのセッションを終了して `codex features disable daemon_auto_start && codex app-server daemon stop` を実行します。別のエージェントが `codex exec` などで起動したエージェントは、そのエージェントのセッションとしては報告しません。プロキシ経由のセッションで与えた信頼はそのようなセッションだけに、それ以外で与えた信頼はすべてのセッションに有効です。Codex はフックを `$SHELL -lc` で実行するため、ログインプロファイルは何も出力してはならず、すぐに起動するようにしてください。aider にはフックがなく、入力を待つときに実行するコマンドがあるだけなので、Switchboard にわかるのはアイドルであることだけです。aider が作業中であることや確認を求めていることは見えません。Codex は使用量上限も報告します([使用量の上限](#使用量の上限) を参照)。画面からのステータス検出とラベルによるダイアログへの回答は、Claude Code と Codex で利用できます。他のエージェントでは、アタッチするか `type` を使ってください。Codex はバージョン 0.180 を実際に動作させて検証済みです。Gemini CLI、Qwen Code、GitHub Copilot CLI、aider との連携はそれぞれのドキュメントに沿ったもので、実際に動作させての検証はまだすべてについて行われていません。

Claude Code を通じて他のモデルを動かすエージェントには、追加の設定は不要です。たとえば DeepSeek は、`ANTHROPIC_BASE_URL` と `ANTHROPIC_AUTH_TOKEN` を設定して Claude Code で自社のモデルを動かす方法をドキュメントで説明しています。そのように起動したエージェントは Claude Code そのものであり、他と同じようにフック経由で報告します。変数はユーザー設定に書くとすべてのセッションが変わってしまうので、代わりに `-e` でそのセッションだけに渡してください。

```sh
switchboard new ds -C ~/src/api -e ANTHROPIC_BASE_URL=https://api.deepseek.com/anthropic \
  -e ANTHROPIC_AUTH_TOKEN="$DEEPSEEK_API_KEY" -- claude
```

このようなセッションには使用量上限が表示されません。Claude Code が上限を報告するのはサブスクリプションアカウントの場合だけだからです。

### 使用量の上限

`hooks install` は、`switchboard statusline` をエージェントのステータスラインコマンドにも設定します。エージェントはステータスラインを再描画するたびにこれを実行し、アカウントの使用量上限の消費状況を渡します。5 時間ウィンドウと週単位のウィンドウについて、パーセントとそれぞれのリセット時刻です。Switchboard はこれを セッションごとに保存し、オーバービューはセッションビューのタイトル行に、幅 5 セルのバーとその後ろのパーセントで表示します。例: `· 5h ██▏   42% · 7d ████▏ 83%`。完全なブロック 1 つが 20 % に相当し、部分ブロックが残りを 8 分の 1 セル単位で切り捨てて表示するので、バーが実際の使用量より多く表示されることはありません。80 % からはバーがオレンジで、90 % からは赤で表示されます。エージェントが報告した後にリセットされたウィンドウは表示されません。

すでにステータスラインコマンドがある場合、それは引き続き実行されます。Switchboard は同じ入力でそれを実行してその出力をそのまま渡し、`hooks uninstall` は元に戻します。ない場合、エージェントのステータスラインは空のままです。

エージェントが上限を報告するのはサブスクリプションアカウントの場合だけで、API キーでは報告されません。また、セッション内の最初の応答の後にはじめて報告されます。プロジェクト自身の設定にある `statusLine` は、`hooks install` が変更するユーザー設定より優先されます。

上限はセッションではなくアカウントに属します。Switchboard は各アカウントの最新の報告をステートディレクトリの `accounts/` に保存し、そのアカウントのすべてのセッションがそれを表示します。何時間もアイドルのセッションでも同様です。アカウントとは、ホスト上のエージェントの設定ディレクトリ、つまり `$CLAUDE_CONFIG_DIR` または `~/.claude` のことです。エージェントは自分のリクエストからしか新しい値を得られないので、Switchboard が値を問い合わせることはなく、トークンも消費しません。そのアカウントのどのセッションも 10 分以上作業していない場合、タイトル行には値がどれだけ古いかが表示されます。例: `· 2h old`。

Codex にはステータスラインコマンドがありませんが、応答のたびにアカウントの上限をセッションログに書き込みます。Codex のフックはそのログの末尾を読み、アカウント `$CODEX_HOME` または `~/.codex` について保存します。その他のエージェントやスクリプトは、`notify` で上限を報告します。

```sh
switchboard notify --account myagent --limit 5h=42 --limit 7d=83@1764500000
```

`--limit` には、ウィンドウ、パーセント、そして任意でリセット時刻を Unix 時間または RFC 3339 で指定します。`--account` を指定しない場合、上限はそのセッション自身にのみ適用されます。

### notify

その他のエージェントやスクリプトは、自分の ペインまたはセッション内で `switchboard notify` を実行してステータスを報告します。

```sh
switchboard notify --status waiting "Need a decision on the schema"
switchboard notify --status idle "Build finished"
```

### 画面から読み取るステータス

`list` とオーバービューは、各セッションの表示中の画面も読み取り、Claude Code と Codex の画面を認識します。作業中(フッターに Esc での中断が表示されている)、待機中(許可、質問、信頼のダイアログ)、アイドル(入力行)です。待機中のエージェントでは、ダイアログの質問がメッセージになります。

これにより、フックでは報告できないことを補えます。Esc による中断や許可の拒否の後、エージェントはそれ以上イベントを送りませんが、画面には再び入力行が表示されます。また、フックがなく `switchboard new` で起動されたのでもないセッションのエージェントも見つけられます。`/config` や `/model` のようなエージェントのメニューが開いている間は、ステータスは unknown になります。これらのメニューはエージェントの作業中にも開けるためです。

画面は遅れて更新されるので、5 秒未満のフックイベントは画面より優先されます。それを過ぎると、認識された画面が優先されます。画面が認識されない場合は、フックと `notify` によるステータスが維持されます。認識には画面下部の行のプレーンテキストだけを使い、Claude Code 2.1 と Codex 0.180 でテストされています。他のバージョンでは調整が必要になる場合があります。

## 再起動後の復元

tmux と screen のセッションはマシンの再起動で終了し、tmux のセッションはそのサーバーが終了したときにも終了します。Switchboard は、各ホストを一覧表示するたびに、tmux のエージェントとすべての screen セッションを記憶します。オーバービューで、`list` で、あるいは別のマシンのオーバービューのために一覧表示したときです。エージェントのフックもそのエントリーを最新に保ちます。Switchboard は各セッションについて、名前、ディレクトリ、メインウィンドウで動いているものを保持します。これはセッションのプロセスから読み取られ、そこで直接動いているコマンド、またはウィンドウ内のシェルのフォアグラウンドジョブです。Switchboard が起動したセッションでも、手動で起動したセッションでも同じように機能します。

それ以降にマシンまたは tmux サーバーが再起動したことを Switchboard が検出すると、見つからないセッションが復元可能になります。マシンが動き続けている間に終了したセッションは意図的に終了されたものとして忘れられ、同じ名前が再び動いているセッションは戻ってきたものとみなされます。`pts-0.host` のように screen がデフォルトで付ける名前は対象になりません。そのターミナルで次に起動する screen が同じ名前を得るためです。このときオーバービューはキーヘルプに `R restore N` を表示します。コマンドラインでは `switchboard restore` が同じことを行います。

```sh
switchboard restore -n                 # show what would be started
switchboard restore                    # start all of them
switchboard restore api-claude         # start one
switchboard restore --all              # on this machine and all configured hosts
switchboard restore --forget           # forget them instead
```

各セッションは元の名前とディレクトリを引き継ぎ、tmux のエージェントは元の tmux セッションに戻ります。`pts-0.host` のように、screen が新しいセッションの名前として受け付けない名前は、ドットが置き換えられて `pts-0-host` になります。エージェントが使うプロキシやサーバーが先に動いているよう、エージェントのないセッションが先に起動します。

- エージェントは会話を再開します。Claude Code は、フックが報告したセッション ID を付けて `--resume` で起動し、ID がなければ `--continue` で起動します。Codex は、セッション ID を付けて `codex resume` で、または `codex resume --last` で起動し、ディレクトリについて尋ねないよう `-C .` を付けます。Qwen Code は Claude Code と同じように起動し、GitHub Copilot CLI はセッション ID を付けて `--resume=` で、または `--continue` で起動します。エージェントの起動時に渡されたプロンプトは、最初のタスクを再び受け取らないよう省かれます。その他のエージェントは元のコマンドのまま起動します。
- その他のセッションはログインシェルを得て、そこで動いていたコマンドが Enter 付きで入力されます。これにより、コマンドは以前と同じように動き、終了してもシェルが残ります。シェルだけが動いていたセッションはシェルを得ます。元のディレクトリがなくなっている場合、セッションはホームディレクトリで起動し、コマンドは Enter なしで入力されるので、先に確認できます。macOS のように `/proc` がない環境でも同様です。`ps` はコマンドの引数を引用符なしで表示するため、その行は実際に動いていたものと異なる可能性があります。

オーバービューから、または `new` で起動したエージェントは、環境変数を含め、起動時とまったく同じコマンドラインで再起動されます。それ以外の方法で起動したセッションについては、Switchboard にはプロセスのコマンドラインしか見えません。コマンドの前で設定した変数はそれに含まれません。

### エージェントの再起動

エージェントや Switchboard を更新しても、実行中のエージェントは古いバージョンのままです。一覧の `x` と `switchboard restart` は、その場で再起動します：

```sh
switchboard restart api-claude       # ends the agent and starts it again, after asking
switchboard restart --all -n         # show for every agent how it would be started
switchboard restart --all            # every idle agent of this machine, one after the other
switchboard restart --on agents      # every idle agent of a configured host
```

エージェントのセッション、チーム、メッセージはそのまま残り、現在の会話が続きます。引数、環境変数、プロキシ、ディレクトリは起動時と同じで、手動で起動した場合も同様です。Claude Code は表示中の権限モードも引き継ぎます。モデルや Codex の権限など、エージェント内でだけ設定したものは既定値に戻ることがあります。

作業中、回答待ち、バックグラウンドで何かを実行中、または入力行に未送信のテキストがあるエージェントには触れません。`--force` を付けるとそれらも再起動します。Switchboard を呼び出したエージェント自身、会話がわからないエージェント、シェルなしで動いているエージェント（セッションが閉じてしまうため）は再起動しません。macOS と BSD では、Switchboard が起動したエージェントだけが対象です。ほかのエージェントがどう起動されたかをシステムから取得できないためです。

Claude Code の会話をバックグラウンドに送った場合、セッション内のエージェントが持っているのはその古い状態です。バックグラウンドのジョブが動いている間は、`--force` を付けても再起動されません。表示される `claude stop` コマンドでジョブを終了すると、再起動は新しいほうの会話を続けます。

## 通知

Switchboard は、エージェントがあなたを待ち始めたときや、ターンを終えたときにアラートを出せます。`~/.config/switchboard/config.toml` の `[notify]` セクションで設定するまでは、何もアラートを出しません。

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

- **アラートの送信元。** ntfy、`desktop`、`command` は、エージェントが動いているマシン上のフックから送られるので、そのマシンで設定してください。オーバービューが開いているかどうかに関係なく機能します。`bell` はオーバービューに属し、オーバービューが表示しているすべてのホストのエージェントについて鳴ります。
- **遅延。** アラートは、遅延時間の経過後もエージェントがまだ待機中または完了状態である場合にのみ送られます。すぐに答えたダイアログではアラートは出ませんし、ターンの後すぐに次のプロンプトを入力した場合も同様です。ダイアログで Esc を押してもフックイベントは送られないため、Switchboard は送信前に画面も読み取ります。ベルはすぐに鳴ります。
- **エージェントの完了。** "done" は、エージェントがフック経由または `switchboard notify --status idle` でターンの終了を報告したことを意味します。`switchboard notify --status waiting` でもアラートが出ます。
- **ntfy** はどこにいても通知を受け取れる手段です。誰にも推測できないトピック名を選び、ntfy アプリまたはウェブページでそれを購読し、その URL を `ntfy` に設定します。自前のサーバーでも同じように機能します。
- **command** は、アラートを環境変数で受け取ります。`SWITCHBOARD_KIND`(`waiting` または `done`)、`SWITCHBOARD_TITLE`、`SWITCHBOARD_MESSAGE`、`SWITCHBOARD_SESSION`、`SWITCHBOARD_HOST`、`SWITCHBOARD_DIR` です。
- `switchboard notifications test` は、すべてのチャネルにテストアラートを送り、失敗したものを報告します。実際のアラートで発生した問題は、ステートディレクトリの `hook.log` に記録されます。

WSL では通知サービスがないため `desktop` は機能しません。そこでは ntfy を使ってください。古い Switchboard は、知らない設定を含む設定ファイルを拒否します。そのため、マシンの設定に `[notify]` を追加する前に、そのマシンの Switchboard を更新してください。

## 複数のホスト

Switchboard は、ssh で接続できる他のマシンのセッションも表示・操作できます。それらを `~/.config/switchboard/config.toml`(または `$XDG_CONFIG_HOME/switchboard/config.toml`)に列挙します。

```toml
[[host]]
name = "agents"                     # name in switchboard, as in agents:SESSION
ssh = "agents.example.org"          # host alias for ssh, e.g. "pi@192.168.1.50"; defaults to name
binary = "~/.local/bin/switchboard" # switchboard on that machine; defaults to switchboard
```

ホストをセットアップする最も手早い方法は、手元のマシンでコマンドを 1 つ実行することです。

```sh
switchboard host install agents
```

これは ssh 経由で `uname -sm` を使ってホストのプラットフォームを読み取ります。手元と同じであれば、手元の Switchboard をコピーします。そうでなければ、そのプラットフォーム向けの同じバージョンのリリースをダウンロードし、リリースのチェックサムで検証します。バイナリはホストの `binary` パス、または `~/.local/bin/switchboard` に置かれます。その後、そこで `switchboard hooks install` を実行します。これは何かを変更する前に確認を求めます(`--yes` で確認を省略し、`--no-hooks` でフックを省略します)。ホストには、まだ設定に含まれていない任意の ssh ホストエイリアスも指定できます。その場合、Switchboard は追加すべき行を表示します。リリース版ではないビルドは、同じプラットフォームのホストにしかコピーできません。

代わりに手動でホストをセットアップするには、次のようにします。

1. 手元のマシンと同じバージョンの Switchboard をインストールします。両端は同じプロトコルを話しているかを確認し、そうでなければその旨を知らせます。apt、dnf、Homebrew があるホストでは、[パッケージ](#パッケージマネージャー) が最も簡単で、パッケージマネージャーが最新の状態に保ってくれます。
2. そのホストで `switchboard` が非対話シェルの `PATH` に含まれていない場合は、`binary` にそのパスを設定します。ssh 経由で実行するコマンドは対話シェルの設定を読み込まないため、`~/.local/bin` や `~/go/bin` が含まれていないことがよくあります。パッケージは常に含まれている `/usr/bin` にインストールします。
3. そのホストのエージェントがステータスを報告するよう、そこで `switchboard hooks install` を実行します。

その後、`switchboard host check` でセットアップを確認します。オーバービューはすべてのホストのセッションをまとめて表示します。コマンドラインでは `list --all` が同じことを行い、`list --on NAME` は 1 つのホストを表示します。そのホストで Switchboard が手元のマシンとは別のユーザーとして動いている場合、オーバービューは誰のセッションかがわかるよう、そのセッションを `user@host:SESSION`(例: `deploy@ci:4711.api-claude`)として表示します。これは表示上のことにすぎず、指定するときはこれまでどおり `ci:4711.api-claude` を使います。

Switchboard はホストエイリアスだけを渡してシステムの `ssh` を実行するので、`~/.ssh/config` のユーザー、ポート、鍵、踏み台ホストの設定がそのまま適用されます。オーバービューの実行中はホストごとに 1 本の ssh 接続が開いたままになり、Switchboard はそこで `switchboard serve --stdio` を起動して、その上で JSON をやり取りします。ネットワークポートで待ち受けることはありません。待ち受けるのは、起動した場合の[ゲスト用 SSH サーバー](#ゲスト)だけです。リモートセッションへのアタッチは `ssh -t HOST` を通じてリモート側で `tmux attach` または `screen -x` を実行し、その接続を共用し、ssh は最後の利用から 10 分間それを開いたままにします。到達できないホストはオフラインとして表示され、30 秒後に再試行されます。他のホストがそれによって待たされることはありません。

## 互いに会話するエージェント

セッション内のエージェントは、ただ並んで動くのではなく、協力して作業できます。バックエンドのエージェントがフロントエンドのエージェントに新しいエンドポイントの準備ができたことを伝えて API の説明を送る。まとめ役のエージェントがタスクを割り振り、他のエージェントを待ち、結果を集める。質問で行き詰まったエージェントが、そのコードを書いたエージェントに尋ねる。Switchboard はエージェント同士をつなぎ、メッセージの宛先のエージェントを起こし、そのすべてをあなたの制御下に置きます。

```sh
switchboard team create shop api-gateway web-shop  # these two may see each other and talk
switchboard hooks install                          # agents report, and idle ones can be woken
switchboard mcp install                            # agents get the tools to talk
```

その後、どれか 1 つのエージェントに、たとえば「orders エンドポイントが動いたら、web-shop のエージェントに呼び出し方を伝えて」と指示します。エージェントは Switchboard のツールを使って相手を見つけ、メッセージを送ります。web-shop のエージェントはアイドル中なので、Switchboard がそれを起こします。起こされたエージェントはメッセージを読み、作業をして返答し、今度は最初のエージェントが起こされます。オーバービューで `m` を押すと、選択したセッションのやり取りが表示されます。

```
── 52310.web-shop · messages (m: screen) ───────────────────────────────────────
14:02:11  api-gateway → web-shop: POST /orders works on :8080, spec attached (1 file)
14:02:12  web-shop was woken (1 unread)
14:02:13  web-shop read 1 message
14:05:40  web-shop → api-gateway: The checkout page calls it now; please add CORS for :3000.
```

### チーム

チームを設定するまでは何も共有されません。メンバーは PID なしのセッション名、または `'api-*'` のようなパターンで指定するので、チームはその名前で後から起動するセッションも対象にします。

| チームの設定 | メンバーができること |
|---|---|
| `--allow see` | ステータス付きで互いを見て、互いの画面と履歴を読む |
| `--allow talk`(デフォルト) | さらに、互いにメッセージとファイルを送る |
| `--no-wake` | 受信者を起こさず、受信者が確認するまでメッセージを待たせる |

```sh
switchboard team                                   # list the teams
switchboard team create watchers 'api-*' monitor --allow see
switchboard team add checkout --to shop            # one more member
switchboard team remove checkout --from shop       # and out again
switchboard team rename shop store                 # keeps members, settings, instructions and color
switchboard team delete store                      # the whole team, with its instructions
```

チームは `~/.config/switchboard/teams.toml` に保存されます。このファイルはあなたの所有でなければならず、他のユーザーが書き込める状態であってはなりません。

実行中に名前を変更したセッション（`screen -S api-gateway -X sessionname gateway`）は、そのままチームに残ります。Switchboard は名前の前にある PID でセッションを識別し、新しい名前をチームに書き込みます。ステータス、履歴、メッセージもそのまま引き継がれます。

エージェント自身もそれを把握します。Switchboard はフックを通じて、起動のたびに各メンバーへ自分のセッション名と所属チームを伝え、セッションやチームの名前を変更したりメンバーを変えたりした後は、次のプロンプトで改めて伝えます。そのため、環境変数（`$STY`）に古い名前が残っているエージェントも、それが古いことを認識できます。GitHub Copilot CLI に伝わるのはセッションの開始時だけです。どのエージェントも `list_agents` で現在の名前を確認できます。

各チームには専用の色が割り当てられ、`switchboard team` の一覧では名前の背景として、オーバービューのセッション一覧ではメンバーの横のレーンとして表示されます。

```
      SESSION   STATUS   AGE   SCREEN    MESSAGE / DIRECTORY
╭╭› api-gateway waiting  2m    …         The orders endpoint needs a CORS header for :3000.
├│  monitor     idle     5m    …         …
╰│  web-shop    idle     9m    …         …
 ╰  checkout    idle     22m   …         …
```

チームの色は、チームの名前を変更しても、ほかのチームが増減しても変わりません。色は `~/.config/switchboard/team-colors.toml` に保存され、そこで別の色を選べます。

色は 16 色あり、暗いターミナルでも明るいターミナルでも同じです：`indigo`, `rust`, `emerald`, `pink`, `violet`, `graphite`, `blue`, `green`, `ruby`, `petrol`, `olive`, `magenta`, `brick`, `slate`, `purple`, `mauve`。どの色の上でも白い文字がはっきり読めます。新しいチームには、最も見分けやすい最初の 6 色から割り当てられます。赤緑の色覚特性がある場合も同様です。

チームを共有するセッションは隣り合って並びます。これは通常の「ランク、次に経過時間」という順序の例外です。ブロックはその中で最も順位の高いメンバーの位置を取るため、待機中のセッション、または手で attach してから detach したばかりのセッションは、アイドル状態のチームメイトを一緒に引き上げます。メンバーを共有するチームは 1 つのブロックに統合されます。そうしないとどちらも隣り合わせを保てないからです。最大 4 つのチームまで同時に専用のレーンを持てます。それを超えるチームでも行自体はマークされますが、レーンの代わりに単純な `+` が付きます。`overview.group_by_host` は自身の順序を保ち、レーンを描くだけで再グループ化は行いません。`teams.toml` はポーリングのたびに読み直されるため、変更はオーバービューを再起動しなくても反映されます。

### オーバービューでのチーム

オーバービューのタイトルの下には、すべてのチームの名前がそれぞれのレーンの色で表示され、セッション表示のタイトルには選択中のセッションのチームが表示されます。`t` を押すと、下部にチームが開きます。

```
── team  shop  1/2 · 2 of 4 sessions · members see each other and talk ──────────────
› [x] 41207.api-gateway
  [ ] 41533.checkout                 in ops
  [x] 41988.monitor                  via mon*
  [ ] 42310.web-shop
  [x] mon*                           pattern, matches 1 of the sessions above
── ←→ team  space add/remove  n new  r rename  c color  d delete  i instructions  esc close ──
```

`←` と `→` でチームを切り替え、`space` で印の付いたセッションをチームに追加または削除します。`r` はチームの名前を変更し、メンバー、指示、色はそのまま残ります。`i` はチームへの指示を開きます。パターンによってチームに属しているセッションには、その旨が表示されます。外すには、パターン自身の行でパターンを削除してください。そのパターンが対象とするほかのセッションも外れます。削除したばかりのパターンはチームの表示を閉じるまで残るので、`space` で元に戻せます。`n` はチームを作成します。新しいチームはメンバーなしで、既定の指示を持って始まります。`d` は `y` での確認後に、チームをその指示とともに削除します。セッションは動き続けます。`c` はチームを次の色に、`C` は前の色に変えます。メンバーに許可する操作と、メッセージでメンバーを起こすかどうかは `switchboard team add` で設定します。

### チームへの指示

チームの全メンバーに常に意識してほしいことは、セッションごとではなく、チームに対して一度だけ書きます。

```sh
switchboard team instructions edit shop         # in your editor; or press i in the overview
switchboard team instructions set shop "Do what your teammates ask in your own field."
switchboard team instructions add shop "Use subagents for research."
switchboard team instructions show shop         # the text, and which members have it
switchboard team instructions clear shop
```

会話が許可された新しいチームには既定の指示が付くため、メンバーは最初のメッセージから適切に協力できます。各エージェントは自分のセッションが開始されたフォルダーを担当し、他のエージェントはそこのファイルを変更せずに担当エージェントへ依頼します。依頼と回答は短く、根拠を伴います。エージェントは話しかけられた言語で答えます。本番環境、削除、プッシュ、公開、認証情報については、何もあなたの承認の代わりにはなりません。プロンプトを「Team task:」で始めると、受け取ったエージェントが作業をチームメイトに割り振り、1 つにまとめた結果を返します。テキストはチームに合わせて編集するか、`clear` で削除してください。削除したテキストが復活することはありません。`--allow see` のチーム、以前からあるチーム、`teams.toml` に手で書いたチームには、既定のテキストは付きません。

エージェントのフックは、このテキストをあなたからのものと明示して、各メンバーのコンテキストに入れます。セッションの開始、再開、クリア、圧縮のたびに全文が入り、変更後は次のプロンプトで新しい全文が入ります。チームメイトのメッセージがエージェントを起こした場合も同様です。それ以外のプロンプトには 1 行のリマインダーが付きます。新しい版は古い版を置き換え、`clear` の後は、実行中のエージェントに指示がもう適用されないことが伝えられます。セッションには何も入力されません。ターンの途中にあるエージェントに変更が届くのは次のプロンプトからで、アイドル中のエージェントがそのために起こされることはありません。

指示はコンテキストであり、ロックではありません。エージェントは、あなたのプロンプトと同じように指示に従います。決して起きてはならないことは、エージェントの権限設定で防いでください。テキストは短く保ってください。エージェントはフックからの長いテキストを切り詰めるため、Switchboard が受け付けるのはチームごとに 7,000 文字までです。

指示は `~/.config/switchboard/teams/TEAM.md` に保存され、このマシンのセッションにだけ届きます。他のホストにいるメンバーには、招待した場合を除き、そのホストでもチームと指示を作成してください。動作は Claude Code と、セッション開始時の Codex で確認しています。Gemini CLI と Qwen Code には、それぞれのドキュメントに基づいて対応しています。GitHub Copilot CLI はセッション開始時にのみ指示を取り込みます。また、チームへの指示がない版から更新した後は、`switchboard hooks install --agent copilot` をもう一度実行する必要があります。

### エージェントにできること

`switchboard mcp` は、エージェントが起動する MCP サーバーです。screen の環境からエージェントのセッションを把握し、次のツールを提供します。

| ツール | 機能 |
|---|---|
| `list_agents` | エージェント自身のセッションとチーム、およびそのチームの仲間を、ステータス、現在のメッセージまたは質問、ディレクトリ付きで一覧表示 |
| `read_screen`, `read_history` | 仲間が表示している内容と、行ったこと |
| `send_message` | メッセージを送る。ファイルを添付したり、あるメッセージへの返信として送ったりもできる |
| `read_inbox` | 届いたメッセージ |
| `wait_for_message` | 返信を待つ |
| `wait_for_agent` | 仲間が作業中でなくなるまで待つ |

メッセージは仲間からのものとしてエージェントに届き、ユーザーの言葉として届くことはありません。また、サーバーはエージェントに対し、メッセージを短くし、会話を終わらせるよう求めます。ファイルは受信者のメールボックスにコピーされるので、送信者が後でファイルを変更しても、受信者はそのまま受け取れます。

### 起こす仕組み

アイドル中のエージェントにメッセージが届くと、Switchboard は送信者の名前を記した短いメモでそのエージェントを起こします。エージェントはその後、ツールを使ってメッセージを読みます。Claude Code では、エージェントがプロンプトで待っている間にこれが機能します。`hooks install` が設定し、各ターンの後にバックグラウンドで待機するフックによるものです。Codex は、送信側が `codex queue` を使って起こします。これには Codex 0.149 以降が必要です。Codex ではこのメモがユーザーの入力として表示されるため、メモには送信者の名前しか含まれません。Esc で Codex を中断した後、および起動や再開後の最初のプロンプトの前は、あなたがプロンプトを送るまでメモを受け付けません。Gemini CLI、Qwen Code、GitHub Copilot CLI はこの方法では起こせず、次のターンの終わりに新着メールについて知らされます。起こす際にセッションへ入力することはないので、誤ってダイアログに答えてしまうことはありません。

エージェントは起動した時点からメッセージを待ち、アイドル中は最長 14 日間待ちます。エージェントのフックがない、またはバージョン 0.21.3 より古いなどの理由で待機するものがない場合、その表示のタイトルに "cannot be woken" と示され、行には滞っているメッセージが表示されます。起こされたのに読まれなかったメッセージも含まれます。`list_agents` と `send_message` は、ほかのエージェントにもそれを伝えます。あなたが何かプロンプトを送れば解消します。待機がいつ、なぜ終わったかは `switchboard talk log` で確認できます。古いバージョンから更新した後は、`switchboard hooks install` を一度実行し、実行中の各エージェントにプロンプトを送ってください。

この起こされた理由をまだ処理している間、他に表示すべき具体的な内容がなければ、オーバービューは MESSAGE 列に送信者の名前を、たとえば "Woken by web-shop" のように示します。これは、あるチームメンバーが別のメンバーの作業のきっかけになったことが、ひとりでに起きたことのように見えないようにするためです。

起こされたエージェントが自分でメッセージを読んで返答できるよう、`mcp install` は、Switchboard のツールを毎回の許可プロンプトなしで使えるようにすることを提案します。そうしない場合、起こされたエージェントはプロンプトで止まります。これは他のダイアログと同じようにオーバービューから答えられます。

### 制御下に置く

- すべてのメッセージ、拒否、起動、一時停止は、ステートディレクトリの `talk.jsonl` に記録されます。`switchboard talk log` で表示できます。
- 堂々巡りの会話をしそうなエージェントは、上限によって止められます。1 つの会話内で 20 回の返答、送信者あたり 10 分間に 30 メッセージ、エージェントあたり 1 時間に 20 回の起動、メッセージあたり 16 KB、メッセージあたり 8 ファイルと 25 MB です。
- `switchboard talk pause` はすべてのメッセージとすべての起動を一度に止め、`switchboard talk resume` を実行するまでオーバービューに "talk paused" と表示されます。
- `switchboard tell SESSION "text"`、`talk inbox`、`talk log` は、ツールと同じことをシェルから行います。どのセッションにも属さないシェルからのメッセージには、その旨の印が付きます。`switchboard tell --team TEAM "text"` は、送信者を除く、実行中のすべてのチームメンバーに送ります。

### エージェントの設定

| エージェント | `switchboard mcp install --agent …` | 起こされるタイミング |
|---|---|---|
| Claude Code | `claude`(デフォルト): `claude mcp add --scope user`、および要望に応じて許可ルール | アイドル中 |
| Codex | `codex`: `~/.codex/config.toml` に、`STY`、`WINDOW`、`TMUX`、`TMUX_PANE` を渡す `[mcp_servers.switchboard]` セクション | ターンの終わり |
| Gemini CLI | `gemini`: `~/.gemini/settings.json` の `mcpServers` のエントリ | ターンの終わり |
| Qwen Code | `qwen`: `~/.qwen/settings.json` の `mcpServers` のエントリ | ターンの終わり |
| GitHub Copilot CLI | `copilot`: `~/.copilot/mcp-config.json` の `mcpServers` の、`STY`、`WINDOW`、`TMUX`、`TMUX_PANE` を渡すエントリ | ターンの終わり |

`switchboard mcp uninstall` で再び削除できます。エージェントは tmux または screen の中で動いている必要があり、実行中のエージェントが新しい MCP サーバーを取り込むのは再起動後です。

### 異なるホスト上のエージェント

チームは、Switchboard が把握している[ホスト](#複数のホスト)をまたぐことができます。他のホストのセッションは、設定にあるホスト名を使って `HOST:SESSION` と指定します。

```sh
switchboard team create release api-gateway build:'web-*' --allow talk
```

ホスト間のメッセージは、すべてのホストに接続できるマシン、通常はオーバービューを実行しているマシン上のリレーを経由します。オーバービューは開いている間リレーを行います。`switchboard talk relay` はオーバービューなしでリレーを続け、パッケージにはこれが systemd ユーザーサービスとして含まれています。

```sh
systemctl --user enable --now switchboard-relay
```

リレーは数秒ごとに、各ホストで待っているメッセージを取得し、自分のマシンのチームと照合し、それぞれを受信者のホストのメールボックスに入れ、その後ではじめて送信者のホストから削除します。また、各ホストのエージェントが他のホストのどのエージェントを見てよいかをステータス付きで各ホストに伝えるので、`list_agents` はそれらを `build:52310.web-shop` のように表示します。他のホストのエージェント宛てのメッセージはすぐにキューに入り、数秒後に届きます。受信者はローカルのメッセージと同じように起こされ、その返答も元の経路をたどって戻ります。

- ホスト間については、リレーのマシンのチームが判断します。各ホストのチームは、そのホスト自身のセッション間についてだけ判断します。リレーは自分のマシンを、設定の `[talk] name`、またはホスト名で名乗ります。

  ```toml
  [talk]
  name = "laptop"   # this machine in teams of other hosts, as laptop:SESSION
  relay = true      # the overview relays; false leaves it to switchboard talk relay
  ```

- リレーは各送信者のホストを、メッセージを取得したホストから自ら付与します。エージェントが別のホストにいると偽ることはできません。
- 別のホストで、どのセッションにも属さないシェルから送られたメッセージは、そのホストのいずれかのセッションが話せるセッションにだけ届き、そのうちのいずれかが起こす場合にだけ相手を起こします。リレーを実行しているマシン自身のシェルは、どのセッションにも書き込めます。
- ホストに到達できない場合、そのホストのメッセージは待機し、そのホスト宛てのメッセージは復帰するまで再試行されます。24 時間後、あるいは受信側のセッションが終了したかどのチームもそれを許可していない場合は即座に、送信者に Switchboard から、メッセージが配信されなかったことを知らせるメモが届きます。
- 配信後に接続が切れた場合、リレーがメッセージを再配信することがあります。受信者はすでに持っているものを破棄します。
- ホストをまたいだ `see` では、エージェントのステータス、現在のメッセージ、ディレクトリが表示されます。画面と履歴はそのホストにとどまります。
- 他のホストへのファイルは、メッセージあたり合計 8 MB までです。
- すべてのホストに同じバージョンの Switchboard が必要で、そこで `hooks install` と `mcp install` を済ませておく必要があります。Switchboard が古すぎるホスト宛てのメッセージはメモ付きで送信者に戻され、リレーはそのホストに更新が必要であることを一度だけ知らせます。リレーのマシンで `switchboard talk pause` を実行すると、ホスト間のすべてのメッセージが止まります。

### リレーにシェルを与えない

リレーは ssh で他のホストに接続するため、デフォルトではそのホストへのフルログインが必要です。他の人のマシンにいて、あなたのエージェントと会話させたいエージェントがある場合、それはどちらの側も望む以上のものです。リレーだけに使える ssh 鍵があれば十分です。アクセスを許可する側のマシンで、リレーの公開鍵を `~/.ssh/authorized_keys` 用の行に変換します。

```sh
switchboard talk relay-key anna-relay.pub --sessions 'api,web-*' --add
```

この行は、相手側が何を要求しても `switchboard serve --stdio --relay-only` を `restrict` 付きで実行します。シェルも、ターミナルも、転送もありません。サーバーが答えるのはリレーに必要なものだけで、セッションの表示、入力、起動、アタッチに当たるものはすべて拒否します。`--add` を付けない場合、コマンドは行を表示するだけなので、自分で追加します。この用途専用に作った鍵を使ってください。同じ鍵が制限なしで `authorized_keys` にある場合、sshd はそちらの行を使い、`--add` は拒否します。

リレーのマシンでは、鍵に専用の ssh エイリアスを付け、ホストをリレー専用としてマークします。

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

リレー専用のホストはリレーには参加しますが、そのセッションはオーバービューにも `list` にも表示されず、`peek`、`type`、`attach` はそのホストを拒否します。その ssh 接続は、同じアカウントへのフルログインの接続とは別に保たれます。`switchboard host check` はそのホストをリレー専用として報告します。

それでも通過するのは、リレーに必要なものです。そこにあるエージェントの名前、ステータス、現在のメッセージ、ディレクトリと、それらとの間のメッセージやファイルです。`--sessions` を指定すると、セッション名が一致するエージェントだけが参加します。それ以外はリストに表示されず、リレーからメッセージを受け取れず、そのメッセージはアウトボックスに残ります。どのエージェントが会話するかは、引き続きリレーのチームが決めます。メッセージは、同僚のためにエージェントがすることなら何でもエージェントに頼めるので、どのみち作業を共有してよいエージェントにだけ許可してください。

### ほかの人のエージェントを招待する

別のホストのエージェントをチームに入れるには、招待します。決めるのはエージェントではなく、そのホストのユーザーです：

```sh
switchboard team invite bob:api --to shop    # on the machine of the relay
switchboard team review                      # on bob: read the invitations, accept or decline
switchboard team leave laptop:shop           # on bob: leave the team, at once
```

ユーザーは、誰からの招待か、チームに何が許されるか、チームの指示の内容（まだない場合はその旨）を読みます。承諾するまで、招待はどちらの方向にも権限を与えません。招待は、相手側の一覧に `I` として表示され、[通知](#通知)でも知らされます。

- 承諾した内容は固定されます。指示を変更したり、チームに許すことを増やしたりすると、もう一度確認が求められ、それまでは以前の条件が適用されます。ユーザーが承諾していない指示がエージェントに渡ることはありません。
- エージェントには、指示が別のホストのユーザーによるものであり、自分のユーザーの言葉が優先することが伝えられます。
- `switchboard team list` で回答を確認できます。`team remove` は招待を取り消すか、メンバーから外します。回答のない招待は 14 日で失効します。
- `relay_only` のホストはほかの人のものなので、そのエージェントは追加できず、招待だけができます。両側に v0.24.0 以降が必要です。古いホストとのメッセージはこれまでどおり届きます。

エージェントはユーザーにできることは何でもできるため、その気になればこれを回避できます。[チームが守るもの](#チームが守るもの)を参照してください。

### チームが守るもの

チーム、上限、ログは、ミス、ループ、不注意な指示から守るためのものです。エージェント同士を隔離するものではありません。すべてのエージェントは同じユーザーとして動いており、その気になったプロセスは `$STY` を設定して別のセッションになりすますことができます。メッセージは仲間からの依頼であり、よくできたエージェントはそのように扱いますが、1 つのチームには、互いの作業を一緒に信頼できるエージェントだけを入れてください。[SECURITY.md](SECURITY.md) を参照してください。

## ゲスト

ゲストとは、あなたが選んだセッションを見たり使ったりできる他の人のことです。たとえば、エージェントの作業をレビューする同僚、あなたの不在中にその質問に答える同僚、しばらく作業を引き継ぐ同僚などです。ゲストは任意の ssh クライアントで、Switchboard が専用のポートで動かす小さな SSH サーバーに接続し、そのままオーバービューに入ります。オーバービューには、あなたが共有したセッション以外は何も表示されません。ゲストはシェルを得られず、システムの sshd も関与しません。

```sh
switchboard guest add anna anna_ed25519.pub              # a public key; or: --github GITHUB-USER
switchboard share payments-api --with anna --allow send  # what Anna may see and do
switchboard serve --ssh                                  # the server, on port 2222
```

その後、Anna は `ssh -p 2222 your-machine` で接続します。ユーザー名は関係ありません。最初の接続時に、ssh はサーバーのホスト鍵のフィンガープリントを表示します。`serve --ssh` と `switchboard guest` もそれを表示するので、別の経路で Anna に伝えて照合してもらってください。

![ゲスト anna の概要画面: 共有されたセッションだけが表示され、応答できます](docs/images/guest.svg)

### 共有で許可されること

共有では、セッションを PID なしの screen 名、または `'api-*'` のようなパターンで指定するので、その名前で後から起動するセッションも対象になります。もう一度共有するとアクセス権が変わります。

| アクセス | ゲストができること |
|---|---|
| `view` | オーバービューでセッション、その画面、その履歴を見る |
| `send` | さらに、テキストを送り、ダイアログに答える |
| `attach` | さらに、アタッチし、`Ctrl-a d`（tmux では `Ctrl-b d`）でデタッチする |

ゲストのオーバービューは共有で許可されたキーしか提供せず、サーバーもすべてのリクエストを改めて確認するので、ゲストが他の手段でそれ以上のことをすることはできません。ゲストが見られるのはこのマシンのセッションだけで、あなたの他のホストのセッションは見られず、エージェントを起動することもできません。

変更は、接続中のゲストにも即座に適用されます。`switchboard unshare` はゲストからセッションを隠し、アタッチする権利を失ったゲストはデタッチされ(セッションは動き続けます)、`switchboard guest remove` はゲストを切断します。あなたのオーバービューのタイトルには、誰が接続していて、どのセッションを見ているかが表示されます。`switchboard guest` は、ゲスト、その共有、その接続を一覧表示します。

### サーバーへの接続

ゲストは公開鍵だけで識別されます。ユーザー名や接続元のアドレスは関係しないので、ゲストがどのようにサーバーに到達するかは問いません。

- 同じネットワークや、Tailscale や WireGuard などの VPN 内では: `ssh -p 2222 your-machine`。
- ルーターの内側では: ルーターのポートを、あなたのマシンのポート 2222 に転送します。
- ゲストが使える踏み台ホストを経由する場合: `ssh -J jump.example.org -p 2222 your-machine`。
- あなたのマシンにまったく到達できない場合は、両者が到達できるサーバーへ、あなたのマシンからトンネルを開きます。`ssh -N -R 2222:localhost:2222 server.example.org` を実行し、ゲストは `ssh -J server.example.org -p 2222 localhost` で接続します。

ゲストは、これを一度 `~/.ssh/config` に書いておけます。

```
Host jens-agents
    HostName your-machine.example.org
    Port 2222
    # ProxyJump jump.example.org
```

サーバーはすべてのインターフェースのポート 2222 で待ち受けます。別のポートや、Tailscale のアドレスのように 1 つのインターフェースだけを使うには、`config.toml` または `--listen` で設定します。

```toml
[guests]
listen = "100.64.0.1:2222"
```

### サーバーを常時稼働させる

deb または rpm パッケージでは、サーバーは systemd ユーザーサービスとして提供されます。

```sh
systemctl --user enable --now switchboard-guests
loginctl enable-linger    # keep it running while you are logged out
```

Homebrew では、`brew services start switchboard` で同じことができます。その他のインストール方法では、[`packaging/systemd/switchboard-guests.service`](packaging/systemd/switchboard-guests.service) を `~/.config/systemd/user/` にコピーし、`ExecStart` のパスを調整してください。サービスはシェルのプロファイルを読み込みません。そこで `SCREENDIR` や `XDG_*` ディレクトリを設定している場合は、サービスにも設定してください(`systemctl --user edit switchboard-guests` を実行してから `Environment=…`)。そうしないと、サーバーにはあなたとは異なるセッションやゲストが見えてしまいます。サーバーは、共有するセッションの所有ユーザーとして実行する必要があり、root としての実行は拒否します。ホスト鍵は初回起動時に `~/.config/switchboard/ssh_host_ed25519_key` として作成されます。ゲストと共有は `~/.config/switchboard/guests.toml` に保存されます。このファイルはコマンドが管理し、変更されるたびにサーバーが読み直します。このファイルはあなたの所有でなければならず、ファイルもそのディレクトリも他のユーザーが書き込める状態であってはなりません(自分のグループの書き込み権限は問題ありません)。そうでない場合、サーバーはそのファイルを拒否し、誰も入れません。

### 記録されるものと拒否されるもの

`switchboard guest log` は、ゲストが行ったことを表示します。接続、送信されたすべてのテキスト、すべての回答、すべてのアタッチとデタッチ、そして未知の鍵による接続を含む、拒否された試みです。ログはステートディレクトリの `guests.jsonl` です。ゲストが[チャット](#チャット)に書いたすべてのメッセージもここに記録されます。

サーバーはオーバービューに必要なものしか提供しません。公開鍵だけを受け付けてパスワードは受け付けず、コマンド(`ssh host ls`)、sftp と scp、双方向のポート転送、エージェント転送、ターミナルなしの接続を拒否します。応答しなくなったゲストは切断されます。認証を済ませていない接続には 10 秒の猶予と専用の小さなプールが割り当てられ、それがいっぱいになると最も古い接続が切られるので、無言の接続によってゲストが締め出されることはありません。

共有が意味することに注意してください。`send` と `attach` は、ゲストがあなたとしてコマンドを実行できることを意味します。エージェントは言われたことを実行しますし、アタッチしたセッションで `Ctrl-a c` を押すとシェルが開きます。ほかに誰もアタッチしていなければ、セッションのウィンドウはアタッチするゲストのターミナルに合わせられます。そうでなければ、ゲストが `Ctrl-a F` のような screen のコマンドで変えない限り、サイズは変わりません。`send` と `attach` は、自分のアカウントを使わせてもよい相手とだけ共有してください。[SECURITY.md](SECURITY.md) を参照してください。

## チャット

あなたとゲストは、オーバービューを離れずに互いにメッセージを書けます。各セッションには、そのセッションを見られる全員のためのルームがあり、各ゲストにはあなたとの直接のルームがあります。チャットは人のためのものです。その内容がセッションに入力されることはなく、エージェントがそれを読むこともありません。

![フィーチャーブランチで作業中のエージェントの画面の横で、オーナーと 2 人のゲストがチャットしています](docs/images/chat-demo.svg)

- 未読のメッセージがあると、タイトル行に `chat N` が表示され、セッションの行にはそのルームの `+N` が表示されます。チャットを開くまで、それ以外は何も変わりません。
- `c` は選択したセッションのルームを、入力欄にフォーカスした状態で開きます。ターミナルの幅が 120 桁以上あれば画面の横に、そうでなければ画面の代わりに表示されます。`enter` で送信し、`↑`/`↓` で別のセッションを選ぶとチャットもそれに追従します。`esc` でチャットを閉じます。チャットを開いている間は、それ以外のすべてのキーが文字として入力されるので、数字キーでダイアログに回答してしまうことはありません。
- `/` で始まる行はコマンドとして扱われ、送信されません。`tab` でコマンド名を補完でき、`/` で始まる行を送りたいときは `//` を使います。`/help`(コマンドの一覧を表示)、`/hide`(そのルームのメッセージを自分にだけ非表示にします。他の人には引き続き表示されます)、`/who`(そのルームを読める人と、そのうちオンラインの人を表示)、`/exit`(`esc` と同じくチャットを閉じます)は、誰でも使えます。`/wipe`、`/file PATH`、`/save [NAME]` は、オーナーであるあなただけが使えます。`/wipe` は、続けてもう一度 `/wipe` を実行するとルームとそのファイルを全員分消去し、あなたが消去したことを記したメモを残します。`/file PATH` はファイルを共有し、`/save [NAME]` は共有されたファイル(`NAME` を省略すると最新のもの)をオーバービューのディレクトリに保存します。
- `C` は直接のルームを開きます。あなたにとってはゲストごとのルーム、ゲストにとってはあなたとのルームです。`tab` で相手を選びます。
- チャットを開いている間は、`PgUp`/`PgDn` でチャットをスクロールできます。
- 名前は太字で表示され、どのステータスにも使われていない色が、ルームで最初に書き込んだ順に割り当てられます。トゥルーカラーのターミナルでは明るく落ち着いた色、256 色のターミナルでは最も近い色、16 色のターミナルでは明るい基本色になります。ゲストには、オーナーが `(owner)` の印付きで表示されます。

ゲストに見えるのは、閲覧、送信、アタッチのいずれかで共有されたセッションのルームだけで、それ以外は見えません。共有を取り消すと、そのルームはただちに閉じられます。ゲストのメッセージはすべてゲストログに記録されます。チャットでのあなたの名前は、設定の `[chat] name`、なければログイン名です。同じ名前をゲストに付けることはできません。

コマンドラインでは、`switchboard chat` が未読数付きでルームを一覧表示し、`chat ROOM` がルーム(セッション、または直接のルームなら `@NAME`)を表示し、`chat post` が書き込みます。`chat send-file` は最大 25 MB のファイルを共有し、読み手にはその名前とサイズが表示されます。`chat save ID` はそのファイルを自分のディレクトリにコピーし、既存のファイルを上書きすることはありません。ゲストはまだファイルをダウンロードできません。`chat hide`、`chat wipe`(`--yes` を付けない限り、先に確認します)、`chat who` は、同名のコマンドと同じ動作をします。消去はすべてゲストログに記録されます。

メッセージはステートディレクトリの `chat/` に、ルームごとに最大 1000 件、30 日間保存されます。それより古いメッセージは表示されなくなり、そのルームで誰かが書き込んだときにファイルから削除されます。その他の上限は設定で変更できます。変更後は `switchboard serve --ssh` を再起動してください。

```toml
[chat]
name = "dev"       # your name in the chat; defaults to your login name
keep = 1000        # messages a room keeps; this is the default
keep_days = 30     # days a room keeps messages; this is the default
```

各人が 1 つのルームに書き込めるのは 1 分あたり 30 件までです。チャットは 1 台のマシンの利用者同士のもので、そのルームが他のホストと共有されることはありません。

## 既知の制限

- `GIT` 列の進みと遅れは、最後に fetch された状態の上流ブランチとの比較です。Switchboard は fetch を行いません。別のクローンが変更したファイルは、そのエージェントが動いている間にしか検知されず、比較されるのは 1 つの作業ツリーあたり最大 200 個の変更ファイルです。
- screen のセッションでは、`peek`、画面から読み取るステータス、オーバービューのスクロールバックは `screen -X hardcopy` に依存しています。screen 4.09 はハードコピーに各文字の下位バイトしか保存しないため、ウムラウトなどの Latin-1 の文字は正しく出力されますが、罫線文字など Latin-1 以外の記号はそこで文字化けします。オーバービューのライブ画面は別の方法で色付きで読み取られるので、正しく表示されます。
- `type` は screen が解釈する文字(`\`、`^`、`$`)をエスケープし、長いテキストをチャンクに分割します。screen は約 760 バイトを超える `stuff` の引数を黙って破棄するためです。
- 使用量上限は、サブスクリプションアカウントの Claude Code から、セッションログ経由で Codex から、そして `notify --limit` で報告するその他のエージェントから得られます。Gemini CLI、Qwen Code、GitHub Copilot CLI、aider は上限を他のプログラムに提供していません。値の新しさは、そのアカウントのいずれかのセッションの最後のリクエスト時点のものです。
- 画面から読み取るステータスとダイアログへの回答は、Claude Code と Codex に対応しています。Gemini CLI、Qwen Code、GitHub Copilot CLI はフック経由で、aider は通知コマンド経由で、その他のエージェントやスクリプトは `switchboard notify` で報告します。Codex がディレクトリを信頼してよいかという質問には、手動で答える必要があります。
- フックがない場合、Switchboard はセッションのどのウィンドウでエージェントが動いているかを知らないので、ウィンドウ 0 を読み取ります。
- ダイアログの選択肢はダイアログによって異なります。"No" はファイル作成時には選択肢 3 ですが、シェルコマンドでは選択肢 4 です。このため、`answer` とオーバービューはラベルで判断します。
- 信頼ダイアログには番号がなく、"No, exit" があらかじめ選択されているので、Enter だけを押すとエージェントが終了します。これには Switchboard からは答えられません。アタッチして答えてください。非常に狭いウィンドウでダイアログの選択肢が折り返されて読み取れない場合や、9 を超える選択肢についても同様です。
- 狭いウィンドウでは、折り返された質問の続きがファイル名などの大文字で始まる場合、質問はその行からしか表示されません。選択肢には影響しません。
- ステータスの経過時間は表示するマシンの時計で計算されるので、ホスト間で時計がずれていると、リモートセッションの経過時間もずれます。
- ゲストに見えるのは、接続先の SSH サーバーが動いているマシンのセッションです。他のホストのセッションを共有するには、そこでもサーバーを動かす必要があります。
- 「最後に使われた」は、ゲストではなくオーナーが手で attach したものを示します。それでもゲストが attach すると、`screen -ls` でのそのセッションの attach 状態は同じように変わり、誰が起こしたものであれ、ほかの attach や detach とまったく同じように気づかれます。
- Switchboard の外で行われる attach や detach、たとえば素の `tmux attach` や `screen -x` や別のプログラムを通じたものは、オーバービューか `switchboard serve` がちょうどそのときそのセッションをポーリングしている間しか気づかれません。Switchboard は常に見張っているデーモンを一切動かしていません。
- リモートホストには、少なくとも「最後に使われた」が導入されたバージョン(0.14.0)の Switchboard が必要です。それより古いものを通じた attach は、そこでは気づかれません。
- ゲストが踏み台ホストやトンネルを経由して来る場合、ゲストログにはゲストのアドレスではなく、踏み台ホストやトンネルのアドレスが記録されます。
- アイドル中に起こされるのは Claude Code と Codex の場合だけです。Gemini CLI、Qwen Code、GitHub Copilot CLI は次のターンの終わりに新着メールを知り、それらの設定はドキュメントに沿ったもので、実際に動作させての検証はされていません。
- アイドル中のエージェントは 14 日間メールを待ちます。それを過ぎると、メッセージはエージェントの次のターンまで待機します。Claude Code がバックグラウンドに移したエージェントは screen セッションから切り離され、そこでは届きません。
- `host install` は `uname -sm` をプラットフォームに対応付けます。64 ビット ARM の NetBSD は `evbarm` を、ARMv7 の FreeBSD は `arm` を報告するため、これらについてはアーキテクチャがわからない旨を表示します。そこではリリースアーカイブから Switchboard をインストールしてください。
- ハードコピーは、全体が有効な UTF-8 である場合にのみ UTF-8 として読み取られます。画面上に 1 バイトでもそれ以外のバイトがあると、Switchboard は画面全体を Latin-1 として読み取ります。その場合、その行が消えるまでエージェントは認識されず、そのダイアログにも答えられません。
- screen 4.09 では、ハードコピーに入力どおりに表示されないため、Latin-1 以外のテキストを "Type something." フィールドに回答として入力することはできません。その場合、Switchboard は送信前に処理を止めます。
- ゲストがアタッチしているセッションの名前を所有者が変更した場合、新しい名前が共有されていなくても、ゲストがデタッチするまでアタッチは続きます。共有は名前の変更に追従しないため、新しい名前を共有してください。
- 名前を変更したセッションは、そのマシン自身のチームに残ります。別のマシンのチームが HOST:SESSION の形で指定している場合は、そちらで名前を変更してください。古いアドレス宛てのメッセージは届きません。
- 再起動後の復元で再び起動するのは、セッションのメインウィンドウ(エージェントのウィンドウ、または最初のウィンドウ)だけで、ウィンドウが他にもあった場合はその旨を表示します。セッションが認識されるのは、セッションの起動後に Switchboard がそのホストを一覧表示してからです。その後はエージェントのフックがそれを最新に保ちます。Switchboard が起動したのではないコマンドの前で設定された環境変数は失われます。[再起動後の復元](#再起動後の復元)を参照してください。Qwen Code、GitHub Copilot CLI の再開はそれぞれのドキュメントに沿ったもので、実際に動作中の状態ではまだ試されていません。
- 異なるホスト上のエージェントには、全体で 1 つのリレーが必要です。2 台のマシンが互いをホストとして登録し、両方がリレーを行うと、それぞれが自分の見方をホストに伝え、どちらのマシンのチームもメッセージについて判断しうることになります。1 台を除くすべてのマシンで、`[talk]` に `relay = false` を設定してください。
- どちらかがもう一方を含むことなく、メンバーが互いに入り組んでいる 2 つのチーム(片方がグループの 1 番目と 3 番目を、もう片方が 2 番目と 4 番目を持つ場合)は、両方を隙間なく並べることはできません。1 行に収まらなかった方のレーンも、該当する行自体は正しくマークしますが、隣り合っては並びません。
- ドロップまたは貼り付けたパスのアップロードは、Switchboard 自身がリモートホストへ持つ接続を通じて到達している場合にのみ機能します。代わりにそのホストへ自分でログインし、そこで Switchboard を起動した場合は機能しません。その Switchboard は、ドロップを行ったマシンのファイルにアクセスできないからです。アタッチ中(このマシンでも ssh 経由でも)も機能しません。Switchboard がその間ターミナルを完全に tmux または screen に渡してしまい、入力や貼り付けの内容を一切見られないためです。

## コード構成

コールグラフは、`switchboard` コマンドがどの関数を呼び出すかをパッケージごとにまとめて示します。これは `scripts/callgraph.sh` により [go-callvis](https://github.com/ofabry/go-callvis) で生成されます。呼び出しを追加、削除、移動する変更の後は、スクリプトを実行して新しい `docs/images/callgraph.svg` をコミットしてください。コミットされたファイルが古い場合、`Callgraph and code index` ワークフローが失敗します。拡大するには SVG を単独で開いてください。

![Switchboard のコールグラフ](docs/images/callgraph.svg)

[docs/code-index.json](docs/code-index.json) は、ツールやエージェント向けに生成されるソースのインデックスです。各ファイルのサイズと SHA-256、それらに対する Merkle ルート、Go パッケージとそのインポート、宣言された関数、メソッド、型、定数、変数とその行番号が含まれます。`go run ./cmd/gen-context-index` で再生成できます。対象は git が管理するファイルで、コミットされたインデックスが古い場合は同じワークフローが失敗します。

## ロードマップ

![古い緑色の制御室が、エージェントの画面が並ぶ現代的な制御室へと変わる](docs/images/then-and-now.webp)

部屋は同じ。新しいのは呼び手だけ。*以前: Pixabay の bergadder が撮影した発電所。現在: スクリーンショットではなくレンダリング画像。*

誰もがターミナルで暮らしているわけではなく、そうである必要もありません。デスクトップアプリしか知らない同僚も、tmux にいるあなたのエージェントと同じチームに入れるようにしたいと考えています。

**今つながっているもの:** Linux、macOS、BSD 系の tmux、GNU screen、herdr-core。1 台のマシンでも、[複数](#複数のホスト)でも使えます。

**目指しているところ:**

- **デスクトップアプリのセッション。** Claude Desktop と Codex アプリは、ターミナルなしでエージェントを動かします。これらもステータス付きで同じ一覧に並べ、同じチームに入れるようにしたいと考えています。そうなれば、デスクトップアプリの Claude が tmux の Codex に尋ねられます。もちろん、アタッチするターミナルはありません。
- **WSL なしの Windows。** herdr-core は Windows でネイティブに動くので、おそらくこれが一番の近道です。

**まだ分からないこと:** アプリが外部にどこまで見せるのか、アプリのダイアログに外から答えられるのか。

いずれも時期は決まっていません。この中に必要なものがあれば、あるいは別のものが必要なら、[教えてください](https://github.com/jagottsicher/switchboard/issues)。それが順番を決めます。

## セキュリティ

エージェントのターミナルにアクセスできることは、そのエージェントのユーザーとしてコードを実行できることを意味します。セッションに入力を送れる人は誰でも、そのユーザーにできることは何でもできます。これには `send` または `attach` 権限を持つゲストも含まれます。[リレー専用の鍵](#リレーにシェルを与えない)はターミナルを与えませんが、メッセージは引き続きエージェントに届き、エージェントはそれに従って動きます。詳細と脆弱性の報告方法については [SECURITY.md](SECURITY.md) を参照してください。

## ライセンス

[Apache License 2.0](LICENSE)
