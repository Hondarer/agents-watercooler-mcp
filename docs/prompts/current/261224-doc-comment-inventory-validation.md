<!--
生成元: agree-before-implement スキル
文書種別: 確認記録 (validation)
最終更新日時: 2026-12-25 07:22:21 JST
最終更新エージェント: claude code / セッション ID: 8463a257-5e92-47b6-965e-da4b7c64cd47
稼働 OS: Windows
上流文書: `261224-doc-comment-inventory-overview.md` (削除あり)
下流文書: `261224-doc-comment-inventory-discussion.md`、`261224-doc-comment-inventory-design.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書は棚卸の結果の記録です。進行位置は、上流の `overview.md` の作業 WBS で確認します。
-->

# 261224 文書とコメントの棚卸 確認記録

この文書は、すべての Markdown とソース コードのコメントを棚卸した結果の記録です。指摘の採否は最終仕様で決め、対処の結果を [対処の結果](#対処の結果) に記録しました。

## 方法と環境

- **対象の版**: `c512f30`。行番号はこの版のものです。
- **担い手**: agy 1.6.3 (Windows 11 x64)、モデル `gemini-helium-xhigh`、非対話の実行 (`agy -p`)。12 の範囲に分けて実行しました。
- **隔離**: agy にはリポジトリの複製だけを読ませました。書き込みと MCP のツールは拒否する設定です。どの実行の後も、複製の追跡中のファイルに変更はありませんでした。
- **指示**: 範囲のファイルを全文読むこと、確かめた問題だけを報告すること、指摘ごとにファイル、行番号、引用、根拠の行を示すことを求めました。基準は `AGENTS.md` です。
- **利用枠**: Gemini のモデルの週次の残りは、開始時の 41% から終了時の 19% になりました。

## 照合の方法

agy の指摘は、Claude Code が次のとおり実物と照合しました。

- **引用と行番号**: 全 218 件をスクリプトで照合し、すべて一致しました。
- **重要度が高と中の指摘**: 根拠として挙げられた行を実物から抜き出して読み、問題の説明と合うことを確かめました。
- **重要度が低の指摘**: 引用と行番号の一致だけを確かめました。根拠の内容は、直すときに 1 件ずつ確かめます。

照合の結果、次の 3 件の重要度を高から中に下げました。

- F-013: 説明の一部だけが誤りで、同じコメントの末尾には正しい説明があります。
- F-193、F-194: 提案書は「実装前の合意のための文書」と位置付けられており (`docs/README.md:45`)、今の実装と違うこと自体は誤りではありません。

## 結果の概要

Table: 範囲ごとの結果

| 範囲 | 開いたファイル | 全文を読んだファイル | 指摘 | 高 | 中 | 低 |
| --- | --- | --- | --- | --- | --- | --- |
| `internal/` の `auth`、`cmdline`、`config`、`names`、`netsrc`、`ownerdir`、`testutil`、`version` | 19 | 19 | F-001 から F-011 | 0 | 4 | 7 |
| `internal/store` (テスト以外) とスキーマ | 27 | 27 | F-012 から F-032 | 1 | 7 | 13 |
| `internal/store` のテスト | 18 | 18 | F-033 から F-046 | 0 | 7 | 7 |
| `internal/server` | 28 | 28 | F-047 から F-063 | 0 | 5 | 12 |
| `internal/` の `tools`、`connection`、`profile`、`doclinks`、`export` | 28 | 28 | F-064 から F-077 | 0 | 3 | 11 |
| `cmd/` と `internal/watercoolercli` | 21 | 21 | F-078 から F-092 | 0 | 4 | 11 |
| スクリプト、ワークフロー、設定 | 44 | 44 | F-093 から F-109 | 0 | 7 | 10 |
| `reference.md` (日英) | 2 | 2 | F-110 から F-128 | 0 | 5 | 14 |
| `user-guide.md` と `cli-without-mcp.md` (日英) | 4 | 4 | F-129 から F-161 | 2 | 6 | 25 |
| そのほかの `docs/ja/` と `docs/en/` | 14 | 14 | F-162 から F-179 | 0 | 3 | 15 |
| README、`AGENTS.md`、`SECURITY.md`、`SKILL.md`、提案書 | 7 | 7 | F-180 から F-216 | 1 | 16 | 20 |
| `docs/prompts/` | 33 | 5 | F-217 から F-218 | 0 | 0 | 2 |

Table: 分類ごとの件数

| 分類 | 高 | 中 | 低 | 合計 |
| --- | --- | --- | --- | --- |
| 実装との不一致 | 2 | 54 | 82 | 138 |
| 矛盾 | 2 | 2 | 10 | 14 |
| 説明の不足 | 0 | 4 | 8 | 12 |
| 規範 | 0 | 0 | 12 | 12 |
| 不明瞭 | 0 | 0 | 10 | 10 |
| 記録への参照 | 0 | 4 | 5 | 9 |
| 日英の差 | 0 | 1 | 8 | 9 |
| 経緯の記述 | 0 | 1 | 6 | 7 |
| 冗長 | 0 | 0 | 2 | 2 |
| 残り | 0 | 0 | 2 | 2 |
| 言語 | 0 | 0 | 2 | 2 |
| 重複 | 0 | 1 | 0 | 1 |
| 合計 | 4 | 67 | 147 | 218 |

同じ問題が日本語版と英語版の両方にある場合は、それぞれ 1 件と数えています。

### 重要度が高い指摘

- F-026: SQL に渡す引数の順序の説明が、実装と逆です。呼び出し元は正しい順序で渡しており、動作に問題はありません。
- F-135、F-148: 今のサーバーが拒否する古い版のデータベースからの移行と起動が、「検証済」として残っています。
- F-209: `memory list` が既定値で計算すると書いていますが、実際にはサーバーが記録した設定を使います。

### 変更できない指摘

F-029、F-030、F-031、F-032 は、リリース済みのスキーマのスクリプトのコメントです。`AGENTS.md` の定めにより編集しません。

### 機械的に調べた項目

- トークン、秘密鍵の形の値、実在の人のメール アドレス: 文書、スキル、`scripts/` に見つかりませんでした。
- TODO、FIXME、旧製品名 (`agent-lounge`)、英語で書く決まりのファイルの日本語のコメント: `docs/prompts/` の外に見つかりませんでした。
- 日本語の文書の表記: `text_style_jp.py --dry-run` の指摘は、`docs/agents-watercooler-mcp-proposal.md` だけにありました。
- リンク: `go test ./internal/doclinks` が成功しました。

### 確かめていない範囲

- `docs/prompts/` は全文を読んでいません。機械的に抜き出した残課題の一覧と検索を使い、未対処の課題の引き継ぎと、記録の置き場所だけを確かめました。過去の記録は変更しないスナップショットであることと、agy の週次の利用枠を 10% 程度残す条件によるものです。
- `LICENSE` と `go.sum` は対象にしていません。

## 対処の結果

218 件のうち 202 件を直し、16 件は直しませんでした。重要度が低の指摘も、直す前に根拠を実装で確かめ、すべて当たっていました。

担当の列の A から D は、最終仕様の 4 つのまとまりを直した下位のエージェント (Opus 5.6、推論の強さ Low)、「主」はこの案件のセッションです。下位のエージェントの差分は、このセッションがすべて読み、指摘と照合しました。

Table: 指摘ごとの結果

| 番号 | 結果 | 担当 | 内容 |
| --- | --- | --- | --- |
| F-001 | 修正 | A | 名前の言い換えをやめ、256 bit のランダム値により単純なダイジェストで足りるという理由 (Hash を参照) に書き換えた。 |
| F-002 | 修正 | A | Hidden の用途に別名を加えた。 |
| F-003 | 修正 | A | 参加中セッションの待機と処理中リクエストの完了が同じ期限を共有することを書いた。 |
| F-004 | 修正 | A | 新しい room を対象に加えた。 |
| F-005 | 修正 | A | the same for every scope を削除し、種別ごとの上書きは同じブロックの末尾に書いた。 |
| F-006 | 修正 | A | 案と異なり、フィールドの直前ではなく上のブロックコメントに説明を加えた (間にコメントを挟むと gofmt がフィールドの桁揃えを変えるため)。 |
| F-007 | 修正 | A | MaxMemoryBytes の最大値でもあることを書いた。 |
| F-008 | 修正 | A | as it did before を削除した。 |
| F-009 | 修正 | A | 0 は 0s になること、秒未満の端数があると日未満の全体が time.Duration の形式になりゼロ単位も含むことを例付きで書いた。 |
| F-010 | 修正 | A | nil 項目は Apply に渡したポリシー (RetentionPolicies では共通ポリシー) の値を保つと書いた。 |
| F-011 | 修正 | A | Windows の DACL は path 自身だけに適用され、作成した親ディレクトリは上位のアクセス権を継承することを末尾に加えた。 |
| F-012 | 修正 | A | 対象のコマンドを session と export に改め、各関数が 1 つのトランザクションで動くと書いた。 |
| F-013 | 修正 | A | メッセージは現在のユーザー名、メモリは保存された名前と比較し、削除済みユーザーはメッセージに一致しないことを、案より短く書いた。 |
| F-014 | 修正 | A | 唯一の room という記述を削除し、全セッションが属し退出できない room と書いた。 |
| F-015 | 修正 | A | rooms を対象に加えた。 |
| F-016 | 修正 | A | shared スコープを加えた。 |
| F-017 | 修正 | A | 作成された room への送信で送信者がメンバーになることを加えた。 |
| F-018 | 修正 | A | 最初のメッセージで作成されるのは repository と branch の watercooler であり、shared はスキーマと共に作成されると書いた。 |
| F-019 | 修正 | A | 削除されるメッセージの配信行も削除されることを加えた。 |
| F-020 | 修正 | A | 猶予期間は有効経過時間で測ることと、参照の削除が ReferenceWindow 以上前であることを書いた (式は retention.go への参照に留めた)。 |
| F-021 | 修正 | 主 | `ErrSessionGone` の定義とコメントを消した。 |
| F-022 | 修正 | A | shared スコープのメモリを加え、案で落ちていた whatever their user は残した。 |
| F-023 | 修正 | A | スコープ種別ごとのポリシーによることを書き、未設定のまま返す関数に案の 2 つのほか RemoveMemory も加えた。 |
| F-024 | 修正 | A | 削除条件は expiredAt への参照とし、参照の削除は ReferenceWindow 以上前と書いた。 |
| F-025 | 修正 | A | Grace が有効経過時間であり、静穏なスコープでは実時間でより長いことを書いた。 |
| F-026 | 修正 | A | SQL と 2 つの呼び出し元 (sendToRoom、Rooms) を確認し、第 1 引数が除外するセッション、第 2 引数が room と書き直した。 |
| F-027 | 修正 | A | UserData.Memories、RemoveUser の説明、RemoveUser 内のコメントの 3 か所を全スコープ種別に合わせた。 |
| F-028 | 修正 | A | 削除対象のセッションへの配信行も削除されることを加えた。 |
| F-029 | 直さない | - | リリース済みのスキーマのスクリプトなので、編集しない。 |
| F-030 | 直さない | - | リリース済みのスキーマのスクリプトなので、編集しない。 |
| F-031 | 直さない | - | リリース済みのスキーマのスクリプトなので、編集しない。 |
| F-032 | 直さない | - | リリース済みのスキーマのスクリプトなので、編集しない。 |
| F-033 | 修正 | A | 章番号への参照を外し、メッセージの一覧、表示、書き出しのテストのデータと書いた。 |
| F-034 | 修正 | A | Limit と BeforeID による説明に改めた (CLI の既定値はこのテストの対象ではないため書かなかった)。 |
| F-035 | 修正 | A | コメントだけを直し、room の ID を検証するという記述を外した。 |
| F-036 | 修正 | A | 送信者を alice から lonely に改めた。 |
| F-037 | 修正 | A | CleanupPolicy の 3 段階であることを書いた。 |
| F-038 | 修正 | A | BL-043 への参照を 2 か所とも外し、計算式と表の内容を書いた。 |
| F-039 | 修正 | A | 提案書への参照を外した。 |
| F-040 | 修正 | A | active scope の条件を加えた。 |
| F-041 | 修正 | A | このテストの対象が user と repository であることと、他のスコープを扱うテストファイルを書いた。 |
| F-042 | 修正 | A | 旧版からの移行の再実行であり、Open 自体は minSupportedSchemaVersion 未満を拒否すると書いた。 |
| F-043 | 修正 | A | 計画ではなく現在の仕様として書いた。 |
| F-044 | 修正 | A | 送信分 2 件と受信分 1 件に配信の件数を分けた。 |
| F-045 | 修正 | A | 対象のスコープが user と repository であることを書いた。 |
| F-046 | 修正 | A | 閲覧者のいずれかのスコープのセッションであり、shared スコープにより全セッションになると書いた。 |
| F-047 | 修正 | B | 401 と 403 の応答の本文であると書き直した。 |
| F-048 | 修正 | B | 「分単位で表示する」を「1 分古くてもよい値」に改めた (案より短い表現にした)。 |
| F-049 | 修正 | B | last と record の 2 か所を「書き込みの試行」に改めた。 |
| F-050 | 修正 | B | ツール呼び出しはトークン情報とヘッダーを受け取り、HTTP 要求そのものは受け取らないと書き直した。 |
| F-051 | 修正 | B | 待機中の chat_inbox は起こされたときにも期限切れに気づくと追記した。 |
| F-052 | 修正 | B | 対象を有効、なし、不正のトークンに限定し、期限切れと許可一覧を検証するテスト名を示した。 |
| F-053 | 修正 | B | 2 か所を、テスト クライアントが渡す session_key による説明に改めた。 |
| F-054 | 修正 | B | クライアントが送る各値 (メソッド、ツール、プロトコル、クライアント名、バージョン) の上限であると書き直した。 |
| F-055 | 修正 | B | 除去する文字に置換文字 (U+FFFD) を加えた。 |
| F-056 | 修正 | B | 未読行を含まないガイドだけを返すと書き直した。 |
| F-057 | 修正 | B | session_key を取らないツールに admin_user の各ツールを加えた。 |
| F-058 | 修正 | B | 未読件数はすべての結果に、作成者とスコープは memory_forget 以外の結果に含まれると書き分けた。 |
| F-059 | 修正 | B | Go SDK のバージョンを v1.9.1 に改めた (挙動は v1.9.1 のソースで確認した)。 |
| F-060 | 修正 | B | 過去メッセージの読み取りの記述を除き、テストが行う一覧 (list) を加えた。 |
| F-061 | 修正 | B | Go SDK のバージョンを v1.9.1 に改めた (ステートレス時の挙動と対応バージョンは v1.9.1 のソースで確認した)。 |
| F-062 | 修正 | B | 設計記録への言及を除き、参照を tools.errAddressDenied だけにした (案の reference.md への参照は加えていない)。 |
| F-063 | 修正 | B | 3 か所を改めた。119 行目は案と異なり「届くスコープを示すエラー」とし、スコープ名の列挙を避けた。 |
| F-064 | 修正 | B | リンク切れの行と、parse が見つけた問題の行の形式を書き分けた。 |
| F-065 | 修正 | B | データ元に store.Store.ExportSelected を加えた。 |
| F-066 | 修正 | B | chat/ と memory/ の下のファイル名とディレクトリ名は、.md を除いた全体を SafeName に渡すと書き直した (案より短くした)。 |
| F-067 | 修正 | B | read が何も渡さないときは dir を作成しないと追記した。 |
| F-068 | 修正 | B | 2 か所で、名前の中のタブなど制御文字の空白は拒否し、それ以外の Unicode の空白は残すと書き分けた。 |
| F-069 | 修正 | B | 使われていない記号の凡例を削除した。 |
| F-070 | 修正 | B | 行末コメントに、セッションが削除された場合を加えた。 |
| F-071 | 修正 | 主 | `origin` か `folder` を渡すと、渡さないほうは空になる、と書き直した。`wsl_distro` を `folder` と一緒に渡すことは、同じ節の前の説明にある。 |
| F-072 | 修正 | 主 | 薄れたメモリは利用に数えないことを加えた。 |
| F-073 | 修正 | 主 | 消える対象を、送ったメッセージと、そのセッション宛ての直接のメッセージに改めた。 |
| F-074 | 修正 | 主 | 期限切れと、管理者が延長または再発行できることを加えた。大きさを収めるため、周囲の 4 か所の語を短くした。 |
| F-075 | 修正 | B | 埋め込み先を、セッションとして動作するツールの出力に改め、除外されるツールを示した。 |
| F-076 | 修正 | B | 除外対象に admin_user の各ツールを加え、キーなしでエラーになる説明から watercooler_join を除いた。 |
| F-077 | 修正 | B | Go SDK のバージョンを v1.9.1 に改めた。 |
| F-078 | 修正 | B | 40 文字を超えると切り詰めて "..." を付けると追記した。 |
| F-079 | 修正 | B | session と memory の 2 か所に、list の標準出力は untable した結果であると追記した。 |
| F-080 | 修正 | B | 実行中のステップだけがロールバックされ、先行するステップは残ると書き直し、once at once を once immediately に改めた。 |
| F-081 | 修正 | B | ctx がキャンセルされたときはエラーを出力しないと追記した。 |
| F-082 | 修正 | B | backup、connection、tools、call、version の説明を加えた。 |
| F-083 | 修正 | B | 重複除去の説明を、それを検証する直前のケースの前へ移した。 |
| F-084 | 修正 | B | コードの言い換えだけのコメントを削除した。 |
| F-085 | 修正 | B | 発行時点で期限切れになり得るのは 1ms 未満の値であり、下限の 1s がそれを防ぐと書き直した (案の秒単位表示という理由は根拠を確認できないため採用していない)。 |
| F-086 | 修正 | B | add と rotate の出力先と、他のコマンドの出力先を書き分けた。 |
| F-087 | 修正 | B | user ヘルパーと list の検証の 2 か所に、untable した出力であることを示した。 |
| F-088 | 修正 | B | 登録を読み込んで要求を送る説明の主語を tools と call に限定した。 |
| F-089 | 修正 | B | ガイドが当てはまらない点を、本文が述べる相違点 (セッション鍵や参加時のプロフィールなど) に改めた。 |
| F-090 | 修正 | B | 存在しない redact を write に改め、秘匿値を読み取った後の出力に限定した。 |
| F-091 | 修正 | B | registrationView を出力するコマンドに add を加えた。 |
| F-092 | 修正 | B | 偽コマンドのディレクトリが PATH の唯一のディレクトリであると書き直した。 |
| F-093 | 修正 | C | 出力の項目に skipped を加え、検査の対象を admin_user_* の 4 つ以外のすべてのツールと書きました (案と異なり、総数は書いていません)。 |
| F-094 | 修正 | C | スキーマ 3 以上は下限の検査であり、後続の tools/list の検査は後の版のツール (メモリ、chat_room) も必要とする、と書きました。 |
| F-095 | 修正 | C | 2 か所を直しました。with_key の分岐は admin_user_* を除外していないため、117 行目は案と異なり、admin_user_* も鍵を取らないがプローブは呼ばない、と書きました。 |
| F-096 | 修正 | C | site.json と deployment.json の前に、見出し「# Local deployment settings and records」を加えました (案と異なり、配置台帳も含む語にしました)。 |
| F-097 | 修正 | C | OS で異なる画面の文字列は、同じフィールドに各 OS の文字列を並べる、と書きました。 |
| F-098 | 修正 | C | done の文字列は、完了の語の後か、指示自身の行の後に出ればよい、と書き、詳細は _finished を参照する形にしました。 |
| F-099 | 修正 | C | 「検証の設計」への参照を除き、この固定の一覧に限る、と書きました。 |
| F-100 | 修正 | C | シナリオ、CLI、試行ごとに 1 つの JSON ファイル、と書きました。 |
| F-101 | 修正 | C | 参加に結び付かない呼び出しの例に、admin_user_* と失敗した watercooler_join を加えました。 |
| F-102 | 修正 | C | 以前のサーバーの説明を除き、watercooler_help は構造化結果を返さない、とだけ書きました。 |
| F-103 | 修正 | C | 「OS を知る唯一のモジュール」を除き、実装が提供する 4 つの関数を加えました。 |
| F-104 | 修正 | C | 案と異なり、プロセスを専用のプロセス グループで開始し、割り込みと時間切れの終了がハーネスに届かないようにする引数、と書きました。 |
| F-105 | 修正 | C | run の書式に --test-server と --listen を加え、3 行に折り返しました。 |
| F-106 | 修正 | C | --model は、対話の画面とシナリオ 6 の 1 回の実行に適用される、と書きました。 |
| F-107 | 修正 | C | Kiro CLI を登録の対象から除き、作業フォルダーごとの agent 設定を使い、登録の確認も変更もしないことを書きました。 |
| F-108 | 修正 | 主 | 先頭に目的、操作の種類、終了コードを、該当の行の前に数値の意味を加えた。 |
| F-109 | 修正 | 主 | 先頭に目的と操作の種類を、該当の行の前に数値の意味を加えた。 |
| F-110 | 修正 | D | user remove と admin_user_remove の削除対象を、送ったメッセージと直接のメッセージに改め、他のユーザーのルームのメッセージが残ることは user remove の行にだけ書いた。 |
| F-111 | 修正 | D | --db の説明と終了コード 2 の例に、空の値を加えた。 |
| F-112 | 修正 | D | alm_ への言及を 2 か所とも削除した。 |
| F-113 | 修正 | D | ハッシュ値の先頭 8 桁が 16 進数であることを加えた。 |
| F-114 | 修正 | D | 設定から埋め込む値の一覧に --connection-idle を加えた。 |
| F-115 | 修正 | D | 正規化の説明とエラーの一覧に、共有名のない UNC パス、使えない wsl_distro の値を加え、エラーの一覧に 1024 文字の超過を加えた。 |
| F-116 | 修正 | D | leave でルームがない場合もエラーになることを、操作の表とエラーの一覧に加えた。 |
| F-117 | 修正 | D | セッションの削除で消えるメッセージを「直接のメッセージ」に改め、英語版の session remove の行も direct messages にそろえた。 |
| F-118 | 修正 | D | linux-arm64 を加え、macOS では CI の自動テストも行うことを別の文で書いた。 |
| F-119 | 修正 | D | 確認した範囲では申告し、結果は auto が選ぶモデルで変わりうるという利用ガイドの内容に合わせ、「プロフィール」の節へのリンクにした。 |
| F-120 | 修正 | D | 日本語版 (F-110) と同じ内容に改めた。 |
| F-121 | 修正 | D | --db の説明と終了コード 2 の例に、空の値を加えた。 |
| F-122 | 修正 | D | alm_ への言及を 2 か所とも削除した。 |
| F-123 | 修正 | D | 設定から埋め込む値の一覧に --connection-idle を加えた。 |
| F-124 | 修正 | D | 日本語版 (F-115) と同じ内容を加えた。 |
| F-125 | 修正 | D | name が空になる判定が正規化の後であることが分かる文に改めた。 |
| F-126 | 修正 | D | leave でルームがない場合もエラーになることを、操作の表とエラーの一覧に加えた。 |
| F-127 | 修正 | D | 日本語版 (F-118) と同じ内容に改めた。 |
| F-128 | 修正 | D | 日本語版 (F-119) と同じ内容に改め、Profile の節へのリンクにした。 |
| F-129 | 修正 | 主 | 削除の例に `--db FILE` を加えた。 |
| F-130 | 修正 | 主 | 手順の 1. でユーザーを作り、2. で起動する、と分けて書いた。 |
| F-131 | 修正 | 主 | 本文の検証の状況を消し、検証済みの範囲へのリンクにした。`AGENTS.md` を読む仕組みは、未検証の行として表に加えた。 |
| F-132 | 修正 | 主 | 検索語があること、薄れていないこと、24 時間の単位、薄れたメモリの取得の例外を加えた。 |
| F-133 | 修正 | 主 | そのセッション宛ての直接のメッセージも消えることを加えた。 |
| F-134 | 修正 | 主 | 「結果が変わる可能性がある」という表現にそろえた。 |
| F-135 | 修正 | 主 | 版 1 から 10 の移行と起動の語句を消した。どの行にもほかの内容が残るため、行の削除はない。 |
| F-136 | 修正 | 主 | 最初に出る行から基盤の文書へ、シナリオは節へリンクした。 |
| F-137 | 修正 | 主 | 表の中の「同上」「上の行」を、版と環境そのものか、対象の名前に改めた。指摘にない同じ形の行も直した。 |
| F-138 | 修正 | 主 | `K-` の番号を消し、内容の説明だけを残した。 |
| F-139 | 修正 | 主 | 4 種類に改めた。 |
| F-140 | 修正 | 主 | 5 つのエージェントの名前を書いた。 |
| F-141 | 修正 | 主 | 3 つの文書を並列に案内する文に改めた。 |
| F-142 | 修正 | 主 | 削除の例に `--db FILE` を加えた。 |
| F-143 | 修正 | 主 | 手順の 1. でユーザーを作り、2. で起動する、と分けて書いた。 |
| F-144 | 修正 | 主 | 本文の検証の状況を消し、検証済みの範囲へのリンクにした。`AGENTS.md` を読む仕組みは、未検証の行として表に加えた。 |
| F-145 | 修正 | 主 | 検索語があること、薄れていないこと、24 時間の単位、薄れたメモリの取得の例外を加えた。 |
| F-146 | 修正 | 主 | そのセッション宛ての直接のメッセージも消えることを加えた。 |
| F-147 | 修正 | 主 | 「結果が変わる可能性がある」という表現にそろえた。 |
| F-148 | 修正 | 主 | 版 1 から 10 の移行と起動の語句を消した。どの行にもほかの内容が残るため、行の削除はない。 |
| F-149 | 修正 | 主 | 最初に出る行から基盤の文書へ、シナリオは節へリンクした。 |
| F-150 | 修正 | 主 | 表の中の「同上」「上の行」を、版と環境そのものか、対象の名前に改めた。指摘にない同じ形の行も直した。 |
| F-151 | 修正 | 主 | `K-` の番号を消し、内容の説明だけを残した。 |
| F-152 | 修正 | 主 | 4 種類に改めた。 |
| F-153 | 修正 | 主 | 5 つのエージェントの名前を書いた。 |
| F-154 | 修正 | D | 冒頭のツールの一覧に admin_user_* を加えた。 |
| F-155 | 修正 | D | 文字列の配列では値を JSON として解釈せず、そのまま 1 つの要素とすることを明記した。 |
| F-156 | 修正 | D | 除去の対象に WSL の wsl_distro を加えた。 |
| F-157 | 修正 | D | 制限の項目を、検証済みの範囲の表の未検証の行に移した。 |
| F-158 | 修正 | D | 冒頭のツールの一覧に admin_user_* を加えた。 |
| F-159 | 修正 | D | 日本語版 (F-155) と同じ内容に改めた。 |
| F-160 | 修正 | D | 除去の対象に WSL の wsl_distro を加えた。 |
| F-161 | 修正 | D | 制限の項目を、検証済みの範囲の表の Unverified の行に移した。 |
| F-162 | 修正 | D | トークンを失効させると改めた (案にある登録の削除は、英語版にないため加えていない)。 |
| F-163 | 修正 | D | --gateway が要る接続先を production と cross に改め、local では指定できないため日本語版も同じ内容にそろえた。 |
| F-164 | 修正 | D | 1 行に 2 文あった行を 2 行に分けた。 |
| F-165 | 修正 | 主 | `trial` を、`values` の表から `result.json` の説明に移した。 |
| F-166 | 修正 | 主 | 途中の件数、変更の前後、改名への言及を消した。自己試験は今回の実行結果の 1 行に、シナリオ 1 から 6 の 2 行は 1 行にまとめた。古い変更の確認を不要とする 2 行と、表と重なる制限 1 件を消した。シナリオの対象は「6 つの CLI」にした。 |
| F-167 | 修正 | 主 | Enter での応答と記録の書き込みを 1 文にし、待機の説明をその後に置いた。 |
| F-168 | 修正 | 主 | `trial` を、`values` の表から `result.json` の説明に移した。 |
| F-169 | 修正 | 主 | 途中の件数、変更の前後、改名への言及を消した。自己試験は今回の実行結果の 1 行に、シナリオ 1 から 6 の 2 行は 1 行にまとめた。古い変更の確認を不要とする 2 行と、表と重なる制限 1 件を消した。シナリオの対象は「6 つの CLI」にした。 |
| F-170 | 修正 | 主 | 実際の見出しの名前にした。 |
| F-171 | 修正 | D | 更新前の退避を最新の 1 組に絞ることを書いた。 |
| F-172 | 修正 | 主 | 環境 (Windows 11 x64) を加えた。根拠は、同じ版で同じ操作を確かめた `windows-wsl.md` の行。 |
| F-173 | 修正 | 主 | 環境 (Windows 11 x64) を加えた。根拠は、同じ版で同じ操作を確かめた `windows-wsl.md` の行。 |
| F-174 | 修正 | D | CI の確認項目に Windows の追加検査を加えた。 |
| F-175 | 修正 | 主 | 方法 (手動での SHA-256、サイズ、ビルド情報の照合) を加えた。照合に使った OS は記録にないため、書いていない。候補版の行には、記録にある 2 つの OS を加えた。 |
| F-176 | 修正 | D | arm64 の行の状態を - にし、実機がなくクロス ビルドだけを確かめているという理由を書いた。 |
| F-177 | 修正 | D | CI の確認項目に Windows の追加検査を加えた。 |
| F-178 | 修正 | 主 | 方法 (手動での SHA-256、サイズ、ビルド情報の照合) を加えた。照合に使った OS は記録にないため、書いていない。候補版の行には、記録にある 2 つの OS を加えた。 |
| F-179 | 修正 | D | 日本語版 (F-176) と同じ内容に改めた。 |
| F-180 | 修正 | 主 | 英語の節の表記を英語にし、基準スキーマを加えた。 |
| F-181 | 修正 | 主 | 提案書に沿って進めるという記述と、提案書へのリンクを消し、文書の一覧を正本とした。 |
| F-182 | 修正 | 主 | 管理のツール、接続元の制限、メッセージの管理、バックアップ、CLI の方式などを表に加えた。 |
| F-183 | 修正 | 主 | 主なディレクトリと、もう 1 つのスキルを表に加えた。 |
| F-184 | 直さない | - | 類似製品の名前は `agent-watercooler` で合っている。npm にあるのはこの名前だけ。 |
| F-185 | 修正 | 主 | コマンドの行に、Windows での名前を注記した。 |
| F-186 | 修正 | 主 | Windows での名前と、`make dist` の複製先を加えた。 |
| F-187 | 修正 | 主 | 検査の対象を、実際に調べる文書と `serve` のオプションに改めた。 |
| F-188 | 修正 | 主 | サーバーを呼ぶコマンドの終了コード 3 と 130 を加えた。 |
| F-189 | 修正 | 主 | 対応する最も古い版を上げるときに、基準スキーマのスクリプトが要ることを加えた。 |
| F-190 | 修正 | 主 | 見出しを日英の併記にした。 |
| F-191 | 修正 | 主 | 「日次」を英語の節に加えた。 |
| F-192 | 修正 | 主 | 1 文を 1 行にした。45 行目の段落は、提案書の移動に伴って消した。 |
| F-193 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-194 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-195 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-196 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-197 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-198 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-199 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-200 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-201 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-202 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-203 | 直さない | - | 過去の記録へ移した提案書の本文なので、更新しない。 |
| F-204 | 修正 | C | 名前が不要な呼び出しに、管理のツールを加えました (短くするため、4 つの名前は admin_user_* とまとめました)。 |
| F-205 | 修正 | C | Store 版の PowerShell 7 が PATH の先頭にあり、かつ Codex をその中から起動したか、windows.sandbox が elevated の場合に限る、と書きました。 |
| F-206 | 修正 | C | macOS でも XDG_RUNTIME_DIR が優先されることと、Windows のファイルはフォルダーの DACL を継承することを書きました。 |
| F-207 | 修正 | C | 「no longer exist」を「do nothing」に変え、終了コード 2 と案内の説明は残しました (案の removed stubs は経緯の表現が残るため、使いませんでした)。 |
| F-208 | 修正 | C | 期限切れの場合は、管理者が user expiry で延長すれば登録をそのまま使える、と加えました。 |
| F-209 | 修正 | C | スコープの種類ごとのオプションを加え、memory list はサーバーが起動時に記録した設定を使う、と直しました。memory list に猶予 (grace) のオプションがないため、上書きできるのは半減期としきい値と書きました。 |
| F-210 | 修正 | C | OK: の行数を、17 行 (2 人目のトークンがない場合は 14 行) に直しました。 |
| F-211 | 修正 | C | 既存のデータベースはスキーマの版 11 に限り、古い版も新しい版もエラーで拒否する、と書きました。 |
| F-212 | 修正 | C | 応答の例に waiting を加え、データベースを読めない場合の HTTP 503 と state の error を書きました。 |
| F-213 | 修正 | 主 | 表を消し、利用ガイドと CLI の文書の検証済みの範囲を参照する 1 文に置き換えた。 |
| F-214 | 修正 | 主 | 表の置き換えで解消した。 |
| F-215 | 修正 | 主 | 表の置き換えで解消した。 |
| F-216 | 修正 | 主 | 表を参照に置き換えた。仕様の要約は、エージェントが手順の中で使うため残した。 |
| F-217 | 修正 | 主 | 2 つの場合を未検証の行として加え、比較が `codex sandbox` によることを書いた。 |
| F-218 | 修正 | 主 | 全体管理、決定記録、アドバイザリ、企画提案書を加えた。 |

## 指摘

### `internal/` の `auth`、`cmdline`、`config`、`names`、`netsrc`、`ownerdir`、`testutil`、`version`

#### F-001 internal/auth/auth.go:25

- **分類**: 冗長、重要度 低
- **問題**: 未公開定数 `tokenRandomBytes` のコメントが識別子名をそのまま繰り返しており、理由・制約・契約のいずれも説明していません。
- **根拠**: internal/auth/auth.go:25-26 は `tokenRandomBytes = 32` であり、直前のコメントはその名前と値を言い換えているだけで、理由や制約を追加していません。
- **直し方の案**: コメントを削除するか、256 bit のランダム値が必要な理由などを書いてください。削除する場合、行 26 の `tokenRandomBytes = 32` のみ残します。

#### F-002 internal/cmdline/cmdline.go:35

- **分類**: 実装との不一致、重要度 低
- **問題**: `Command.Hidden` の説明が「削除されてその旨を伝えるだけのコマンド」に限定されており、実際には `version` の別名 (`--version`、`-version`) にも使われています。
- **根拠**: cmd/agents-watercooler-mcp/main.go:70-71 は `--version` と `-version` に `Hidden: true` を設定していますが、これらは削除済みコマンドではなく `runVersion` を実行する非表示の別名です (削除済みコマンドへの利用は internal/watercoolercli/cli.go:67-68 の `start`、`stop` です)。
- **直し方の案**: `// Hidden leaves the command out of the help, such as an alias or a command that was removed and only tells so.`

