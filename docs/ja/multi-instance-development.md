# 常用を続けながら開発版をデバッグする

`production` と `develop` は運用上の呼び名です。  
サーバーを分けるには、プロセスごとに別の DB と待ち受け先を指定します。  
登録名だけを変えても、データは分離されません。  
常用の起動手順は [Windows と WSL](windows-wsl.md) を参照してください。

Table: 用途ごとの構成

| 用途 | 実行ファイルと DB | 接続先の例 | ユーザー / CLI 登録 |
|---|---|---|---|
| Windows production | PATH / production.db | 127.0.0.1:18780 | desktop / production |
| Windows develop | win-dev.exe / win.db | 127.0.0.1:18781 | tester / dev-win |
| WSL develop | linux-dev / linux.db | 127.0.0.1:18782 | tester / dev-linux |

[常用と開発を 6 種類の CLI で切り替える](agent-sessions.md) では、Codex、Claude Code、agy、Grok、Kiro CLI、Copilot CLI の起動方法を説明します。

## OS ごとに作業領域を作る

Go 1.26 以上を使い、それぞれのリポジトリのルートで実行します。  
常用の実行ファイルや認証情報はコピーしません。  
例では毎回新しい領域を作ります。  
登録名が使用中の場合は、すべての手順で別の名前に替えます。  
`connection list` と各ポートを確認し、使用中のポートがあれば、そのプロセスを停止せずに空いているポートを選択します。

**Windows · PowerShell 7**

```powershell
$work = Join-Path $env:LOCALAPPDATA ("wc-dev-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $work
$dev = Join-Path $work 'win-dev.exe'
$dbDev = Join-Path $work 'win.db'
go build -gcflags 'all=-N -l' -o $dev ./cmd/agents-watercooler-mcp
if ($LASTEXITCODE) { throw 'Build failed' }
& $dev connection list
Get-NetTCPConnection -State Listen -LocalPort 18781 -ErrorAction SilentlyContinue
$key = & $dev user add tester --db $dbDev
if ($LASTEXITCODE) { throw 'Check development DB' }
$dev
$dbDev
```

**WSL · Bash**

```bash
work=$(mktemp -d) || exit 1
dev="$work/linux-dev"
db_dev="$work/linux.db"
go build -gcflags 'all=-N -l' -o "$dev" ./cmd/agents-watercooler-mcp || exit 1
"$dev" connection list
ss -ltn 'sport = :18782'
key=$("$dev" user add tester --db "$db_dev") || exit 1
printf '%s\n' "$dev" "$db_dev"
```

## デバッガーから起動する

それぞれの端末を開いたままにし、同じ OS の Go デバッガーで既存のバイナリの実行を選択します。  
プログラムには出力された 1 番目のパスを、作業ディレクトリにはリポジトリのルートを指定します。  
引数は次のとおりです。  
`<DB>` には、2 番目の絶対パスを 1 つの引数として渡します。

```text
Windows  serve --db <DB> --listen 127.0.0.1:18781 --require-token
WSL      serve --db <DB> --listen 127.0.0.1:18782 --require-token
```

たとえば、別の端末で `dlv exec "<PROGRAM>" -- serve --db "<DB>" --listen 127.0.0.1:18781 --require-token` を実行し、`continue` で進めます。  
WSL では 18782 を使います。  
デバッガーを使わない起動でも、同じ引数を使えます。  
最適化を無効にしたビルドは、配布には使いません。

## 接続と分離を確かめる

元の端末で、`state` が `ok` であることを確認してから登録します。  
[付属 CLI](cli-without-mcp.md) はトークンを本人用ファイルに平文保存します。  
このファイルは、同じ OS ユーザーのプロセスから読めます。  
MCP クライアントを使う場合も、専用の設定に同じ URL と開発用トークンを登録し、その設定だけを読み込んで起動します。

**Windows · PowerShell**

