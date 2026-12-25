# Deploy Windows and WSL operations from Git

The [deployment tool](../../scripts/operations/deploy.py) installs scripts for a single everyday Windows server shared by Windows and WSL 2. Installed copies work independently of the development checkout. This is an alternative to [manual setup](windows-wsl.md). Stop any manual server on the selected port before deployment.

Table: Recovery goals and required inputs

| Recovery goal | Required inputs |
|---|---|
| Operations scripts | This repository. In-place repair also uses the deployment manifest |
| Equivalent new installation | Two executables and their SHA-256 values, distribution name, ports and retention count |
| Previous conversations, memories and authentication | Separately protected DB backup, matching executable and credential revision records. Rotate credentials as needed |

## Prepare the installation

Use Windows 11 x64, PowerShell 7, Python 3.12 or later on Windows with `pythonw.exe` beside `python.exe`, and x86_64 Linux under WSL 2 NAT with Python 3.11 or later, `ip` and `wslinfo`. Install and sign into each agent on its respective OS. Task and firewall rule names are machine-wide. This setup supports one production installation.

At the repository root use [verified release binaries](release.md) for Windows amd64 and Linux amd64, or build both from the same source as below. Use Git and Go 1.26 or later in a fresh PowerShell session. For downloads, compare the computed digests below with trusted release values before proceeding.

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

Identify the distribution with `wsl.exe --list --quiet`. Choose the ports and retention count at installation. The example uses defaults. Add `--disposable` only for a trial that can be explicitly erased.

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

`--test` uses a temporary Windows installation for repair and loopback checks. Without `--test` the command only compares files with the actual destinations. Investigate ownership and differences on conflict. There is no forced takeover of existing files.

## Deploy and start for the first time

Run each line separately as a standard user. Check for exit code zero after each step and investigate any failure before continuing.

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

- `--apply` places scripts, seed binary, companion CLI and non-secret `deployment.json` and `ops/site.json` under `$root` on Windows. The WSL companion CLI lives under `.local/share/agents-watercooler-mcp/clients/` in the home directory. `preflight` checks NAT, tasks, settings and inbound rules for conflicts.
- On first use `install` creates a dedicated DB, per-OS users and secrets, Codex profiles and a WSL launcher. Keep secrets private. Existing managed databases are preserved. `nat` only compares. Verify the Windows WSL adapter and measured subnet before `nat apply`. Proceed only on a trusted network. Rule changes require elevation. The inbound rule is limited by the gateway address, source range, port and program. It names no adapter, because WSL gets a new adapter when the PC restarts. HTTP listening on `0.0.0.0` is unencrypted.
- `enable` registers logon and daily tasks, starts the server and checks authentication and initial backup. Use `status` to inspect PID, version and tasks. The start at logon also starts WSL, and checks the network and the inbound rule before listening. The daily job checks today's backup and the response of the server every five minutes. If there is no response, it requests a start and that run ends with exit code 1. The reason is in `$root/production/logs/tasks.log`. Use `stop` and `start` for maintenance. A server stopped with `stop` does not start until you run `start`.

## Select an agent

Use `launch <agent> <target>` with one of `codex`, `claude`, `agy`, `grok`, `kiro-cli`, `copilot` and one of `production`, `local`, `cross`. Remove `--check` to start an interactive session. Codex defaults to a dedicated native MCP profile. Add `--companion` to use the [companion CLI](agent-sessions.md) like the other five agents.

```powershell
& $wc launch codex production --check
& $wc launch claude production --check
```

```bash
python3 "$HOME/.config/agents-watercooler-mcp/launch.py" codex production --check
python3 "$HOME/.config/agents-watercooler-mcp/launch.py" grok production --check
```

`local` targets loopback development on the same OS. Place development builds at `$root/develop/server.exe` on Windows and `.local/share/agents-watercooler-mcp/develop/server` under the WSL home directory. Start each manually with its own `local.db` and configured development port. Managed local mode uses no token. The [standalone example](multi-instance-development.md) uses tokens.

Use `cross` only for testing Windows develop from both sides. Stop Windows develop before `& $wc cross-on` provisions the temporary rule and credential. Start that build with `serve --listen 0.0.0.0:18781 --allow-remote --db <absolute-path-to-develop-cross.db>` using the file named `cross.db` inside `develop`. After testing stop it and run `& $wc cross-off` to remove the rule and revoke the token. Check cleanup if `cross.json` remains after interruption.

## Repair and maintenance

If `deployment.json` survives, restore scripts without downloading binaries again. Choose a trusted Git revision before proceeding.

```powershell
python -B scripts/operations/deploy.py --repair
python -B scripts/operations/deploy.py --repair --apply
& $wc sync
& $wc status
```

`sync` uses the recorded network to synchronize the WSL launcher, managed profiles and WSL credential while preserving unrelated Codex preferences. After a network change or an update of the scripts, run `nat`. If it shows `Firewall change required: True`, run `nat apply`, then check both systems. A running supervisor retains its code until restarted.

Table: Conditions and effects of the operations

| Operation | Conditions and effects |
|---|---|
| `daily` | Check today's backup and the response of the server. Reuse a verified set. Without a response, request a start and end with exit code 1. Do nothing after `stop` or during maintenance |
| `rotate windows` / `rotate wsl` | Rotate one OS credential and restart affected clients |
| `update <tag>` | Verify a specified Windows amd64 release and save a rollback pair. Companion binaries are separate |
| `restore <name>` | Confirm a daily or rollback directory name to restore it. Later changes will be lost |
| `reset` | Disposable trials on their seed version only. Explicit confirmation removes the production DB, secrets, backups, tasks and managed settings |

Review [operations and recovery](operations.md). The manifest pins settings and seed hashes. Reapply the original deployment arguments to recover missing binaries. If both manifest and settings are lost, Git recovers the procedure but cannot recover the original machine values, credentials or database.

## Verified scope

Table: Verified scope

| Item | Status | Method and environment |
|---|---|---|
| Deployment, repair of missing files, change detection, rejection of legacy syntax, Codex messaging, backups, restore, and detecting a stopped server and requesting its start | Verified | Automated test. Temporary schema 11 databases. Windows 11 x64 (Python 3.14), Oracle Linux 8.10 x86_64 (WSL 2 NAT, Python 3.12) |
| Synchronization while the everyday server keeps running, and `production --check` for [six CLIs](agent-sessions.md) on both systems | Verified | Real machine. Same environment as the row above. Windows server `rc-b8f65cf2b8ae` |
| Upgrading to a published release | Verified | Real machine. Same environment as the row above. Upgraded a stopped server from `v20261213.0.0` to `v20261223.0.0`, and a running server with no joined session from `v20261223.0.0` to `v20261225.0.0` |
| Connections from both systems through an inbound rule that names no adapter, and detecting and starting a killed server | Verified | Real machine. Same environment as the row above. Windows server `v20261223.0.0`. Killed the supervisor and the server, and ran `daily` with the PID record left behind |
| Full installation on a new PC, automatic start after a restart of the PC and logon, a real NAT change | Unverified | |
| Upgrading a server with joined sessions, restoring or erasing live data | Unverified | |
| macOS | - | The deployment is specific to Windows |

## Limitations

- The deployment is specific to Windows. It covers only Windows and WSL 2 (NAT) on the same PC.
- No operation forcibly takes over existing files. Resolve a conflict after checking the owner and the differences.
- Lost secrets and databases cannot be restored from Git. If both the deployment record and the settings are lost, the earlier machine-specific values cannot be restored either.