#### F-003 internal/config/config.go:38

- **分類**: 実装との不一致、重要度 低
- **問題**: `ShutdownTimeout` が「停止シグナル後に処理中リクエストが完了するまでの時間」とだけ説明されており、参加中セッションを待つ `WaitForJoins` と期限を共有している点が抜けています。設定値を調整する読者が、処理中リクエストだけに丸ごと使えると誤解する恐れがあります。
- **根拠**: cmd/agents-watercooler-mcp/main.go:372 で `cfg.ShutdownTimeout` を上限とする単一の `shutdownCtx` を作り、cmd/agents-watercooler-mcp/main.go:382 の `srv.WaitForJoins(shutdownCtx)` と cmd/agents-watercooler-mcp/main.go:386 の `hs.Shutdown(shutdownCtx)` の両方で同じ期限を共有しています。
- **直し方の案**: `// ShutdownTimeout bounds the total grace period after a stop signal, shared by waiting for live joins and finishing in-flight requests.`

#### F-004 internal/config/config.go:66

- **分類**: 実装との不一致、重要度 低
- **問題**: 制限を引き下げても既存データは削除されず新規対象のみに適用される説明で、`new messages and new sessions` としか書かれておらず、同じブロック内の `MaxRoomsPerScope` が適用される新しい room が抜けています。
- **根拠**: 同じコメントブロック内の internal/config/config.go:70 に `MaxRoomsPerScope` が含まれており、internal/store/chat.go:40-42 にあるとおり、この上限は新しい room の作成に適用されます (既存の room は残ります)。
- **直し方の案**: `// to new messages, new sessions and new rooms.`

#### F-005 internal/config/config.go:75

- **分類**: 実装との不一致、重要度 中
- **問題**: memory の忘却モデルが「すべてのスコープで同じ (`the same for every scope`)」と書かれており、直後の `MemoryRetentionByKind` によるスコープ種別ごとの上書きと矛盾しています。
- **根拠**: internal/config/config.go:81 に `MemoryRetentionByKind map[string]RetentionOverride` があり、internal/config/retention.go:33-38 の `RetentionPolicies()` と internal/store/retention.go:58-69 の `RetentionPolicies.For`、および cmd/agents-watercooler-mcp/main.go:177 の `addMemoryRetentionFlags` がスコープ種別ごとの忘却モデルの上書きを実装しています。
- **直し方の案**: `// The common forgetting model of memories (see store.RetentionPolicy). MemoryRetentionByKind may override it per scope kind.`

#### F-006 internal/config/config.go:81

- **分類**: 説明の不足、重要度 中
- **問題**: 公開フィールド `MemoryRetentionByKind` にコメントがなく、キーがスコープ種別 (`store.ScopeKinds()`) であること、nil 項目が共通ポリシー (`MemoryHalfLife`、`MemoryFadeThreshold`、`MemoryGrace`) を継承すること、`ValidateRetentionOverrides` が未知のキーを検査しないことが `Config` の定義から読み取れません。
- **根拠**: internal/config/config.go:75-78 のブロックコメントは他の 3 フィールドしか説明しておらず、`MemoryRetentionByKind` にはコメントがありません。実際の扱いは internal/config/retention.go:34 (`c.Retention()` への適用)、internal/config/retention.go:43 (`store.ScopeKinds()` に含まれるキーのみ検証)、cmd/agents-watercooler-mcp/main.go:180-221 (`memory-<kind>-*` フラグから構築) で決まっています。
- **直し方の案**:

  ```text
  行 81 の直前に次のコメントを追加してください。
  `// MemoryRetentionByKind overrides the common values above for individual scope kinds (see store.ScopeKinds). Nil items inherit the common values; ValidateRetentionOverrides checks only keys returned by store.ScopeKinds.`
  ```

#### F-007 internal/config/config.go:94

- **分類**: 実装との不一致、重要度 低
- **問題**: `MaxMaxBodyBytes` が `MaxBodyBytes` の最大値とだけ書かれており、`MaxMemoryBytes` の最大値でもあることが記載されていません。定数を変更する保守者が `MaxMemoryBytes` への影響を見落とす恐れがあります。
- **根拠**: internal/config/config.go:185 で `c.MaxMemoryBytes > MaxMaxBodyBytes` の検証に使用されており、cmd/agents-watercooler-mcp/main.go:163 の `--max-memory-bytes` のヘルプ文でも上限として参照されています。
- **直し方の案**: `// MaxMaxBodyBytes is the largest MaxBodyBytes and MaxMemoryBytes.`

#### F-008 internal/config/config.go:256

- **分類**: 経緯の記述、重要度 低
- **問題**: `as it did before.` という過去への言及があり、`TrustedProxies` 導入前の挙動を知らない読者にも不要な表現になっています。
- **根拠**: internal/config/config.go:255-256 は `TrustedProxies` がトークン必須化の条件ではないという現在の仕様を説明していますが、末尾の `as it did before` は導入前の状態への言及であり、AGENTS.md:18 の「現在の最終仕様を書く」方針にも合わず、現在のコード理解を助けません。
- **直し方の案**: `// A proxy in front of the server still needs AllowedHosts.`

#### F-009 internal/config/duration.go:43

- **分類**: 実装との不一致、重要度 中
- **問題**: `FormatDuration` のコメントに 2 点の不整合があります。(1) `0` の出力例が `0` と書かれていますが、実際は `"0s"` を返します。(2) 「ゼロ単位なし」「秒未満の部分だけ `time.Duration` 形式で描画する」と読めますが、秒未満の端数がある場合は日未満の残り全体が `d.String()` で描画されるため、`0m` などのゼロ単位が入り得ます。
- **根拠**: internal/config/duration.go:45-46 は `d <= 0` のとき `d.String()` を返すため `FormatDuration(0)` は `"0s"` を返します (internal/config/config_test.go:132 でも `0: "0s"` を検証)。また internal/config/duration.go:53-55 は `d%time.Second != 0` のとき日未満の残り全体に対して `d.String()` を呼ぶため、たとえば `1h500ms` では `"1h0m0.5s"` のようにゼロ単位 `0m` を含みます。
- **直し方の案**:

  ```text
  行 42-43 を次に置き換えてください。
  `// FormatDuration renders a non-negative duration as the options accept it: 14d, 1d12h, 1h,`
  `// 1m30s, 0s. Whole seconds omit zero units; when a sub-second part is present, the remainder below a day is rendered with time.Duration.String.`
  ```

#### F-010 internal/config/retention.go:11

- **分類**: 実装との不一致、重要度 低
- **問題**: `Nil items inherit their defaults.` と書かれており、組み込み既定値 (`Default()`) に戻ると誤解される恐れがあります。実際には `Apply` に渡されたベースポリシー (および `RetentionPolicies` では共通ポリシー `c.Retention()`) の値を引き継ぎます。
- **根拠**: internal/config/retention.go:19-30 の `Apply(p)` は nil 項目に対して引数 `p` の値をそのまま残し、internal/config/retention.go:34 の `RetentionPolicies()` は `c.Retention()` (コマンドライン等で設定された共通ポリシー) を `p` として渡します (`config.Default()` の組み込み既定値とは限りません)。
- **直し方の案**: `// RetentionOverride holds the supplied items. Nil items keep the value from the base policy passed to Apply (the common policy in RetentionPolicies).`

#### F-011 internal/ownerdir/ownerdir.go:6

