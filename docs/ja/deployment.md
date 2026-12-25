# Git から Windows と WSL の運用環境を構築する

[配置ツール](../../scripts/operations/deploy.py) は Windows に常用サーバーを 1 台置き、Windows と WSL 2 の両方から利用するためのスクリプトを配置します。  
開発用の作業ツリーを切り替えても、配置済みのコピーで起動できます。  
この構成は、[手動で接続する手順](windows-wsl.md) とは別の例です。  
手動で起動したサーバーを、同じポートで動かしたままにしないでください。

Table: 復元の目的と必要なもの

| 復元したいもの | 必要なもの |
|---|---|
| 運用スクリプト | このリポジトリ。既存環境の修復には配置台帳も使用 |
| 新規の同等環境 | 実行ファイル 2 本と SHA-256、ディストリビューション名、ポート、保持世代数 |
| 以前の会話、メモリ、認証 | 別途保護した DB の保存と対応する版、認証の変更記録。必要に応じてトークンを再発行 |

## 配置の準備

Windows 11 x64、PowerShell 7、Windows の Python 3.12 以上 (`python.exe` と同じ場所の `pythonw.exe` が必要)、WSL 2 NAT の Linux x86_64、WSL の Python 3.11 以上、`ip`、`wslinfo` を使います。  
各 CLI のインストールとサインインは各 OS で行います。  
この構成のタスク名と受信規則名は、マシンの中で一意にします。  
常用環境は 1 組だけです。

リポジトリのルートで、[検証した配布物](release.md) の Windows amd64 と Linux amd64 を使うか、次の例で同じソースから両方を作ります。  
例は Go 1.26 以上と Git を使います。  
新しい PowerShell で実行してください。  
ダウンロードした場合は、下の計算結果を信頼できる配布元の値と照合してから続けます。

```powershell
$ErrorActionPreference = 'Stop'
$version = 'rc-' + (git rev-parse --short=12 HEAD)
$flags = "-s -w -X github.com/hondarer/agents-watercooler-mcp/internal/version.Version=$version"
$env:CGO_ENABLED = '0'
$env:GOARCH = 'amd64'
$env:GOOS = 'windows'
go build -trimpath -ldflags $flags -o dist/agents-watercooler-mcp-windows-amd64.exe ./cmd/agents-watercooler-mcp
if ($LASTEXITCODE) { throw 'Windows build failed' }
$env:GOOS = 'linux'
go build -trimpath -ldflags $flags -o dist/agents-watercooler-mcp-linux-amd64 ./cmd/agents-watercooler-mcp
if ($LASTEXITCODE) { throw 'Linux build failed' }
Remove-Item Env:GOOS,Env:GOARCH,Env:CGO_ENABLED
```

`wsl.exe --list --quiet` で対象の名前を確認します。  
ポートと保存する世代数は、初回に決めます。  
次の例の値は既定値です。  
`--disposable` は、明示的に破棄可能な試行環境だけで指定します。

```powershell
$win = 'dist/agents-watercooler-mcp-windows-amd64.exe'
$linux = 'dist/agents-watercooler-mcp-linux-amd64'
$deploy = 'scripts/operations/deploy.py'
$site = @(
  '--distro', (Read-Host 'WSL distribution'),
  '--windows', $win, '--windows-sha256', (Get-FileHash $win -Algorithm SHA256).Hash,
  '--linux', $linux, '--linux-sha256', (Get-FileHash $linux -Algorithm SHA256).Hash,
  '--production', '18780', '--win-dev', '18781', '--wsl-dev', '18782', '--keep', '7'
)
python -B $deploy @site --test
if ($LASTEXITCODE) { throw 'Test failed' }
python -B $deploy @site
```

`--test` を付けると、一時領域で Windows 側の配置と修復、ループバックでの検証を行います。  
引数の末尾の `--test` を外すと、実際の配置先との比較だけを行います。  
競合した場合は、所有者と差分を確認します。  
既存のファイルを強制的に取り込む操作はありません。

## 配置と初回起動

通常権限で次の行を順番に実行します。  
各行の終了コードが 0 であることを確認し、失敗した場合は、次に進まずに原因を調べてください。

```powershell
python -B $deploy @site --apply
$root = Join-Path $env:LOCALAPPDATA 'agents-watercooler-mcp'
$wc = Join-Path $root 'ops/wc.ps1'
& $wc preflight
& $wc install
& $wc nat
& $wc nat apply
& $wc enable
& $wc status
```

- `--apply` は Windows の `$root` に運用処理、初期バイナリ、付属 CLI、秘密を含まない `deployment.json` と `ops/site.json` を配置します。WSL 側の付属 CLI はホーム配下の `.local/share/agents-watercooler-mcp/clients/` に置きます。`preflight` は WSL NAT、同名タスク、設定と受信規則の競合を確認します。
- `install` は、初回に専用の DB と OS 別のユーザーと秘密を作り、Codex の専用設定と WSL の起動ファイルを配置します。秘密は OS の間で共有しません。すでに管理している環境では、DB を維持します。`nat` は比較だけを行います。Windows 側の WSL アダプターと実測したサブネットを確認し、信頼できる場合だけ `nat apply` を実行します。受信規則を変更するときに昇格します。受信規則は、ゲートウェイのアドレス、送信元の範囲、ポート、プログラムで絞ります。WSL のアダプターは PC の再起動で作り直されるため、規則にはアダプターを指定しません。`0.0.0.0` で待ち受ける HTTP は暗号化されません。
- `enable` は、ログオン時の起動と日次のタスクを登録し、起動、認証、初回保存を確認します。`status` で PID、版、タスクを確認します。ログオン時の起動では、WSL も起動し、ネットワークと受信規則を確認してから待ち受けを始めます。日次の処理は、5 分ごとに当日分とサーバーの応答を確認します。応答がなければ起動を依頼し、その回は終了コード 1 で終わります。理由は `$root/production/logs/tasks.log` に残ります。保守のときは `stop` と `start` を使います。`stop` で止めたサーバーは、`start` を実行するまで起動しません。