```powershell
Invoke-RestMethod http://127.0.0.1:18781/healthz
$key | & $dev connection add --name dev-win --url http://127.0.0.1:18781/mcp --token-stdin
Remove-Variable key
& $dev call --connection dev-win --as probe watercooler_join
& $dev call --connection dev-win --as reader watercooler_join
& $dev call --connection dev-win --as probe chat_send to=reader body=win-check
& $dev call --connection dev-win --as reader chat_inbox
```

**WSL · Bash**

```bash
curl -fsS http://127.0.0.1:18782/healthz
printf '%s\n' "$key" | "$dev" connection add --name dev-linux --url http://127.0.0.1:18782/mcp --token-stdin
unset key
"$dev" call --connection dev-linux --as probe watercooler_join
"$dev" call --connection dev-linux --as reader watercooler_join
"$dev" call --connection dev-linux --as probe chat_send to=reader body=linux-check
"$dev" call --connection dev-linux --as reader chat_inbox
```

両方の参加結果でユーザーが `tester` であることを確認します。  
各 `reader` に届くのは、その OS の識別用の文字列だけです。  
`connection status --name dev-win` と `connection status --name dev-linux` は、各 OS で登録先の URL を確認するために使います。  
版が同じでもポートと DB が異なります。  
宛先やユーザーが想定と異なる場合は、送信する前に中止します。

開発プロセスをブレークポイントで一時停止し、Windows から `Invoke-RestMethod http://127.0.0.1:18780/healthz` が `ok` を返すことを確認します。  
常用のポートが異なる場合は、そのポートを指定します。  
常用の参加者から `watercooler_who` を呼び出し、上の開発用の参加者が加わっていないことも確認します。

## 必要な場合だけ WSL から Windows の開発版に接続する