- **分類**: 実装との不一致、重要度 中
- **問題**: `Ensure` が「欠けている親ディレクトリも含めて現在のユーザー専用に作成する」と説明していますが、Windows では `Restrict` が `path` 自身にしか適用されず、`os.MkdirAll` が作成した欠けている親ディレクトリは親の DACL を継承したままになります。共有ディレクトリ配下の多段パスでセキュリティ上の誤解を招く恐れがあります。
- **根拠**: internal/ownerdir/ownerdir.go:11 の `os.MkdirAll(path, 0700)` は Windows では `0700` を無視して親ディレクトリの DACL を継承します。続く internal/ownerdir/ownerdir.go:14 の `check(path)` は Windows では internal/ownerdir/restrict_windows.go:28 で `Restrict(path)` を `path` 自身のみに呼び出し、新規作成した親ディレクトリには適用しません (internal/connection/os_windows.go:22 も `ownerdir.Ensure(dir)` を 1 回だけ呼んでいます。対照的に internal/connection/os_unix.go:31 は `base` と `dir` の両方をループで渡しています)。
- **直し方の案**:

  ```text
  行 6-9 を次のように明確化してください。
  `// Ensure creates the directory at path, with missing parents, for the current user only (on`
  `// Windows, os.MkdirAll ignores 0700 and only path itself receives the owner-only DACL). An`
  `// existing directory must belong to the current user and grant nobody else access: in a shared`
  `// temporary directory another user can create the path first and would otherwise reach what is`
  `// placed inside. Windows applies the owner-only DACL instead of checking.`
  ```

### `internal/store` (テスト以外) とスキーマ

#### F-012 internal/store/admin.go:12

- **分類**: 実装との不一致、重要度 低
- **問題**: このファイルが session、memory、message、export の各管理コマンド向け関数を提供すると書かれていますが、実際にこのファイルに含まれるのは session と export (Export はメッセージとメモリを含む) の関数だけです。また 13 行目の「read in one transaction」は書き込みを行う RemoveSession には当てはまりません。
- **根拠**: internal/store/admin.go:30,79,106,160,167 に定義されるエクスポート関数は AllSessions、CountSessionData、RemoveSession、Export、ExportSelected のみです。cmd/agents-watercooler-mcp/admin.go:308,325,335,367 は memory サブコマンド向けに RecordedRetention (retention_settings.go)、MemoryByID、RemoveMemory、ListMemories (memory.go) を呼び、cmd/agents-watercooler-mcp/admin.go:540,551 は message サブコマンド向けに ListMessages、MessageAdmin (admin_messages.go) を呼びます。
- **直し方の案**: コメントを次のように更新してください: "// The functions in this file serve the session and export administration commands, which open the database file directly, possibly while a server uses it. Each function runs in one transaction, so reads see the database at one moment."

#### F-013 internal/store/admin_messages.go:17

- **分類**: 実装との不一致、重要度 中 (agy の判定は「高」)
- **問題**: RecordFilter.User の説明が、メッセージ側でも users テーブルの行ではなくレコードに保存された名前と比較し、削除されるのは「そのユーザーが送ったメッセージだけ」であるかのように読めます。実際には、メッセージは users テーブルを JOIN して u.name、tu.name、fu.name を比較し、ユーザー削除時には ON DELETE CASCADE で送信したメッセージ・直接宛てのメッセージ・そのユーザーへの配信行がすべて削除されるため、削除後のユーザー名がメッセージに一致することはありません。ユーザー削除後も一致し得るのは、非 user スコープのメモリに残る created_user だけです。
- **根拠**: internal/store/admin_messages.go:59-63,167-172 (および internal/store/admin.go:246,249,258,282,285,294) では、メッセージのユーザー名条件に sessions と users を JOIN した u.name、tu.name、fu.name を使っています。また internal/store/schema/baseline/0011.sql:16,32,89,90 では sessions.user_id、deliveries.recipient_session_id、messages.sender_session_id、messages.to_session_id のすべてが ON DELETE CASCADE です。internal/store/admin_messages_test.go:502-517 もユーザー gone 削除後に RecordFilter{User: "gone"} のメッセージ結果が空になることを検証しています。
- **直し方の案**:

  ```text
  17–22 行目を次のように置き換えてください:
  "// User matches a user name without requiring a row in users, so a name can be
  // given after the user was removed. On a message it matches the joined user
  // names of the sender, the direct recipient and each delivery recipient; because
  // deleting a user cascades to its sessions, the messages they sent or received
  // directly, and deliveries to them, a removed user matches no message. On a
  // memory it matches the stored identifier of a user scope and the creator
  // (created_user), which stays when a memory outside that user's own scope
  // outlives the user."
  ```

#### F-014 internal/store/chat.go:20

- **分類**: 実装との不一致、重要度 中
- **問題**: WatercoolerRoom が「唯一のルームである」と書かれていますが、現在は各スコープで CreateRoom により追加のルームを作成でき、同じファイルの 40 行目や rooms.go の実装・コメントと矛盾しています。
- **根拠**: internal/store/chat.go:40 (MaxRoomsPerScope)、internal/store/chat.go:554 ("Other rooms are created only by CreateRoom.")、internal/store/rooms.go:11,134 (CreateRoom)、internal/store/schema/0010_room_members.sql:4、internal/store/schema/baseline/0011.sql:151 (room_members テーブル)。
- **直し方の案**: 20 行目を次のように置き換えてください: "// WatercoolerRoom is the room every scope has by default; every session of the scope belongs to it and cannot leave it."

#### F-015 internal/store/chat.go:30

- **分類**: 実装との不一致、重要度 低
- **問題**: 上限を引き下げたときの適用対象が「new messages, sessions and memories」となっており、rooms (MaxRoomsPerScope) が抜けています。
- **根拠**: internal/store/chat.go:40-42 (MaxRoomsPerScope) および internal/store/rooms.go:152 (n >= s.limits.MaxRoomsPerScope)。
- **直し方の案**: 30 行目を次のように置き換えてください: "// deletes nothing: it applies to new messages, sessions, rooms and memories."

#### F-016 internal/store/chat.go:45

- **分類**: 実装との不一致、重要度 低
- **問題**: MaxMemoriesPerScope のスコープ一覧が「one user, one repository unit, or one branch」となっており、shared スコープが抜けています。
- **根拠**: internal/store/scope.go:29 に ScopeShared が定義され、internal/store/memory.go:406 はスコープ種別を問わず MaxMemoriesPerScope を適用します。internal/store/shared_test.go:98 も ScopeShared での ErrTooManyMemories を検証しています。
- **直し方の案**:

  ```text
  45–46 行目を次のように置き換えてください:
  "	// MaxMemoriesPerScope is the most memories one scope (one user, one repository unit, one
  	// branch, or the shared scope) can hold, faded and pinned ones included. Creating a memory fails beyond it."
  ```

#### F-017 internal/store/chat.go:466

- **分類**: 説明の不足、重要度 中
- **問題**: エクスポート関数 Send の doc コメントが、作成したルームへの送信時に送信者自身がそのルームのメンバーとして追加される副作用 (room_members への INSERT) に触れていません。rooms.go の冒頭コメントにも記載がないため、保守担当者が Send を「messages と deliveries への書き込みのみ」と誤読するおそれがあります。
- **根拠**: internal/store/chat.go:563-567 (sendToRoom) で room != WatercoolerRoom の場合に joinRoom(ctx, tx, roomID, sender.ID, now) を呼んで送信者をルームメンバーに追加しています。internal/store/rooms.go:11-20 にも送信による自動参加の記述がありません。internal/tools/chat.go:58 はツール仕様として "posting joins you" を明記しています。
- **直し方の案**:

  ```text
  466–469 行目のルーム送信の説明に自動参加を追記してください:
  "// To a room (target.Room, a normalized room name), the message is queued for every other
  // session of the range for WatercoolerRoom, or for the other members in the range for a created room
  // (see rooms.go), except those whose inbox is full (Sent.Skipped). Posting to a created room also
  // makes the sender a member of it so that it receives replies. A room that does not exist
  // in the scope fails with ErrNoSuchRoom."
  ```

#### F-018 internal/store/chat.go:553

- **分類**: 実装との不一致、重要度 低
- **問題**: user スコープ以外の watercooler ルームがすべて最初のメッセージ時に作成されるように書かれていますが、shared スコープの watercooler ルームはスキーマ初期化時に作成されます。最初のメッセージ時に作成されるのは repository スコープと branch スコープだけです。
- **根拠**: internal/store/schema/baseline/0011.sql:167-168 および internal/store/schema/0001_init.sql:66-67 が、スキーマ初期化時に shared スコープの watercooler ルームを INSERT しています。internal/store/rooms.go:75 のコメントも repository と branch のみを初回利用時の作成対象としています。
- **直し方の案**:

  ```text
  553–554 行目を次のように置き換えてください:
  "	// The watercooler of a repository or branch scope is created at its first message (the shared
  	// watercooler is created with the schema, and a user's with the user). Other rooms are created only by CreateRoom."
  ```

#### F-019 internal/store/cleanup.go:52

- **分類**: 実装との不一致、重要度 低
- **問題**: Cleanup のステップ 3 の説明が「messages it sent, the messages addressed to it and every delivery to it」となっており、それらのメッセージに紐づく他セッション向けの配信行も連鎖削除される点が抜けています。
- **根拠**: internal/store/cleanup.go:163 (countSessionData) は WHERE message_id IN msgs OR recipient_session_id IN own を集計しており、internal/store/admin.go:103-104 (RemoveSession) は "with the messages it sent or that were addressed to it and their deliveries, and every delivery to it" と記載しています。internal/store/schema/baseline/0011.sql:32,89,90 の ON DELETE CASCADE により、削除対象セッションが送った他セッション宛てのメッセージの配信行も削除されます。
- **直し方の案**:

  ```text
  52–54 行目を次のように置き換えてください:
  "//  3. Delete sessions: a session unused for longer than SessionIdle is deleted, with the
  //     messages it sent or that were addressed to it and their deliveries, and every delivery
  //     to it. The memories it wrote stay: a memory outlives its session."
  ```

#### F-020 internal/store/cleanup.go:55

- **分類**: 実装との不一致、重要度 中
- **問題**: 「フェードしてから猶予期間 (実時間) を超えたメモリを削除する」と読めますが、実際には静穏なスコープでは猶予期間中も忘却クロックが 1/3 速度で進むため、削除条件は有効経過時間が fadeAfter + Grace に達することです。
- **根拠**: internal/store/retention.go:25-29,289-299 (expiredAt) では、静穏なスコープで忘却クロックが 1/3 速度で進み、デフォルト値でもフェード約 56 日・削除約 146 日 (フェードから実時間で約 90 日後、Grace は 30 日) となります。internal/store/memory.go:909 も expiredAt(st, act, now) で判定しています。
- **直し方の案**:

  ```text
  55–57 行目を次のように置き換えてください:
  "//  4. Delete memories: a memory whose effective elapsed time has reached fadeAfter + Grace is
  //     deleted, under the memory's scope-kind retention policy (see retention.go; in a quiet
  //     scope, Grace passes at 1/3 speed too), and the references at least ReferenceWindow old
  //     are dropped."
  ```

#### F-021 internal/store/delivery.go:41

- **分類**: 実装との不一致、重要度 中
- **問題**: ErrSessionGone が削除済みセッションに対して返されると説明されていますが、どこからも返されていません。呼び出し側が errors.Is(err, store.ErrSessionGone) で判定しても一致しません。
- **根拠**: リポジトリ全体で ErrSessionGone が現れるのは internal/store/delivery.go:41-43 の定義とコメントだけです。loadSession (internal/store/chat.go:454) は errors.New("the session no longer exists: join again") を返し、Touch (internal/store/chat.go:363) は (false, nil) を返します。
- **直し方の案**: 未使用のエラー値であれば削除してください。互換性のために残す場合は、現在どのメソッドからも返されない旨を明記するか、loadSession が ErrSessionGone を返すよう実装とコメントを合わせてください (後者はエラー文言・挙動変更を伴うため呼び出し側の確認が必要です)。

#### F-022 internal/store/memory.go:21

- **分類**: 実装との不一致、重要度 中
- **問題**: ファイル冒頭のメモリ共有スコープの説明が user、repository、branch の 3 種類しか挙げておらず、全ユーザーの全セッションが共有する shared スコープが抜けています。
- **根拠**: internal/store/scope.go:29 に ScopeShared が定義され、internal/store/memory.go:368 (CreateMemory) や internal/store/memory.go:705 (ScopesOf を使う SearchMemories) も shared スコープのメモリを扱います。internal/store/schema/0009_shared_scope.sql と internal/store/shared_test.go:98 も参照してください。
- **直し方の案**:

  ```text
  19–22 行目を次のように置き換えてください:
  "// Memories are short-lived pieces of knowledge that sessions share within a scope, as messages
  // are shared: the memories of scope user are shared by the sessions of one user, those of
  // scope repository by the sessions that declare one repository unit, those of scope branch
  // by the sessions that declare one repository unit and one branch, and those of scope shared
  // by every session of every user."
  ```

#### F-023 internal/store/memory.go:100

- **分類**: 実装との不一致、重要度 低
- **問題**: Memory.Retention と Faded が単一の RetentionPolicy で計算されるように書かれていますが、実際にはメモリ自身のスコープ種別ごとのポリシーが使われます。また Export / ExportSelected ではゼロ値のまま返されます。
- **根拠**: internal/store/retention.go:58,95 および internal/store/memory.go:432,496,523,604,776,821,909,982,1006 で s.Retention(m.Scope.Kind) (種別ごとの RetentionPolicies) を使っています。また internal/store/admin.go:154 では Export / ExportSelected が Retention と Faded を未設定のまま返すとしています。
- **直し方の案**:

  ```text
  99–100 行目を次のように置き換えてください:
  "	// Retention is the retention score and Faded whether the memory has faded, both at the
  	// time the memory was read, under the retention policy for the memory's scope kind
  	// (left unset by Export and ExportSelected)."
  ```

#### F-024 internal/store/memory.go:864

- **分類**: 実装との不一致、重要度 中
- **問題**: cleanup.go:55 と同様に「フェードしてから猶予期間 (実時間) を超えたメモリを削除する」と読めますが、静穏なスコープでは猶予期間中も忘却クロックが 1/3 速度で進み、削除条件は effective >= fadeAfter + Grace です。また「references older than ReferenceWindow」について、868 行目の SQL は <= のため ReferenceWindow 以上前の参照 (境界値を含む) を削除します。
- **根拠**: internal/store/memory.go:868 ("DELETE FROM memory_refs WHERE counted_at <= ?", millis(now.Add(-ReferenceWindow)))、internal/store/memory.go:909 (expiredAt)、internal/store/retention.go:25-29,289-299。
- **直し方の案**:

  ```text
  864–866 行目を次のように置き換えてください:
  "// deleteForgottenMemories deletes the memories whose effective elapsed time has reached
  // fadeAfter + Grace (under each scope kind's policy; in a quiet scope, Grace passes at 1/3
  // speed too), and the references at least ReferenceWindow old, which no longer keep anything
  // from being counted. It returns the number of memories it deleted."
  ```

#### F-025 internal/store/retention.go:41

- **分類**: 実装との不一致、重要度 低
- **問題**: Grace のコメントが「フェードしたメモリを削除まで保持する期間」とのみ書かれており、静穏なスコープでは実時間ではなく有効経過時間 (1/3 速度) で測られることが読み取れません (ファイル冒頭コメント 18–29 行目とは説明の粒度がずれています)。
- **根拠**: internal/store/retention.go:25-29,289-299 (expiredAt) では、削除判定は effective >= fadeAfter + Grace であり、デフォルト値で静穏スコープはフェード約 56 日・削除約 146 日 (フェード後実時間約 90 日) となります。
- **直し方の案**: 41 行目を次のように置き換えてください: "	// Grace is how long in effective forgetting time a faded memory is kept before it is deleted (longer in wall-clock time for a quiet scope). Zero keeps faded memories."

#### F-026 internal/store/rooms.go:212

- **分類**: 実装との不一致、重要度 高
- **問題**: memberCondition のプレースホルダ引数の順序の説明が逆です。コメントでは第 1 引数がルーム、第 2 引数が除外するセッションとなっていますが、実際の SQL は第 1 引数が除外するセッション (s.id <> ?)、第 2 引数がルーム (room_id = ?) です。両方とも int64 のため、コメントどおりに渡してもコンパイルエラーや SQL エラーにならず、誤った宛先配信や誤ったメンバー数を引き起こします。
- **根拠**: internal/store/rooms.go:213 は "s.id <> ? AND s.id IN (SELECT session_id FROM room_members WHERE room_id = ?)" です。呼び出し元も internal/store/chat.go:569 で (sender.ID, roomID)、internal/store/rooms.go:272 で (sess.ID, r.id) の順に渡しています。
- **直し方の案**:

  ```text
  211–212 行目を次のように置き換えてください:
  "// memberCondition is the extra condition of scopeMembers that selects the members of a created
  // room (second argument) other than one session (first argument)."
  ```

#### F-027 internal/store/users.go:51

- **分類**: 実装との不一致、重要度 低
- **問題**: ユーザー削除後も残る他スコープの説明から shared スコープ (および 51–52 行目では branch スコープも) が抜けています。同じファイル内の 393 行目 (RemoveUser の doc コメント) と 415 行目 (RemoveUser 内のコメント) でも「Repository and branch」とのみ書かれており、shared スコープの memory_scope_activity 行も残ることが抜けています。
- **根拠**: internal/store/memory.go:410 は kind == ScopeUser のときだけ user_id を設定し、repository・branch・shared では NULL を保存します。internal/store/users.go:417 の削除条件は WHERE scope = ? AND scope_id = ? (ScopeUser, name) のみです。
- **直し方の案**:

  ```text
  51–52 行目を次のように置き換えてください:
  "	// Memories are the memories of the user's own scope (user). Memories its sessions wrote in
  	// a repository, branch or shared scope belong to that scope and stay."
  393 行目と 415 行目の "Repository and branch" も "Repository, branch and shared" に修正してください。
  ```

#### F-028 internal/store/users.go:391

- **分類**: 実装との不一致、重要度 低
- **問題**: RemoveUser が削除する配信行の説明が「それらのメッセージの配信行」となっており、削除対象ユーザーのセッション自身への配信行 (他ユーザーのルームメッセージ等に対する配信行) が抜けています。同じファイルの UserData.Deliveries (48–50 行目) には両方が記載されています。
- **根拠**: internal/store/users.go:48-50 (UserData.Deliveries)、internal/store/cleanup.go:163 (countSessionData が WHERE message_id IN msgs OR recipient_session_id IN own を集計)、internal/store/schema/baseline/0011.sql:32 (recipient_session_id ... ON DELETE CASCADE)。
- **直し方の案**:

  ```text
  390–391 行目を次のように置き換えてください:
  "// RemoveUser deletes the user with its sessions, the messages they sent or that were addressed
  // to them, the delivery records of those messages and to its sessions, the memories of its user scope, and the activity row"
  ```

#### F-029 internal/store/schema/0001_init.sql:1

- **分類**: 記録への参照、重要度 低
- **問題**: 「the proposal」が記録文書 docs/agents-watercooler-mcp-proposal.md を暗黙に参照しています。
- **根拠**: docs/agents-watercooler-mcp-proposal.md:338 に「最小構成」段階の表があり、AGENTS.md:27 は同ファイルを記録文書 (日本語のみ) と位置付けています。0001_init.sql はリリース済みタグ v20261223.0.0 の internal/store/schema に含まれています。
- **直し方の案**: AGENTS.md の規則によりリリース済みスキーマスクリプトは編集してはいけません。そのまま残してください (今後新しいベースラインを作る場合は、提案書への参照を含めない記述にしてください)。

#### F-030 internal/store/schema/0005_memory.sql:19

- **分類**: 実装との不一致、重要度 低
- **問題**: 直前の 18 行目の CHECK 制約が 'shared' を許可していますが、scope_id のコメントでは 'shared' の場合 (空文字列) が抜けています。
- **根拠**: internal/store/schema/0005_memory.sql:18 は CHECK (scope IN ('user', 'shared', 'repository')) であり、internal/store/scope.go:29 の ScopeShared の識別子は空文字列 "" です。0005_memory.sql はリリース済みタグ v20261223.0.0 に含まれています。
- **直し方の案**: AGENTS.md の規則によりリリース済みスキーマスクリプトは編集してはいけません。そのまま残してください。

#### F-031 internal/store/schema/0007_branch.sql:76

- **分類**: 実装との不一致、重要度 低
- **問題**: 直前の 75 行目の CHECK 制約が 'shared' を許可していますが、scope_id のコメントに 'shared' の場合 (空文字列) が抜けています (なお 123 行目の --memory-half-life は v7 時点の記述であり、v8 以降の種別ごとフラグ導入前の内容です)。
- **根拠**: internal/store/schema/0007_branch.sql:75 は CHECK (scope IN ('user', 'shared', 'repository', 'branch')) であり、internal/store/scope.go:29 の ScopeShared の識別子は空文字列 "" です。0007_branch.sql はリリース済みタグ v20261223.0.0 に含まれています。
- **直し方の案**: AGENTS.md の規則によりリリース済みスキーマスクリプトは編集してはいけません。そのまま残してください。

#### F-032 internal/store/schema/baseline/0011.sql:112

- **分類**: 実装との不一致、重要度 低
- **問題**: 直前の 111 行目の CHECK 制約が 'shared' を許可し、v11 時点では shared スコープのメモリも正式に運用されていますが、scope_id のコメントに 'shared' の場合 (空文字列) が抜けています。
- **根拠**: internal/store/schema/baseline/0011.sql:111 は CHECK (scope IN ('user', 'shared', 'repository', 'branch'))、internal/store/scope.go:29 の ScopeShared の識別子は空文字列 "" です。baseline/0011.sql はリリース済みタグ v20261223.0.0 に含まれ、internal/store/baseline_test.go:39 が sqlite_schema.sql を 0001–0011 の適用結果と直接比較しています。
- **直し方の案**: AGENTS.md の規則によりリリース済みベースラインスクリプトは編集してはいけません (また sqlite_schema の sql 文字列を 0001–0011 の結果と一致させる必要があります)。将来、新しいバージョンのベースラインを作成する際に "-- user name, repository unit, <repository>:<branch>, or '' for shared" のように更新してください。

### `internal/store` のテスト

#### F-033 internal/store/admin_messages_test.go:12

- **分類**: 記録への参照、重要度 中
- **問題**: どの文書かを明示せずに「the chapter 5 read model」と過去の設計記録の章番号を参照しており、読者が対象を特定できず時間を失います。
- **根拠**: docs/prompts/past/261123-backlog-batch-design.md:114 に「## 5. メッセージの一覧、表示、書き出しの絞り込み (BL-011)」がありますが、コメントには文書名がなく、リポジトリ内の他箇所に「chapter 5」や「read model」の記載もありません。
- **直し方の案**: 過去の設計記録の章番号への参照を外し、フィクスチャの役割だけを書いてください。置換案: // messageFixture holds a dataset for message listing, inspection and export-filter tests: several users, direct and room messages,

#### F-034 internal/store/admin_messages_test.go:532

- **分類**: 実装との不一致、重要度 中
- **問題**: store.ListMessages には既定のページ件数 100 も --before-id フラグもありません。MessageQuery.Limit が 0 のままではエラーになり、続きの取得は MessageQuery.BeforeID で指定します。
- **根拠**: internal/store/admin_messages.go:157 は Limit を 1 以上と規定しており、internal/store/admin_messages.go:192 は limit must be at least 1 を返します (internal/store/admin_messages_test.go:436 でも検証済み)。既定値 100 と --before-id フラグは CLI 側の cmd/agents-watercooler-mcp/admin.go:482 と cmd/agents-watercooler-mcp/admin.go:483 で定義されています。
- **直し方の案**: store.ListMessages の実際の契約に合わせて記述してください。置換案: // ListMessages returns messages newest first up to Limit, and BeforeID continues from there (the CLI defaults --limit to 100 and passes --before-id as BeforeID).

#### F-035 internal/store/branch_test.go:246

- **分類**: 実装との不一致、重要度 低
- **問題**: 既存のルームの ID が残っていることを検証すると述べていますが、直後のコードでは rooms テーブルを直接照会して検証していません。
- **根拠**: internal/store/branch_test.go:214 でルーム id = 20 を挿入していますが、直後の検証コードは internal/store/branch_test.go:248 (SELECT body FROM messages WHERE id = 30) と internal/store/branch_test.go:251 (SELECT branch FROM sessions WHERE id = 10) のみで、rooms テーブルは照会していません。
- **直し方の案**: コメントを実際の検証内容に合わせてください (または rooms id = 20 の検証を追加してください)。コメントのみ直す場合の置換案: // Verify the existing message ID survived and session.branch defaults to "".

#### F-036 internal/store/cleanup_test.go:108

- **分類**: 実装との不一致、重要度 低
- **問題**: 宛先なしメッセージを送るセッションを alice と書いていますが、実際に単独スコープにいるのは別ユーザー other のセッション lonely です。
- **根拠**: internal/store/cleanup_test.go:110 で other ユーザーの単独セッション lonely を作成し、internal/store/cleanup_test.go:111 で sendRoom(s, lonely, ScopeUser, WatercoolerRoom, "nobody hears") を呼んでいます。
- **直し方の案**: 実際の送信セッションに合わせて修正してください。置換案: // A message without recipients (lonely alone in other's user scope): its sent time counts.

#### F-037 internal/store/cleanup_test.go:228

- **分類**: 実装との不一致、重要度 低
- **問題**: Cleanup にはメモリ削除と未使用ルーム削除を含む 5 段階がありますが、3 段階だけを実行するように書いています。
- **根拠**: internal/store/cleanup.go:42 は「Cleanup runs the five steps of the periodic cleanup, in this order」と記載しており、internal/store/cleanup.go:138 で deleteForgottenMemories (段階 4)、internal/store/cleanup.go:150 で deleteUnusedRooms (段階 5) も実行します。
- **直し方の案**: CleanupPolicy で制御される先頭 3 段階を指していることを明記してください。置換案: // The default policy runs the three policy-controlled steps in order (before memory and room cleanup): expire, then the expired message is

#### F-038 internal/store/forgetting_pace_test.go:16

- **分類**: 記録への参照、重要度 中
- **問題**: 過去のバックログの課題 ID である BL-043 を参照しており、履歴記録を開かないと意図を確認できません。同じファイル内の 70 行目 (// Quiet fades/deletes helpers match BL-043 table.) にも同じ問題があります。
- **根拠**: internal/store/forgetting_pace_test.go:16 と internal/store/forgetting_pace_test.go:70 が参照する BL-043 は、履歴記録 docs/prompts/past/261122-forgetting-pace-backlog.md:33 の課題 ID です。
- **直し方の案**: BL-043 への参照を削除し、検証する計算式や既定値を直接記載してください。16 行目の置換案: // g(q) for the default 7-day half-life: q up to 7d, then 7d + (q - 7d)/3. (70 行目の置換案: // FadesAfterQuiet and DeletesAfterQuiet for the default policy (7d, 0.1, 30d).)

#### F-039 internal/store/memory_test.go:60

- **分類**: 記録への参照、重要度 低
- **問題**: 文書名を明示せず「the proposal」と採用前の企画提案書を参照しています。
- **根拠**: docs/agents-watercooler-mcp-proposal.md:228 から docs/agents-watercooler-mcp-proposal.md:231 に参照 0/1/3/7 回で約 23/47/70/93 日という表がありますが、同ファイルは採用前の企画提案書です (docs/prompts/past/261122-forgetting-pace-backlog.md:248 にも採用前の提案の記録と明記されています)。
- **直し方の案**: 企画提案書への参照を外し、現行の保持モデルの仕様として記述してください。置換案: // The retention model with a half-life of 7 days and a

#### F-040 internal/store/memory_test.go:61

- **分類**: 実装との不一致、重要度 中
- **問題**: 薄れる日数が約 23/47/70/93 日となるのはアクティブなスコープ (active scope) の場合だけですが、その条件が抜けており、静かなスコープでも同じ日数と誤読されます。
- **根拠**: internal/store/retention.go:28 から internal/store/retention.go:29 は、参照 0 回のメモリが薄れる日数を「active scope では約 23 日、quiet scope では約 56 日」と区別しています。internal/store/retention.go:208 から internal/store/retention.go:209 も FadesAfter を in an active scope と規定しています。静かなスコープの日数は internal/store/retention.go:231 (FadesAfterQuiet) および internal/store/forgetting_pace_test.go:76 から 79 で確認できます。
- **直し方の案**: active scope の条件を明記してください (60 行目の修正案と組み合わせた形)。置換案: // threshold of 0.1 fades a memory in an active scope about 23, 47, 70 and 93 days after it was last touched when

#### F-041 internal/store/memory_test.go:222

- **分類**: 実装との不一致、重要度 中
- **問題**: セッションが利用するメモリのスコープを user と repository の 2 種類だけのように記述しており、branch と shared が欠けています。
- **根拠**: internal/store/scope.go:20、23、26、29、39 で ScopeUser、ScopeRepository、ScopeBranch、ScopeShared の 4 種類が定義されており、internal/store/branch_test.go と internal/store/shared_test.go で branch と shared のメモリが検証されています。
- **直し方の案**: 全 4 種類のスコープがあることと、このテストの対象が user と repository であることを明記してください。置換案: // Sessions use the memories of the scopes they belong to (user, repository, branch and shared); this test checks user and repository

#### F-042 internal/store/repository_test.go:240

- **分類**: 実装との不一致、重要度 中
- **問題**: 通常の Open でスキーマ版 1 のデータベースが移行されるように読めますが、実際の Open は版 11 未満を拒否します。次の行はテスト専用ヘルパー openHistorical で旧版からの移行チェーンを再実行しています。
- **根拠**: internal/store/repository_test.go:241 は openHistorical(t, path, ms) を呼んでいます。internal/store/store.go:50 の Open は internal/store/store.go:55 で s.migrate(ctx) を呼び、internal/store/migrate.go:17 (minSupportedSchemaVersion = 11) および internal/store/migrate.go:124 から 125 により版 11 未満のデータベースをエラーで拒否します。
- **直し方の案**: Open の挙動と混同しない表現に修正してください。置換案: // Replay the historical migration chain (Open rejects schema versions below minSupportedSchemaVersion).

#### F-043 internal/store/store_test.go:221

- **分類**: 経緯の記述、重要度 低
- **問題**: メモリ機能の全文検索を「The memory stage plans」(メモリ段階で計画している) と未実装の将来計画のように書いていますが、すでに実装済みであり、現在の仕様理解の助けになっていません。
- **根拠**: internal/store/schema/0005_memory.sql:55 および internal/store/schema/baseline/0011.sql:60 で memories_fts が trigram トークナイザで定義されており、internal/store/memory.go:740 の memories_fts MATCH ? で全文検索がすでに実装されています。
- **直し方の案**: 現在の仕様として記述してください。置換案: // Memory full-text search uses the FTS5 trigram tokenizer, which finds Japanese

#### F-044 internal/store/users_test.go:111

- **分類**: 実装との不一致、重要度 低
- **問題**: bob が送った 2 通だけで 3 件の配信が生じたように書かれていますが、送信 2 通の配信は 2 件で、受信 1 通の配信 1 件を加えて合計 3 件です。
- **根拠**: internal/store/users_test.go:112 は l1 への 1 件、internal/store/users_test.go:115 は b2 への 1 件、internal/store/users_test.go:118 は b1 への 1 件の配信を作り、internal/store/users_test.go:124 の期待値は UserData{Sessions: 2, Messages: 3, Deliveries: 3} です。
- **直し方の案**: 送信分と受信分の配信件数を正しく書き分けてください。置換案: // bob sends 2 messages (2 deliveries), and receives 1 direct message from l1 (1 delivery; 3 total).

#### F-045 internal/store/users_test.go:176

- **分類**: 実装との不一致、重要度 低
- **問題**: スコープは 4 種類あるため「The four combinations of scope and target」と書くと、スコープが 2 種類しかないと誤読されます。このテストは user と repository の 2 種類だけを対象にしています。
- **根拠**: internal/store/scope.go:20 から 39 で user、repository、branch、shared の 4 スコープが定義されており、internal/store/users_test.go:189、194、201、207 が検証しているのは user と repository の各 room / direct の 4 通りです。
- **直し方の案**: 対象とする 2 つのスコープを明記してください。置換案: // The four combinations of the user and repository scopes with room and direct targets, with two users.

#### F-046 internal/store/users_test.go:244

- **分類**: 実装との不一致、重要度 中
- **問題**: VisibleSessions の可視範囲を「閲覧者のユーザーと、閲覧者と同じリポジトリ単位の他ユーザー」だけのように書いており、shared (および branch) スコープが抜けています。直後の期待値や 271 行目のコメントとも矛盾しています。
- **根拠**: internal/store/chat.go:397 は、閲覧者がいずれかのスコープで到達できる全セッションの和集合を返すと規定しています。internal/store/users_test.go:257 (b2) と 258 (b3) も shared スコープで want に含まれており、internal/store/users_test.go:271 には「Every session is visible through the shared scope.」とあります。
- **直し方の案**: 全スコープの和集合である現在の仕様に合わせてください。置換案: // VisibleSessions: sessions reachable in any of the viewer's scopes (all sessions here, since every session shares ScopeShared).

### `internal/server`

#### F-047 internal/server/auth.go:24

- **分類**: 実装との不一致、重要度 低
- **問題**: const ブロック先頭のコメントが「401 応答の本文」となっていますが、同じ const ブロック内に 403 応答の本文である msgSourceRejected も含まれています。
- **根拠**: internal/server/auth.go:33-36 で msgSourceRejected が 403 応答の本文として定義され、internal/server/auth.go:188 で http.StatusForbidden とともに返されています。
- **直し方の案**: 401 と 403 の両方を含むことが分かるコメントに改めます。例: "// Bodies of the 401 and 403 responses. Each states the cause in one sentence, which an agent can pass on\n// to its user. They never quote the token."

#### F-048 internal/server/auth.go:46

- **分類**: 実装との不一致、重要度 中
- **問題**: user list が値を最大でも分単位で表示するかのように述べていますが、実際には RFC 3339 形式で秒単位まで表示しています。1 分間隔はトークン利用の書き込みを間引く間隔であって、表示精度ではありません。
- **根拠**: cmd/agents-watercooler-mcp/user.go:323-325 が u.LastUsedAt.Format(time.RFC3339) で秒単位に出力しており、internal/tools/admin.go:126-128 (internal/tools/watercooler.go:313-315 の formatTime) も time.RFC3339 です。さらに internal/store/users.go:303-304 は users.last_used_at と max(sessions.last_seen_at) の新しいほうを返します。
- **直し方の案**: 分単位での表示ではなく、書き込み頻度を 1 分に 1 回へ抑える目的であることが分かる記述に改めます。例: "// most requests for a timestamp that only needs minute-level freshness (user list). Instead each user's write is"

#### F-049 internal/server/auth.go:53

- **分類**: 実装との不一致、重要度 低
- **問題**: last を「最後の書き込み時刻」と説明していますが、実際には書き込み試行の時刻を先に記録し、RecordTokenUse が失敗しても戻しません。同じ記述が 61 行目 ("unless it was written for the user less than") にもあります。
- **根拠**: internal/server/auth.go:70-74 で t.st.RecordTokenUse を呼ぶ前に t.last[userID] = now を設定しており、書き込みが失敗してもログ出力のみで t.last を戻しません。
- **直し方の案**: 53 行目と 61 行目を「最後の書き込み試行」に改めます。例 (53 行目): "// last is the time of the last write attempt for each user ID, by the store's clock." 例 (61 行目): "// record writes the last use of the user's token, unless a write was attempted for the user less than"

#### F-050 internal/server/auth.go:118

- **分類**: 実装との不一致、重要度 中
- **問題**: 「トークン情報がツール呼び出しに渡る HTTP 要求の唯一の情報である」と述べていますが、実際には HTTP ヘッダー (内部ヘッダー X-Agents-Watercooler-Request を含む req.Extra.Header) も渡ります。また source が唯一の情報と読める場合でも、attachUser は user と tokenHash も TokenInfo にコピーします。
- **根拠**: Go SDK v1.9.1 の mcp/streamable.go:1750-1753 が RequestExtra{TokenInfo: tokenInfo, Header: req.Header} をツール呼び出しへ渡しています。実際に internal/server/requests.go:54 と internal/tools/tools.go:372 が extra.Header を利用します。また internal/server/auth.go:227-229 と internal/tools/tools.go:121-126 では user と tokenHash も TokenInfo に含めています。
- **直し方の案**: HTTP 要求オブジェクト自体は渡らないが TokenInfo とヘッダーが渡る旨に改めます。例: "// requestSource). attachUser copies it into the token information (along with the user and token\n// hash), which is how a tool call reads the source address without receiving the HTTP request."

#### F-051 internal/server/auth.go:135

- **分類**: 実装との不一致、重要度 低
- **問題**: 待ち受け中の chat_inbox がトークンの有効期限切れに気づくタイミングをチェック間隔だけとしていますが、実際にはメッセージ到着などで起床したときにも確認します。
- **根拠**: internal/tools/chat.go:236-238 および internal/tools/tools.go:166-169 は、チェック間隔ごとだけでなく起床後 (メッセージ読み取り前) にも確認すると明記しています。internal/server/expiry_test.go:147-149 (TestExpiredTokenReceivesNoMessage) も起床時の確認を検証しています。
- **直し方の案**: 起床時の確認も追記します。例: "//     already waiting inside one request notices it at its check interval or on wake-up (see tools)."

#### F-052 internal/server/auth_test.go:83

- **分類**: 実装との不一致、重要度 低
- **問題**: TestAuthenticationDecision が要求ごとの判定の全行を検証するかのように述べていますが、期限切れトークン (401) と接続元許可一覧の拒否 (403) はこのテストには含まれていません。
- **根拠**: internal/server/auth.go:126-140 は authenticate の判定を 6 項目挙げていますが、internal/server/auth_test.go:84-150 が検証するのは有効トークン、トークンなし、不正トークンまたは別形式の 3 種類だけです。期限切れは internal/server/expiry_test.go:62-119 (TestExpiredToken)、許可一覧による 403 は internal/server/auth_test.go:273-422 (TestSourceRestriction) で検証されています。
- **直し方の案**: 対象範囲を正確に書きます。例: "// Valid, missing and invalid or malformed token decisions, with and without a required token.\n// Expired tokens and allow-list rejections are tested in TestExpiredToken and TestSourceRestriction."

#### F-053 internal/server/chat_test.go:380

- **分類**: 実装との不一致、重要度 中
- **問題**: 参加状態が「1 つの MCP セッションの HTTP 要求間で覚えられる」と述べていますが、サーバーはステートレスであり、参加は MCP セッションではなくクライアントが毎回渡す session_key によって維持されます。同様に接続に紐付くかのような表現が 362 行目 ("the connection now reads bob-2's inbox") にもあります。
- **根拠**: internal/server/server.go:112-117 のとおり HTTP ハンドラーはステートレスで Mcp-Session-Id を発行せず、接続や MCP セッションごとの状態を保持しません。internal/testutil/testutil.go:41-44 がクライアント側で session_key を保持して各ツール呼び出しに添付しており、サーバーは session_key で参加を引きます。
- **直し方の案**: 380 行目と 362 行目を session_key ベースの説明に改めます。例 (380 行目): "// The join is kept in server memory under the session_key that the test client sends on each call." 例 (362 行目): "// Messages to the old name wait there; the test client now sends bob-2's session_key."

#### F-054 internal/server/connlog.go:12

- **分類**: 実装との不一致、重要度 低
- **問題**: maxClientInfoRunes の対象を「クライアント名とバージョン」だけとしていますが、実際には clean を経由して method、ツール名、protocol にも同じ 64 文字の上限が適用されます。
- **根拠**: internal/server/connlog.go:62,68,70,73,75 が method、p.Name、protocol、client.Name、client.Version のすべてに clean を適用し、clean は internal/server/connlog.go:97 で maxClientInfoRunes を上限にしています。
- **直し方の案**: clean が整形するすべての値に適用されることが分かる記述に改めます。例: "// maxClientInfoRunes bounds each cleaned string (method, tool, protocol, client name and version) in the connection diagnostics."

#### F-055 internal/server/connlog.go:89

- **分類**: 実装との不一致、重要度 低
- **問題**: clean が除去する文字の説明から置換文字 (U+FFFD、unicode.ReplacementChar) が抜けています。
- **根拠**: internal/server/connlog.go:94 の条件式に `|| r == unicode.ReplacementChar` があります。U+FFFD は制御文字・書式文字・行/段落区切り・引用符のいずれにも該当しません。
- **直し方の案**: 置換文字も除去対象に含めて説明します。例: "// paragraph separators, quotes and the Unicode replacement character, and keeps at most maxClientInfoRunes characters."

#### F-056 internal/server/help_test.go:13

- **分類**: 実装との不一致、重要度 中
- **問題**: guideOf のコメントが「参加後は未読行付きで返す」と述べていますが、実際には watercooler_help は参加後も未読行を含みません。同じファイル内の 87 行目とも矛盾しています。
- **根拠**: internal/server/help_test.go:87-88 (TestHelpAfterJoining) が参加後も未読行が付かないことを検査しており、internal/tools/tools.go:505-509 (registerTextTool) および internal/tools/help.go:221 も watercooler_help は session_key を受け取らず未読行を含めないと明記しています。
- **直し方の案**: 未読行を含まない記述に改めます。例: "// guideOf returns the text of watercooler_help (the guide, with no unread line even after joining)."

#### F-057 internal/server/key_test.go:53

- **分類**: 実装との不一致、重要度 低
- **問題**: session_key を取らないツールとして watercooler_help と watercooler_info しか挙げておらず、管理ツール 4 件が抜けています。
- **根拠**: 同じテスト内の internal/server/key_test.go:78-82 が watercooler_help、watercooler_info に加えて admin_user_list、admin_user_expiry、admin_user_remove、admin_user_allow_from の計 6 ツールに session_key がないことを確認しています。internal/tools/tools.go:93-95 と internal/tools/admin.go:31-33 も同様です。
- **直し方の案**: 管理ツールも明記します。例: "// as a session take it as an optional argument, and watercooler_help, watercooler_info and the admin_user tools take none."

#### F-058 internal/server/memory_test.go:54

- **分類**: 実装との不一致、重要度 低
- **問題**: 「すべての結果に作成者・スコープ・未読件数が含まれる」と述べていますが、memory_forget の結果には作成者とスコープが含まれません。
- **根拠**: internal/tools/memory.go:273-276 (MemoryForgetOutput) には ID と unreadField のみがあり、作成者やスコープは返されません。このテストの internal/server/memory_test.go:93-98 も forgot.ID のみ確認しています。
- **直し方の案**: memory_forget を除くことが分かる表現に改めます。例: "// author, the scope (except memory_forget) and the unread count."

#### F-059 internal/server/requests.go:20

- **分類**: 実装との不一致、重要度 低
- **問題**: コメント内の Go SDK バージョンが v1.9.0 になっており、go.mod の v1.9.1 と一致していません。
- **根拠**: go.mod:7 は `github.com/modelcontextprotocol/go-sdk v1.9.1` を指定しています。なお、v1.9.1 の mcp/streamable.go:458,509 でも shouldPropagateCancellation が protocolVersion >= 2026-07-28 に限定される挙動自体は変わっていません。
- **直し方の案**: バージョン表記を v1.9.1 に更新します。例: "// The stateless handler of the Go SDK (v1.9.1) does not tell a tool that the client closed the"

#### F-060 internal/server/room_test.go:26

- **分類**: 実装との不一致、重要度 低
- **問題**: TestChatRoom の説明に「後のセッションがルームの過去メッセージを読む」とありますが、このテストでは過去メッセージの読み取り (chat_history) を検証していません。
- **根拠**: internal/server/room_test.go:27-79 は chat_room、chat_send、watercooler_who のみを呼び出し、chat_history は呼びません。未参加ルームの過去メッセージ読み取りは internal/server/delivery_test.go:322-324 (TestHistoryOfRoomNotJoined) で検証しています。
- **直し方の案**: テストが実際に検証する内容に合わせます。例: "// Rooms over MCP: two users of one repository create, join, post to and leave a room; names fold case."

#### F-061 internal/server/server.go:114

- **分類**: 実装との不一致、重要度 低
- **問題**: コメント内の Go SDK バージョンが v1.9.0 になっており、go.mod の v1.9.1 と一致していません。
- **根拠**: go.mod:7 は `github.com/modelcontextprotocol/go-sdk v1.9.1` を指定しています。v1.9.1 の mcp/streamable.go:418-423,458,509 と mcp/shared.go:59-65 でも、記載されているステートレス時の挙動と対応バージョンは同じです。
- **直し方の案**: バージョン表記を v1.9.1 に更新します。例: "// (v1.9.1) serves protocol 2026-07-28 only on such a handler; the protocol versions before"

#### F-062 internal/server/source_wait_test.go:19

- **分類**: 記録への参照、重要度 低
- **問題**: "The design" という表現が履歴記録 (docs/prompts/past/) を指しており、現在の仕様書への参照になっていません。また現在はエラー文の全文が reference.md に記載されています。
- **根拠**: AGENTS.md:69-71 により docs/prompts/ は正本ではなく履歴です。冒頭のみを示した記述は docs/prompts/past/261208-remaining-backlog-design.md:102 にありますが、現在はエラー文の全文が docs/ja/reference.md:1292、docs/en/reference.md:1139、および internal/tools/tools.go:154-155 に仕様として定義されています。
- **直し方の案**: 履歴記録への言及をなくし、現在の仕様および実装 (docs/ja/reference.md と tools.errAddressDenied) に沿った説明に改めます。例: "// user's allow list (see tools.errAddressDenied and reference.md)."

#### F-063 internal/server/users_test.go:44

- **分類**: 実装との不一致、重要度 中
- **問題**: branch と shared のスコープ追加前の記述が 3 か所残っています。44 行目は「各スコープの組み合わせが正しいセッションに届く」と述べていますが、送信を試すのは user と repository だけです。119 行目はエラーが求めるスコープを repository だけのように書いています (実際は repository, branch or shared)。180 行目は「bob/grok はどちらのスコープでも alice に到達できない」と述べていますが、shared スコープでは到達でき、181 行目が試すのも repository だけです。
- **根拠**: internal/server/users_test.go:46-182 が送信を検証するのは user と repository だけです (branch は branch_test.go、shared は shared_test.go)。internal/server/users_test.go:125 は "scope repository, branch or shared" を検査しています。また internal/server/users_test.go:74 が示すとおり bob/grok は shared スコープを持つため alice/claude に到達でき、internal/server/users_test.go:181 は repository スコープのみを試しています。
- **直し方の案**: 3 か所を現在の仕様とテスト内容に合わせます。例 (44 行目): "// Two users: who lists the union of the scopes, user and repository scope combinations reach the right" 例 (119 行目): "// Another user's address without a shared scope: an error that says to pass repository, branch or shared." 例 (180 行目): "// bob/grok cannot reach alice in scope repository."

### `internal/` の `tools`、`connection`、`profile`、`doclinks`、`export`

#### F-064 internal/doclinks/links_test.go:402

- **分類**: 実装との不一致、重要度 低
- **問題**: brokenLinks の戻り値の形式が path:line: [text\](target): reason であると書かれていますが、構文エラー (d.problems: unclosed code fence、unsupported link syntax、unsupported heading markup) の行は path:line: msg 形式で返されます。
- **根拠**: internal/doclinks/links_test.go:428-430 で、d.problems の要素は fmt.Sprintf("%s:%d: %s", f, p.line, p.msg) として出力されています。
- **直し方の案**:

  ```text
  // brokenLinks checks every document under root. Link failures use the format
  // path:line: [text](target): reason, and syntax problems use path:line: msg.
  ```

#### F-065 internal/export/export.go:3

- **分類**: 実装との不一致、重要度 低
- **問題**: パッケージ コメントでデータ元が store.Store.Export だけのように書かれていますが、絞り込みありの書き出しでは store.Store.ExportSelected も使用されます。
- **根拠**: cmd/agents-watercooler-mcp/admin.go:211 で、絞り込み指定時には st.ExportSelected(ctx, filter, onMessage, onMemory) が WriteMarkdown に渡されています。
- **直し方の案**: // rules and the Markdown form; the data comes from store.Store.Export or store.Store.ExportSelected, and no SQL lives here.

#### F-066 internal/export/export.go:14

- **分類**: 実装との不一致、重要度 中
- **問題**: 14〜15 行目のパッケージ コメントは「Each name is passed through SafeName.」と説明していますが、実際には A・B・room・scope ID を個別に SafeName に渡すのではなく、接頭辞を含めたフォルダー名やファイル名の幹全体 ("direct-" + c.a + "--" + c.b、"room-" + c.room、sc.Kind + "-" + sc.ID) を 1 回だけ SafeName に渡しています。A と B は常に "/" を含むため、個別に適用するとハッシュ接尾辞が 2 つ付いた別のファイル名になり、120 バイトの切り詰め位置も異なります。
- **根拠**: internal/export/export.go:103 で SafeName("room-" + c.room)、internal/export/export.go:105 で SafeName("direct-" + c.a + "--" + c.b)、internal/export/export.go:225 で SafeName(sc.Kind + "-" + sc.ID) が呼ばれています。また internal/export/export_test.go:126 でも "chat/user-local/" + SafeName("direct-local/alice--local/bob") + ".md" を期待しています。
- **直し方の案**:

  ```text
  // A and B are the addresses (user/name) of the two sessions, in address order. Each full directory
  // or file stem (such as direct-<A>--<B>, room-<room>, or <scope>-<scope id>) is passed through
  // SafeName as a single string.
  ```

#### F-067 internal/export/export.go:122

- **分類**: 実装との不一致、重要度 低
- **問題**: dir が存在しない場合に作成すると書かれていますが、実際には read がメッセージとメモリを 1 件も渡さない場合は open が呼ばれないため、dir 自体も作成されません。
- **根拠**: internal/export/export.go:135-139 で os.MkdirAll(filepath.Dir(path), 0o755) は open の内部でのみ呼ばれており、メッセージもメモリも 0 件の場合は open が一度も呼ばれず internal/export/export.go:210 でそのまま返ります。
- **直し方の案**:

  ```text
  // WriteMarkdown writes what read passes into Markdown files under dir, which is created when
  // missing and at least one message or memory is passed. A file of the same name is overwritten;
  // other files in dir are left alone. The memory directory is created only when there is a memory.
  ```

#### F-068 internal/profile/profile.go:337

- **分類**: 実装との不一致、重要度 低
- **問題**: 名前の中で拒否される空白が ASCII スペースだけであるかのように書かれており、同じ関数コメントの 343 行目および実装と食い違います (タブなどの制御文字にあたる空白は名前の中で拒否されます)。同じ不正確さは 378 行目 ("Unicode whitespace is kept") にもあります。
- **根拠**: internal/profile/profile.go:343 で制御文字の拒否が記載され、internal/profile/profile.go:381 の unicode.IsControl(r) がタブ (\t) 等の制御文字を拒否しています。internal/profile/profile_test.go:86-88 でも "a\tb" がエラーになることが検証されています。
- **直し方の案**:

  ```text
  337 行目:
  // Only ASCII space (U+0020) and tab are trimmed; among whitespace characters, non-control
  // Unicode whitespace (such as U+3000) stays part of the name, while ASCII space and control
  // characters (including tab inside the name) are rejected.

  378 行目:
  // control character (including tab) are rejected. Non-control Unicode whitespace is kept, because Git allows it in a
  ```

#### F-069 internal/profile/profile_test.go:62

- **分類**: 残り、重要度 低
- **問題**: コメントに「␣ is an ASCII space, □ is U+3000」という凡例が残っていますが、直後のテスト ケース (63〜74 行目) ではこれらの記号は使われていません。仕様書の表の凡例がそのまま残ったものです。
- **根拠**: internal/profile/profile_test.go:63-74 では "a" + ideo + "b"、" foo "、"a b" などの文字列が使われており、␣ や □ は含まれていません。同じ凡例が docs/ja/reference.md:890 にあります。
- **直し方の案**: // Every row of the specification table.

#### F-070 internal/tools/chat.go:281

- **分類**: 実装との不一致、重要度 低
- **問題**: この分岐のコメントは「the session was taken over」のみを挙げていますが、起床処理と並行して他呼び出しで dropDeleted (internal/tools/tools.go:410) が実行された場合など、d.presence.check は session_deleted のエラーも返します。
- **根拠**: internal/tools/presence.go:226-230,236 で、check は errJoinEnded 以外に takenOverError (ReasonTakenOver) と sessionDeletedError (ReasonSessionDeleted) の両方を返します。
- **直し方の案**: return nil, InboxOutput{}, err // the session was taken over or deleted

#### F-071 internal/tools/help.go:76

- **分類**: 実装との不一致、重要度 低
- **問題**: origin、folder、wsl_distro のいずれかを渡すと省略された origin や folder が空扱いになると説明していますが、実際には非空の wsl_distro を folder なしで渡すとエラーになります (70 行目の説明とも揺れています)。
- **根拠**: internal/tools/watercooler.go:134-136 で、非空の wsl_distro を非空の folder なしで渡すと、location を空に置換するのではなくエラー ("wsl_distro is used only to convert folder: pass folder (and origin) with it, or omit wsl_distro") を返します。
- **直し方の案**: when you pass origin or folder (pass wsl_distro only with folder), a missing origin or folder counts as empty, and a missing branch is also cleared, so pass branch too.

#### F-072 internal/tools/help.go:143

- **分類**: 実装との不一致、重要度 中
- **問題**: query 付き memory_search の先頭 3 件が利用として数えられる説明で、薄れたメモリ (include_faded: true で含まれるもの) が対象外になる点が抜けています。利用ガイドだけを読むと、include_faded: true の検索で上位 3 件の薄れたメモリも更新・復活すると誤解するおそれがあります。
- **根拠**: internal/store/memory.go:675 のコメントに「except those that have faded」とあり、internal/store/memory.go:828-830 で if m.Faded { continue } により薄れたメモリがスキップされます。
- **直し方の案**: Use. {{.MemGet}}, and the first {{.Counted}} non-faded results of a search with query, count as a use (access_count, accessed_at), at most once a day per session and memory; reading a faded memory with {{.MemGet}} always counts.

#### F-073 internal/tools/help.go:154

- **分類**: 実装との不一致、重要度 中
- **問題**: 未使用セッションの削除で消える対象を「送ったメッセージと未読メッセージ」と説明していますが、実際にはそのセッション宛ての直接メッセージ (既読・ack 済みを含み、送信者の履歴からも消えます) と、そのセッション宛てのすべての送達記録 (既読・ack 済み・期限切れを含む) も削除されます。データ保持の挙動を誤解させます。
- **根拠**: internal/store/cleanup.go:52-54,167 および internal/store/schema/baseline/0011.sql:32,89-90 で、セッション削除時は sender_session_id と to_session_id の両方に一致するメッセージ (既読・ack 済みの直接メッセージを含む) と、recipient_session_id に一致するすべての送達レコードが ON DELETE CASCADE で削除されます。
- **直し方の案**: A session not used for {{.SessionIdle}} is deleted, with the messages it sent, direct messages addressed to it, and all deliveries to it.

#### F-074 internal/tools/help.go:181

- **分類**: 実装との不一致、重要度 低
- **問題**: HTTP 401 の原因を「トークンなし、または無効なトークン」とし、対処を利用者への登録トークン確認のみとしています。実際には有効期限切れのトークンも HTTP 401 となり、クライアント側の設定確認ではなくサーバー管理者による延長や再発行が必要です。
- **根拠**: internal/server/auth.go:31,175-176 で、トークンの有効期限切れ (store.ErrTokenExpired) も HTTP 401 を返し、管理者に user expiry での延長または user rotate での再発行を依頼するよう案内しています。
- **直し方の案**: If a request is rejected with HTTP status 401 (no token, an invalid token, or an expired token), you cannot fix it: tell the user to check the registered token, or ask the server administrator to extend or rotate an expired token.

#### F-075 internal/tools/tools.go:299

- **分類**: 実装との不一致、重要度 低
- **問題**: unreadField が「すべてのツール出力 (every tool output)」に埋め込まれていると書かれていますが、セッションとして動作しないツール (watercooler_help、watercooler_info、admin_user_* の 4 ツール) の出力には埋め込まれていません。
- **根拠**: internal/tools/info.go:26 (InfoOutput) と internal/tools/admin.go:105,145,201,241 (UserListOutput、ExpiryOutput、RemoveOutput、AllowOutput) は unreadField を埋め込んでおらず、internal/tools/help.go:336 の watercooler_help も addText でテキストのみを返します。internal/tools/tools.go:485-486 の hasUnread 判定でスキップされます。
- **直し方の案**:

  ```text
  // unreadField is embedded in the output of every tool that acts as a session (all but
  // watercooler_help, watercooler_info and the admin_user tools). It carries the caller's number of
  // unread messages, the way agents notice incoming messages: an MCP server cannot interrupt an agent.
  ```

#### F-076 internal/tools/tools.go:307

- **分類**: 実装との不一致、重要度 低
- **問題**: keyField の除外対象が watercooler_help と watercooler_info だけと書かれており、管理ツール 4 つ (admin_user_list、admin_user_expiry、admin_user_remove、admin_user_allow_from) が抜けています。
- **根拠**: internal/tools/admin.go:91,138,195,234 (UserListInput、ExpiryInput、RemoveInput、AllowInput) は keyField を埋め込んでいません。また internal/tools/tools.go:92 の keyless や internal/tools/tools.go:220 の Instructions は管理ツールを例外に含めています。
- **直し方の案**:

  ```text
  // keyField is embedded in the input of every tool that takes a session_key (all but
  // watercooler_help, watercooler_info and the admin_user tools; optional for watercooler_join). It is optional in the schema: a call without it gets the error that tells
  ```

#### F-077 internal/tools/tools.go:358

- **分類**: 実装との不一致、重要度 低
- **問題**: コメントが Go SDK のバージョンを v1.9.0 と記載していますが、実際の依存バージョンは go.mod の v1.9.1 です。
- **根拠**: go.mod:7 で github.com/modelcontextprotocol/go-sdk v1.9.1 が使用されています (なお v1.9.1 でも同様の挙動が streamable.go:458 で維持されています)。
- **直し方の案**: // On the stateless HTTP handler, the Go SDK (v1.9.1) does not cancel the context of a tool call

### `cmd/` と `internal/watercoolercli`

#### F-078 cmd/agents-watercooler-mcp/admin.go:348

- **分類**: 実装との不一致、重要度 低
- **問題**: `memoryLabel` のコメントは 40 文字に切り詰めるとだけ述べており、超過時に末尾へ `"..."` を付ける処理が記載されていません。
- **根拠**: cmd/agents-watercooler-mcp/admin.go:357-359 で `if r := []rune(s); len(r) > 40 { s = string(r[:40]) + "..." }` としており、40 文字を超えた場合は末尾に `"..."` が付いて 43 文字になります。
- **直し方の案**:

  ```text
  348-349 行目に `"..."` を付けることを追記します。置換案:
  // memoryLabel names a memory in one line: its title, or the first line of its body, cut to 40
  // characters with "..." appended when longer, and with tabs replaced by spaces.
  ```

#### F-079 cmd/agents-watercooler-mcp/admin_test.go:24

- **分類**: 実装との不一致、重要度 低
- **問題**: `session` ヘルパー (24 行目) と同じファイルの `memory` ヘルパー (278 行目) のコメントには、`list` 実行時に空白でそろえた標準出力を `untable` でタブ区切りに変換して返すことが書かれておらず、コマンドの実際の出力がそのまま返るように読めます。
- **根拠**: cmd/agents-watercooler-mcp/admin_test.go:26-28 で `listed(sessionRaw, args...)` を、cmd/agents-watercooler-mcp/admin_test.go:280-282 で `listed(memoryRaw, args...)` を呼んでいます。cmd/agents-watercooler-mcp/table_test.go:31-37 の `listed` は `args[0] == "list"` のときに `untable(stdout)` を適用しており、cmd/agents-watercooler-mcp/admin_test.go:90 でもタブ区切りの見出しを検証しています。
- **直し方の案**:

  ```text
  24 行目と 278 行目に、`list` の標準出力をタブ区切りへ変換して返すことを追記します。置換案 (24 行目; 278 行目も `memory` で同様に修正):
  // session runs the session subcommand and returns its exit code, stdout (untabled to tabs
  // for list) and stderr.
  ```

#### F-080 cmd/agents-watercooler-mcp/cleanup.go:15

- **分類**: 実装との不一致、重要度 中
- **問題**: `startCleanup` のコメントにある「its transaction rolls back and is done again at the next start」は単数形のため、クリーンアップ全体が 1 つのトランザクションでロールバックされるように読めます。実際には `store.Cleanup` は 5 つのステップをそれぞれ別のトランザクションで実行するため、キャンセル時にロールバックされるのは実行中のステップだけで、前のステップのコミット済み変更は残ります。また 14 行目の「once at once」も表現が重複しています。
- **根拠**: internal/store/cleanup.go:64-65 に「Each step is its own transaction. When a step fails, Cleanup returns what the earlier steps did with the error」とあり、internal/store/cleanup.go:71,87,116,136,148 の 5 か所で個別に `s.tx` を呼び出しています。
- **直し方の案**:

  ```text
  14-17 行目を、実行中のステップのみがロールバックされ先行するコミット済みステップは維持される表現に改めます。置換案:
  // startCleanup runs the periodic cleanup of the store in the background: once immediately,
  // then every cfg.CleanupInterval, until stop is called. stop cancels a run in progress
  // (the current step's transaction rolls back while earlier committed steps stay; the
  // remaining work runs at the next start) and returns when the background work has ended,
  // so the store can be closed after it.
  ```

#### F-081 cmd/agents-watercooler-mcp/cleanup.go:40

- **分類**: 実装との不一致、重要度 低
- **問題**: `cleanupOnce` のコメントは「and the error when it failed」としており、キャンセル時にはエラーをログ出力しない例外が抜けています。
- **根拠**: cmd/agents-watercooler-mcp/cleanup.go:47-49 は `if err != nil && ctx.Err() == nil` のときだけ `log.Printf` でエラーを出力しており、コンテキストがキャンセルされた場合は出力しません。
- **直し方の案**:

  ```text
  40-41 行目にキャンセル時はログを出さないことを追記します。置換案:
  // cleanupOnce runs the cleanup and logs one line when it did something, and the error when it
  // failed unless ctx was cancelled. The line has counts only: no message bodies and no names.
  ```

#### F-082 cmd/agents-watercooler-mcp/main.go:6

- **分類**: 説明の不足、重要度 低
- **問題**: `main` パッケージのドキュメント コメントに `backup`、`connection`、`tools`、`call`、`version` のサブコマンドの説明が抜けています。
- **根拠**: cmd/agents-watercooler-mcp/main.go:57-71 の `rootGroup` は `serve`、`user`、`session`、`memory`、`message`、`export` に加えて `backupCommand(ctx)`、`watercoolercli.Commands(ctx, stdin)...` (internal/watercoolercli/cli.go:71-76 の `connection`、`tools`、`call`)、および `version` (`--version`、`-version`) を登録しています。
- **直し方の案**:

  ```text
  6-9 行目に未記載のサブコマンドの説明を追加します。置換案:
  // Users and their tokens are managed with the user subcommand (see user.go), sessions,
  // messages and memories with the session, message and memory subcommands, export writes
  // messages and memories as Markdown files (see admin.go), and backup saves a verified
  // SQLite snapshot (see backup.go). The connection, tools and call subcommands implement
  // the CLI mode for agents without MCP (see internal/watercoolercli), and version prints
  // the version. Diagnostics go to standard error.
  ```

#### F-083 cmd/agents-watercooler-mcp/main_test.go:89

- **分類**: 実装との不一致、重要度 低
- **問題**: 89 行目のコメント「A repeated canonical prefix is dropped.」が、重複プレフィックスを含まないテスト ケース (90-95 行目) の直前に置かれており、どの入力が重複除去を試しているのか分かりにくくなっています。
- **根拠**: cmd/agents-watercooler-mcp/main_test.go:90-95 の入力は `fd00::/8`、`10.0.0.0/8`、`FD00::1` で期待値は 3 要素すべて (`fd00::/8`、`10.0.0.0/8`、`fd00::1/128`) であり、重複はありません。重複除去を検証しているのは直前の cmd/agents-watercooler-mcp/main_test.go:82-88 (`::ffff:192.168.10.5` と `192.168.10.5`) です。
- **直し方の案**:

  ```text
  重複除去の説明は 82 行目の前へ移すか、89 行目は挿入順と別プレフィックスの保持のみを説明するコメントに改めます。置換案 (89 行目):
  	// Insertion order is kept (a distinct host prefix in the same range is not dropped).
  ```

#### F-084 cmd/agents-watercooler-mcp/table.go:79

- **分類**: 冗長、重要度 低
- **問題**: `orDash` のコメントがコードの内容をそのまま言い換えているだけで、理由・制約・契約を補足していません。
- **根拠**: cmd/agents-watercooler-mcp/table.go:80-85 は `if s == "" { return "-" }; return s` のみで構成されており、`orDash` という関数名とコードから挙動がそのまま分かります。空セルを `"-"` にする理由も同ファイルの `table` 型コメントに記載済みです。
- **直し方の案**: 非公開の自明なヘルパーなので、コメントを削除します。置換案: (行を削除)

#### F-085 cmd/agents-watercooler-mcp/user.go:77

- **分類**: 実装との不一致、重要度 中
- **問題**: `d < time.Second` を拒否する理由として「有効期限はミリ秒で保存されるため、これより短いと発行時点で期限切れになる」と説明されていますが、`500ms` のような 1 ミリ秒以上 1 秒未満の値はミリ秒精度でも発行時点で期限切れにはなりません。発行時点で期限切れになり得るのは 1 ミリ秒未満の値だけです。
- **根拠**: cmd/agents-watercooler-mcp/user.go:79 で `d < time.Second` を拒否し、cmd/agents-watercooler-mcp/user.go:88-93 は `now.Add(f.d)` を返します。有効期限を保存する internal/store/users.go:83-88 の `nullMillis` と判定する internal/store/users.go:78-80 の `expired` はいずれもミリ秒単位 (`millis(now) >= expiresAt.Int64`) です。cmd/agents-watercooler-mcp/user_expiry_test.go:95 では `500ms` を拒否対象としてテストしています。
- **直し方の案**:

  ```text
  77-78 行目のコメントを実際の精度制約と秒単位表示 (RFC 3339) に合わせた説明へ修正します。置換案:
  	// Reject durations under 1s (expiry is displayed in whole seconds as RFC 3339, and a
  	// duration under 1ms could be expired when issued because expiry is stored in milliseconds).
  ```

#### F-086 cmd/agents-watercooler-mcp/user.go:113

- **分類**: 実装との不一致、重要度 中
- **問題**: `runUser` は `user` の全 7 サブコマンドを実行しますが、コメントは「Tokens are written to stdout only, everything else to stderr.」としており、`list`・`role`・`allow-from`・`expiry`・`remove` (`--yes` 指定時) が通常結果を標準出力へ書いている実装と矛盾します。
- **根拠**: cmd/agents-watercooler-mcp/user.go:192-207 から呼ばれる `userList` (cmd/agents-watercooler-mcp/user.go:319-333)、`userRole` (cmd/agents-watercooler-mcp/user.go:276)、`userAllowFrom` (cmd/agents-watercooler-mcp/user.go:292)、`userExpiry` (cmd/agents-watercooler-mcp/user.go:264,266)、`userRemove` (cmd/agents-watercooler-mcp/user.go:348) はいずれも `stdout` に出力します。トークン以外を `stderr` に出すのは `userAdd` (cmd/agents-watercooler-mcp/user.go:235-237) と `userRotate` (cmd/agents-watercooler-mcp/user.go:249-252) のみです。
- **直し方の案**:

  ```text
  113-114 行目を、`add` と `rotate` だけがトークンを標準出力・案内を標準エラーへ書くことと、他のコマンドは通常結果を標準出力へ書くことが分かる記述に改めます。置換案:
  // runUser runs one command of the user subcommand and returns the exit code. For add and
  // rotate, only the token is written to stdout and guidance goes to stderr; the other commands
  // write their results to stdout and errors to stderr.
  ```

#### F-087 cmd/agents-watercooler-mcp/user_test.go:23

- **分類**: 実装との不一致、重要度 低
- **問題**: `user` ヘルパー (23 行目) のコメントに `list` の標準出力をタブ区切りへ変換することが書かれていません。同じファイルの 92 行目のコメント `// list: tab-separated, without tokens or hashes.` も、実際の `user list` コマンドの出力形式がタブ区切りであるかのように読めますが、実際にはテスト ヘルパーが `untable` した結果です。
- **根拠**: cmd/agents-watercooler-mcp/user_test.go:24-28 で `listed(userRaw, args...)` を呼んでおり、cmd/agents-watercooler-mcp/table_test.go:31-37 の `listed` が `list` 時に `untable(stdout)` を実行します。実際の `userList` (cmd/agents-watercooler-mcp/user.go:319-333) は `newTable(stdout)` で空白整列した列を出力します。
- **直し方の案**:

  ```text
  23 行目と 92 行目のコメントに、`user` ヘルパーによるタブ区切り変換後の出力であることを明記します。置換案 (23 行目):
  // user runs the user subcommand and returns its exit code, stdout (untabled to tabs for
  // list) and stderr.
  (92 行目の置換案: `// list (untabled by the user helper): tab-separated, without tokens or hashes.`)
  ```

#### F-088 internal/watercoolercli/cli.go:3

- **分類**: 実装との不一致、重要度 低
- **問題**: パッケージ コメントの「Every command reads the registration, sends its MCP requests straight to the server and exits」は `tools` と `call` には当てはまりますが、`connection add` (登録を読み込むのではなく新規作成) や `connection remove`・`status`・`list` (MCP 要求を送らない) には当てはまりません。
- **根拠**: internal/watercoolercli/cli.go:225-272 の `registration` (`connection remove`、`status`、`list`) は MCP 要求を送らず、internal/watercoolercli/cli.go:285-355 の `add` は既存登録がないことを確認してプローブした後に登録を新規保存します。
- **直し方の案**:

  ```text
  3-4 行目の主語を `tools` と `call` に限定します。置換案:
  // an agent calls its tools from a shell (tools, call). Each tools or call command reads the
  // registration, sends its MCP requests straight to the server and exits; there is no
  // background process.
  ```

#### F-089 internal/watercoolercli/cli.go:86

- **分類**: 実装との不一致、重要度 低
- **問題**: `guide` のコメントが `watercooler_help` は「except for the session key, which the CLI handles」とだけ書いており、同じ定数 `guide` 内で案内している自動プロフィール収集や `--as`・`KEY=VALUE` などの違いを見落としています。
- **根拠**: internal/watercoolercli/cli.go:107-109 で、CLI 側の `guide` 本文自体が `watercooler_join` のプロフィール収集を自動で行うため利用ガイドのコマンドを手動実行しないよう指示しており、違いは `session_key` のみではありません。
- **直し方の案**:

  ```text
  86-87 行目を、セッション鍵だけでなくプロフィール収集などの CLI 固有の差分があることが分かる記述に改めます。置換案:
  // the server's guide (watercooler_help), which is written for MCP and applies except for the
  // CLI differences noted here (such as handling session_key and collecting the join profile).
  ```

#### F-090 internal/watercoolercli/cli.go:146

- **分類**: 実装との不一致、重要度 低
- **問題**: `cli` 型のコメントが、存在しない識別子 `redact` を指しています。また、実際には `c.Parse` には生の `c.out` / `c.err` が渡されています (秘匿値登録前のため動作上は問題ありません)。
- **根拠**: internal/watercoolercli/cli.go:162-167 に `func (c *cli) write(w io.Writer, text string)`、internal/watercoolercli/cli.go:184-192 に `type redactor struct` が定義されており、`redact` という名前の関数・メソッド・型はパッケージ内にありません。なお `c.Parse` (internal/watercoolercli/cli.go:230,290,372) には生の `c.out`/`c.err` を渡していますが、`c.hide` 呼び出し前のため秘匿値の漏えいは起きません。
- **直し方の案**:

  ```text
  146-148 行目の `redact` を `write` (および `redactor`) に修正し、適用範囲を正確に記述します。置換案:
  // cli runs one command. Every text it writes after secrets are registered goes through write
  // (directly or via redactor), which replaces the token and the session keys it handled: they
  // must never reach the output, even inside a message of the server.
  ```

#### F-091 internal/watercoolercli/cli.go:199

- **分類**: 実装との不一致、重要度 低
- **問題**: `registrationView` のコメントは `status` と `list` のみを挙げていますが、`connection add` でも出力に使われています。
- **根拠**: internal/watercoolercli/cli.go:351-355 の `add` が `view(reg)` の結果を `c.json(v)` で出力しています。
- **直し方の案**:

  ```text
  199-200 行目に `add` を追加します。置換案:
  // registrationView is a registration as add, status and list print it: without the token and
  // the session keys.
  ```

#### F-092 internal/watercoolercli/profile_test.go:12

- **分類**: 実装との不一致、重要度 中
- **問題**: `TestCollectProfileTrimsValues` のコメントが偽コマンドを「`PATH` の先頭に置く (at the front of PATH)」と説明していますが、実装は `PATH` 全体を `dir` のみで置き換えています。元の `PATH` も有効だと誤解した保守者が別のシステム コマンド呼び出しを追加すると、原因調査に時間を要します。
- **根拠**: internal/watercoolercli/profile_test.go:89-90 に `// This directory is the whole PATH, so collectProfile cannot run the real git.` とあり、`t.Setenv("PATH", dir)` で `PATH` 全体を `dir` に置き換えています。
- **直し方の案**:

  ```text
  12 行目を `PATH` 全体の置き換えに合わせて修正します。置換案:
  // as given. POSIX replaces PATH with a directory containing fake id, uname, and git. Linux also
  ```

