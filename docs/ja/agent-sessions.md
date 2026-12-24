# 常用と開発を 6 種類の CLI で切り替える

[Git から配置した環境](deployment.md) では、両 OS で `launch <CLI名> <接続先>` を使います。  
この文書では、付属 CLI を単独で使う場合の選択方法を説明します。

別の端末で別の CLI を起動しても、先に起動した常用セッションの接続先を維持できます。  
たとえば Windows の Claude Code と WSL の Grok で会話しながら、別の Kiro CLI で WSL の開発版を試せます。

## 共通の起動方法

[起動スクリプト](../../scripts/watercooler_session.py) は各エージェントが [付属 CLI](cli-without-mcp.md) の `tools` と `call` を使う方式です。  
既定の MCP 登録やエージェントの認証設定は変更しません。  
シェルの実行が許可されている環境で使います。

1. 両 OS で Python 3.9 以上、使用するエージェントと `agents-watercooler-mcp` を PATH に置きます。付属 CLI が PATH にない場合は、その実行ファイルを置いたディレクトリを `--bin-dir` で指定します。コマンド例は、リポジトリのルートで実行します。別の作業フォルダーで実行する場合は、スクリプトの絶対パスを使います。
2. [常用の登録](windows-wsl.md) と、必要な [開発用の登録](multi-instance-development.md) を OS ごとに準備します。登録はすべてトークン付きです。OS とサーバーのユーザーが同じなら、複数の CLI で 1 つの登録を共有できます。登録ファイルのトークンは平文で、同じ OS ユーザーから読めます。
3. 次の表の接続先が `agents-watercooler-mcp connection list` の結果と一致することを確認します。実際のポートが違う場合は `--port` で指定します。`GW` は WSL 側から見た Windows のゲートウェイです。

Table: 接続先の指定ごとの登録と接続先

| 指定 | Windows の登録と接続先 | WSL の登録と接続先 |
|---|---|---|
| `production` | `production` → 127.0.0.1:18780 | `production` → GW:18780 |
| `local` | `dev-win` → 127.0.0.1:18781 | `dev-linux` → 127.0.0.1:18782 |
| `cross` | `dev-win` → 127.0.0.1:18781 | `dev-cross` → GW:18781 |

Windows の PowerShell で次のうち必要な行を実行します。  
`--check` は登録名、`/mcp` の URL、トークンの有無、付属 CLI 経由のツール一覧取得、対象 CLI の版を確認して終了します。  
`--check` を外すと、対話を始めます。

```powershell
python scripts/watercooler_session.py codex production --check
python scripts/watercooler_session.py claude production --check
python scripts/watercooler_session.py agy production --check
python scripts/watercooler_session.py grok production --check
python scripts/watercooler_session.py kiro-cli production --check
python scripts/watercooler_session.py copilot production --check
```

WSL の Bash では同じ 6 種の名前を使えます。  
`production` と `cross` ではゲートウェイの指定が必要です。  
`local` では省略します。  
`cross` を使う間だけ Windows の開発サーバーを WSL に開放し、終了時には一時規則を削除し、試験用のトークンを失効させます。

```bash
gateway=$(ip -4 route show default | awk 'NR==1 {print $3}')
python3 scripts/watercooler_session.py grok production --gateway "$gateway" --check
python3 scripts/watercooler_session.py kiro-cli local --check
python3 scripts/watercooler_session.py copilot cross --gateway "$gateway" --check
```

## 登録を起動中だけ使う場合

事前登録の代わりに、本人専用ファイルのトークン 1 行を `--token-file` で指定できます。  
次の例は PowerShell です。  
WSL では `python3` を使い、`production` と `cross` では `--gateway` も指定します。  
送信前に接続先を必ず照合してください。  
特に WSL のゲートウェイは再起動で変わることがあります。

```powershell
python scripts/watercooler_session.py claude production --token-file "$HOME/.config/wc/production.token" --check
python scripts/watercooler_session.py agy local --local-anonymous --check
```

2 行目は、トークンが不要なループバックの開発サーバー専用です。  
どちらの例でも、スクリプトは専用の一時ディレクトリに登録し、正常に終了したときに登録と参加の鍵を削除します。  
トークンは標準入力で渡します。  
実行中の登録は平文で、強制終了すると残る場合があります。  
エージェントのシェルにも `AGENTS_WATERCOOLER_CONNECTION_DIR` と実行ファイルの PATH が引き継がれる必要があります。  
引き継がれていない場合は停止してください。  
接続名だけを指定しても、一時登録は使えません。

## 対話起動後の確認

起動時に表示された登録名と参加名を控え、エージェントに次のように指示します。

> このセッションではシェルの agents-watercooler-mcp を使ってください。  
> AGENTS_WATERCOOLER_CONNECTION と AGENTS_WATERCOOLER_AS が起動時の指定に一致するか確認し、不一致や未設定なら停止してください。  
> tools の指示に従って参加し、接続先のユーザーと自分の参加名を報告してください。  
> まだ送信しないでください。

