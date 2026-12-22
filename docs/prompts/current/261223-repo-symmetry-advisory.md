<!--
文書種別: アドバイザリ (advisory)。ほかの repo の作業で見つかった改善点の提案
最終更新日時: 2026-12-23 08:12:47 JST
最終更新エージェント: claude code / セッション ID: 1a6568a8-be37-4006-878f-9d102d8336ac
稼働 OS: Windows
作成元の案件: Hondarer/hyperv-tweezers-mcp の `261223-repo-symmetry`
扱い: 進行中の案件の記録ではありません。採用する改善点は、この repo の案件として起こしてください。すべての採否が決まったら、`docs/prompts/past/` へ移してください。
-->

# 261223 repo 構成の対称化 アドバイザリ

## この文書の位置付け

`hyperv-tweezers-mcp` の文書と構成を、`backscratcher-mcp` と `agents-watercooler-mcp` にそろえる作業を行いました。そのときに見つかった、この repo の改善点をまとめています。

この文書は提案です。採否と時期は、この repo の作業で決めてください。この文書のほかに、この repo のファイルや設定は変更していません。

- **調べた日**: 2026-12-23
- **調べた版**: `agents-watercooler-mcp` のコミット `d922e7b`
- **調べた方法**: 文書の構成、リンク、キャプションをスクリプトで調べ、整形ツール `text_style_jp.py --dry-run` を日本語の文書に実行しました。実行ファイルを一時フォルダーにビルドし、ヘルプの出力先と終了コードを確かめました。サーバーは起動していません。GitHub の設定は読み取りだけで調べました。
- **比べた規範**: 日本語の文書は、docsfw ([Hondarer/pub_markdown](https://github.com/Hondarer/pub_markdown)、コミット `36aab06`) の規範と比べました。`hyperv-tweezers-mcp` では、この規範に合わせることが決まっています。この repo で同じ規範を採用するかどうかは、まだ決まっていません。

## 改善点

Table: 改善点の一覧

| 改善点 | 優先度 |
| --- | --- |
| 脆弱性の報告先と依存の更新の仕組みを用意する | 高 |
| サブコマンドのヘルプの出力先と終了コードをそろえる | 中 |
| 文書のリンクと名前を自動テストで検査する | 中 |
| GitHub Actions のアクションをコミット ID で固定する | 中 |
| リリースの作成を自動化し、来歴の証明を付ける | 中 |
| 日本語の文書を docsfw の規範にそろえる | 中 |
| 検証済みの範囲と制限の見出しの名前をそろえる | 低 |
| 改行の扱いを `.gitattributes` で決める | 低 |
| 記録の種類に `advisory` を加えるかどうかを決める | 低 |

### 脆弱性の報告先と依存の更新の仕組みを用意する

- **優先度**: 高
- **現状と根拠**: `SECURITY.md` と `.github/dependabot.yml` がありません。GitHub の非公開の報告機能 (Private vulnerability reporting) は無効です (`gh api repos/Hondarer/agents-watercooler-mcp/private-vulnerability-reporting` の結果が `{"enabled":false}`)。
- **影響**: この製品はトークンでの認証を扱い、HTTP で待ち受けます。脆弱性を見つけた人が、公開の issue のほかに連絡する方法を見つけられません。依存の更新にも気付きにくくなります。
- **提案**: `backscratcher-mcp` の [SECURITY.md](https://github.com/Hondarer/backscratcher-mcp/blob/2f0597a/SECURITY.md) と [dependabot.yml](https://github.com/Hondarer/backscratcher-mcp/blob/2f0597a/.github/dependabot.yml) を基にして 2 つのファイルを加え、GitHub の設定で非公開の報告機能を有効にします。設定を変えられるのは、repo の管理者だけです。

### サブコマンドのヘルプの出力先と終了コードをそろえる

- **優先度**: 中
- **現状と根拠**: 次の違いがあります。
    - `help` と、`user --help`、`connection --help` は標準出力に出ます。`user add --help`、`session list --help`、`memory list --help`、`message list --help`、`export --help`、`backup --help`、`serve --help`、`connection add --help`、`tools --help`、`call --help` は標準エラーに出ます。終了コードはどれも 0 です。
    - `help user` と `help serve` は、サブコマンドのヘルプではなく全体のヘルプを表示します。
    - `serve` に知らないオプションを付けると、終了コードは 1 です。`user list`、`session list`、`export`、`backup`、`tools`、`call` では 2 です。`cmd/agents-watercooler-mcp/main.go` の `serve` の分岐が、オプションの誤りを `log.Fatal` で終わらせているためです。
- **影響**: `agents-watercooler-mcp serve --help | more` のようにつなぐと、ヘルプが渡りません。スクリプトやサービスの設定で、使い方の誤りと実行時の失敗を終了コードで区別できません。
- **提案**: 求められたヘルプは標準出力に出して終了コード 0、使い方の誤りは標準エラーに出して終了コード 2 にそろえ、`help COMMAND` に対応します。`backscratcher-mcp` の [internal/cmdline](https://github.com/Hondarer/backscratcher-mcp/blob/2f0597a/internal/cmdline/cmdline.go) が、この動作をまとめた実装です。終了コードが変わるため、リリース ノートに書いてください。

### 文書のリンクと名前を自動テストで検査する

- **優先度**: 中
- **現状と根拠**: 文書を検査するテストがありません。現在の正本の文書には、切れた相対リンクはありません。`serve` のオプション 34 個とツール 19 個の名前も、日英の `reference.md` にすべて載っています。一方、`docs/prompts/past/` の記録には、行き先のない相対リンクが 19 か所あります (改名前の `internal/tools/lounge.go` や、`past/` へ移した記録へのリンクなど)。
- **影響**: 今は手作業でそろっていますが、オプションや見出しを変えたときのずれを検出できません。
- **提案**: `backscratcher-mcp` の [internal/doclinks](https://github.com/Hondarer/backscratcher-mcp/blob/2f0597a/internal/doclinks/links_test.go) と [docsync_test.go](https://github.com/Hondarer/backscratcher-mcp/blob/2f0597a/cmd/backscratcher/docsync_test.go) を移します。この検査は過去の記録も対象にするため、先に 19 か所の扱いを決める必要があります。`AGENTS.md` は過去の記録を直さないと定めているので、リンクの修正だけを例外にするか、過去の記録を検査から外してください。

### GitHub Actions のアクションをコミット ID で固定する

- **優先度**: 中
- **現状と根拠**: [ci.yml](../../../.github/workflows/ci.yml) は、`actions/checkout@v7`、`actions/setup-go@v7`、`actions/upload-artifact@v7` をタグで指定しています。
- **影響**: タグは別のコミットへ移せるため、同じ指定でも実行される内容が変わることがあります。
- **提案**: `backscratcher-mcp` の [ci.yml](https://github.com/Hondarer/backscratcher-mcp/blob/2f0597a/.github/workflows/ci.yml) のように、コミット ID で指定し、版をコメントに書きます。`dependabot.yml` に `github-actions` を加えると、ID とコメントの更新も任せられます。

### リリースの作成を自動化し、来歴の証明を付ける

- **優先度**: 中
- **現状と根拠**: [release.md](../../ja/release.md) の手順は、手元でビルドした 6 本の実行ファイルと `SHA256SUMS` を Release に添付します。リリースのワークフローはなく、来歴の証明 (attestation) もありません。
- **影響**: 利用者は、配布物がこの repo のソースから作られたことを確かめられません。`SHA256SUMS` は配布物と同じ場所にあるため、両方が差し替えられた場合は検出できません。
- **提案**: `backscratcher-mcp` の [release.yml](https://github.com/Hondarer/backscratcher-mcp/blob/2f0597a/.github/workflows/release.yml) のように、Release の公開で起動し、書き込み権限のないジョブでビルドし、別のジョブで来歴の証明を付けて添付します。`release.md` にある、公開前の試行と判断の手順はそのまま使えます。

### 日本語の文書を docsfw の規範にそろえる

- **優先度**: 中
- **現状と根拠**: `README.md`、`docs/README.md`、`docs/ja/` の 12 件に `text_style_jp.py --dry-run` を実行すると、266 件の指摘があります。多い順に、表の後ろにあるキャプション 88 件、全角と半角の間の空白 49 件、罫線文字 41 件、複合語の空白 30 件、全角の英数字と括弧 28 件、見出しの番号 17 件です。`backscratcher-mcp` の文書では 0 件です。`AGENTS.md` には、規範への案内がありません。
- **影響**: 3 つの repo で、文書の見た目と書き方が異なります。docsfw の [表のキャプションの規範](https://github.com/Hondarer/pub_markdown/blob/36aab06/docs/table-caption.md) は、`Table:` 行を直後の表のキャプションとして扱います。表の後ろに書くと、次の表のキャプションと解釈されることがあります。
- **提案**: 最初に、docsfw の規範を採用するかどうかを決めます。採用する場合は、`AGENTS.md` に要点と規範への URL を書き、`text_style_jp.py` の結果を目で確かめながら文書ごとに直します。罫線文字は自動では直らないため、`|`、`-`、`+` か Mermaid の図に書き換えます。見出しの番号を取ると見出しへのリンクも変わるため、先にリンクの検査を入れておくと安全です。同じ変更を `docs/en/` にも反映してください。

### 検証済みの範囲と制限の見出しの名前をそろえる

- **優先度**: 低
- **現状と根拠**: 検証の節の見出しは、[user-guide.md](../../ja/user-guide.md) と [interactive-verification.md](../../ja/interactive-verification.md) では「検証済みの範囲」、`agent-sessions.md`、`deployment.md`、`multi-instance-development.md`、`operations.md`、`release.md`、`windows-wsl.md` では「検証範囲」です。制限の節は、ある場合は「制限事項」です。`backscratcher-mcp` は「検証済みの範囲」と「制限」です。
- **影響**: 同じ種類の情報を、文書をまたいで探しにくくなります。
- **提案**: 見出しを「検証済みの範囲」と「制限」にそろえ、`AGENTS.md` に節のひな形を書きます。`backscratcher-mcp` の [AGENTS.md](https://github.com/Hondarer/backscratcher-mcp/blob/2f0597a/AGENTS.md) の `Section template` が例になります。

### 改行の扱いを .gitattributes で決める

- **優先度**: 低
- **現状と根拠**: `.gitattributes` がありません。`git ls-files --eol` で調べると、`docs/prompts/past/` の `261213-*` の記録 6 件に、LF と CRLF が混在しています。ほかの登録されたファイルは LF です。
- **影響**: 改行が混在したまま登録されても気付けません。また、`core.autocrlf` が有効な Windows の環境では作業ツリーのファイルが CRLF になり、実行ファイルに埋め込む SQL の内容が環境によって変わります。
- **提案**: `backscratcher-mcp` の [.gitattributes](https://github.com/Hondarer/backscratcher-mcp/blob/2f0597a/.gitattributes) のように、既定を LF と定めます。加えると、混在している 6 件は次に登録するときに LF へそろいます。改行だけの変更として、別のコミットにしてください。

### 記録の種類に advisory を加えるかどうかを決める

- **優先度**: 低
- **現状と根拠**: `AGENTS.md` の `Updating` にある `<kind>` は、`overview`、`discussion`、`lightadr`、`design`、`backlog`、`validation` の 6 つです。この文書の種類 `advisory` は含まれていません。
- **影響**: この文書は、定めた種類に当てはまりません。
- **提案**: ほかの repo からの提案を今後も受け取るなら、`advisory` を加えます。今回だけなら、採否を決めたあとに `past/` へ移し、種類は変えません。

## 改善点としなかったもの

- **help が話題ごとに分かれていないこと**: `watercooler_help` は 1 本の案内で全体を示しています。話題別に分けることと、MCP のリソースとして公開することは、案内が長くなったときの選択肢です。現在の長さで支障があるとは判断しませんでした。
- **README の文書の表が一部の文書だけを載せていること**: 主な 3 件のほかは、`docs/README.md` の一覧へ案内しています。意図した構成と判断しました。
- **macOS の実機での確認がないこと**: `AGENTS.md` が、対象外とする理由を定めています。