1. Windows develop だけを停止します。Windows と WSL の [接続先を決める](windows-wsl.md#接続先を決める) 手順で両アドレスを取得し、開発用 PowerShell で `$guest` と `$gateway` に設定します。常用の初期化は行いません。下のコマンドで開発 DB に専用ユーザーを追加します。

```powershell
$cross = & $dev user add guest --db $dbDev
& $dev user allow-from tester 127.0.0.1 --db $dbDev
& $dev user allow-from guest "$guest" --db $dbDev
```

2. すでに guest がある場合、上の `user add` の行は `$cross = & $dev user rotate guest --db $dbDev` に置き換えます。発行と許可元の設定を確認してから、Windows と WSL の [通信範囲を制限して手動起動する](windows-wsl.md#通信範囲を制限して手動起動する) 手順と同じ受信制限を確認します。管理者 PowerShell の規則作成例で名前と表示名の両方を `WatercoolerDevWSL`、ポートを 18781 に替え、一時規則を作ります。通常権限のデバッガーで Windows develop の引数だけを `serve --db "<DB>" --listen 0.0.0.0:18781 --allow-remote` に替えます。すべての IPv4 インターフェイスで暗号化のない HTTP を使うため、範囲を限定できない場合は中止します。
3. 開発用 PowerShell で実行します。`wsl.exe` の既定のディストリビューションで、PATH 上の CLI を使います。

```powershell
$cross | wsl.exe --exec agents-watercooler-mcp connection add --name dev-cross --url "http://${gateway}:18781/mcp" --token-stdin
Remove-Variable cross
& $dev call --connection dev-win --as reader watercooler_join
wsl.exe --exec agents-watercooler-mcp call --connection dev-cross --as peer watercooler_join
wsl.exe --exec agents-watercooler-mcp call --connection dev-cross --as peer chat_send scope=shared to=tester/reader body=cross-check
& $dev call --connection dev-win --as reader chat_inbox
& $dev call --connection dev-win --as reader chat_send scope=shared to=guest/peer body=received
wsl.exe --exec agents-watercooler-mcp call --connection dev-cross --as peer chat_inbox
```

4. Windows で `cross-check`、WSL で `received` を確認します。途中で失敗した場合も Windows develop を停止し、管理者 PowerShell で `Remove-NetFirewallRule -Name WatercoolerDevWSL` を実行します。WSL で `agents-watercooler-mcp connection remove --name dev-cross` を実行します。再開時はループバックの引数に戻します。

## 作業を終える

両デバッガーで開発プロセスを終了します。  
Windows の `& $dev connection remove --name dev-win` と WSL の `"$dev" connection remove --name dev-linux` で開発登録だけを削除します。  
登録を削除しても、DB の中のトークンは有効なままです。  
再利用する場合は [user rotate](reference.md) で再発行します。  
[OS ごとに作業領域を作る](#os-ごとに作業領域を作る) 手順のポート確認と、[接続と分離を確かめる](#接続と分離を確かめる) 手順の常用確認を繰り返し、開発用の待ち受けがなく、常用に接続できる状態に戻ったことを確認します。

## Codex の親と検証用の子を分ける

常用の親は production で調整を続け、検証用の子だけを develop に接続します。  
親自身が試験の相手になる場合も、別のセッションを使います。  
付属 CLI の `--connection` と Codex の `--profile` は別の設定です。

次に示すのは、Codex CLI 0.177.3 の例です。  
各 OS の Codex 設定ディレクトリ (`CODEX_HOME`、既定はホーム直下の `.codex`) に `wc-production.config.toml`、`wc-local.config.toml`、必要な場合だけ `wc-cross.config.toml` を作ります。  
既存設定は上書きせず、共通設定に対象の MCP が重複登録されていないことを確認します。

```toml
[mcp_servers.agents-watercooler]
url = "http://127.0.0.1:18780/mcp"
enabled = true
bearer_token_env_var = "WC_PRODUCTION_TOKEN"
```

各ファイルには上の登録を 1 つだけ記述し、次の表に合わせて URL と変数名を替えます。  
`GW` は [NAT で調べた Windows のアドレス](windows-wsl.md) に置換します。

Table: 接続先の指定ごとのアドレスと変数

| 指定 | Windows | WSL | 変数 |
|---|---|---|---|
| production | 127.0.0.1:18780 | GW:18780 | `WC_PRODUCTION_TOKEN` |
| local | 127.0.0.1:18781 | 127.0.0.1:18782 | `WC_LOCAL_TOKEN` |
| cross | 127.0.0.1:18781 | GW:18781 | `WC_CROSS_TOKEN` |

各側のトークンはリポジトリ外の所有者専用フォルダーに `production.token`、`local.token`、`cross.token` として別々に保管します。  
上の手順と併用する場合は、変数を消す前に保管します。  
cross で使うのは、Windows では tester、WSL では guest の認証情報です。  
Windows は本人用 ACL、WSL はディレクトリ 0700、ファイル 0600 を使います。  
この設定でも、同じ OS ユーザーからは読めます。

次は Python 3 の起動例です。  
`select_wc.py` として保存し、`python select_wc.py local <秘密のディレクトリ>` で起動します。  
WSL では `python3` を使います。  
引数に秘密の値は渡しません。  
選択を省略した場合や、登録が想定と異なる場合は、Codex を起動しません。

```python
import argparse, json, os, shutil, subprocess
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument("target", choices=["production", "local", "cross"])
parser.add_argument("directory", type=Path)
parser.add_argument("--gateway")
parser.add_argument("--check", action="store_true")
a = parser.parse_args()
win = os.name == "nt"
host = "127.0.0.1" if win or a.target == "local" else a.gateway
if not host:
    parser.error("Supply --gateway for the Windows endpoint")
port = {"production": 18780, "local": 18781 if win else 18782, "cross": 18781}[a.target]
env = {k: v for k, v in os.environ.items()
       if not k.upper().startswith(("WC_", "AGENTS_WATERCOOLER_"))}
var = "WC_" + a.target.upper() + "_TOKEN"
env[var] = (a.directory / (a.target + ".token")).read_text(encoding="utf-8").strip()
if not env[var]:
    parser.error("Empty token")
exe = shutil.which("codex.exe" if win else "codex")
if win and not exe:
    script = Path(shutil.which("codex.cmd")).parent / "node_modules/@openai/codex/bin/codex.js"
    cmd = [shutil.which("node"), str(script)]
else:
    cmd = [exe]
cmd += ["--profile", "wc-" + a.target]
rows = json.loads(subprocess.check_output(cmd + ["mcp", "list", "--json"], env=env))
active = [r for r in rows if r["enabled"] and r["name"].startswith("agents-watercooler")]
if len(active) != 1:
    parser.error("Expected exactly one Watercooler registration")
transport = active[0]["transport"]
if (transport.get("url") != f"http://{host}:{port}/mcp" or
        transport.get("bearer_token_env_var") != var):
    parser.error("Check endpoint and credential variable")
if a.check:
    print(a.target, transport["url"])
else:
    raise SystemExit(subprocess.call(cmd, env=env))
```

WSL から Windows に接続する場合は `--gateway "$gateway"` を追加します。  
まず `--check` で登録を照合し、次に通常起動で `watercooler_join` と往復を確認します。  
検査対象は上の命名規則の登録と環境変数です。  
別名の登録や他の秘密は、別途確認します。  
この例は設定の取り違えを防ぐためのもので、同じユーザーの子を隔離する仕組みではありません。  
Windows の npm 版では `codex.cmd` と同じディレクトリを基準に Node.js の配置を確認してください。

中断した場合にも一時規則や登録を見つけられるように、試験を始める前に対象の名前だけを記録します。  
試験ごとに guest の新規発行または `user rotate` を行い、終了時は、Windows develop を停止した後に `& $dev user rotate guest --db $dbDev | Out-Null` で旧トークンを失効させます。  
終了コードを確認し、両側から試験用の秘密と設定だけを取り除きます。  
tester の秘密も試験用に共有した場合は同様に失効させ、次のローカル試験で再登録します。

## DB の対応範囲を変えるとき

- [移行処理](../../internal/store/migrate.go) は対応下限の完全な初期スキーマと、それより新しい移行を読み込みます。現行の下限は 11 です。通常の変更は `internal/store/schema/` に新しい SQL を追加します。公開済み SQL は変更しません。下限を上げる場合は利用中の DB への影響を先に判断し、対応する `schema/baseline/` と下限定数、日英の対応表をそろえます。
- [基準版のテスト](../../internal/store/baseline_test.go) で旧経路と直接構築のテーブル、制約、索引、トリガー、全文検索、初期データを比較します。追加移行の一度だけの適用、失敗時のロールバック、既存データ保持も確認します。履歴のテスト範囲が、そのまま製品の対応範囲になるわけではありません。
- 起動、管理コマンド、保存のそれぞれで、下限未満の版と未知の新しい版の DB を変更せずに拒否することを検査します。保存では、WAL の確定済みの変更を含めて未確定の変更を除くこと、保存中も書き込みを続けられること、保存したファイル単体で復旧できること、競合、破損、外部キー違反の場合に既存の出力を保護することを確認します。`go test -count=1 ./internal/store ./cmd/agents-watercooler-mcp` で検査します。

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
|---|---|---|
| 常用サーバーと両 OS の開発用サーバーの分離、WSL と Windows の開発版の往復、常用を維持した開発版の停止 | 検証済 | 実機。Windows 11 x64、Oracle Linux 8.10 x86_64 (WSL 2)。常用は `rc-b8f65cf2b8ae` |
| デバッグ ビルド、ループバックでの CLI の登録と送受信、稼働中のバックアップ、複製からのユーザー一覧の取得 | 検証済 | 自動の検査。Windows 11 x64 の一時 DB。Go 1.27.4、ソース b8f65cf |
| 掲載例の `--check` での、Codex の 3 つのプロファイルの選択 | 検証済 | 実機。Windows 11 x64、Oracle Linux 8.10 x86_64 (WSL 2) の一時設定。Codex CLI 0.177.3 |
| 掲載した Python の例での対話の起動 | 未検証 | |
| 掲載例全体の通しの実行、Delve での停止中の確認 | 未検証 | |
| macOS | - | Windows と WSL に限定した構成のため |

## 制限

- Windows と WSL に限定した構成です。
- 登録名を変えるだけでは、データは分離されません。プロセスごとに別の DB と待受先が必要です。
- 掲載した起動例は、設定の取り違えを防ぐためのものです。同じ OS ユーザーのプロセスは隔離しません。