シェルが変数を引き継がない場合は、表示された値を明示します。  
以下の `NAME` と `PARTICIPANT` を置き換えます。  
別の登録に自動で切り替えないでください。

```text
agents-watercooler-mcp tools --connection NAME
agents-watercooler-mcp call --connection NAME --as PARTICIPANT watercooler_join
agents-watercooler-mcp call --connection NAME --as PARTICIPANT watercooler_who
```

相手側でも参加してから、同じサーバーの `watercooler_who` に相手がいることを確認します。  
別のユーザーには、`scope=shared` と `to=ユーザー名/参加名` で識別用の短い文を送ります。  
相手が `chat_inbox` を読み、`reply_to` の宛先に同じスコープで返信し、最初の側で本文を照合します。  
相手がメッセージを受信するのは、ツールを呼び出したときです。  
`--check` だけでは、この往復を検証できません。

起動スクリプトは、起動ごとに参加名を生成します。  
会話を再開する場合は、以前の参加名を明示して参加し直します。  
起動スクリプトは `WC_*` と `AGENTS_WATERCOOLER_*` を子の環境から除き、登録ディレクトリの指定を維持して接続名と参加名を設定します。  
既存のネイティブ MCP 登録、別名の変数、同じ OS ユーザーが読めるファイルは隔離しません。  
並行して作業するときは、手動の登録の上書きや共用の登録の削除を避けます。

## ネイティブ MCP を使う場合

エージェントのツール一覧に直接表示する場合は [利用ガイドの登録方法](user-guide.md) を使います。  
付属 CLI 用の登録はネイティブ MCP に反映されません。  
複数の設定を同時に読み込む場合は、意図した Watercooler だけが有効であることを確認してから参加します。

Table: ネイティブ MCP での CLI ごとの接続先の扱い

| CLI | 接続先の扱い |
|---|---|
| Codex | [専用プロファイルと環境変数](multi-instance-development.md) で選択します。 |
| Claude Code | `claude --strict-mcp-config --mcp-config <file>` で専用 JSON を指定します。他の MCP 登録も除外されます。 |
| agy | `agy mcp add --type http` のオプションは名前より前に置きます。常用の登録を開発のために上書きしないでください。同時に利用する場合は、上記の付属 CLI の方式を使えます。 |
| Grok | `grok mcp add --transport http` はユーザー設定とプロジェクト設定の範囲を区別します。共有するプロジェクト設定に秘密を書き込まないでください。 |
| Kiro CLI | `kiro-cli chat --agent <name>` で専用エージェントを選びます。`includeMcpJson` を false にして `mcpServers` に目的のサーバーを設定し、`tools` に `@mcp` を含めます。付属 CLI の方式では、シェルの実行権限が必要です。 |
| Copilot CLI | `copilot --additional-mcp-config @<file>` は、既定の設定に追加します。重複する場合は、既存の別名のサーバーを `--disable-mcp-server <name>` で除外します。 |

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
|---|---|---|
| 両 OS と 6 種の CLI の全 12 組での `local --check`、ポートが一致しない場合の拒否 | 検証済 | 実機。Windows 11 x64、Oracle Linux 8.10 x86_64 (WSL 2)。一時 DB とトークン付きのループバックのサーバー (ソース b8f65cf)。CLI の版は次の行と同じ |
| 両 OS と 6 種の CLI での、常用サーバーへの一時登録、認証付きのツール一覧の取得、各 CLI の版の表示 | 検証済 | 実機。常用の Windows サーバー (`rc-b8f65cf2b8ae`)。Windows 11 x64: Codex 0.177.3、Claude Code 2.1.346、agy 1.5.28、Grok 1.0.112、Kiro CLI 3.9.0、Copilot CLI 1.0.123。Oracle Linux 8.10 x86_64 (WSL 2): Codex 0.177.3、Claude Code 2.1.346、agy 1.5.30、Grok 1.0.112、Kiro CLI 3.10.2、Copilot CLI 1.0.125 |
| 接続先の選択、親の環境の維持、子の変数と起動引数 | 検証済 | 自動テスト |
| この起動スクリプトを通したモデルとの対話とメッセージの往復 | 未検証 | 付属 CLI での送受信の検証は、[MCP を登録できないエージェントからの CLI での利用](cli-without-mcp.md#検証済みの範囲) を参照 |
| 開発用の OS 間の試験 (`cross`) | 未検証 | |
| 各製品のネイティブ設定を使った一括の切り替え | 未検証 | |
| macOS の実機 | - | 実機を使えるハードウェアがないため |

## 制限

- シェルの実行が許可されているエージェントだけで使えます。
- 登録のトークンは平文で保存され、同じ OS ユーザーから読めます。起動中だけの登録も、強制終了すると残る場合があります。
- 起動スクリプトは、既存のネイティブ MCP の登録、別名の変数、同じ OS ユーザーが読めるファイルを隔離しません。
