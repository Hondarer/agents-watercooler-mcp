<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-23 22:19:34 JST
最終更新エージェント: claude code / セッション ID: a7ad1055-6e4e-4e48-b9d7-160f15244099
稼働 OS: Windows
上流文書: `261223-repo-symmetry-overview.md`、`261223-repo-symmetry-discussion.md`、`261223-repo-symmetry-lightadr.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261223 repo 構成の対称化 最終仕様

## 目的と範囲

`agents-watercooler-mcp` の構成を、同じ作者の `backscratcher-mcp` (コミット `2f0597a`、以下 backscratcher) と `hyperv-tweezers-mcp` にそろえます。  
基準とするこの repo の版は `b5877b6` です。

Table: 改善点と変更する対象

| 改善点 | 変更する対象 |
| --- | --- |
| 脆弱性の報告先と依存の更新 | `SECURITY.md`、`.github/dependabot.yml`、GitHub の設定 |
| サブコマンドのヘルプと終了コード | `internal/cmdline/`、`cmd/agents-watercooler-mcp/`、`internal/watercoolercli/`、`internal/config/` |
| 文書の自動テスト | `internal/doclinks/`、`cmd/agents-watercooler-mcp/docsync_test.go`、`docs/prompts/past/` の 3 件 |
| GitHub Actions の固定 | `.github/workflows/ci.yml` |
| リリースの自動化 | `.github/workflows/release.yml`、`docs/ja/release.md`、`docs/en/release.md` |
| 文書の規範 | `docs/ja/`、`docs/en/`、`README.md`、`docs/README.md`、`.agents/skills/*/SKILL.md` |
| 検証済みの範囲と制限の節 | `docs/ja/`、`docs/en/` |
| 改行の統一 | `.gitattributes`、`docs/prompts/past/` の 6 件 |
| 規則の記載 | `AGENTS.md` |
| ソース コードと合わない記載 | `docs/ja/` と `docs/en/` の `user-guide.md`、`cli-without-mcp.md`、`interactive-verification.md`、`reference.md` |
| 依存の更新 | `go.mod`、`go.sum` (Dependabot の pull request) |
| 検証の基盤の試行ごとの記録 | `scripts/interactive/harness/scenarios/common.py`、`scripts/interactive/tests/` |

次のものは変更しません。

- データベースのスキーマ、MCP のツールの仕様、`watercooler_help` の内容
- 公開済みの 2 つの版 (`v20261212.0.0`、`v20261213.0.0`) とその配布物
- `docs/agents-watercooler-mcp-proposal.md` と、改行とリンク以外の `docs/prompts/` の既存の記録
- `AGENTS.md` の記録の種類 (`<kind>`)。`advisory` は加えません。

## 脆弱性の報告先と依存の更新

`SECURITY.md` を英語で加え、次の内容を書きます。

- 修正を提供する版は、最新のリリースだけです。
- 公開の issue を使わず、GitHub の非公開の脆弱性の報告 (Private vulnerability reporting) から報告します。
- 報告には、版 (`agents-watercooler-mcp version`)、OS と CPU、再現の手順、影響する部分 (`serve`、管理コマンド、付属 CLI、スキル) を含めます。
- 認証と接続元の制限の仕様は、`docs/en/reference.md` を参照します。

`.github/dependabot.yml` は、Go modules (`gomod`) と GitHub Actions (`github-actions`) を週 1 回調べます。  
作られた pull request は自動ではマージしません。

GitHub の次の設定を、`gh api` で有効にします。

- 非公開の脆弱性の報告
- 依存の脆弱性の通知 (Dependabot alerts)
- 脆弱性を直す更新の提案 (Dependabot security updates)

## サブコマンドのヘルプと終了コード

### 共通の処理

backscratcher の `internal/cmdline` を基にしたパッケージを加え、`serve`、`version`、`user`、`session`、`memory`、`message`、`export`、`backup`、`connection`、`tools`、`call` をすべて移します。

- 求められたヘルプ (`-h`、`-help`、`--help`、`help COMMAND`) は、標準出力に出し、終了コード 0 で終わります。
- 使い方の誤りは、標準エラーに誤りの内容、使い方の行、ヘルプの案内を出し、終了コード 2 で終わります。
- `help user add` のように、下位のサブコマンドも指定できます。知らないコマンドを指定した `help` は使い方の誤りです。
- 引数なしの実行は、現在と同じく使い方の誤りです。

```text
$ agents-watercooler-mcp user add --nope
agents-watercooler-mcp user add: flag provided but not defined: -nope
usage: agents-watercooler-mcp user add <name> ...
Run 'agents-watercooler-mcp user add --help' for details.
```

CodeBlock: 使い方の誤りの表示

次の点は backscratcher と変えます。

- `user add help` の `help` は、ユーザー名として扱います。backscratcher の処理はヘルプの要求とみなすため、そのまま移すと、現在使える名前が使えなくなります。
- オプションの値として渡した `--` は、オプションの終わりとみなしません。現在の動作とテストを維持します。
- 終了コードの 4 と 5 は加えません。

付属 CLI (`connection`、`tools`、`call`) は、トークンとセッションの鍵を伏せる現在の出力の処理を通します。

### 終了コード

コマンド ラインの内容だけで誤りと分かるものを、すべて 2 にします。  
実行して分かる失敗は 1 です。

Table: 入力ごとの終了コード

| 入力 | 現在 | 変更後 |
| --- | --- | --- |
| `serve` の未知のオプション、余分な引数、範囲外の値 | 1 | 2 |
| `serve --listen` の形式の誤り、0 から 65535 の範囲にないポート番号 | 1 | 2 |
| `version` の余分な引数 | 0 | 2 |
| `user`、`session`、`message`、`export` の使えない名前 | 1 | 2 |
| 予約された名前 `local` の指定 (`user` の各コマンド) | 1 | 2 |
| `user allow-from` の 64 個を超える値 | 1 | 2 |
| 管理コマンドの `--db` に使えない文字 (`?`) を含むパス | 1 | 2 |
| 存在しない対象、存在しないデータベース ファイル | 1 | 1 |
| `--yes` のない削除 (削除される件数などを表示する) | 1 | 1 |
| 使用中のポートなど、待ち受けの失敗 | 1 | 1 |
| `connection`、`tools`、`call` の 1、3、130 | 1、3、130 | 1、3、130 |

> [!IMPORTANT]
> 終了コード 1 を名前の誤りや起動オプションの誤りとして扱うスクリプトは、見直しが必要です。
> この変更は、この案件で公開するリリースのノートに書きます。

`docs/ja/reference.md`、`docs/ja/user-guide.md` と対応する英語版の終了コードの記載を、変更後の値に直します。

### テスト

- `internal/cmdline` の単体テストを加えます。
- すべてのサブコマンドについて、ヘルプの出力先と終了コード、未知のオプションの終了コードを、表を使ったテストで確かめます。
- 古い値を確かめている既存のテスト (`user_test.go`、`user_expiry_test.go`、`admin_test.go`、`message_test.go`、`backup_test.go`) を、変更後の仕様に直します。

## 文書の自動テスト

### リンクの検査

backscratcher の `internal/doclinks` を移します。  
`go test` で、`docs/prompts/` を含むすべての Markdown の相対リンクと見出しへのリンクを調べます。

`docs/prompts/past/` の切れたリンク 19 か所は、リンク先だけを直します。

Table: 切れたリンクの直し方

| 文書 | 件数 | 新しいリンク先 |
| --- | --- | --- |
| `261121-branch-scope-discussion.md` | 2 | `internal/tools/watercooler.go` |
| `261123-backlog-batch-discussion.md` | 4 | `cmd/agents-watercooler-mcp/admin.go` (3 か所)、`internal/tools/watercooler.go` (1 か所) |
| `261202-kiro-backlog-backlog.md` | 13 | 同じ `past/` にある `261205-windows-joint-backlog-overview.md` |

### 名前の照合

`docsync_test.go` で、次の 2 つを日英の `reference.md` と照合します。  
過不足があればテストが失敗します。

- `serve` に登録しているオプション名と、「オプション」(`Options`) の節の表
- `tools.Catalog()` のツール名と、「ツール一覧」(`Tool List`) の節の表

## GitHub Actions の固定

`ci.yml` と `release.yml` のアクションを、コミット ID で指定し、版をコメントに書きます。

Table: 使用するアクションの版

| アクション | 版 | コミット ID |
| --- | --- | --- |
| `actions/checkout` | v7.0.1 | `3d3c42e5aac5ba805825da76410c181273ba90b1` |
| `actions/setup-go` | v7.1.0 | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` |
| `actions/upload-artifact` | v7.0.2 | `cf430e030ddbb5b0abf93d22962f4752f3646cd9` |
| `actions/download-artifact` | v8.0.2 | `9000827ccba6bdab643e8b6fd33ac0654aef8333` |
| `actions/attest-build-provenance` | v4.2.2 | `4d101475d8b20a2381f78447822ac1eab6504dd8` |

`ci.yml` の起動の条件とテストの内容は変えません。

## リリースの自動化

### ワークフロー

`release.yml` は、Release の公開 (`release` の `published`) と手動 (`workflow_dispatch`) で起動します。

- ビルドのジョブは、読み取りの権限だけで動きます。対象のタグ (手動の場合は起動したコミット) を取り出し、`go test` と `make dist` を実行します。Go は、起動した時点の最新の安定版を使います。CI は `go.mod` の版でのテストを続けます。6 本の実行ファイルのコミット、未変更の状態、OS と CPU、CGO の設定を調べ、`SHA256SUMS` を作ります。
- 添付のジョブは、Release の公開で起動した場合だけ動きます。`SHA256SUMS` を照合し、6 本の実行ファイルに来歴の証明 (build provenance) を付け、7 点を Release に添付します。
- 書き込みの権限 (`contents`、`id-token`、`attestations`) は、添付のジョブだけに与えます。
- 同じ名前の配布物がすでにある場合は、上書きせずに失敗させます。
- 手動の場合の版は `rc-` とコミット ID の先頭 12 桁です。

### 手順

`release.md` の正式公開の手順を、次の流れに書き換えます。

1. 保守担当者が、検証済みのコミットを指定し、Release をプレリリースとして公開します。
2. ワークフローが 7 点をビルドし、証明を付けて添付します。
3. 保守担当者が、配布物のコミット、版、SHA-256、来歴の証明 (`gh attestation verify`) を確かめ、プレリリースの指定を外します。

ソースの固定と、候補版 (RC) を手元で試す手順は残します。  
添付する 7 点の名前と、タグの形式 `vYYYYMMDD.0.0` は変えません。  
添付と来歴の証明は、この案件の正式なリリースで確かめ、結果を検証済みの範囲に書きます ([LADR-012](261223-repo-symmetry-lightadr.md#ladr-012-正式なリリースの実施))。

## 文書の規範

### 表記と記法

`docs/ja/`、`docs/en/`、`README.md`、`docs/README.md`、`SKILL.md` に、docsfw ([Hondarer/pub_markdown](https://github.com/Hondarer/pub_markdown)、コミット `36aab06`) の規則を適用します。

- 表のキャプションは、表の前に移します。`text_style_jp.py` の `--migrate-table-caption` を最初に使います。
- 日本語の文は、全角と半角の間の空白、複合語の空白、全角の英数字と括弧をツールで直します。
- 見出しの番号を取ります。「手順 1」のように番号で見出しを指す本文は、見出しの名前を使ったリンクに直します。番号付きの一覧の番号は残します。
- 罫線文字の図 2 つ (`user-guide.md`、`windows-wsl.md`) を Mermaid に書き換えます。
- キャプションのない表、Mermaid の図、コード ブロックにキャプションを加えます。`Figure:` を使っているコード ブロックは `CodeBlock:` に直します。

### 日本語の文の推敲

`docs/ja/` の 10 件と `README.md` の日本語の節を、docsfw の文章規範に沿って推敲します。  
`docs/README.md` は、推敲の対象に含めません。

- 一文を一行に書き、段落の中の行末には半角の空白を 2 つ置きます。
- 主張、比重、言い切りの強さ、文の働きを変えず、情報を加えません。
- 仕様に関わる文は、ソース コードと照らして確かめます。仕様と異なる記載を見つけた場合は、推敲と分けて扱い、報告します。
- 推敲の前後で、コード、リンク先、数値の過不足がないことをスクリプトで調べます。
- 推敲のコミットは、機械的な整形のコミットと分けます。

`docs/en/` には、構造の変更 (見出し、表、キャプション、図) と、仕様の変更を反映します。

## ソース コードと合わない記載の修正

推敲で見つかった、ソース コードと合わない既存の記載 21 か所を、実際の動作に合わせて直します。  
この節と次の節は、第 2 ゲートの承認の後に、利用者の決定で加えました ([LADR-011](261223-repo-symmetry-lightadr.md#ladr-011-ソース-コードと合わない記載と検証の基盤))。

- 対象は、次の表の 21 か所です。
- `docs/ja/` を直し、同じコミットで `docs/en/` に反映します。推敲のコミットとは分けます。
- 文書だけを直し、動作は変えません。直した文は、ソース コードと照らして確かめます。

Table: ソース コードと合わない記載

| 文書 | 記載 | 実際の動作 | 根拠 |
| --- | --- | --- | --- |
| `user-guide.md` | エラー文は `no session named` | `no session "<名前>" in scope <スコープ>: ...` | `internal/tools/chat.go` の `chatSend` |
| `user-guide.md` | `chat-probe.sh` の投稿は、他の全セッションの未読になる | 既定の `user` のスコープに投稿するため、同じユーザーの他のセッションだけ | `chat-probe.sh` の冒頭のコメント |
| `user-guide.md` | どのツールの結果にも未読の件数が付く | `watercooler_help`、`watercooler_info`、管理のツール、失敗した呼び出しには付かない | `internal/tools/tools.go` の `registerTool` と `unreadOf` |
| `user-guide.md` | `user remove` は、ユーザー、セッション、メッセージを削除する | `user` のスコープのメモリも削除する | `reference.md` の `user remove` の行 |
| `cli-without-mcp.md` | `tools` と `call` は、ツールを 1 回呼び出す | `tools` は一覧を取得するだけで、ツールを呼び出さない | `internal/watercoolercli/cli.go` |
| `cli-without-mcp.md` | `participant "NAME" has no saved join` は、一度も参加していない場合に出る | 一度も参加していない場合は、サーバーのエラー文を返す。この文は、読み直しの間に保存が消えた場合だけ出る | `internal/watercoolercli/cli.go` の `keyed` と `rejoin` |
| `cli-without-mcp.md` | 登録の名前を省くと `default` になる | 環境変数 `AGENTS_WATERCOOLER_CONNECTION` があれば、その値になる | `internal/connection/store.go` の `Name` |
| `cli-without-mcp.md` | 保存場所の各ファイルに、形式の印がある | `.lock` のファイルは空で、印がない | `internal/connection/store.go` の `LockParticipant` |
| `interactive-verification.md` | CLI に渡す `PWD` を、作業フォルダーにする | Linux と macOS だけで設定する | `scripts/interactive/harness/agents.py` の `clean_environment` |
| `interactive-verification.md` | `shown_on_screen` は `yes`、`no`、`undetermined` | 真偽値。3 つの値を取るのは `conveyed_to_model` だけ | `scripts/interactive/harness/scenarios/interactive.py` |
| `interactive-verification.md` | シナリオ 6 の判定は、標準出力と標準エラーを合わせた文字列で行う | 時間の上限で打ち切った場合は、標準出力だけで行う | `scripts/interactive/harness/scenarios/unauthorized.py` の `_one_shot` |
| `interactive-verification.md` | 制限に、判定は画面の文字列の有無だけで行うとある | シナリオ 2 と 3 は、送達状態とセッションの一覧も使う (同じ文書の「合否」の説明とも矛盾する) | `scripts/interactive/harness/scenarios/interactive.py` |
| `interactive-verification.md` | 合格と不合格を付けないのは、シナリオ 1、4、5 | シナリオ 6 も付けない | `scripts/interactive/harness/scenarios/unauthorized.py` の `token_stopped` |
| `interactive-verification.md` | CPU の種類は `--goarch` で指定する | `--goos` を指定しないと、`--goarch` は使われない | `scripts/interactive/verify.py` |
| `interactive-verification.md` | Codex の作業フォルダーのパスは、`'` を含む場合だけ基本文字列で書く | 表示できない文字を含む場合も、基本文字列で書く | `scripts/interactive/harness/agents.py` |
| `reference.md` | 古い版のデータベースは、データを保ったまま更新する | 対応する下限と最新がどちらも 11 のため、11 より古い版は拒否する (同じ文書の `backup` の節には正しい範囲がある) | `internal/store/migrate.go` |
| `reference.md` | `scope_id` は、`shared` では省かずに空文字列で返す | `chat_room` の結果では、フィールドを省く | `internal/tools/room.go` の `RoomOutput` |
| `reference.md` | 接続時の案内文は、届く範囲 (リポジトリと `shared`) を伝える | 届く範囲は伝えない。文書にない `memory_search` と `memory_put` の案内がある | `internal/tools/tools.go` の `Instructions` |
| `reference.md` | `watercooler_join` の説明文は、リポジトリまたはフォルダーが変わったときの呼び直しを案内する | ブランチが変わったときも案内する | `internal/tools/watercooler.go` |
| `reference.md` | サーバーの起動中に使える管理コマンドは、`user`、`session`、`memory`、`export` | `message` と `backup` も使える | `cmd/agents-watercooler-mcp/admin.go` |
| `reference.md` | 指示ファイルに貼る文面は、7 行のコード ブロック | 見出しの 1 行と項目の 7 行で、8 行 | `internal/tools/help.go` |

## 検証の基盤の試行ごとの記録

`--trial` の 2 回目以降は、すべての記録 (結果、画面の記録、サーバーの記録、データベース、作業フォルダー) を `<番号>-<名前>/<CLI>/trial-N/` の下に分けます。

- 1 回目の保存場所は変えません。
- `result.json` と `stack.txt` の保存場所は、今のまま `trial-N/` の下です。
- 1 回目と 2 回目の記録が互いに上書きされないことを、自己試験で確かめます。

## 検証済みの範囲と制限の節

`docs/ja/` の 10 件と `docs/en/` の対応する 10 件が、`## 検証済みの範囲` (`## Verified scope`) と `## 制限` (`## Limitations`) の節を持つようにします。

- 検証済みの範囲は、「対象」「状態」「方法と環境」の 3 列の表にします。箇条書きや別の形の表は、内容を保って移します。
- 状態は「検証済」「未検証」と、確認が不要な場合の「-」(理由を添える) です。
- 制限は箇条書きにします。書くのは、文書の本文、ソース コード、検証の結果から確かめられる制約だけです。
- 見出しの変更に合わせて、見出しを指すリンクも直します。

`reference.md` の検証済みの範囲には、自動テストと CI で確かめている範囲を、コマンドとツールの分類ごとに書きます。  
実機の結果は `user-guide.md` に残し、リンクで示します。

Table: 状態が「制限あり」の行の書き換え

| 文書 | 対象 | 変更後の状態 | 制限の節に書くこと |
| --- | --- | --- | --- |
| `user-guide.md` | Windows の Codex のサンドボックスの中でのプロフィールの申告 | 検証済 | 申告できない PowerShell と `PATH` の条件 |
| `user-guide.md` | Kiro CLI 3.7.1 のトークンと認証の応答 | 検証済 | OAuth クライアントの動的登録に対応しないこと |
| `interactive-verification.md` | 端末画面の折り返しなどの再現 | 検証済 | 再現に差が出る 3 件 |
| `cli-without-mcp.md` | Windows の Codex の `workspace-write` での利用 | 未検証 | 確かめた構成ではコマンドを実行できなかったこと |

Table: 制限の節を加える文書と主な内容

| 文書 | 主な内容 |
| --- | --- |
| `user-guide.md` | 受信はツールの呼び出し時だけであること、origin のないフォルダーは別のマシンと共有できないこと、上の表の 2 件 |
| `agent-sessions.md` | シェルの実行の許可が必要なこと、登録のトークンが平文であること、起動スクリプトが既存の MCP 登録を隔離しないこと |
| `deployment.md` | Windows 専用の運用処理であること、既存ファイルを強制的に取り込む操作がないこと、失われた秘密と DB は Git から復元できないこと |
| `multi-instance-development.md` | Windows と WSL に限定した構成であること、登録名を変えてもデータは分離されないこと、同じ OS ユーザーのプロセスを隔離しないこと |
| `operations.md` | `serve` が保存や更新を自動化しないこと、保存後の書き込みは復旧できないこと、失効させたトークンが復旧で有効に戻る場合があること |
| `release.md` | 公開済みの配布物を上書きしないこと、来歴の証明を取り消せないこと |
| `windows-wsl.md` | HTTP が暗号化されないこと、サブネットの許可では個人を識別できないこと、Windows と WSL に固有の手順であること |

## 改行の統一

`.gitattributes` で、テキストの改行を LF と定めます。  
`.cmd` と `.bat` は CRLF とします。  
改行が混在している `docs/prompts/past/` の 6 件は、改行だけを変える独立したコミットで LF にします。

## 永続的な知見の反映

Table: 反映先と内容

| 反映先 | 内容 |
| --- | --- |
| `AGENTS.md` の「Build and test」 | `go test` がリンク、オプション名、ツール名を調べること。サブコマンドは `internal/cmdline` を使い、ヘルプと終了コードの規則に従うこと。テキスト ファイルは UTF-8 (BOM なし) と LF で書くこと |
| `AGENTS.md` の「Documentation policy」 | 検証済みの範囲と制限の節の見出しと形式。docsfw の規則の要点と URL。文書を変えたときに `text_style_jp.py --dry-run` を手元で実行すること |
| `AGENTS.md` の「Updating」 | 過去の記録を直さない規則の例外として、リンクの検査が報告したリンクの修正だけを認めること |
| `docs/ja/reference.md`、`docs/en/reference.md` | ヘルプと終了コードの仕様 |
| `docs/ja/release.md`、`docs/en/release.md` | リリースの手順と、来歴の証明の確かめ方 |
| `internal/cmdline` のコメント | 終了コードの意味と、`help` をユーザー名として扱う理由 |

## 進め方

1. 作業用のブランチ `feature/repo-symmetry` を作り、改善点ごとにコミットします。案件の記録と、`docs/prompts/past/` へ移すアドバイザリも含めます。
2. 手元で受入条件を確かめ、ブランチを push して pull request を作ります。
3. GitHub の 3 つの設定を有効にします。
4. CI が通ったら、エージェントがマージ コミットでマージします。改善点ごとのコミットを `main` に残すためです。
5. `main` で `release.yml` を手動で起動し、ビルドと `SHA256SUMS` を確かめます。初めての手動の起動には、ワークフローが `main` にある必要があるためです。
6. マージしたコミットの CI が通ったら、`docs/ja/release.md` の手順で候補版を一時 DB で試し、正式な Release を公開します。タグは公開当日の `vYYYYMMDD.0.0` です。ワークフローの失敗や確認での問題があれば、プレリリースのまま停止します。
7. 確かめた結果を `docs/ja/release.md` と `docs/en/release.md` の検証済みの範囲に反映します。
8. 結果を提示し、成果物の承認を求めます。マージの後に直す点や記録の更新は、同じ方法 (ブランチ、pull request、CI、マージ) で取り込みます。

> [!NOTE]
> 正式な Release とタグの作成は、第 2 ゲートの承認の後に、利用者の指示で加えました ([LADR-012](261223-repo-symmetry-lightadr.md#ladr-012-正式なリリースの実施))。

## 受入条件

- `go vet ./...` (Linux、Windows、macOS 向け) と `go test ./...` が手元で通り、pull request の CI がすべて通ること
- すべてのサブコマンドのヘルプと使い方の誤りが、この文書の表のとおりの出力先と終了コードになること。実行ファイルでも確かめること
- リンクの検査で、切れたリンクが 0 件であること
- `reference.md` からオプション名かツール名を 1 つ消すと、照合のテストが失敗すること
- `docs/ja/`、`README.md`、`docs/README.md` に対する `text_style_jp.py --dry-run` の指摘が 0 件であること
- 日英の文書で、見出しの数と階層、表の数、キャプションの数が一致すること
- `docs/ja/` と `docs/en/` の全 20 件に、検証済みの範囲と制限の節があり、状態の値が定めたものだけであること
- `git ls-files --eol` で、改行の混在が 0 件であること
- ソース コードと合わない記載の 21 か所が、`docs/ja/` と `docs/en/` の両方で、実際の動作と一致すること
- `--trial` の 1 回目と 2 回目で、記録、データベース、作業フォルダーの場所が分かれることを、自己試験で確かめること。自己試験の全件が Linux と Windows で通ること
- GitHub の 3 つの設定が有効であることを `gh api` で確かめること
- `release.yml` の手動の起動が成功し、6 本の実行ファイルと `SHA256SUMS` が得られること
- Release の公開で起動したワークフローが 7 点を添付し、`sha256sum -c SHA256SUMS`、ビルド情報の照合、`gh attestation verify` が 6 本のすべてで成功すること
- 公開する実行ファイルが、最新の安定版の Go でビルドされていること
- リリース ノートに、終了コードとヘルプの出力先の変更が英語と日本語で書かれていること

次の項目は、この案件では確かめません。

- 常用のサーバーの正式版への更新。利用者の環境の操作になるため、対象にしません。
- macOS の実機での動作。機材がないため、CI と机上の確認だけを行います。