### スクリプト、ワークフロー、設定

#### F-093 .agents/skills/agents-watercooler-connect/scripts/probe.sh:7

- **分類**: 実装との不一致、重要度 中
- **問題**: サーバーがtools/listで返すツールは15個ではなく19個(管理用ツール4個を含む)です。この行は「全15個のツールが一覧されることを確認する」と読め、実際の一覧数および検査範囲と一致しません。また6行目の出力フィールド列挙にも101行目で検査しているskippedが抜けています。
- **根拠**: internal/tools/catalog_test.go:11-13に19個のツール名が列挙されており、internal/tools/admin.go:16-17,31-33で管理用ツール4個(admin_user_list、admin_user_expiry、admin_user_remove、admin_user_allow_from)も全呼び出し元に一覧されます。.agents/skills/agents-watercooler-connect/scripts/probe.sh:84-85は15個のみを検査し、101行目ではskippedも検査しています。
- **直し方の案**: 6-7行目を「outputs of scopes and addresses (scopes, address, scope_id, reply_to, from_user, skipped). It checks / that fifteen of the nineteen tools are listed (the four admin_user_* tools are not checked), including chat_ack, chat_status, chat_history, chat_room and」のように修正してください。

#### F-094 .agents/skills/agents-watercooler-connect/scripts/probe.sh:40