## エージェントを選ぶ

`launch <agent> <target>` で、`codex`、`claude`、`agy`、`grok`、`kiro-cli`、`copilot` のいずれかと、`production`、`local`、`cross` のいずれかを必ず指定します。  
`--check` を外して対話を始めます。  
Codex では、専用の MCP プロファイルが既定です。  
`--companion` を付けると、他の 5 種と同じ [付属 CLI 経由](agent-sessions.md) に切り替わります。

```powershell
& $wc launch codex production --check
& $wc launch claude production --check
```

```bash
python3 "$HOME/.config/agents-watercooler-mcp/launch.py" codex production --check
python3 "$HOME/.config/agents-watercooler-mcp/launch.py" grok production --check
```

`local` は各 OS のループバック開発用です。  
Windows は `$root/develop/server.exe`、WSL はホーム配下の `.local/share/agents-watercooler-mcp/develop/server` に開発ビルドを置き、各ディレクトリの `local.db` と指定した開発ポートで手動起動します。  
この構成の local はトークンを使いません。  
[トークン付きの独立した開発例](multi-instance-development.md) と区別してください。

`cross` は両 OS から Windows develop を試す場合に限ります。  
Windows develop を停止してから `& $wc cross-on` を実行し、専用の受信規則と認証情報を用意します。  
開発版を `serve --listen 0.0.0.0:18781 --allow-remote --db <develop内のcross.dbの絶対パス>` で起動します。  
終了時は開発版を停止し、`& $wc cross-off` で規則を外してトークンを失効させます。  
中断した場合も、`cross.json` があれば、後片付けが済んだかを確認します。

## 修復・保守

既存の `deployment.json` が残っていれば、バイナリを再取得せずにスクリプトを復元できます。  
Git の信頼する版を選んでから実行します。

```powershell
python -B scripts/operations/deploy.py --repair
python -B scripts/operations/deploy.py --repair --apply
& $wc sync
& $wc status
```

`sync` は記録済みの経路を使い、WSL ランチャー、専用プロファイルと WSL 用トークンを同期します。  
接続先以外の Codex 設定は保持します。  
NAT が変わった場合と、スクリプトを更新した場合は、`nat` を実行します。  
`Firewall change required: True` と表示されたら `nat apply` を実行し、両 OS で再確認します。  
実行中の監視プロセスは、再起動するまで元のコードで動作します。

Table: 操作の条件と効果

| 操作 | 条件・効果 |
|---|---|
| `daily` | 当日分とサーバーの応答を確認。同日分が検証済みなら再作成しない。応答がなければ起動を依頼し、終了コード 1 で終わる。`stop` の後と保守中は何もしない |
| `rotate windows` / `rotate wsl` | 該当 OS のトークンを再発行。対象 CLI を再起動 |
| `update <tag>` | 明示した正式版の Windows amd64 を照合し、更新前の一組を退避。付属 CLI は別管理 |
| `restore <name>` | 日次または更新前のフォルダー名を再入力して復旧。保存後の変更は失われる |
| `reset` | 破棄可能な初期版の試行だけ。明示確認後に常用 DB、秘密、保存、タスク、専用設定を削除 |

[運用と復旧](operations.md) の注意点を確認してください。  
配置台帳の設定と初期版のハッシュは固定です。  
バイナリが失われた場合は、初回と同じ引数で再配置します。  
台帳と設定の両方が失われた場合、手順は Git から復元できますが、以前の端末固有の値、秘密、DB は復元できません。

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
|---|---|---|
| 配置、欠けたファイルの修復、変更の検出、旧構文の拒否、Codex の送受信、保存、復旧、停止の検出と起動の依頼 | 検証済 | 自動テスト。スキーマ 11 の一時 DB。Windows 11 x64 (Python 3.14)、Oracle Linux 8.10 x86_64 (WSL 2 NAT、Python 3.12) |
| 常用サーバーの稼働を維持した同期、両 OS での [6 種の CLI](agent-sessions.md) の `production --check` | 検証済 | 実機。環境は上の行と同じ。Windows サーバー `rc-b8f65cf2b8ae` |
| 正式版への実際の更新 | 検証済 | 実機。環境は上の行と同じ。停止していたサーバーを `v20261213.0.0` から `v20261223.0.0` に、稼働中で参加中のセッションがないサーバーを `v20261223.0.0` から `v20261225.0.0` に更新 |
| アダプターを指定しない受信規則での両 OS からの接続、強制終了したサーバーの検出と起動 | 検証済 | 実機。環境は上の行と同じ。Windows サーバー `v20261223.0.0`。監視プロセスとサーバーを終了し、PID の記録が残った状態で `daily` を実行 |
| 新規の PC での全手順、PC の再起動とログオンの後の自動起動、実際の NAT の変更 | 未検証 | |
| 参加中のセッションがあるサーバーの更新、実データの復旧と破棄 | 未検証 | |
| macOS | - | Windows 専用の運用処理のため |

## 制限

- Windows 専用の運用処理です。Windows と、同じ PC の WSL 2 (NAT) だけを対象にします。
- 既存のファイルを強制的に取り込む操作はありません。競合した場合は、所有者と差分を確認して解消します。
- 失われた秘密と DB は、Git から復元できません。配置台帳と設定が両方失われた場合は、以前の端末固有の値も復元できません。