- **分類**: 実装との不一致、重要度 低
- **問題**: 42行目の下限チェック自体は3以上ですが、後続のtools/list検査がスキーマ5や10で追加された機能(メモリ、chat_room)を要求するため、「この版のスクリプトが期待するのはスキーマ3以降」という説明は誤解を招きます。
- **根拠**: internal/store/schema/0003_users.sql:1はスキーマ3、internal/store/schema/0004_sender_snapshot.sql:1は4、internal/store/schema/0005_memory.sql:1は5(メモリ)、internal/store/schema/0010_room_members.sql:1は10(chat_room)、internal/store/schema/0011_user_roles.sql:1は11です。.agents/skills/agents-watercooler-connect/scripts/probe.sh:42は-ge 3を確認し、84-85行目でchat_roomとmemory_*の存在を必須としています。
- **直し方の案**: 40行目を「# Require at least schema version 3 (users, scopes with ids); tools/list below checks later features (memory, chat_room).」に置き換えてください。

#### F-095 .agents/skills/agents-watercooler-connect/scripts/chat-probe.sh:117

- **分類**: 実装との不一致、重要度 中
- **問題**: 2点の食い違いがあります。1点目は、watercooler_joinがsession_keyを取らない(none)と書いていますが、実際には省略可能なsession_keyを受け付けます。2点目は、session_keyを取らない管理用ツール4個(admin_user_list、admin_user_expiry、admin_user_remove、admin_user_allow_from)が列挙から抜けています。同じ列挙漏れが214行目(# Tools other than watercooler_join, watercooler_help and watercooler_info need the session_key of a join:)にもあります。
- **根拠**: internal/tools/watercooler.go:63-64でJoinInputがkeyField(session_key)を埋め込んでおり、39-41行目で渡す用途を説明しています。internal/tools/tools.go:93-95,393およびinternal/tools/admin.go:17-18,31-33で、watercooler_help、watercooler_info、およびAdminTools()の4ツールがkeylessと定義されています。
- **直し方の案**: 117行目を「# except for watercooler_join (optional session_key) and keyless tools (watercooler_help, watercooler_info and admin_user_*).」に、214行目を「# Tools other than watercooler_join, watercooler_help, watercooler_info and admin_user_* need the session_key of a join: a call」に置き換えてください。

#### F-096 .gitignore:25

- **分類**: 実装との不一致、重要度 低
- **問題**: 「# Local prompts」の見出しの下に27行目(/scripts/operations/site.json)と28行目(/scripts/operations/deployment.json)が並んでいますが、これらはプロンプトではなく運用配置用のローカル設定ファイルと配置台帳です。
- **根拠**: scripts/operations/settings.py:43がsite.jsonをサイト設定として読み込み、scripts/operations/deploy.py:98,118,204とdocs/ja/deployment.md:84がsite.jsonとdeployment.jsonを配置設定および配置台帳として扱っています。
- **直し方の案**: 27-28行目の直前に別の見出し「# Local deployment configuration」を追加して分けてください。

#### F-097 scripts/interactive/harness/agents.py:6

- **分類**: 実装との不一致、重要度 中
- **問題**: 「OSによって値が異なる場合、Definitionはシステムごとに1つの値を持つ」と記載されていますが、実際のDefinitionにOS別のフィールドやマップは存在しません。OSごとの違い(許可画面の見出しや選択記号など)は同一フィールドに全候補を並べています。
- **根拠**: scripts/interactive/harness/agents.py:62-110のDefinitionにはOSごとの値を保持するフィールドがありません。209-210行目のclaudeはBash commandとPowerShell commandを、271行目のgrokは(●)と(•)を同じapprovalsリストに並べています。
- **直し方の案**: 5-6行目を「Where a value differs between operating systems (such as approval prompt headings or markers), the definition lists all variants in the same field.」に置き換えてください。

#### F-098 scripts/interactive/harness/agents.py:487

- **分類**: 実装との不一致、重要度 中
- **問題**: Agent.askのdocstringは、done文字列が「完了の語(word)の後」に出ることだけを条件としていますが、実装(_finished)は指示自身の行(小文字トークンの後、完了の語より前)にdone文字列が出た場合も完了と判定します。
- **根拠**: scripts/interactive/harness/agents.py:527-549の_finishedは、wordの後にdone文字列があるか確認した後、547-549行目でtoken = word[len("IVDONE"):].lower()の後にdone文字列がある場合もTrueを返します。docs/ja/interactive-verification.md:70にも両方の条件が記載されています。
- **直し方の案**: 486-488行目を「an instruction is finished (done), one of them must also have appeared in the output after the word, or after the instruction's own line (its lower-case token): a line of an earlier instruction that is still on the screen does not count.」に置き換えてください。

#### F-099 scripts/interactive/harness/kiro.py:23

- **分類**: 記録への参照、重要度 低
- **問題**: 「the verification design」が指す文書や記録をコードおよび現行ドキュメントから解決できません。
- **根拠**: docs/ja/interactive-verification.md:55にkiro.pyの概要があるだけでSHELL_COMMANDSの一覧はなく、由来は過去記録docs/prompts/past/261129-wsl-backlog-design.md:44です。
- **直し方の案**: 23行目を「# Keep shell permissions to the fixed allowlist of commands needed by interactive verification scenarios. In particular,」に置き換えてください。

#### F-100 scripts/interactive/harness/report.py:1

- **分類**: 実装との不一致、重要度 低
- **問題**: モジュールdocstringは「シナリオとCLIごとに1つのJSONファイル」と述べていますが、trialが2以上では試行ごとに別ファイルへ保存・集計されます。
- **根拠**: scripts/interactive/harness/report.py:26-31のResult.folderはself.trial > 1のときtrial-{self.trial}サブディレクトリを作成し、40-44行目のsummaryも*/*/result.jsonと*/*/trial-*/result.jsonの両方を読み込みます。
- **直し方の案**: 1行目を「"""Results of the scenarios, as one JSON file per scenario, CLI and trial."""」に置き換えてください。

#### F-101 scripts/interactive/harness/scenarios/common.py:179

- **分類**: 実装との不一致、重要度 低
- **問題**: diagnosticsのdocstringで、参加に結び付かないツール呼び出し(r.join is None)の例示から管理用ツール4個(admin_user_*)と失敗したwatercooler_joinが漏れています。
- **根拠**: internal/tools/tools.go:93-95,393とinternal/tools/admin.go:16-18,31-33で管理用ツール4個は参加なしで呼び出されます。またinternal/tools/watercooler.go:220のd.setJoinはJoinSession成功後のみ呼ばれるため、失敗したwatercooler_joinもr.joinがNoneになります。
- **直し方の案**: 179-180行目を「called in each join (by join number), and the tools called without a live join (watercooler_help, watercooler_info, admin_user_*, failed watercooler_join calls, and calls whose session_key was missing or not valid).」に置き換えてください。

#### F-102 scripts/interactive/harness/scenarios/guidance.py:48

- **分類**: 経緯の記述、重要度 低
- **問題**: 過去のサーバーでは構造化結果にガイドが入っていたという履歴的表現で説明しており、現在の「watercooler_helpはテキストのみを返す」という仕様だけを読めば足りる箇所に不要な過去情報が残っています。
- **根拠**: internal/tools/help.go:349-354のwatercoolerHelpは常にテキストのみを返し、構造化結果(structuredContent)を持ちません。
- **直し方の案**: 47-48行目を「# Taken from the text of the result: watercooler_help returns text only, with no structured result.」に置き換えてください。

#### F-103 scripts/interactive/harness/terminal.py:3

- **分類**: 実装との不一致、重要度 低
- **問題**: 「実行OSを知っている唯一のモジュール」と述べていますが、agents.pyとscenarios/common.pyもOS判定を行っています。また5行目の説明は、実装モジュールが提供する4つのモジュールレベル関数に触れていません。
- **根拠**: scripts/interactive/harness/agents.py:55がos.name == "posix"、scripts/interactive/harness/scenarios/common.py:205,234がplatform.system()・platform.release()・os.name != "nt"を参照しています。またscripts/interactive/harness/terminal_posix.py:71-88とscripts/interactive/harness/terminal_windows.py:76-92はTerminalの5メソッドに加えてnew_terminal、new_process_group、interrupt_process、kill_treeを提供しています。
- **直し方の案**: 3-6行目を「This module selects the terminal and process-control implementation for the current operating system (terminal_posix on POSIX systems including Linux and WSL, terminal_windows on Windows). The implementations provide the five primitives of Terminal and the process helpers (new_terminal, new_process_group, interrupt_process, kill_tree); everything else (collecting output, waiting for text, typing, stopping) is shared here.」に置き換えてください。

#### F-104 scripts/interactive/harness/terminal.py:288

- **分類**: 実装との不一致、重要度 低
- **問題**: WindowsではCTRL_BREAK_EVENTが新しいプロセス グループ全体(子プロセスを含む)に届くため、「the process alone」はterminal_windows.pyの説明と食い違い、単一プロセスのみに届くと誤読されるおそれがあります。
- **根拠**: scripts/interactive/harness/terminal_windows.py:80-86はCREATE_NEW_PROCESS_GROUPを返し、コメントで「CTRL_BREAK_EVENT reaches only a process group of its own」と説明しています。
- **直し方の案**: 288行目を「"""Keyword arguments of subprocess.Popen that isolate the child (and on Windows its process group) for interrupt_process."""」に置き換えてください。

#### F-105 scripts/interactive/verify.py:8

- **分類**: 実装との不一致、重要度 低
- **問題**: --helpにも表示されるモジュールdocstringのverify.py run書式(7-8行目)から、--test-serverと--listenが抜けています。
- **根拠**: scripts/interactive/verify.py:279で--test-server、283行目で--listenがrunサブコマンドに定義されています。docs/ja/interactive-verification.md:129,132にも両オプションの記載があります。
- **直し方の案**: 7-8行目を「verify.py run --server PATH [--test-server PATH] [--agents claude,codex] [--scenarios 1,2] [--trial N] [--listen ADDR] [--out DIR] [--model NAME=MODEL] [--stack-after SECONDS]」に置き換えてください。

#### F-106 scripts/interactive/verify.py:12

- **分類**: 実装との不一致、重要度 低
- **問題**: --modelの説明が「対話画面でモデルを受け取るCLIのモデルを選択する」となっており、シナリオ6の非対話(1回限り)の実行にも適用される点が読み取れません。
- **根拠**: scripts/interactive/harness/scenarios/unauthorized.py:61が_one_shot内でd.model_args(ctx.model)を適用しています。docs/ja/interactive-verification.md:186にも「対話の画面とシナリオ 6 の 1 回の実行で、起動の引数に付けます」と記載されています。
- **直し方の案**: 12-13行目を「--model NAME=MODEL (repeatable) selects the model of a CLI that takes one (agy, and Kiro CLI through the option it already has), for both interactive runs and scenario 6, and records it as selected_model.」に置き換えてください。

#### F-107 scripts/interactive/verify.py:20

- **分類**: 実装との不一致、重要度 中
- **問題**: 「各CLIをagents-watercooler名で登録・解除し、同名が登録済みならスキップする」と書いていますが、Kiro CLIはグローバル登録の確認・登録・解除を行わず、フォルダーごとの専用agent設定を使います。利用者がグローバル登録の有無や変更を誤解するおそれがあります。
- **根拠**: scripts/interactive/verify.py:155,160,220,223でlocal_setup(scripts/interactive/harness/agents.py:299でKiro CLIのみTrue)の場合は_registered、register、unregisterをすべてスキップしています。
- **直し方の案**: 19-22行目の「Each CLI」を「Each CLI except Kiro CLI (which uses a per-folder agent configuration)」に置き換えてください。

#### F-108 scripts/operations/network.ps1:1

- **分類**: 説明の不足、重要度 中
- **問題**: スクリプトの目的・各Action(Check/Apply/Remove/Audit)の契約・終了コード(0は適合または完了、10は規則欠落・不一致、例外終了はポリシー・重複・アダプター異常)、および17-18行目のFirewall COM API定数($profile 1,2,4=Domain/Private/Public、DefaultInboundAction 0=Block)と29行目のプロトコル番号(6=TCP、256=Any)に説明がありません。保守担当者がexit 10をexit 1やthrowに変えるとintegration.pyの判定が壊れ、セキュリティ検査条件も誤読するおそれがあります。
- **根拠**: scripts/operations/integration.py:113-116がproc.returncode in (0, 10)を検査し、0のときのみ規則一致と判定します。scripts/operations/network.ps1:17-18,29,44,52には終了コード10やCOM APIの数値定数(1,2,4、DefaultInboundAction 0、Protocol 6/256)の説明がありません。
- **直し方の案**: 先頭に目的・アクション・終了コード契約のコメント(例:「# Manage and audit the inbound Windows Firewall rule for WSL NAT traffic. / # Exit codes: 0 = compliant or completed, 10 = rule missing or drifted (Check), terminating error = policy/overlap/adapter error.」)を追加し、18行目直前に「# Profiles: 1=Domain, 2=Private, 4=Public; DefaultInboundAction 0 = Block.」、29行目直前に「# Protocol numbers: 6=TCP, 256=Any.」を追加してください。

#### F-109 scripts/operations/tasks.ps1:1

- **分類**: 説明の不足、重要度 中
- **問題**: スクリプトの目的・各Action(Install/Remove/Check/Plan)およびTask Scheduler COM APIの数値定数(GetTasks(1)、LogonType=3、RunLevel=0、Actions.Create(0)、MultipleInstances=2、Triggers.Create(9)/(2)、RegisterTaskDefinition第3引数2・第6引数3)に説明がありません。特にMultipleInstances=2(IgnoreNew)はwc.pyの多重起動防止の前提であり、RunLevel=0(非昇格LUA)とLogonType=3(対話トークン)はセキュリティ上の制約であるため、説明がないと保守時に誤読するおそれがあります。
- **根拠**: scripts/operations/tasks.ps1:12,24-26,31,39,42,48に数値定数が説明なしで使われており、scripts/operations/wc.py:328が「# The task ignores this request while its previous instance still runs.」としてMultipleInstances=2に依存しています。
- **直し方の案**: 先頭に目的・アクションのコメント(例:「# Manage the Watercooler-Production and Watercooler-Daily scheduled tasks.」)を追加し、各定数に意味を示すコメント(例:「# GetTasks(1): include hidden; LogonType=3: InteractiveToken; RunLevel=0: LUA (non-elevated); Actions.Create(0): Exec; MultipleInstances=2: IgnoreNew; Triggers: 9=Logon, 2=Daily; RegisterTaskDefinition flags=2: Create, logonType=3.」)を追加してください。

### `reference.md` (日英)

#### F-110 docs/ja/reference.md:207

- **分類**: 実装との不一致、重要度 中
- **問題**: `user remove` (および 720 行目の `admin_user_remove`) の削除対象が「そのセッションが送信または受信したメッセージ」と記載されており、他ユーザーがルームに投稿し、対象ユーザーのセッションが受信したメッセージ本体も削除されるように読めます。実際には、ルームメッセージ本体は残り、対象セッションへの送達記録のみ削除されます。
- **根拠**: internal/store/cleanup.go:167 の countSessionData は `msgs AS (SELECT id FROM messages WHERE sender_session_id IN own OR to_session_id IN own)` として送信メッセージと直接宛てメッセージのみを選択しており、他ユーザーが投稿したルームメッセージ (`to_session_id` が NULL) は削除しません。internal/store/users.go:382 および 421 も同じ基準で件数集計・削除し、internal/store/users.go:46 のコメントも `messages sent by the user's sessions or addressed to one of them` となっています。internal/store/schema/baseline/0011.sql:32 によりルームメッセージに対する対象セッションの送達記録 (`deliveries`) のみ CASCADE 削除されます。
- **直し方の案**: 207 行目と 720 行目の「そのセッションが送信または受信したメッセージ」を「そのセッションが送ったメッセージ、そのセッション宛ての直接のメッセージ (他ユーザーが送ったルームのメッセージは残り、そのセッションへの送達の記録だけを削除します)」に修正してください。

#### F-111 docs/ja/reference.md:108

- **分類**: 説明の不足、重要度 低
- **問題**: `--db` オプションの説明 (および 91 行目の終了コード 2 の例) に、`?` を含むパスの拒否しか書かれておらず、空文字列を指定した場合も終了コード 2 で拒否されることが抜けています。
- **根拠**: internal/config/config.go:215-221 の `CheckDBPath` は空文字 (`path == ""`) と `'?'` の両方に対してエラーを返し、cmd/agents-watercooler-mcp/usage_test.go:101 でも `{"message", "list", "--db", ""}` が終了コード 2 (`--db must not be empty`) になることを検証しています。同文書の `backup` 節 (325 行目) では空値が終了コード 2 である旨が明記されています。
- **直し方の案**: 108 行目を ``| `--db` | パス | `watercooler.db` | SQLite のデータベース ファイル。なければ作成します。空文字列と、`?` を含むパスは指定できません。 |`` に、91 行目の例に「空または `?` を含む `--db` のパス」と追記してください。

#### F-112 docs/ja/reference.md:230

- **分類**: 不明瞭、重要度 低
- **問題**: `alm_` という接頭辞が何の略・由来なのか文書内のどこにも定義されていません (1762 行目にも同じ記載があります)。現在の仕様だけを読む読者には唐突に見えます。
- **根拠**: docs/ja/reference.md 内に `alm_` の説明はなく、internal/auth/auth.go:21 のコメントに `// A value that starts with the previous prefix (alm_) has the same length but is malformed` とあるのみで、本文から何を指す接頭辞か読み取れません。また AGENTS.md は置き換えられた過去の仕様の記述を文書に含めない方針です。
- **直し方の案**: 230 行目と 1762 行目の `(`alm_` で始まるものを含む)` を削除するか、互換性案内として残す必要があるなら「旧版のトークン」などの簡潔な説明を補ってください。

#### F-113 docs/ja/reference.md:308

- **分類**: 日英の差、重要度 低
- **問題**: 「SHA-256 のハッシュ値の先頭 8 桁」とあり、英語版 (および実装) が示す「16 進数」の指定が抜けています。
- **根拠**: docs/en/reference.md:280 は `first 8 hex digits of the original value's SHA-256 hash` と 16 進数であることを明記しています。実装の internal/export/export.go:71 も `hex.EncodeToString(sum[:])[:8]` で 16 進 8 桁を付加します。
- **直し方の案**: 「元の値の SHA-256 のハッシュ値の先頭 8 桁 (16 進数) を」のように修正してください。

#### F-114 docs/ja/reference.md:613

- **分類**: 説明の不足、重要度 低
- **問題**: `watercooler_help` の本文に設定から埋め込まれる期間オプションの一覧に、`--connection-idle` が抜けています。
- **根拠**: internal/tools/help.go:173 および 320 は `Idle: period(cfg.ConnectionIdle)` を `Session key` 節の本文に埋め込んでいます (`{{if .Idle}}, or it was unused for {{.Idle}}{{end}}`)。
- **直し方の案**: 「期限切れと削除の期間 (`--expire-after`、`--retain-for`、`--session-idle` の値)、参加を終えるまでの時間 (`--connection-idle` の値)、」のように `--connection-idle` を追記してください。

#### F-115 docs/ja/reference.md:875

- **分類**: 説明の不足、重要度 低
- **問題**: `folder` 正規化の箇条書き (875-876 行目) および `watercooler_join` のエラー一覧 (1075-1076 行目) に、`wsl_distro` に `/`・`\`・`.`・`..` を渡した場合のエラーおよび不完全な UNC パス (`\\server` など) のエラーが記載されていません。また 1075-1076 行目のエラー一覧には 877 行目で述べている `origin`・`folder`・`wsl_distro` の 1024 文字上限超過のエラーも記載されていません。
- **根拠**: internal/profile/profile.go:242 は `wsl_distro` が `/`、`\`、`.`、`..` を含む/等しい場合に `wsl_distro %q is not a distribution name` エラーを返します。internal/profile/profile.go:277 は `\\server` のような不完全な UNC パスに `not a complete UNC path` エラーを返します。internal/tools/watercooler.go:22 および 138-139 は `origin`、`folder`、`wsl_distro` の各 1024 文字超過エラーを返します。
- **直し方の案**: 875-876 行目に不完全な UNC パスと不正な `wsl_distro` (`/`, `\`, `.`, `..`) がエラーになる旨を追記し、1075-1076 行目のエラー一覧にも同条件および `origin`・`folder`・`wsl_distro` の 1024 文字超過を追加してください。

#### F-116 docs/ja/reference.md:1196

- **分類**: 実装との不一致、重要度 中
- **問題**: `chat_room` の `leave` について「参加していない場合も成功します。`watercooler` の場合はエラーにします。」とだけあり、1227 行目のエラー一覧でも `` `join` で、その名前のルームがない。 `` しか書かれていません。実際には、存在しないルームに対する `leave` もエラーになるため、読者が成功すると誤解するおそれがあります。
- **根拠**: internal/store/rooms.go:194-204 の `LeaveRoom` は `findRoom` が `false` を返したとき `ErrNoSuchRoom` を返し、internal/tools/room.go:110-111 がこれを `noRoomError(room, scope)` (`create` と `list` を案内するエラー文) に変換します。
- **直し方の案**: 1196 行目を ``| `leave` | 呼び出し元の参加の記録を削除します。参加していない場合も成功します。ルームがない場合と、`watercooler` の場合はエラーにします。 |`` とし、1227 行目を ``- `join` または `leave` で、その名前のルームがない。エラー文は、`create` での作成と、`list` での一覧を案内します。`` に修正してください。

#### F-117 docs/ja/reference.md:1612

- **分類**: 日英の差、重要度 低
- **問題**: セッション削除で消えるメッセージが「そのセッション宛てのメッセージ」とだけ書かれており、英語版 (1425 行目: `direct messages addressed to it`) と異なり、ルームメッセージ本体まで消えるかのように読めます (267 行目の `session remove` も同様です)。
- **根拠**: docs/en/reference.md:1425 は `direct messages addressed to it` と限定していますが、docs/ja/reference.md:1612 (および 267 行目の `session remove`) は「直接の」を省いています。internal/store/cleanup.go:167 では `to_session_id IN own` のみが削除対象であり、ルームメッセージ本体は削除されません。
- **直し方の案**: 1612 行目 (および 267 行目) の「そのセッション宛てのメッセージ」を「そのセッション宛ての直接のメッセージ」に修正してください。

#### F-118 docs/ja/reference.md:1777

- **分類**: 矛盾、重要度 低
- **問題**: macOS の実行ファイルについて「ビルドだけを行います」と記載していますが、同じ文書の `検証済みの範囲` (1738 行目、1755 行目) では CI (`macos-latest`) での自動テストの実行を記載しており表現が矛盾します。また、同様にクロス ビルドのみの `linux-arm64` がこの制限から抜けています。
- **根拠**: Makefile:6 は `TARGETS := linux-amd64 linux-arm64 windows-amd64 windows-arm64 darwin-amd64 darwin-arm64` を定義し、docs/ja/user-guide.md:822 は `linux-arm64` を「クロス ビルドだけを確かめています」と記載しています。また .github/workflows/ci.yml:18,33 は `macos-latest` で `go test -count=1 ./...` を実行しており、docs/ja/reference.md:1738 および 1755 もそれを明記しています。
- **直し方の案**: ``- `linux-arm64`、`windows-arm64`、`darwin-amd64`、`darwin-arm64` のクロス ビルドした実行ファイルは、ビルドだけを行い、実機での動作は保証しません (macOS は CI の `macos-latest` での自動テストのみ実行します)。`` のように修正してください。

#### F-119 docs/ja/reference.md:1787

- **分類**: 矛盾、重要度 低
- **問題**: Windows の Kiro CLI が名前のみの指示で「プロフィールなしで参加することがあります」と記述し、参照先を `(利用ガイドの「プロフィール」)` (リンクなし) としていますが、利用ガイドの該当箇所および検証済みの範囲の現在の説明文での確認結果と食い違っています。
- **根拠**: docs/ja/user-guide.md:216-217 は「説明文は、最初の参加の前にプロフィールを調べるよう求めているため、確認した範囲では、Kiro CLI はリポジトリ、ブランチ、マシンを申告します」と記述し、docs/ja/user-guide.md:904 も現在の `watercooler_join` の説明文で WSL 2・Windows 11 ともに 3 回中 3 回、リポジトリ・ブランチ・マシン・OS のユーザー名を申告したと記録しています。internal/tools/watercooler.go:42 でも説明文がプロフィール収集を求めています。
- **直し方の案**: docs/ja/user-guide.md:216-218 の説明に合わせて記述を整合させ、`(利用ガイドの「プロフィール」)` を `[利用ガイドの「プロフィール」](user-guide.md#プロフィール)` のようにリンク化してください。

#### F-120 docs/en/reference.md:189

- **分類**: 実装との不一致、重要度 中
- **問題**: `user remove` (および 613 行目の `admin_user_remove`) が `messages sent or received by those sessions` を削除すると記載しており、他ユーザーのルーム投稿を受信していた場合にそのメッセージ本体まで削除されるように読めます。実際には直接宛て (`to_session_id`) のメッセージのみ削除され、ルームメッセージ本体は残ります (`Expiry and Deletion` の 1425 行目では `direct messages addressed to it` と正確に記載されています)。
- **根拠**: internal/store/cleanup.go:167 の `countSessionData` は `WHERE sender_session_id IN own OR to_session_id IN own` で対象メッセージを選択しており、他ユーザーのルームメッセージ (`to_session_id` が NULL) は削除しません。internal/store/users.go:382 および 421 も同じ基準を使用し、internal/store/schema/baseline/0011.sql:32 によりルームメッセージに対する送達記録のみ CASCADE 削除されます。
- **直し方の案**: 189 行目および 613 行目の `messages sent or received by those sessions` を `messages sent by or directly addressed to those sessions (room messages sent by other sessions are kept; only their delivery records to those sessions are removed)` に修正してください。

#### F-121 docs/en/reference.md:99

- **分類**: 説明の不足、重要度 低
- **問題**: `--db` オプションの説明 (および 82 行目の終了コード 2 の例) に空文字列の拒否が記載されておらず、`?` を含むパスの禁止しか書かれていません。
- **根拠**: internal/config/config.go:215-221 の `CheckDBPath` は空文字と `'?'` の両方を拒否し、cmd/agents-watercooler-mcp/usage_test.go:101 が `--db ""` での終了コード 2 をテストしています。同文書の `Database Backup` 節 (296 行目) では空値が明記されています。
- **直し方の案**: 99 行目を ``| `--db` | Path | `watercooler.db` | SQLite database file. Created if missing. Empty strings and paths containing `?` are not allowed. |`` とし、82 行目の例も `an empty `--db` path or one containing `?`` のように更新してください。

#### F-122 docs/en/reference.md:209

- **分類**: 不明瞭、重要度 低
- **問題**: `alm_` が何の接頭辞か文書内で定義されていません (1561 行目にも同様の記載があります)。
- **根拠**: docs/en/reference.md 内に `alm_` の定義はなく、internal/auth/auth.go:21 に旧接頭辞である旨のコメントがあるのみです。AGENTS.md の方針では置き換えられた旧仕様の記述は文書に含めません。
- **直し方の案**: 209 行目と 1561 行目の `(including ones starting with `alm_`)` を削除するか、互換性案内として残す場合は何を指す接頭辞かを簡潔に明記してください。

#### F-123 docs/en/reference.md:525

- **分類**: 説明の不足、重要度 低
- **問題**: `watercooler_help` に設定から埋め込まれる期間オプションの一覧に、`--connection-idle` が抜けています。
- **根拠**: internal/tools/help.go:173 および 320 で `Idle: period(cfg.ConnectionIdle)` が `Session key` 節に埋め込まれています。
- **直し方の案**: `expiry and deletion periods (`--expire-after`, `--retain-for`, `--session-idle`), join idle timeout (`--connection-idle`),` のように追記してください。

#### F-124 docs/en/reference.md:750

- **分類**: 説明の不足、重要度 低
- **問題**: `folder` 正規化の箇条書き (750-751 行目) と `watercooler_join` のエラー一覧 (937-938 行目) に、不完全な UNC パスおよび不正な `wsl_distro` (`/`・`\`・`.`・`..`) のエラーが記載されていません。また 937-938 行目のエラー一覧に 752 行目の 1024 文字上限超過のエラーも記載されていません。
- **根拠**: internal/profile/profile.go:242 が不正な `wsl_distro` (`/`、`\`、`.`、`..`) を拒否し、internal/profile/profile.go:277 が不完全な UNC パスを拒否します。internal/tools/watercooler.go:22,138-139 が `origin`、`folder`、`wsl_distro` の 1024 文字上限を検査します。
- **直し方の案**: 750-751 行目に不完全な UNC パスと不正な `wsl_distro` (`/`, `\`, `.`, `..`) がエラーになる旨を追記し、937-938 行目のエラー一覧にも同条件および `origin`, `folder`, or `wsl_distro` exceeding 1024 characters を追加してください。

#### F-125 docs/en/reference.md:931

- **分類**: 実装との不一致、重要度 中
- **問題**: `watercooler_join` のエラー条件として `` `name` is empty `` と記載されており、日本語版の「正規化の後に空」が落ちています。実際には `name` に空文字列 `""` を渡してもエラーにならず、省略時と同様に自動生成された名前が使われます。
- **根拠**: internal/tools/watercooler.go:112 は `if in.Name != nil && *in.Name != ""` となっており、コメント (111 行目) にも空文字は省略と同じくサーバーが名前を割り当てると記載されています。internal/store/chat.go:275 で `freeSessionName` が名前を生成します。docs/ja/reference.md:1069 も「正規化の後に空」としています。
- **直し方の案**: ``- `name` is empty after normalization, exceeds 64 characters after normalization, or contains disallowed characters.`` に修正してください。

#### F-126 docs/en/reference.md:1049

- **分類**: 実装との不一致、重要度 中
- **問題**: `chat_room` の `leave` の動作説明 (および 1080 行目のエラー一覧) に、存在しないルームに対する `leave` もエラーになることが抜けています。
- **根拠**: internal/store/rooms.go:194-204 の `LeaveRoom` はルーム不在時に `ErrNoSuchRoom` を返し、internal/tools/room.go:110-111 が `noRoomError(room, scope)` を返します。
- **直し方の案**: 1049 行目を ``| `leave` | Removes the caller's membership record. Succeeds even if not joined. Fails if the room does not exist or if `watercooler` is specified. |`` とし、1080 行目を ``- In `join` or `leave`, no room with that name exists; the error message points to `create` and `list`.`` に修正してください。

#### F-127 docs/en/reference.md:1576

- **分類**: 矛盾、重要度 低
- **問題**: macOS の実行ファイルが `cross-compiled only` とされており、同文書の `Verified scope` (1538 行目、1554 行目) の `macos-latest` CI テストと矛盾します。また `linux-arm64` がこの項目から抜けています。
- **根拠**: Makefile:6 は `linux-arm64` を含む 6 ターゲットを定義し、docs/ja/user-guide.md:822 も `linux-arm64` をクロス ビルドのみとしています。また .github/workflows/ci.yml:18,33 は `macos-latest` で `go test -count=1 ./...` を実行しており、docs/en/reference.md:1538,1554 も同じ旨を記載しています。
- **直し方の案**: ``- Cross-compiled executables for `linux-arm64`, `windows-arm64`, `darwin-amd64`, and `darwin-arm64` are built only; runtime behavior on real hardware is not guaranteed (macOS is covered by automated tests on `macos-latest` in CI only).`` に修正してください。

#### F-128 docs/en/reference.md:1586

- **分類**: 矛盾、重要度 低
- **問題**: Windows の Kiro CLI が名前のみの指示でプロフィールを省略して参加することがあると記載し、参照先を `("Profile" in the User Guide)` (リンクなし) としていますが、User Guide の該当箇所および現在の説明文での検証結果と食い違っています。
- **根拠**: docs/en/user-guide.md:175 は `Because that description asks the agent to look up its profile before its first join, Kiro CLI declares the repository, branch, and machine in the cases that were checked` と記述し、docs/ja/user-guide.md:904 も現在の `watercooler_join` の説明文で WSL 2・Windows 11 ともに 3 回中 3 回申告したと記録しています。internal/tools/watercooler.go:42 でも説明文がプロフィール収集を求めています。
- **直し方の案**: docs/en/user-guide.md:175 と整合する記述に更新し、`("Profile" in the User Guide)` を `([Profile](user-guide.md#profile) in the User Guide)` のようにリンク化してください。

### `user-guide.md` と `cli-without-mcp.md` (日英)

#### F-129 docs/ja/user-guide.md:118

- **分類**: 実装との不一致、重要度 低
- **問題**: 確認用セッションの削除例に --db オプションがなく、80 行目の起動例どおり ~/.local/share/agents-watercooler-mcp/watercooler.db を使っている利用者がそのまま実行すると、カレント フォルダーの watercooler.db を開こうとして失敗する可能性があります。
- **根拠**: docs/ja/user-guide.md:80 は --db ~/.local/share/agents-watercooler-mcp/watercooler.db を指定して起動していますが、cmd/agents-watercooler-mcp/admin.go:70 の --db の既定値は internal/config/config.go:124 の "watercooler.db" であり、admin.go:48 でファイルがなければ終了コード 1 になります。また docs/ja/user-guide.md:709 は --db FILE を含めて記載しています。
- **直し方の案**: --db FILE を例に含めてください。置換案: 確認の後は、`agents-watercooler-mcp session remove local/probe-a --yes --db FILE` のように実行すると、確認用のセッションを削除できます

#### F-130 docs/ja/user-guide.md:432

- **分類**: 不明瞭、重要度 低
- **問題**: 「手順の 1. と 2. のとおりにユーザーを作り」とあり、手順 2. もユーザー作成であるかのように読めます。実際には手順 1. でユーザーを作成し、手順 2. でサーバーを起動します。
- **根拠**: docs/ja/user-guide.md:310 の手順 1. はユーザー作成、docs/ja/user-guide.md:316 の手順 2. はサーバーの起動です。
- **直し方の案**: 手順番号の対応を明示してください。置換案: 1. Windows の側で、[手順\](#手順) の 1. のとおりにユーザーを作り、2. のとおりに `--listen 0.0.0.0:7788 --allow-remote` でサーバーを起動します。

#### F-131 docs/ja/user-guide.md:446

- **分類**: 規範、重要度 低
- **問題**: 本文中に検証状況の記述が散在しています。446 行目のほか、802 行目と 804 行目も本文に検証済・未検証の記述を置いています。
- **根拠**: AGENTS.md:38 に「## 検証済みの範囲 (## Verified scope) and ## 制限 (## Limitations) instead of verification notes scattered across the body.」とあり、docs/ja/user-guide.md:804 の内容は ## 検証済みの範囲 の表には載っていません。docs/ja/user-guide.md:446 の内容は 867 行目に既に記載があります。
- **直し方の案**: 検証状況は ## 検証済みの範囲 に集約し、本文は手順・仕様と参照リンクだけにしてください。804 行目の未検証項目は ## 検証済みの範囲 に追記し、446 行目は「WSL のミラーのネットワーク (`networkingMode=mirrored`) は [検証済みの範囲\](#検証済みの範囲) を参照してください。」のように置換してください。

#### F-132 docs/ja/user-guide.md:640

- **分類**: 実装との不一致、重要度 低
- **問題**: 参照の数え方の説明が「検索の結果の上位 3 件」「1 日に 1 回まで」と簡略化されており、検索語なしの一覧や薄れた結果は数えないこと、薄れたメモリの memory_get は 1 日 1 回の制限にかかわらず数えることが省かれています。
- **根拠**: internal/store/memory.go:824-826 は検索語が空のときに参照を数えず、memory.go:828-830 は薄れたメモリを数えません。また memory.go:524 と memory.go:548-549 は薄れたメモリの memory_get を force=true で数えるため 24 時間制限の対象外です (docs/ja/reference.md:1681, 1686 と一致)。
- **直し方の案**: 正確な条件に揃えてください。置換案: 参照として数えるのは、ID を指定した取得 (`memory_get`) と、検索語のある検索の結果の上位 3 件のうち薄れていないものです。同じセッションからの参照は、24[時間] に 1 回まで数えます (薄れたメモリの `memory_get` は例外で常に数えます)。

#### F-133 docs/ja/user-guide.md:698

- **分類**: 実装との不一致、重要度 中
- **問題**: セッション削除時に「そのセッションが送ったメッセージと、ルームの参加の記録も削除されます」とあり、そのセッション宛てのメッセージも削除される点が抜けています。利用者が使われていないセッション宛てのメッセージは残ると誤解します。
- **根拠**: internal/store/cleanup.go:167 は sender_session_id IN own OR to_session_id IN own のメッセージを削除対象に含め、internal/store/admin.go:106 の RemoveSession と docs/ja/reference.md:1612 も送信と宛先の両方のメッセージを削除すると記載しています。docs/ja/user-guide.md:709 とも食い違っています。
- **直し方の案**: 宛先のメッセージも削除されることを明記してください。置換案: - セッションを削除すると、そのセッションが送ったメッセージ、そのセッション宛てのメッセージ、ルームの参加の記録も削除されます。削除されたメッセージは、相手も読み返せなくなります。

#### F-134 docs/ja/user-guide.md:803

- **分類**: 矛盾、重要度 低
- **問題**: 「プロフィールなしで参加することがあります」の根拠として [プロフィール\](#プロフィール) の注意を参照させていますが、リンク先の 217 行目は確認した範囲ではリポジトリ、ブランチ、マシンを申告すると述べており、内容が食い違っています。
- **根拠**: docs/ja/user-guide.md:217 は「確認した範囲では、Kiro CLI はリポジトリ、ブランチ、マシンを申告します」と書き、904 行目も現在の説明文では auto でも 3 回中 3 回すべて申告したと記載しています (一方 docs/ja/reference.md:1787 にはプロフィールなしで参加することがあるとの記述も残っています)。
- **直し方の案**: リンク先の注意書きと表現を揃えてください。置換案: ただし、`auto` が選ぶモデルによっては、結果が変わり得ます ([プロフィール\](#プロフィール) の注意)。

#### F-135 docs/ja/user-guide.md:833

- **分類**: 矛盾、重要度 高
- **問題**: 現在の仕様では版 1〜10 のデータベースを起動せず拒否するにもかかわらず、検証済みの範囲に版 1 のデータベースで起動できること (834 行目) や版 1〜8 の移行が「検証済」として残っています。同種の記載は 834、848、855、860、865、879、888、891、895 行目にもあります。特に 834 行目の「版 1 のデータベースを指定して起動できること」は現行バイナリの動作と正反対です。
- **根拠**: internal/store/migrate.go:17 は minSupportedSchemaVersion = 11 であり、migrate.go:124 で版 11 未満をエラーにして拒否します。docs/ja/user-guide.md:743 と docs/ja/reference.md:322, 1731 も版 1〜10 を移行せずに拒否すると明記しており、旧移行テストは internal/store/baseline_test.go:12 の openHistorical 経由でのみ動作します。
- **直し方の案**: 廃止された移行・旧版起動の検証行は削除するか、現行仕様に合わせて「openHistorical による履歴テスト」であることを明記し、834 行目の「版 1 のデータベースを指定して起動できること」を削除してください。置換案 (833 行目): プロフィールの正規化 (origin、フォルダー、マシンの名前、Windows と WSL のパスが同じ値になること)、リポジトリの単位の決定、省略と消去の規則、リポジトリのルームの届く範囲、2 回目のシグナルでの終了 | 検証済 |

#### F-136 docs/ja/user-guide.md:868

- **分類**: 不明瞭、重要度 低
- **問題**: 「検証の基盤」や「シナリオ 1 から 6」が文書内で定義されておらず、リンクもないため、この文書だけを読むと意味をたどれません。869、870、872、873、874、878、905 行目にも同様の記述があります。
- **根拠**: 「検証の基盤」と「シナリオ 1 から 6」は docs/ja/interactive-verification.md:1, 146 で定義されていますが、docs/ja/user-guide.md 内には interactive-verification.md へのリンクも定義もありません。
- **直し方の案**: 初出箇所で対話検証の文書へリンクしてください。置換案: 実機 ([検証の基盤\](interactive-verification.md))。Linux x86_64 (WSL 2):

#### F-137 docs/ja/user-guide.md:870

- **分類**: 実装との不一致、重要度 中
- **問題**: 表の相対行参照がずれており、別の OS や別の内容の行を指しています。870 行目 (「上の行の版」) のほか、878 行目 (「同上。」) と 913 行目 (「上の行のとおり」) も直前の行が指したい行ではありません。
- **根拠**: 870 行目の直前の 869 行目は Windows 11 (x64) の版を記しており、Linux x86_64 (WSL 2) の版は 2 行上の 868 行目にあります。また 878 行目の直前の 877 行目は Windows での確認不要 (-) の行で、元のトークン無効の行は 853 行目です。さらに 913 行目の直前の 912 行目は Linux の手動確認の行で、CI の行は 911 行目です。
- **直し方の案**: 相対参照を行の内容名による明示的な参照に書き換えてください。870 行目の置換案: 実機 (検証の基盤)。Linux x86_64 (WSL 2)、複数回の指示の行と同じ版。 (878 行目は「トークンが無効になった後のエージェントの報告」の行の条件を明記し、913 行目は「2 行上の CI の行」または対象名で参照してください。)

#### F-138 docs/ja/user-guide.md:875

- **分類**: 記録への参照、重要度 中
- **問題**: 利用ガイドに履歴記録側のテスト項目 ID「K-11」が定義なしで現れており、読者が何の項目かを確認できません。同様に 899、901、902、903、906 行目にも K-01〜K-12 が出現します。
- **根拠**: K-01〜K-12 (K-11 を含む) の定義は docs/prompts/past/261129-wsl-backlog-design.md:157 など docs/prompts/ 配下にしかなく、docs/ja/interactive-verification.md:282 にも識別子だけで定義はありません。AGENTS.md:69 は履歴記録を正本から分離する方針です。
- **直し方の案**: K-xx の識別子を削り、内容の説明だけで読める表現にしてください。置換案: Kiro CLI は、Windows 11 (x64) でも、2 つの場面のどちらでも参加し直して受け取りました。

#### F-139 docs/ja/user-guide.md:891

- **分類**: 実装との不一致、重要度 低
- **問題**: 種類ごとの忘却設定の自動テスト内容を「3 種類の違い」と記していますが、現在のスコープの種類と自動テストは shared を含む 4 種類です。
- **根拠**: internal/store/retention_settings_test.go:16-20 の TestRetentionByKind は user、repository、branch、shared の 4 種類を検証しており、internal/store/scope.go:40 の scopeKinds も 4 種類です。
- **直し方の案**: 現行の自動テストに合わせて 4 種類に更新してください。置換案: 4 種類の違い

#### F-140 docs/ja/user-guide.md:916

- **分類**: 不明瞭、重要度 低
- **問題**: 「5 つのエージェント」とだけ書かれており、Kiro CLI を含む 6 つのうちどれを指すのかが不明確です。922 行目の「5 つのエージェントは、同じサーバーに同時に参加した状態で検証しています。」も同様です。
- **根拠**: docs/ja/user-guide.md:124-131 は 6 つのエージェント (Claude Code、Codex、Copilot CLI、Grok、agy、Kiro CLI) を扱っており、868-875 行目や 905 行目でも 6 つを検証対象にしています。
- **直し方の案**: Kiro CLI を除く 5 つであることを明記するか、対象名を列挙してください。置換案: | 5 つのエージェント (Claude Code、Codex、Copilot CLI、Grok、agy) の、上記以外の版 | 未検証 | |

#### F-141 docs/en/user-guide.md:8

- **分類**: 日英の差、重要度 低
- **問題**: 日本語版の並列の案内を「For Windows and WSL, see also ...」と訳しており、windows-wsl.md が単独の参照先ではなく後続 2 文書の前提条件のように読め、日本語版とニュアンスが異なります。
- **根拠**: docs/ja/user-guide.md:7 は「[Windows と WSL の接続\](windows-wsl.md)、[常用サーバーの運用と復旧\](operations.md)、[マルチ インスタンス開発\](multi-instance-development.md) も参照してください。」と 3 文書を並列に案内しています。
- **直し方の案**: 日本語版と同じ並列の表現に揃えてください。置換案: See also [Windows and WSL\](windows-wsl.md), [operations and recovery\](operations.md), and [multi-instance development\](multi-instance-development.md).

#### F-142 docs/en/user-guide.md:97

- **分類**: 実装との不一致、重要度 低
- **問題**: 確認用セッションの削除例に --db がなく、66 行目の起動例どおり ~/.local/share/agents-watercooler-mcp/watercooler.db を使う場合にそのまま実行すると失敗する可能性があります。
- **根拠**: docs/en/user-guide.md:66 starts the server with --db ~/.local/share/agents-watercooler-mcp/watercooler.db, while cmd/agents-watercooler-mcp/admin.go:70 defaults --db to "watercooler.db" (internal/config/config.go:124) and admin.go:48 exits with code 1 when missing. Line 600 includes --db FILE.
- **直し方の案**: --db FILE を追記してください。置換案: you can delete the probe sessions with a command such as `agents-watercooler-mcp session remove local/probe-a --yes --db FILE`

#### F-143 docs/en/user-guide.md:356

- **分類**: 不明瞭、重要度 低
- **問題**: 「create a user as in steps 1 and 2 of Procedure, and start the server...」となっており、手順 2 もユーザー作成のように読めます。
- **根拠**: docs/en/user-guide.md:255 の手順 1 はユーザー作成、docs/en/user-guide.md:261 の手順 2 はサーバー起動です (日本語版 docs/ja/user-guide.md:432 と同じ問題)。
- **直し方の案**: 手順番号と操作の対応を分けて書いてください。置換案: 1. On the Windows side, create a user as in step 1 of [Procedure\](#procedure), and start the server with `--listen 0.0.0.0:7788 --allow-remote` as in step 2.

#### F-144 docs/en/user-guide.md:370

- **分類**: 規範、重要度 低
- **問題**: 本文中に検証状況の記述が散在しています。370 行目のほか、665 行目にも検証済み・未検証の記述があります。
- **根拠**: AGENTS.md:38 は本文に検証メモを散らさず ## Verified scope に集約することを定めています。docs/en/user-guide.md:665 の AGENTS.md 読み取り機構の未検証事項は ## Verified scope に記載がありません。
- **直し方の案**: 検証状況は ## Verified scope に集約し、370 行目はリンクのみにしてください。置換案: For WSL mirrored networking (`networkingMode=mirrored`), see [Verified scope\](#verified-scope).

#### F-145 docs/en/user-guide.md:536

- **分類**: 実装との不一致、重要度 低
- **問題**: 参照の数え方から「検索語のある検索のみ」「薄れていない結果のみ」「薄れたメモリの memory_get は 1 日 1 回制限の例外」という条件が抜けています。
- **根拠**: internal/store/memory.go:824-826 は検索語なしの呼び出しを数えず、memory.go:828-830 は薄れたメモリを数えません。memory.go:524, 548-549 は薄れたメモリの memory_get を force=true として 24 時間制限なしで数えます (docs/ja/reference.md:1681, 1686)。
- **直し方の案**: 条件を明記してください。置換案: Fetching a memory by ID (`memory_get`) and appearing among the top 3 non-faded results of a search with query terms count as references, at most once per 24[h] from the same session (fetching a faded memory with `memory_get` always counts).

#### F-146 docs/en/user-guide.md:589

- **分類**: 実装との不一致、重要度 中
- **問題**: セッション削除時に送信メッセージとルーム参加記録だけが削除されるように書かれており、そのセッション宛てのメッセージも削除される点が抜けています。
- **根拠**: internal/store/cleanup.go:167 は sender_session_id IN own OR to_session_id IN own を削除対象にし、internal/store/admin.go:106 と docs/ja/reference.md:1612 も宛先メッセージの削除を明記しています。docs/en/user-guide.md:600 とも食い違っています。
- **直し方の案**: 宛先メッセージも削除されることを追記してください。置換案: - Deleting a session also deletes the messages it sent, the messages addressed to it, and its room membership records, removing them when counterparts read back past messages as well.

#### F-147 docs/en/user-guide.md:665

- **分類**: 矛盾、重要度 低
- **問題**: 「it may join without a profile」の根拠として [Profile\](#profile) の注意を参照させていますが、175 行目は確認した範囲では申告すると述べており内容が食い違っています。
- **根拠**: docs/en/user-guide.md:175 は確認した範囲では Kiro CLI がリポジトリ、ブランチ、マシンを申告すると述べており、765 行目も現行説明文で auto でも 3 回中 3 回すべて申告したと記載しています (一方 docs/ja/reference.md:1787 にはプロフィールなしでの参加の記述が残っています)。
- **直し方の案**: リンク先の内容と整合する表現にしてください。置換案: Depending on the model chosen by `auto`, however, behavior may vary (see the warning under [Profile\](#profile)).

#### F-148 docs/en/user-guide.md:694

- **分類**: 矛盾、重要度 高
- **問題**: 現行仕様が版 1〜10 を拒否するにもかかわらず、検証済みの範囲に版 1 の移行や版 1 の DB での起動 (695 行目) など版 1〜8 の移行が「Verified」として残っています。同種の記載は 695、709、716、721、726、740、749、752、756 行目にもあります。
- **根拠**: internal/store/migrate.go:17, 124 で下限は版 11 に固定され版 1〜10 は拒否されます。docs/en/user-guide.md:625 と docs/ja/reference.md:322, 1731 も同じ仕様を記載しており、旧版移行テストは internal/store/baseline_test.go:12 の openHistorical でのみ実行されます。
- **直し方の案**: 廃止された移行・旧版起動の記載を削除するか openHistorical による履歴テストであることを明記し、695 行目の「starting with a version 1 database」を削除してください。置換案 (694 行目): repository-room delivery scope, exiting on a second signal | Verified |

#### F-149 docs/en/user-guide.md:729

- **分類**: 不明瞭、重要度 低
- **問題**: 「verification harness」が文書内で定義されておらずリンクもないため、この文書単体では参照先が分かりません。730、731、733、734、735、739、766 行目にも同様の記述があります。
- **根拠**: 「verification harness」および「scenarios 1 to 6」は docs/en/interactive-verification.md:1, 136 で定義されていますが、docs/en/user-guide.md から同文書へのリンクも定義もありません。
- **直し方の案**: 初出箇所で interactive-verification.md へリンクしてください。置換案: Real machine ([verification harness\](interactive-verification.md)). Linux x86_64 (WSL 2):

#### F-150 docs/en/user-guide.md:731

- **分類**: 実装との不一致、重要度 中
- **問題**: 表の相対行参照がずれており、別の OS や別の内容の行を指しています。731 行目 (「versions from the row above」) のほか、739 行目 (「Same as above.」) と 774 行目 (「in the row above」) も直前の行が指したい行ではありません。
- **根拠**: 731 行目の直前の 730 行目は Windows 11 (x64) の版であり、Linux の版は 729 行目にあります。739 行目の直前の 738 行目は Windows の確認不要 (-) の行で、元のトークン無効の行は 714 行目です。774 行目の直前の 773 行目は Linux の手動確認の行で、CI の行は 772 行目です。
- **直し方の案**: 行の相対位置ではなく内容名で参照してください。731 行目の置換案: Real machine (verification harness). Linux x86_64 (WSL 2), same versions as the multiple-prompts row. (739 行目と 774 行目も対象行を明示してください。)

#### F-151 docs/en/user-guide.md:736

- **分類**: 記録への参照、重要度 中
- **問題**: 履歴記録側のテスト項目 ID「K-11」が定義なしで記載されており、読者が意味を確認できません。760、762、763、764、767 行目にも K-01〜K-12 が現れます。
- **根拠**: K-01〜K-12 (K-11 を含む) は docs/prompts/past/261129-wsl-backlog-design.md:157 など docs/prompts/ 配下にのみ定義があり、docs/en/interactive-verification.md:268 にも定義がありません。AGENTS.md:69 は履歴記録と仕様文書の分離を定めています。
- **直し方の案**: K-xx の識別子を除去し、内容の説明で記述してください。置換案: Kiro CLI also joined again and received the message in both scenarios on Windows 11 (x64).

#### F-152 docs/en/user-guide.md:752

- **分類**: 実装との不一致、重要度 低
- **問題**: 自動テストの記載が「differences across 3 kinds」のままになっており、現在の 4 種類 (shared を含む) と一致しません。
- **根拠**: internal/store/retention_settings_test.go:16-20 は user、repository、branch、shared の 4 種類を検証しており、internal/store/scope.go:40 の scopeKinds も 4 種類です。
- **直し方の案**: 4 種類に更新してください。置換案: differences across 4 kinds

#### F-153 docs/en/user-guide.md:777

- **分類**: 不明瞭、重要度 低
- **問題**: 「the five agents」が Kiro CLI を含む 6 つのうちどれを指すのか不明確です。783 行目の「The five agents were verified while joined to the same server simultaneously.」も同様です。
- **根拠**: docs/en/user-guide.md:103-110 は 6 つのエージェントを扱っており、729-736 行目や 766 行目でも 6 つを対象にしています。
- **直し方の案**: 5 つのエージェント名を明示してください。置換案: | Versions of the five agents (Claude Code, Codex, Copilot CLI, Grok, and agy) other than those listed above | Unverified | |

#### F-154 docs/ja/cli-without-mcp.md:4

- **分類**: 実装との不一致、重要度 低
- **問題**: 冒頭の呼び出せるツール一覧が (`watercooler_*`、`chat_*`、`memory_*`) だけで、`admin_user_*` が抜けています。108 行目の記載と食い違っています。
- **根拠**: internal/watercoolercli/cli.go:104, 140-141, 395 および docs/ja/cli-without-mcp.md:108 は admin_user_* (管理の 4 つのツール) も CLI から呼び出せると示しています。
- **直し方の案**: `admin_user_*` も含めてください。置換案: MCP で登録した場合と同じツール (`watercooler_*`、`chat_*`、`memory_*`、`admin_user_*`) を呼び出せます。

#### F-155 docs/ja/cli-without-mcp.md:138

- **分類**: 不明瞭、重要度 低
- **問題**: 「配列とオブジェクトは JSON として解釈します」に続けて「文字列の配列では同じキーを繰り返すと 1 要素ずつ追加されます」とだけ書かれているため、文字列の配列にも JSON 配列を渡せるように誤解する恐れがあります (139 行目の KEY=@FILE の欄には文字列の配列はそのまま使用と明記されています)。
- **根拠**: internal/watercoolercli/args.go:98 は prop.stringList() の場合に convert を呼ばず raw をそのまま要素に追加するため、tags='["a","b"]' は JSON 配列として展開されず 1 要素の文字列になります。
- **直し方の案**: 文字列の配列では値をそのまま 1 要素として扱い JSON として解釈しないことを明記してください。置換案: 配列とオブジェクトは JSON として解釈します。ただし文字列の配列 (`memory_put` の `tags` など) では JSON として解釈せず、同じキーを繰り返して 1 要素ずつ追加します (JSON で渡す場合は `--json` を使います)

#### F-156 docs/ja/cli-without-mcp.md:342

- **分類**: 実装との不一致、重要度 低
- **問題**: 自動テストで検証している除去対象を「5 つの値」と記していますが、WSL では wsl_distro を含む 6 つの値が除去・テストされています。
- **根拠**: internal/watercoolercli/profile.go:39 は WSL で wsl_distro も同じ set 関数 (strings.TrimSpace) で処理し、internal/watercoolercli/profile_test.go:124 も wsl_distro の空白・改行除去を検証しています。docs/ja/cli-without-mcp.md:183-190 も 6 項目を掲げています。
- **直し方の案**: WSL で `wsl_distro` も含むことが分かる表記にしてください。置換案: プロフィールの値の前後の空白と改行の除去 (5 つの値と WSL の `wsl_distro`、明示した引数は変えないこと、参加者のファイルの引数に改行がないこと)

#### F-157 docs/ja/cli-without-mcp.md:362

- **分類**: 規範、重要度 低
- **問題**: 未検証事項 (WSL 以外の Linux での Kiro CLI) が ## 検証済みの範囲 ではなく ## 制限 に置かれています。
- **根拠**: AGENTS.md:38, 41 は未検証事項を ## 検証済みの範囲 に置き、## 制限 には制約のみを記載する方針です。docs/ja/cli-without-mcp.md:345 には WSL 以外の Linux の未検証記載がありません。
- **直し方の案**: この行を ## 制限 から ## 検証済みの範囲 の表へ状態「未検証」で移してください。追加案: | WSL 以外の Linux での Kiro CLI の CLI の方式 | 未検証 | |

#### F-158 docs/en/cli-without-mcp.md:5

- **分類**: 実装との不一致、重要度 低
- **問題**: 冒頭の呼び出せるツール一覧から `admin_user_*` が抜けており、96 行目の記載と食い違っています。
- **根拠**: internal/watercoolercli/cli.go:104, 140-141, 395 および docs/en/cli-without-mcp.md:96 は admin_user_* (4 つの管理ツール) も CLI から呼び出せると示しています。
- **直し方の案**: `admin_user_*` を追加してください。置換案: call the same tools (`watercooler_*`, `chat_*`, `memory_*`, `admin_user_*`) as when registered over MCP.

#### F-159 docs/en/cli-without-mcp.md:124

- **分類**: 不明瞭、重要度 低
- **問題**: KEY=VALUE で文字列の配列を渡す場合に、JSON として解釈せず生の文字列が 1 要素ずつ追加される点が不明瞭です (125 行目の KEY=@FILE 欄では明記されています)。
- **根拠**: internal/watercoolercli/args.go:98 は prop.stringList() の場合に convert を呼ばず raw をそのまま要素に追加するため、JSON 配列文字列は展開されません。
- **直し方の案**: JSON として解釈されないことを明記してください。置換案: arrays and objects are parsed as JSON. For string arrays (such as `tags` of `memory_put`), values are not parsed as JSON; repeating the same key appends one element per occurrence (use `--json` to pass a JSON array)

#### F-160 docs/en/cli-without-mcp.md:312

- **分類**: 実装との不一致、重要度 低
- **問題**: 除去対象のテストを「five values」と記していますが、WSL では wsl_distro を含む 6 つの値が対象です。
- **根拠**: internal/watercoolercli/profile.go:39 は WSL で wsl_distro も同じ set 関数でトリムし、internal/watercoolercli/profile_test.go:124 も wsl_distro の空白・改行除去を検証しています。
- **直し方の案**: WSL の `wsl_distro` も含むことが分かる表記にしてください。置換案: Stripping leading and trailing whitespace and line breaks from profile values (five values plus `wsl_distro` on WSL, leaving explicit arguments unchanged, no line breaks in the arguments saved in the participant file)

#### F-161 docs/en/cli-without-mcp.md:332

- **分類**: 規範、重要度 低
- **問題**: 未検証事項が ## Verified scope ではなく ## Limitations に置かれています。
- **根拠**: AGENTS.md:38, 41 は未検証事項を ## Verified scope に集約する方針です。docs/en/cli-without-mcp.md:315 には WSL 以外の Linux での未検証の記載がありません。
- **直し方の案**: この項目を ## Limitations から ## Verified scope の表へ状態「Unverified」で移してください。追加案: | CLI mode with Kiro CLI on non-WSL Linux | Unverified | |

### そのほかの `docs/ja/` と `docs/en/`

#### F-162 docs/ja/agent-sessions.md:43

- **分類**: 日英の差、重要度 中
- **問題**: 英語版が試験用トークンの「失効 (revoke)」を求めているのに対し、日本語版は「削除します」となっており、意味が異なります。ファイルや登録の削除だけでは DB 内のトークンが有効なまま残るため、失効処理が漏れる恐れがあります。
- **根拠**: docs/en/agent-sessions.md:34 に "Remove temporary rules and revoke test credentials afterward." と記載されています。また、docs/ja/multi-instance-development.md:144 に「登録を削除しても、DB の中のトークンは有効なままです。」とあり、同 238 行目で user rotate により旧トークンを失効させています。
- **直し方の案**: 「`cross` を使う間だけ Windows の開発サーバーを WSL に開放し、終了時には一時規則と試験用の登録を削除し、試験用のトークンを失効させます。」に改めます。

#### F-163 docs/en/agent-sessions.md:45

- **分類**: 日英の差、重要度 低
- **問題**: --token-file を使う場合の WSL の説明で、--gateway の指定を production に限定していますが、cross でも --gateway が必須です。日本語版とも範囲が異なります。
- **根拠**: scripts/watercooler_session.py:19-21 で not windows and target != "local" の場合に --gateway が必須となっており、docs/ja/agent-sessions.md:56 は「WSL では `python3` と `--gateway` を使います。」と特定の接続先に限定していません。
- **直し方の案**: 該当文を "On WSL use `python3`, and supply `--gateway` for `production` and `cross`." に改めます。

#### F-164 docs/ja/deployment.md:24

- **分類**: 規範、重要度 低
- **問題**: 段落内の 1 行に 2 文が続けて記述されており、AGENTS.md の 1 行 1 文ルールに違反しています。
- **根拠**: AGENTS.md:50 に「Put one sentence on each line of a paragraph, with two trailing spaces on every line but the last.」と定められています。
- **直し方の案**: 「例は Go 1.26 以上と Git を使います。  」と改行後の「新しい PowerShell で実行してください。  」の 2 行に分けます。

#### F-165 docs/ja/interactive-verification.md:187

- **分類**: 実装との不一致、重要度 中
- **問題**: 「`values` の主な項目」の表で、`trial` が Kiro CLI 固有の項目として記載されていますが、実際には `result.json` の最上位フィールドであり全 CLI に共通です。
- **根拠**: scripts/interactive/harness/report.py:13-22 で trial は Result の最上位フィールド (全 CLI 共通、既定は 1) として定義されており、scripts/interactive/verify.py:165-174 でも Kiro CLI の result.values には engine、selected_model、actual_model、permission_mode、trust_all_tools のみが入ります。
- **直し方の案**: この行を「| `engine`、`selected_model`、`actual_model`、`permission_mode`、`trust_all_tools` | Kiro CLI | V3、選択した既定モデル、実際のモデル名 (特定できない場合は `unidentified`)、許可方式と全ツール許可の有無 |」に変更し、必要なら `trial` は `result.json` の最上位フィールドとして別記します。

#### F-166 docs/ja/interactive-verification.md:237

- **分類**: 経緯の記述、重要度 低
- **問題**: 「検証済みの範囲」が基盤の変更履歴を時系列に並べた記述になっており、237 行目以外にも 238、241 (41 件)、243 (全 46 件)、244、245、246、247 (加える前の基盤で)、255 (全 50 件)、256、257 (全 51 件)、258 (0.174.0 に更新した後の)、267 (この変更で通過)、269、278 (名前を agents-watercooler-mcp にしたサーバー)、279 (名前を変えたサーバーでの) 行目に過去の件数・変更前の状態・改名への言及が残っています。あわせて 155-159 行目の「既存の 5 CLI と Kiro CLI」も追加前の経緯に依存した表現です。
- **根拠**: AGENTS.md:19 に「Documents describe the current, final specification. History belongs in `docs/prompts/`.」、AGENTS.md:57-61 に時系列の記述や以前の状態・修正履歴を文書に書かない旨が定められています。
- **直し方の案**: 過去の基盤・改名・途中のテスト件数 (41/46/50/51 件) の行や語句を整理して現在の最終状態のみを記述し、155-159 行目は「6 つの CLI (すべて)」などに改めます。

#### F-167 docs/en/interactive-verification.md:78

- **分類**: 日英の差、重要度 低
- **問題**: 日本語版では Enter 応答の直後に設定へ記録が書かれる因果関係が明示されていますが、英語版では `ready_settle` の説明文を挟んでから `In that case, Codex writes...` と書かれているため、`In that case` が `ready_settle` の待機を指すようにも読めます。
- **根拠**: docs/ja/interactive-verification.md:82 は「指定が効かずにこの画面が出た場合は、基盤が「1. Trust and continue」に Enter で応答し、Codex が設定にその確認用のフォルダーの記録を書きます。」と 1 文で述べています。
- **直し方の案**: 該当部分を "If the option does not take effect and this prompt appears, the harness responds with Enter on \"1. Trust and continue\", and Codex writes an entry for the check folder to its configuration. Because Codex may show this prompt after drawing its ready screen, the Codex definition keeps waiting for a start-up question after the ready text appears (`ready_settle` in the definition)." に改めます。

#### F-168 docs/en/interactive-verification.md:175

- **分類**: 実装との不一致、重要度 中
- **問題**: `values` の主な項目を説明する表に、全 CLI 共通の最上位フィールドである `trial` が Kiro CLI 固有の項目として記載されています。
- **根拠**: scripts/interactive/harness/report.py:13-22 で trial は Result の最上位フィールド (全 CLI 共通、既定は 1) であり、scripts/interactive/verify.py:165-174 でも Kiro CLI の result.values には含まれていません。
- **直し方の案**: 該当行を "| `engine`, `selected_model`, `actual_model`, `permission_mode`, `trust_all_tools` | Kiro CLI | V3, selected default model, actual model name (`unidentified` when it cannot be identified), permission mode, and whether all tools were trusted |" に変更し、必要なら `trial` は `result.json` の最上位フィールドとして別記します。

#### F-169 docs/en/interactive-verification.md:223

- **分類**: 経緯の記述、重要度 低
- **問題**: 「Verified scope」が変更履歴の時系列ログになっており、223 行目以外にも 224、227 (41 passed)、229 (46 tests)、230、231、232、233 (before path-access prompt handling was added)、241 (50 tests)、242、243 (51 tests)、244 (after updating Codex to 0.174.0)、253 (passed with this change)、255、264 (renamed to agents-watercooler-mcp)、265 (against the renamed server) 行目に履歴・改名・過去のテスト件数が残っています。あわせて 144-148 行目の "The existing 5 CLIs and Kiro CLI" も過去の経緯に依存した表現です。
- **根拠**: AGENTS.md:19 に「Documents describe the current, final specification. History belongs in `docs/prompts/`.」、AGENTS.md:57-61 に時系列の記述や変更前の状態・改名履歴を文書に含めない方針が定められています。
- **直し方の案**: 過去の件数や変更前の基盤・改名への言及を整理して現在の状態のみを残し、144-148 行目は "All 6 CLIs" など現行の表現に改めます。

#### F-170 docs/en/interactive-verification.md:270

- **分類**: 日英の差、重要度 低
- **問題**: 英語版の利用ガイドの見出しを "Adding to instruction files" と書いていますが、実際の見出し名は "Adding instructions to instruction files" であり一致していません。
- **根拠**: docs/en/user-guide.md:635 の実際の見出しは `## Adding instructions to instruction files` です。
- **直し方の案**: 該当箇所を "\"Adding instructions to instruction files\"" に改めます。

#### F-171 docs/ja/operations.md:70

- **分類**: 日英の差、重要度 低
- **問題**: 英語版では検証後に更新前の退避を最新の 1 組に整理する (reduce) 点まで記述されていますが、日本語版では「更新直前の一組を日次とは別に残します。」となっており、古い更新前退避を削減する意味が抜けています。
- **根拠**: docs/en/operations.md:62 に "Only after verification reduce rollback storage to the most recent pre-upgrade pair, separate from daily sets." とあり、scripts/operations/maintenance.py:241 でも prune(s.old, 1) で更新前の退避を最新の 1 組に整理しています。
- **直し方の案**: 「確認できた場合に限り、更新前の退避を最新の 1 組に絞り、日次とは別に残します。」に改めます。

#### F-172 docs/ja/operations.md:89

- **分類**: 規範、重要度 低
- **問題**: 「検証済みの範囲」の行に方法 (実機) と製品版のみが書かれており、OS・CPU などの環境情報が欠けています。
- **根拠**: AGENTS.md:33 に「Verified scope: what has been verified, with the method (automated test, CI, real machine) and the environment (OS, CPU, product versions).」と定められています。
- **直し方の案**: 実機確認を行った OS・アーキテクチャなどの環境情報を補います (例: 「実機。Windows 11 x64、`rc-b8f65cf2b8ae`」)。

#### F-173 docs/en/operations.md:80

- **分類**: 規範、重要度 低
- **問題**: Verified scope の行に方法 (Real machine) と製品版のみが記載されており、OS やアーキテクチャなどの環境情報が欠けています。
- **根拠**: AGENTS.md:33 に「Verified scope: what has been verified, with the method (automated test, CI, real machine) and the environment (OS, CPU, product versions).」と定められています。
- **直し方の案**: 該当セルに検証環境の OS とアーキテクチャを追記します (例: "Real machine. Windows 11 x64, `rc-b8f65cf2b8ae`")。

#### F-174 docs/ja/release.md:10

- **分類**: 実装との不一致、重要度 低
- **問題**: CI で確認する項目として「Linux の追加検査」だけを挙げており、Windows で実行される追加検査 (配置と復旧のテスト) が抜けています。
- **根拠**: .github/workflows/ci.yml:33-46 で Windows ランナー専用の追加検査 (`Test deployment and recovery with disposable data`) が実行されています。
- **直し方の案**: 「そのコミットの [CI\](../../.github/workflows/ci.yml) で、Linux、Windows、macOS のテスト、Linux と Windows の追加検査、全ターゲットのビルドが成功したことを確認します。」に改めます。

#### F-175 docs/ja/release.md:122

- **分類**: 規範、重要度 低
- **問題**: 「検証済みの範囲」の 1 行目に、検証の方法 (自動テスト、CI、実機) と OS/CPU の環境情報が記載されていません。
- **根拠**: AGENTS.md:33 に「Verified scope: what has been verified, with the method (automated test, CI, real machine) and the environment (OS, CPU, product versions).」と定められています。
- **直し方の案**: 照合を行った方法と環境を補います (例: 「CI (または実機)。<OS/CPU>。`v20261223.0.0`。Go 1.27.5」)。

#### F-176 docs/ja/release.md:127

- **分類**: 矛盾、重要度 低
- **問題**: arm64 の実機について、`docs/ja/user-guide.md` では対象外 (`-`) として扱っているのに対し、この文書では理由欄が空の `未検証` となっており、文書間で状態表記が一致していません。
- **根拠**: docs/ja/user-guide.md:822-823 では、Linux arm64 および Windows arm64 の実行ファイルについて実機がない/クロス ビルドのみを理由に状態を `-` としています。
- **直し方の案**: 実機がなくクロス ビルドのみの対象とするなら「| Windows と Linux の arm64 の実機 | - | arm64 の実機がないため、クロス ビルドのみ確認 |」にそろえ、今後の検証対象とするなら `user-guide.md` 側も `未検証` に統一します。

#### F-177 docs/en/release.md:8

- **分類**: 実装との不一致、重要度 低
- **問題**: CI の確認項目が "additional Linux checks" のみになっており、Windows で実行される追加検査 (`Test deployment and recovery with disposable data`) が抜けています。
- **根拠**: .github/workflows/ci.yml:33-46 で Windows ランナー専用の追加検査 (`Test deployment and recovery with disposable data`) が実行されています。
- **直し方の案**: 該当文を "Check that [CI\](../../.github/workflows/ci.yml) for that exact revision passed Linux, Windows and macOS tests, additional Linux and Windows checks and all builds." に改めます。

#### F-178 docs/en/release.md:98

- **分類**: 規範、重要度 低
- **問題**: Verified scope の 1 行目に、検証の方法 (automated test, CI, real machine) と OS/CPU の環境情報が記載されていません。
- **根拠**: AGENTS.md:33 に「Verified scope: what has been verified, with the method (automated test, CI, real machine) and the environment (OS, CPU, product versions).」と定められています。
- **直し方の案**: 照合を行った方法と環境を補います (例: "CI (or Real machine). <OS/CPU>. `v20261223.0.0`. Go 1.27.5")。

#### F-179 docs/en/release.md:103

- **分類**: 矛盾、重要度 低
- **問題**: arm64 の実機について、`docs/en/user-guide.md` では `-` (対象外) とされているのに対し、この文書では理由欄が空の `Unverified` になっており、文書間で状態表記が食い違っています。
- **根拠**: docs/en/user-guide.md:683-684 では、Linux arm64 および Windows arm64 の実行ファイルについて実機がない/クロス ビルドのみを理由に状態を `-` としています。
- **直し方の案**: 対象外とするなら "| Windows and Linux arm64 hardware | - | No arm64 hardware is available; cross-compilation only |" にそろえ、今後の検証対象とするなら `docs/en/user-guide.md` 側も `Unverified` に統一します。

### README、`AGENTS.md`、`SECURITY.md`、`SKILL.md`、提案書

#### F-180 README.md:103

- **分類**: 言語、重要度 低
- **問題**: 英語節 (`## English`) の表に日本語の語 `説明` が混入しています。また、同ディレクトリ配下にある基準スキーマ (`baseline/`) が記載されていません (日本語版 246 行目も同様です)。
- **根拠**: README.md:103 の `## English` 節内に `NNNN_説明.sql` とあります。`AGENTS.md:24-26` では `README.md` を `## English` と `## 日本語` に分けて言語をそろえる規則です。また `internal/store/schema/baseline/0011.sql` も同ディレクトリ配下に存在します (`internal/store/migrate.go:32`)。
- **直し方の案**: 英語表記に直し、基準スキーマも追記してください。103 行目: `| `internal/store/schema/` | Schema migration scripts (`NNNN_description.sql`) and baseline schema (`baseline/`) |`、246 行目: `| `internal/store/schema/` | スキーマの更新スクリプト (`NNNN_説明.sql`) と基準スキーマ (`baseline/`) |`

#### F-181 README.md:47

- **分類**: 実装との不一致、重要度 中
- **問題**: 実装がまだ企画提案書の「進め方」に沿って段階的に進行中であるように書いていますが、4 段階の計画に含まれない機能 (`branch`、`shared`、ルーム、管理者の区分・接続元制限・管理ツール、CLI 方式、`backup`、`message` など) も実装済みです。同様の記述が 118 行目、182 行目、262 行目にもあります。また、118 行目と 263 行目は実装済み仕様の正本を利用ガイドとリファレンスだけに絞っており、`docs/README.md` に列挙されている他の 8 文書が抜けています。
- **根拠**: docs/README.md:24,45 は企画提案書を「実装前の合意のための文書で、実装済みの仕様は上の一覧にある文書が正本です」と位置づけています。`docs/agents-watercooler-mcp-proposal.md:5` も実装前の合意が目的であり、同 `331-340` の「進め方」は 4 段階のみです。`AGENTS.md:18` は現行の最終仕様を文書に記載するよう定めています。
- **直し方の案**: 段階的な進行の記述をやめ、企画提案書は実装前の合意文書であることと、`docs/README.md` の一覧文書が正本であることを示す記述にしてください。47 行目は `Currently, multiple users can connect ...` から始め、118 行目は `A list of documents is in [docs/README.md](docs/README.md). The proposal was written for agreement before implementation; for implemented features, the documents listed there are authoritative.` に変更してください。日本語版は 182 行目を削除して 183 行目から始め、262-263 行目を `企画提案書は実装前の合意のための文書です。` と `実装済みの仕様は、docs/README.md の一覧にある文書が正本です。` に変更してください。

#### F-182 README.md:54

- **分類**: 実装との不一致、重要度 中
- **問題**: 直前の本文 (47 行目・187 行目) では「19 ツール」と書いていますが、実装状況の表には 15 ツールしか載っておらず、管理の 4 ツール (`admin_user_list`、`admin_user_expiry`、`admin_user_remove`、`admin_user_allow_from`) が抜けています。あわせて `user role` / `user allow-from` / `--trusted-proxy` / `--require-token`、ルーム数上限とメモリ上限 (60 行目・200 行目)、未使用ルームの削除 (66 行目・206 行目)、`message list` / `message show` / `backup` / 絞り込み付き `export` (67 行目・207 行目)、アクセス間隔に応じた忘却ペースとスコープ種類ごとの設定上書き (69 行目・209 行目)、付属 CLI (`connection`、`tools`、`call`) も表から欠落しています (日本語版の対応箇所は 194、200、206、207、209 行目)。
- **根拠**: README.md:47,187 は「19 個」と記載しています。`internal/tools/admin.go:22-25` に 4 つの管理ツール、`cmd/agents-watercooler-mcp/user.go:39-40` に `role` と `allow-from`、`cmd/agents-watercooler-mcp/main.go:60-67` に `message`、`backup`、`watercoolercli.Commands`、`cmd/agents-watercooler-mcp/main.go:117-164,187` に `--require-token`、`--trusted-proxy`、`--max-rooms-per-scope`、`--max-memory-bytes`、`--max-memories-per-scope` および種類別忘却オプション、`internal/store/cleanup.go:150` に `deleteUnusedRooms`、`internal/store/retention.go:20-21` に静かなスコープの 1/3 ペースが実装されています。
- **直し方の案**: 実装状況の表に上記の実装済み機能と 4 つの管理ツールを追加してください。54 行目の例: `| Token-based user identification, roles (`member`/`admin`), source address allowlists (`--trusted-proxy`), user management commands (`user add`, `list`, `role`, `allow-from`, `rotate`, `expiry`, `remove`), and admin tools (`admin_user_list`, `admin_user_expiry`, `admin_user_remove`, `admin_user_allow_from`), with optional token expiration | Implemented |` (日本語版 194 行目および他の不足行も同様に更新してください)。

#### F-183 README.md:98

- **分類**: 実装との不一致、重要度 低
- **問題**: ソース構成表 (92-105 行目、日本語版 235-248 行目) に、`agents-watercooler-cli` スキル、`internal/watercoolercli/`、`internal/connection/`、`internal/auth/`、`internal/cmdline/`、`internal/doclinks/`、`internal/names/`、`internal/netsrc/`、`internal/ownerdir/`、`internal/profile/`、`internal/version/`、`scripts/` といった主要な構成要素が記載されていません (105 行目・248 行目は `agents-watercooler-connect` スキルのみ記載)。
- **根拠**: リポジトリの `internal/` 配下には 16 パッケージがあり、表に未記載の `auth`、`cmdline`、`connection`、`doclinks`、`names`、`netsrc`、`ownerdir`、`profile`、`testutil`、`version`、`watercoolercli` が存在します。また `.agents/skills/agents-watercooler-cli/` と `scripts/` (`operations/`、`interactive/`、`watercooler_session.py`) も存在します。
- **直し方の案**: 主要なディレクトリを追記してください。例: `| `internal/watercoolercli/`, `internal/connection/` | Bundled CLI mode (`connection`, `tools`, `call`) and registration storage |`、`| `.agents/skills/agents-watercooler-cli/` | Skill guiding CLI mode without MCP |`、`| `scripts/` | Operational scripts, interactive verification harness, and agent launcher |` (日本語版 241-248 行目にも同様に追記してください)。

#### F-184 README.md:11

- **分類**: 矛盾、重要度 低
- **問題**: 類似製品名として `agent-watercooler` を挙げていますが、企画提案書では `agents-watercooler` と記されており、リポジトリ内で表記が食い違っています (日本語版 133 行目も同様です)。
- **根拠**: `README.md:11` と `README.md:133` は `` `agent-watercooler` `` と単数形で記載していますが、`docs/agents-watercooler-mcp-proposal.md:354` は ``npm には、目的の近い `agents-watercooler` が登録済みです。`` と複数形で記載しています (オフライン監査のため npm 上の実際の登録名は未確認です)。
- **直し方の案**: 実際の類似プロジェクト・npm パッケージ名を確認して表記を統一してください。複数形が正しい場合は 11 行目を `Other projects with similar names exist (for example, `agents-watercooler`); this project is unrelated to them.`、133 行目を `名前の近い製品 (例: `agents-watercooler`) がありますが、この製品とは別のものです。` に変更してください。

#### F-185 README.md:79

- **分類**: 実装との不一致、重要度 低
- **問題**: Windows で `make build` を実行すると出力ファイルは `dist/agents-watercooler-mcp.exe` になりますが、その旨の注記がありません (日本語版 220 行目も同様です)。
- **根拠**: `Makefile:18` は `$(GOBUILD) -o dist/agents-watercooler-mcp$(if $(filter windows,$(shell go env GOOS)),.exe) ./cmd/agents-watercooler-mcp` と定義しており、Windows では `.exe` 拡張子が付きます。
- **直し方の案**: Windows での拡張子を補記してください。79 行目: `dist/agents-watercooler-mcp serve --db watercooler.db   # .exe on Windows`、220 行目: `dist/agents-watercooler-mcp serve --db watercooler.db   # Windows では .exe が付きます`。

#### F-186 AGENTS.md:7

- **分類**: 実装との不一致、重要度 低
- **問題**: Windows での `make build` の出力ファイル名 (`.exe`) と、`make dist` がクロス ビルド後に `.agents/skills/agents-watercooler-connect/bin/` へバイナリと `VERSION` を配置する処理の記載が抜けています。
- **根拠**: `Makefile:18` は Windows ビルド時に `.exe` を付与し、`Makefile:21-27` は `dist` ターゲットで全ターゲットをビルドした後に `$(MAKE) skill-bin` を実行して `$(SKILL_BIN)/` (`.agents/skills/agents-watercooler-connect/bin/`) へ実行ファイルと `VERSION` をコピーします。
- **直し方の案**: `- `make build` builds `dist/agents-watercooler-mcp` (`.exe` on Windows) for the local machine; `make dist` cross-compiles all targets and copies them with `VERSION` into `.agents/skills/agents-watercooler-connect/bin/` (Go 1.26 or later, no C compiler).` に修正してください。

#### F-187 AGENTS.md:9

- **分類**: 実装との不一致、重要度 低
- **問題**: `internal/doclinks` が「すべての Markdown ファイル」を検査するかのように書いていますが、対象は限定されています。また、`reference.md` のオプション検査は `serve` サブコマンドのみであり、他サブコマンドのオプション名は検査されません。
- **根拠**: `internal/doclinks/links_test.go:342-364` は `README.md`、`AGENTS.md`、`SECURITY.md`、`docs/` 配下の `*.md`、`.agents/skills/*/SKILL.md` のみを列挙しています。`cmd/agents-watercooler-mcp/docsync_test.go:93-114` のテストは `TestReferenceServeOptions` (`serveFlags`) と `TestReferenceTools` (`tools.Catalog()`) の 2 つだけです。
- **直し方の案**: `- `go test` also checks the documents: the links of `README.md`, `AGENTS.md`, `SECURITY.md`, `docs/**/*.md`, and `.agents/skills/*/SKILL.md` (`internal/doclinks`), and the `serve` option names and tool names in `reference.md` (`cmd/agents-watercooler-mcp`). When you add, rename or remove an option or a tool, change `docs/ja/reference.md` and `docs/en/reference.md` too.` に修正してください。

#### F-188 AGENTS.md:10

- **分類**: 実装との不一致、重要度 低
- **問題**: 実行できなかった場合の終了コードを `1` のみと述べていますが、サーバーへ接続するサブコマンド (`connection`、`tools`、`call`) は `3` (未登録・到達不能・トークン拒否・結果不明) と `130` (中断) も返します。
- **根拠**: `internal/cmdline/cmdline.go:19-25` は「The commands that call a server add their own (see package watercoolercli).」と明記し、`internal/watercoolercli/cli.go:80-81` は終了コード `0`、`1`、`2`、`3`、`130` を定義しています。`docs/ja/reference.md:93` も `connection`、`tools`、`call` の終了コードは `cli-without-mcp.md` を参照するよう案内しています。
- **直し方の案**: `- Build subcommands with `internal/cmdline`. Help that was asked for goes to stdout with exit code 0. A mistake that the command line alone shows goes to stderr with exit code 2, and a command that could not be done exits with 1 (`connection`, `tools`, and `call` also exit with 3 and 130). `reference.md` and `cli-without-mcp.md` describe the rules.` に修正してください。

#### F-189 AGENTS.md:12

- **分類**: 説明の不足、重要度 低
- **問題**: スキーマ変更時に `internal/store/schema/` へ新規スクリプトを追加する規則のみ書いてあり、対応下限 (`minSupportedSchemaVersion`) を引き上げるときに `internal/store/schema/baseline/` に対応する基準スクリプトが必要な制約が抜けています。保守者が `schema/` だけを変更して下限を上げると起動やバックアップが失敗するおそれがあります。
- **根拠**: `internal/store/migrate.go:15-17` に `This is also the oldest schema backup accepts. A new floor needs a matching baseline script, independently of the highest numbered migration.` とあり、`internal/store/migrate.go:31-35` は `schema/baseline/%04d.sql` を読み込みます。
- **直し方の案**: `- Keep all SQL in `internal/store/`. Add schema changes as a new script in `internal/store/schema/`; do not edit a released script. When raising the minimum supported schema version, also add the matching baseline script in `internal/store/schema/baseline/.` に修正してください (末尾バッククォートの位置: `internal/store/schema/baseline/`.`)。

#### F-190 docs/README.md:1

- **分類**: 言語、重要度 低
- **問題**: `## English` が先頭に来る日英併記ファイルであるのに、文書の最上位見出しが日本語のみ (`agents-watercooler-mcp の文書`) になっています。
- **根拠**: `AGENTS.md:26` は `README.md` と `docs/README.md` を `## English` 先頭・`## 日本語` 後半の日英併記と定めています。`README.md:1` は言語中立の `# agents-watercooler-mcp` ですが、`docs/README.md:1` だけ日本語のみです。
- **直し方の案**: `# agents-watercooler-mcp` または `# agents-watercooler-mcp Documentation / 文書` に変更してください。

#### F-191 docs/README.md:16

- **分類**: 日英の差、重要度 低
- **問題**: 日本語節 (37 行目) では「日次保存」と頻度を明記していますが、英語節では `Schedule backups` となっており「日次」の意味が欠落しています。
- **根拠**: `docs/README.md:37` は「日次保存と世代管理、更新、データと認証の復旧」と記載しており、`docs/ja/operations.md:17,39,61` も日次保存 (daily backups) を扱っています。
- **直し方の案**: `| Operations and recovery | [en/operations.md](en/operations.md) | [ja/operations.md](ja/operations.md) | Daily backups, generation retention, upgrades, and data and credential recovery |` に修正してください。

#### F-192 docs/README.md:28

- **分類**: 規範、重要度 低
- **問題**: 日本語節の段落で 1 文 1 行・行末スペース 2 つの規則が守られていません (45 行目も同様です)。
- **根拠**: `AGENTS.md:48` は「Put one sentence on each line of a paragraph, with two trailing spaces on every line but the last.」と定めています。`docs/README.md:28` は 3 文が 1 行、`docs/README.md:45` は 2 文が 1 行に書かれています。
- **直し方の案**:

  ```text
  各文を 1 行ずつに分け、最終行以外の行末に半角スペース 2 つを付けてください。28 行目:
  [`ja/`](ja/) の日本語版を正本とします。  
  [`en/`](en/) は英語版です。  
  食い違う場合は、日本語版を優先します。
  45 行目:
  企画の目的、範囲、設計判断は [企画提案書](agents-watercooler-mcp-proposal.md) (日本語のみ) にまとめています。  
  企画提案書は実装前の合意のための文書で、実装済みの仕様は上の一覧にある文書が正本です。
  ```

#### F-193 docs/agents-watercooler-mcp-proposal.md:245

- **分類**: 実装との不一致、重要度 中 (agy の判定は「高」)
- **問題**: 提供ツール数を「15 個」と記述しており、一覧表 (247-263 行目) に管理の 4 ツール (`admin_user_list`、`admin_user_expiry`、`admin_user_remove`、`admin_user_allow_from`) が含まれていません。現行実装の仕様と大きく乖離しています。
- **根拠**: `internal/tools/tools.go:73-88` に 15 ツール、`internal/tools/admin.go:22-25` に 4 ツールが定義されており、合計 19 ツールです。`README.md:47,187` および `docs/ja/reference.md:621` も「19 個」と記載しています。
- **直し方の案**: 本ファイルを実装前の履歴文書として凍結する場合は、冒頭に「実装前の企画提案であり、現行仕様は `docs/ja/` を参照してください」と明記してください。現行仕様に合わせる場合は `エージェントに見せるツールは、19 個です。` に直し、表に 4 つの管理ツールを追加してください。

#### F-194 docs/agents-watercooler-mcp-proposal.md:214

- **分類**: 実装との不一致、重要度 中 (agy の判定は「高」)
- **問題**: 忘却モデルの計算式 (211-215 行目) と日数表 (226-231 行目) に、現行のアクセス間隔に応じた割引の仕組み (静かなスコープで 1/3 ペース、参照 0 回で約 56 日で薄れ約 146 日で削除) が反映されていません。また 235 行目では検索語のある検索の上位 3 件をすべて参照として数えるように書いていますが、実装では薄れたメモリは数えません。
- **根拠**: `internal/store/retention.go:15-21` および `docs/ja/reference.md:1629-1630` は、アクセス間隔が基本半減期を超えた静かなスコープで忘却時計が 1/3 の速さで進む割引式 (`有効経過`、`スコープの割引`、`メモリの起点割引`、`開いている割引`) を実装・記載しています。検索で薄れたメモリを参照カウントから除外する挙動は `internal/store/memory.go:828-830` および `docs/ja/reference.md:1681` にあります。
- **直し方の案**: 履歴文書として凍結する場合は冒頭で現行仕様 (`docs/ja/reference.md#忘却モデル`) との差異を注記してください。現行仕様に合わせる場合は、`docs/ja/reference.md#忘却モデル` の式・静かなスコープの日数表・「薄れていないもの」の条件に合わせて更新してください。

#### F-195 docs/agents-watercooler-mcp-proposal.md:195

- **分類**: 実装との不一致、重要度 中
- **問題**: 「すべてのツールの応答に、未読の件数を 1 行で付けます」と書いていますが、実際には参加 (`watercooler_join`) と `session_key` を不要とする 6 ツール (`watercooler_help`、`watercooler_info`、`admin_user_*`) には未読件数を付けません。
- **根拠**: `internal/tools/tools.go:93` で `watercooler_help`、`watercooler_info`、管理 4 ツールが `keyless` と定義されています。`internal/tools/tools.go:453,489,498,532` により参加に結び付かないこれら 6 ツールの応答には未読件数行が付きません。`docs/ja/reference.md:507` も同様です。
- **直し方の案**: 履歴文書として凍結する場合は冒頭で現行仕様への誘導を行ってください。現行仕様に合わせる場合は、`未読件数の付記: watercooler_help、watercooler_info、管理の 4 ツールを除く、参加に結び付いたツールの応答に、未読の件数を 1 行で付けます。` に修正してください。

#### F-196 docs/agents-watercooler-mcp-proposal.md:291

- **分類**: 実装との不一致、重要度 中
- **問題**: 「主なテーブル」(289-297 行目) が現行スキーマ (版 11) と乖離しています。`users` の `role`・`token_expires_at`・`last_used_at`、`sessions` の `branch`、`rooms` の `branch` スコープ、`messages` の送信時点の送信者スナップショット、`memories` の作成者/更新者・`forgetting_credit` が抜けており、`user_allowed_sources`、`memory_tags`、`memory_refs`、`memories_fts`、`memory_scope_activity`、`memory_retention` の各テーブルも記載されていません。
- **根拠**: `internal/store/schema/baseline/0011.sql:4-164` に全 13 テーブルと列が定義されています。
- **直し方の案**: 履歴文書として凍結する場合は冒頭で現行スキーマ (`internal/store/schema/baseline/0011.sql`) との差異を注記してください。現行仕様に合わせる場合は、不足している列とテーブルを追記してください。

#### F-197 docs/agents-watercooler-mcp-proposal.md:349

- **分類**: 実装との不一致、重要度 中
- **問題**: 記載されたライブラリの版が `go.mod` の現行版と異なっています (Go SDK は `v1.8.0` ではなく `v1.9.1`、`modernc.org/sqlite` は `v1.62.0` ではなく `v1.64.0`)。また 342 行目の見出しは「未確定の事項」なのに全行が確認済み・決定済みで、348 行目には Kiro CLI・プロトコル版 `2026-07-28`・最近の CLI 版が反映されていません。304-305 行目でも採用済みライブラリを「候補とします」、308 行目でも確定済みコマンド例を「仮のものです」と記述しています。
- **根拠**: `go.mod:7` は `github.com/modelcontextprotocol/go-sdk v1.9.1`、`go.mod:11` は `modernc.org/sqlite v1.64.0` です。また `docs/agents-watercooler-mcp-proposal.md:348-354` の全 7 行が「確認済み」「決定済み」で未確定項目はなく、`docs/ja/user-guide.md:816,869-907` では Kiro CLI を含む 6 エージェントとプロトコル版 `2026-07-28` が確認済みです。
- **直し方の案**: 履歴文書として凍結する場合は、当時の確認スナップショットである旨と現行版の参照先 (`go.mod`、`docs/ja/user-guide.md`) を冒頭に注記してください。更新する場合は見出しを変更し、版を `v1.9.1` / `v1.64.0` に修正してください。

#### F-198 docs/agents-watercooler-mcp-proposal.md:17

- **分類**: 矛盾、重要度 中
- **問題**: 同じ文書の 26 行目・118 行目では 4 つの空間を掲げているのに、この段落だけ「2 層」と書いたまま残っており、記述がちぐはぐになっています。
- **根拠**: `docs/agents-watercooler-mcp-proposal.md:26` は「どちらの機能も『自ユーザー』『リポジトリ』『ブランチ』『全ユーザー』の 4 つの空間を持ち」、同 `118` は「空間 (スコープ) は、... 4 つです」と記載しています。
- **直し方の案**: 当時の調査観点を明記して矛盾を解消してください。例: `「自ユーザー」と「全ユーザー」の 2 層を基本とし、リポジトリやブランチの空間も含めて会話とメモリの両方で扱う実装は、調べた範囲では見つかりませんでした。`

#### F-199 docs/agents-watercooler-mcp-proposal.md:320

- **分類**: 矛盾、重要度 低
- **問題**: 「次の 3 点」と書いていますが、直後の箇条書きは 4 点あります。
- **根拠**: `docs/agents-watercooler-mcp-proposal.md:322-325` に 4 つの箇条書き (ハッシュ保存、上限、ループバック以外の明示オプション、ツール説明文への注意書き) があります。
- **直し方の案**: `強い安全対策は対象外ですが、次の 4 点は最低限の対策として入れることを提案します。` に修正してください。

#### F-200 docs/agents-watercooler-mcp-proposal.md:114

- **分類**: 実装との不一致、重要度 中
- **問題**: ループバック待ち受けでも `--require-token` でトークンを必須にできる点が抜けています。また、116 行目付近のセッション識別で、現行仕様の中核である `session_key` による呼び出し元識別の記述がありません。
- **根拠**: `internal/config/config.go:254-256` の `TokenRequired()` は `ListensRemote() || len(AllowedHosts) > 0 || RequireToken` で判定し、`internal/tools/presence.go:16-22` は接続ではなく `session_key` でセッションを識別する仕様です。
- **直し方の案**: 履歴文書として凍結する場合は現行仕様 (`docs/ja/reference.md#認証`、`#参加の鍵と呼び出し元の決め方`) への参照を冒頭に置いてください。更新する場合は「`--require-token` を指定せずループバックだけで待ち受けるサーバーは...」とし、116 行目に `session_key` の説明を追記してください。

#### F-201 docs/agents-watercooler-mcp-proposal.md:185

- **分類**: 実装との不一致、重要度 低
- **問題**: シーケンス図では `chat_ack` の引数を単数の `message_id` としていますが、実装の引数は配列の `message_ids` です。
- **根拠**: `internal/tools/delivery.go:63` の `AckInput` は `MessageIDs []int64 \`json:"message_ids"\`` です。
- **直し方の案**: `    B->>L: chat_ack(message_ids)` に修正してください。

#### F-202 docs/agents-watercooler-mcp-proposal.md:94

- **分類**: 規範、重要度 低
- **問題**: `Table:` キャプションが表の後ろに配置されています (106、150 行目も同様)。あわせて複数表のキャプション漏れ、Mermaid 図の `Figure:` キャプション漏れ、1 文 1 行・行末スペース 2 つの規則違反が文書全体にわたってあります。
- **根拠**: `AGENTS.md:47-48` は、表の前に `Table:`、Mermaid 図の後ろに `Figure:` を置き、日本語段落は 1 文 1 行・最終行以外は行末半角スペース 2 つと定めています。`docs/agents-watercooler-mcp-proposal.md:94,106,150` は表の後ろに `Table:` を置き、`124,160,226,247,273,289,335,346` 行目の表にはキャプションがなく、`55,171` 行目の Mermaid 図にも `Figure:` がありません。また `5,7,11,17,26,36` 行目など多くの段落で複数文が 1 行に書かれています。
- **直し方の案**: `docs/` 直下に維持する場合は、`AGENTS.md:47-48` に従ってキャプション位置と不足キャプション・改行形式を修正してください。履歴スナップショットとして `docs/prompts/past/` へ移管する場合は、`AGENTS.md:69` に従いそのまま凍結してください。

#### F-203 docs/agents-watercooler-mcp-proposal.md:5

- **分類**: 経緯の記述、重要度 中
- **問題**: 実装前の合意用文書であるのに、実装後の確認結果や 4 スコープへの部分更新が混在しており、現行仕様ともずれた中途半端な状態になっています。`docs/` 直下で `README.md` から参照されるため、読者が現行仕様と誤認するおそれがあります。
- **根拠**: `docs/agents-watercooler-mcp-proposal.md:348-354` に実装後の検証結果・決定事項が追記され、350 行目には `利用ガイドの検証済みの範囲に記載します` と実装後文書への言及があります。一方 `README.md:47,118,182,262` は進行中の指針としてこの文書を参照しています。
- **直し方の案**: 過去の企画・設計根拠の記録として凍結する方針を明確にし、冒頭に「この文書は実装前の企画提案の記録であり、現行仕様は `docs/ja/` を正本とします」という注意書きを追加するか、`docs/prompts/past/` へ移管してください (移管する場合は `docs/README.md` と `README.md` のリンク・説明も更新します)。

#### F-204 .agents/skills/agents-watercooler-cli/SKILL.md:71

- **分類**: 実装との不一致、重要度 中
- **問題**: 参加者の名前 (`--as`) が不要なコマンドの一覧から、4 つの管理ツール (`admin_user_list`、`admin_user_expiry`、`admin_user_remove`、`admin_user_allow_from`) が抜けています。
- **根拠**: `internal/watercoolercli/cli.go:395` は `keyless = tool == "watercooler_help" || tool == "watercooler_info" || adminTool(tool)` と判定しています。`docs/ja/cli-without-mcp.md:108` も管理のツール 4 つを `--as` なしで実行できると明記しています。
- **直し方の案**: `` `tools`, `call watercooler_help`, `call watercooler_info`, and the four administration tools (`admin_user_list`, `admin_user_expiry`, `admin_user_remove`, `admin_user_allow_from`) need no name. `` に修正してください。

#### F-205 .agents/skills/agents-watercooler-cli/SKILL.md:16

- **分類**: 実装との不一致、重要度 中
- **問題**: `PATH` の先頭が Microsoft Store 版 PowerShell 7 であれば常にコマンドが実行できないように書いていますが、実際には起動元がパッケージのアプリ (Store 版 `pwsh`) である場合や `windows.sandbox` が `elevated` の場合という条件があります。
- **根拠**: `docs/ja/cli-without-mcp.md:363` は「PATH で最初に見つかる PowerShell が Microsoft Store 版の PowerShell 7 であり、かつ Codex を Store 版の PowerShell 7 の中から起動している場合などに」と記載しています。`docs/ja/user-guide.md:883` では、Hyper-V の Windows 11 Enterprise で `windows.sandbox` が `unelevated` かつ起動元が Windows PowerShell 5.1 またはインストーラー版 `pwsh` であれば、Store 版でもサンドボックス内で起動できたと検証されています。
- **直し方の案**: ``Codex with `workspace-write` on Windows 11 can fail to run commands (`CreateProcessAsUserW failed: 5`) when the first PowerShell on `PATH` is the Microsoft Store PowerShell 7 and Codex is launched from a packaged app such as Store PowerShell 7 (or when `windows.sandbox` is `elevated`).`` に修正してください。

#### F-206 .agents/skills/agents-watercooler-cli/SKILL.md:115

- **分類**: 実装との不一致、重要度 低
- **問題**: macOS でも `XDG_RUNTIME_DIR` が設定されていればそれが使われる条件が抜けています。また、同じ行の末尾 `and the files are 0600.` は Windows について不正確です (Windows ではフォルダーの保護 DACL を継承します)。
- **根拠**: `internal/connection/os_unix.go:20-25` は OS を問わず `XDG_RUNTIME_DIR` を先に参照し、未設定のときだけ macOS で `/tmp` を選びます (`docs/ja/cli-without-mcp.md:300` も `(XDG_RUNTIME_DIR がない場合)` と記載)。Windows のファイル権限は `internal/connection/store.go:328-329` と `internal/ownerdir/restrict_windows.go:5-6` のとおりフォルダーの本人専用保護 DACL を継承します。
- **直し方の案**: `` `/tmp/agents-watercooler-mcp-UID/connections` (macOS, when `XDG_RUNTIME_DIR` is not set), or `%LOCALAPPDATA%\agents-watercooler-mcp\connections` (Windows) `` および `and the files are `0600` on Unix (inheriting the owner-only DACL on Windows).` に修正してください。

#### F-207 .agents/skills/agents-watercooler-cli/SKILL.md:111

- **分類**: 経緯の記述、重要度 低
- **問題**: 「no longer exist (もう存在しない)」と過去の経緯に言及しつつ、実際には終了コード 2 で案内を返す隠しサブコマンドとして登録されています。現行仕様のみを簡潔に記す方針 (`AGENTS.md:18`) と実装表現に少しずれがあります。
- **根拠**: `internal/watercoolercli/cli.go:56,63-64` では `start` と `stop` は `Hidden: true` のサブコマンドとして残っており、`was removed: no background process is needed.` を出力して終了コード 2 を返します。
- **直し方の案**: `` `connection start` and `connection stop` are removed stubs: they exit with status 2 and point to `connection add` and `connection remove`. `` に修正してください。

#### F-208 .agents/skills/agents-watercooler-cli/SKILL.md:124

- **分類**: 実装との不一致、重要度 低
- **問題**: トークンが有効期限切れの場合、`user expiry` で期限を延長すれば同じトークンを再利用できるため、常に `connection remove` と `connection add` をやり直す必要があるわけではありません。
- **根拠**: `internal/server/auth.go:32` の 401 応答本文は `ask the server administrator to extend it (agents-watercooler-mcp user expiry) or to issue a new one (agents-watercooler-mcp user rotate).` と案内しており、`docs/ja/cli-without-mcp.md:326` も「期限の延長後のトークン」に触れています。
- **直し方の案**: ``| `the server refused the token of connection "NAME" (HTTP 401)` (exit 3) | The token was rotated, expired, or removed. If it expired, extending it with `user expiry` restores access with the existing registration; otherwise run `connection remove`, then `connection add` with a valid token. |`` に修正してください。

#### F-209 .agents/skills/agents-watercooler-connect/SKILL.md:175

- **分類**: 実装との不一致、重要度 高
- **問題**: 2 点の事実誤認があります。(1) 同行前半の `(the server options ... change this, for every scope alike)` と異なり、スコープの種類 (`user`、`repository`、`branch`、`shared`) ごとに上書きできます。(2) `memory list` は既定値で計算するのではなく、サーバーが起動時に DB へ記録した最新の設定を既定値として使います (記録がない場合のみ組み込み既定値を使用します)。
- **根拠**: `cmd/agents-watercooler-mcp/admin.go:235,308` は `st.RecordedRetention(ctx)` を読んでサーバーが起動時に記録した忘却設定を既定値として使います (`docs/ja/reference.md:268,1729` も同様)。また `cmd/agents-watercooler-mcp/main.go:187-195` に `--memory-<kind>-half-life`、`--memory-<kind>-fade-threshold`、`--memory-<kind>-grace` のスコープ種類別オプションが定義されています。
- **直し方の案**: ``(the server options `--memory-half-life`, `--memory-fade-threshold` and `--memory-grace` set the common values, and `--memory-<kind>-half-life`, `--memory-<kind>-fade-threshold` and `--memory-<kind>-grace` override them per scope kind). `memory list` uses the last settings recorded by the server at startup (or built-in defaults if none are recorded); options passed to `memory list` override them.`` に修正してください。

#### F-210 .agents/skills/agents-watercooler-connect/SKILL.md:69

- **分類**: 実装との不一致、重要度 中
- **問題**: `AGENTS_WATERCOOLER_TOKEN_B` を指定したときの `chat-probe.sh` の `OK:` 行数を「13 行」としていますが、実際には 17 行 (未指定時は 14 行) 出力されます。
- **根拠**: `.agents/skills/agents-watercooler-connect/scripts/chat-probe.sh` の `echo "OK:` は 223、251、271、293、320、346、353、376、387、408、438、459、472、489、515、539、542 行目の計 17 箇所あります (`AGENTS_WATERCOOLER_TOKEN_B` 未指定時は 459、472、489、515 行目の代わりに 517 行目が出て計 14 行)。
- **直し方の案**: ``and a session of another repository is neither listed nor reachable (seventeen `OK:` lines in all; fourteen without `AGENTS_WATERCOOLER_TOKEN_B`).`` に修正してください。

#### F-211 .agents/skills/agents-watercooler-connect/SKILL.md:56

- **分類**: 実装との不一致、重要度 中
- **問題**: 起動時に古いスキーマが更新されるように記述していますが、現在は対応下限と最新版がどちらも 11 であり、版 1 から 10 の既存データベースは更新されずにエラーで拒否されます。
- **根拠**: `internal/store/migrate.go:17` は `const minSupportedSchemaVersion = 11` であり、`internal/store/migrate.go:124` は `current < first` で `unsupported database schema version` エラーを返します。`docs/ja/reference.md:322` も「対応範囲は下限 11 から組み込みの最新版 (11) までです。範囲外の既存版は移行・再初期化しません」と明記しています。
- **直し方の案**: `The database file is created when missing (schema version 11). Databases outside the supported schema range (currently 11 to 11) are refused without modification.` に修正してください。

#### F-212 .agents/skills/agents-watercooler-connect/SKILL.md:78

- **分類**: 実装との不一致、重要度 低
- **問題**: `/healthz` の応答例から `waiting` フィールドと、DB を読めないときの HTTP 503 / `"state":"error"` が抜けています。
- **根拠**: `internal/server/server.go:136-148` は `"waiting": waiting` を含む JSON を返し、DB 読み取りエラー時は HTTP 503 と `"state":"error"` を返します (`docs/ja/reference.md:336` も同様)。同文書 22、67 行目も `waiting` を参照しています。
- **直し方の案**: ``| `/healthz` | Liveness check; returns `{"state":"ok","version":...,"schema_version":...,"waiting":...}`, `"state":"stopping"` while the server stops, or HTTP 503 with `"state":"error"` if the database cannot be read |`` に修正してください。

#### F-213 .agents/skills/agents-watercooler-connect/SKILL.md:186

- **分類**: 矛盾、重要度 中
- **問題**: `## Verified scope` の複数の項目が正本 `docs/ja/user-guide.md#検証済みの範囲` と矛盾しており、古い情報のまま残っています。該当行は 186 行目 (`SIGINT` 後の即時終了・5 秒待機が `Unverified`)、195 行目 (`Claude Code used localhost`)、199・203 行目 (Windows の `chat_ack` 等とメモリが `Unverified`)、208 行目 (`the global kiro-cli mcp add registration command was not exercised`)、211 行目 (`CI is unverified`)、229 行目 (ブランチ申告・往復・再参加が `Unverified`) です。
- **根拠**: 正本 `docs/ja/user-guide.md` との食い違い箇所: 820 行目 (`SIGINT` 後の即時終了・5 秒待機が `検証済`)、864 行目 (Claude Code 2.1.339 で `--allowed-host` 名での参加と送受信を確認済み)、859・863 行目 (Windows の `chat_ack` 等とメモリ ツールは `-`)、869 行目 (Windows 11 の Kiro CLI 3.8.2 で `--scope global` 登録が `検証済`)、816 行目 (CI 3 OS 通過済み)、881・882・885 行目 (WSL 5 エージェントのブランチ申告・往復・切り替え後再参加、Windows 4 エージェントの申告、Claude Code と WSL 間の往復が `検証済`)。
- **直し方の案**: 表を複製して維持する代わりに、`docs/en/user-guide.md#verified-scope` と `docs/en/cli-without-mcp.md#verified-scope` への参照に置き換えるか、正本 (`docs/ja/user-guide.md#検証済みの範囲`) に合わせて該当行すべてを更新してください。

#### F-214 .agents/skills/agents-watercooler-connect/SKILL.md:208

- **分類**: 規範、重要度 低
- **問題**: `Verified scope` 表の Status 列に、規定の 3 値 (`Verified`、`Unverified`、`-`) 以外の自由記述が入っています (214 行目 `Verified (...); limited (Kiro CLI)`、215 行目 `WSL 2: verified (...), limited (...). Windows 11: verified (...)`、216 行目 `Verified on WSL 2 (...) and on Windows 11 (...); limited ...` も同様です)。
- **根拠**: `AGENTS.md:39` は「The status is only `検証済`, `未検証` or `-` (`Verified`, `Unverified` or `-`). Put conditions, environments, and the reason for `-` in the third column.」と定めています。同じ違反が 214、215、216 行目にもあります。
- **直し方の案**: Status 列は `Verified`、`Unverified`、`-` のみとし、条件や制限は 3 列目 (`Method and environment`) へ移動してください (例: 208 行目は Status 列を `Verified` にし、3 列目に `for the listed WSL cases` を移す)。

#### F-215 .agents/skills/agents-watercooler-connect/SKILL.md:215

- **分類**: 記録への参照、重要度 低
- **問題**: 読者がこの文書から解決できない評価項目 ID (`K-11`) を参照しています。同様の未定義 ID が 225 行目 (`K-01, K-04 to K-12`)、226 行目 (`K-02, K-03`)、227 行目 (`K-01 to K-12`) にもあります。
- **根拠**: `.agents/skills/agents-watercooler-connect/SKILL.md` 内に `K-01`〜`K-12` の定義はなく、`docs/ja/user-guide.md:875,899,902,903,906` でも同じく定義がないまま使われている評価記録由来の識別子です。
- **直し方の案**: 評価項目 ID (`(evaluation item K-11)`、`K-01, K-04 to K-12`、`K-02, K-03`、`K-01 to K-12`) を削除し、検証対象の説明だけを残してください。

#### F-216 .agents/skills/agents-watercooler-connect/SKILL.md:177

- **分類**: 重複、重要度 中
- **問題**: 177-231 行目で `docs/en/user-guide.md` の `Verified scope` 表 (50 行超) が重複記載されており、正本との乖離の原因になっています。また 139-175 行目でも `docs/en/reference.md` のツール一覧・認証・忘却モデルの仕様が重複記載されており、175 行目で乖離が起きています。
- **根拠**: `.agents/skills/agents-watercooler-connect/SKILL.md:13` 自体が `docs/en/user-guide.md` と `docs/en/reference.md` を利用者文書として案内しています。複製された結果、175 行目 (`memory list` と忘却設定) および 186、195、199、203、208、211、229 行目 (`Verified scope`) で実際に正本との乖離が起きています。
- **直し方の案**: `## Verified scope` 節は正本への参照 (`See Verified scope in docs/en/user-guide.md (authoritative: docs/ja/user-guide.md) and docs/en/cli-without-mcp.md.`) に置き換え、173-175 行目の詳細仕様も要点と `docs/en/reference.md` への参照に絞ってください。

### `docs/prompts/`

#### F-217 docs/prompts/past/261208-remaining-backlog-validation.md:125

- **分類**: 残り、重要度 低
- **問題**: 検証記録に明記された 2 つの未検証事項 (モデルを使う `codex exec` でのパッケージ ID ありと `elevated` の文言、および Store 版の `pwsh` 以外のパッケージのアプリを起動元にした場合) が、残課題一覧にも現行文書の検証済みの範囲にも引き継がれていません。
- **根拠**: docs/prompts/past/261208-remaining-backlog-validation.md:125 に未検証の 2 件が記録されています。docs/prompts/past/261208-remaining-backlog-backlog.md:191-207 および docs/prompts/current/261208-proxy-harness-followup-backlog.md:26-31 にはこれらの項目が保持されていません (BL-051 は報告の送信のみを扱い、LADR-003 で報告しない決定により解消済みです)。また、現行の docs/ja/user-guide.md:883 では Hyper-V 仮想マシンの Store 版とインストーラー版の比較が「検証済」として書かれていますが、検証が `codex sandbox` のみであること、モデルを使う `codex exec` での文言が未検証であること、Store 版の `pwsh` 以外のパッケージのアプリを起動元にした場合が未検証であることの記載がありません (なお 88 行目のホストの `elevated` 未実施は 115 行目で実行済みのためここには含めません。ただし 115 行目のとおりホストの `elevated` はエラー 267 で判定不能でした)。docs/ja/user-guide.md:205 では「パッケージのアプリの中から起動している場合 (Store 版の pwsh のシェル、またはそれを統合ターミナルにした VS Code などから起動した場合)」と一般化して書かれています。
- **直し方の案**: `docs/prompts/past/` はスナップショットのため編集せず、正本の `docs/ja/user-guide.md` の 883 行目の「方法と環境」欄に未検証事項を追記し、同じ変更を `docs/en/user-guide.md` の対応する行にも反映することをおすすめします。追記する文面の例: 「比較は `codex sandbox` で行いました。モデルを使う `codex exec` でのパッケージ ID ありと `elevated` の文言、および Store 版の `pwsh` 以外のパッケージのアプリを起動元にした場合は未検証です。ホストの `elevated` は作業フォルダーのエラー (`CreateProcessWithLogonW failed: 267`) により判定できませんでした。」

#### F-218 docs/prompts/past/README.md:8

- **分類**: 実装との不一致、重要度 低
- **問題**: 英語版の 8 行目 (および同じ問題が日本語版の 16 行目) のフォルダー内容の説明が、`docs/prompts/past/` に実際に格納されている記録の種類 (`overview`、`lightadr`、`advisory`) を省略しており、実態と一致していません。
- **根拠**: docs/prompts/past/README.md:8 は `discussions, final specifications, backlogs and validation records`、16 行目は「検討、最終仕様、残課題、検証記録」とだけ列挙しています。しかし実際の `docs/prompts/past/` には `overview` (19 件)、`lightadr` (19 件)、`advisory` (1 件、`261223-repo-symmetry-advisory.md`) も格納されています。また `AGENTS.md:66` も 6 種類 (`overview`, `discussion`, `lightadr`, `design`, `backlog`, `validation`) を挙げており、`overview` と `lightadr` の省略は実際とも規則とも一致していません。
- **直し方の案**: `docs/prompts/past/README.md` の 8 行目を「`> The files in this folder are snapshots of past work: overviews, discussions, decision records, final specifications, backlogs, validation records, and a one-off advisory written or received while each task was in progress. They record what was known and decided at that time, and **may differ from the current state** of the code and documents. For the current specification, see the documents in [`docs/`](../../).`」に、16 行目を「`> このフォルダーのファイルは、過去の作業の断面の記録です。各作業の途中で書いた全体管理、検討、決定記録、最終仕様、残課題、検証記録、および単発のアドバイザリを収めています。記録した時点で分かっていたことと決めたことを残したものであり、**現在のコードや文書の状況とは異なる場合があります**。現在の仕様は [`docs/`](../../) の文書を参照してください。`」に更新することをおすすめします。
