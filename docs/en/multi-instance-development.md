# Debug a development build alongside a running server

`production` and `develop` are labels used in this guide. Give each server process its own database and listening address. Changing only the registration name does not isolate data. See [Windows and WSL](windows-wsl.md) for the everyday setup.

Table: Configuration for each purpose

| Purpose | Executable and DB | Example endpoint | User / CLI registration |
|---|---|---|---|
| Windows production | PATH / production.db | 127.0.0.1:18780 | desktop / production |
| Windows develop | win-dev.exe / win.db | 127.0.0.1:18781 | tester / dev-win |
| WSL develop | linux-dev / linux.db | 127.0.0.1:18782 | tester / dev-linux |

See [agent sessions](agent-sessions.md) to select an endpoint for Codex, Claude Code, agy, Grok, Kiro CLI or Copilot CLI.

## Prepare a workspace on each OS

Use Go 1.26 or newer at the root of each checkout. Leave the production executable and credentials in place. The examples create fresh directories each time. Check `connection list` and port availability. If a name or port is in use, choose another throughout the examples and leave existing processes running.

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

## Launch under a debugger

Keep both terminals open. In a Go debugger on the same OS, choose to run an existing binary. Set the program to the first printed path and the working directory to the repository root. Pass the second absolute path as a single argument in place of `<DB>`.

```text
Windows  serve --db <DB> --listen 127.0.0.1:18781 --require-token
WSL      serve --db <DB> --listen 127.0.0.1:18782 --require-token
```

For example, run `dlv exec "<PROGRAM>" -- serve --db "<DB>" --listen 127.0.0.1:18781 --require-token` in another terminal and enter `continue`. Use 18782 on WSL. The same server arguments also work without a debugger. Keep these unoptimized binaries out of release builds.

## Check connections and isolation

Back in each original terminal, check for `state` equal to `ok` before registering. The [companion CLI](cli-without-mcp.md) stores tokens in plaintext in private files readable by processes of the same OS user. For an MCP client, put the same endpoint and development token in a separate configuration and launch with only that configuration.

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

Check that both joins identify the user as `tester` before sending. Each `reader` should receive only its OS-specific marker. Use `connection status --name dev-win` and `connection status --name dev-linux` on the respective systems to inspect registered URLs. Ports and databases differ even when versions match. Stop before sending if a URL or user differs from the expected value.

Pause a development process at a breakpoint. From Windows check that `Invoke-RestMethod http://127.0.0.1:18780/healthz` still returns `ok`. Substitute the actual production port. Run `watercooler_who` as a production participant to check that the development participants have not appeared there.

## Optional test from WSL to the Windows development server

1. Stop only Windows develop. Obtain both addresses as in [Find the endpoint](windows-wsl.md#find-the-endpoint) of the Windows and WSL guide and set `$guest` and `$gateway` in the development PowerShell session. Skip production initialization. Add a dedicated user to the development DB with the commands below.

```powershell
$cross = & $dev user add guest --db $dbDev
& $dev user allow-from tester 127.0.0.1 --db $dbDev
& $dev user allow-from guest "$guest" --db $dbDev
```

2. If guest exists, replace the `user add` line above with `$cross = & $dev user rotate guest --db $dbDev`. Verify issuance and source restrictions, then check the inbound restrictions in [Restrict access and start manually](windows-wsl.md#restrict-access-and-start-manually) of the Windows and WSL guide. In elevated PowerShell create a temporary rule using that example with both names changed to `WatercoolerDevWSL` and port 18781. Change only the Windows development debugger arguments to `serve --db "<DB>" --listen 0.0.0.0:18781 --allow-remote`. This serves unencrypted HTTP on all IPv4 interfaces. Stop if you cannot restrict access.
3. Run in the development PowerShell session. This uses the CLI on PATH in the default distribution of `wsl.exe`.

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

4. Expect `cross-check` on Windows and `received` on WSL. Even on failure stop Windows develop and run `Remove-NetFirewallRule -Name WatercoolerDevWSL` in elevated PowerShell. In WSL run `agents-watercooler-mcp connection remove --name dev-cross`. Restore the loopback arguments for the next run.

## Finish the session

Terminate development processes in both debuggers. Remove only their registrations using `& $dev connection remove --name dev-win` on Windows and `"$dev" connection remove --name dev-linux` in WSL. Registration removal leaves tokens valid in the database. For reuse, issue new ones with [user rotate](reference.md). Repeat the port checks in [Prepare a workspace on each OS](#prepare-a-workspace-on-each-os) and the production check in [Check connections and isolation](#check-connections-and-isolation). Expect no development listeners and a responsive production server.

## Separate the coordinating Codex session from test sessions

Keep the coordinating session on production and connect only test sessions to develop. Use a separate session even when the coordinator needs to act as a test peer. The companion CLI’s `--connection` and Codex’s `--profile` select different configurations.

This example uses Codex CLI 0.177.3. In each OS’s Codex configuration directory (`CODEX_HOME`, by default `.codex` under the home directory), create `wc-production.config.toml`, `wc-local.config.toml` and optionally `wc-cross.config.toml`. Preserve existing settings and check for duplicate registrations in the base configuration.

```toml
[mcp_servers.agents-watercooler]
url = "http://127.0.0.1:18780/mcp"
enabled = true
bearer_token_env_var = "WC_PRODUCTION_TOKEN"
```

Put one such entry in each file, substituting the URL and variable below. Replace `GW` with the [Windows address discovered under NAT](windows-wsl.md).

Table: Addresses and variables for each selection

| Selection | Windows | WSL | Variable |
|---|---|---|---|
| production | 127.0.0.1:18780 | GW:18780 | `WC_PRODUCTION_TOKEN` |
| local | 127.0.0.1:18781 | 127.0.0.1:18782 | `WC_LOCAL_TOKEN` |
| cross | 127.0.0.1:18781 | GW:18781 | `WC_CROSS_TOKEN` |

Store the corresponding tokens separately outside the repository as `production.token`, `local.token` and `cross.token` in a private directory. If combining with the earlier procedure, save them before clearing the variables. Cross uses tester on Windows and guest on WSL. Use an owner-only ACL on Windows and directory mode 0700 and file mode 0600 on WSL. Processes of the same OS user can read them.

Save this Python 3 example as `select_wc.py` and run `python select_wc.py local <secret-directory>`. Use `python3` on WSL. Pass only the directory path. The launcher rejects missing selections and unexpected registrations.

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

For Windows endpoints from WSL add `--gateway "$gateway"`. Use `--check` first, then launch normally and verify `watercooler_join` and message delivery. The check covers the registration and environment naming conventions above. Inspect aliases and other secrets separately. This prevents selection mistakes but does not sandbox a child running as the same user. For npm on Windows check the Node.js script location relative to `codex.cmd`.

Record the names of temporary rules and registrations before testing so interrupted cleanup is detectable. Issue or rotate guest credentials for each test. After stopping Windows develop, invalidate the old guest token with `& $dev user rotate guest --db $dbDev | Out-Null`. Check the exit code and remove only temporary credentials and settings from both sides. If tester credentials were shared for testing, rotate those too and register again for the next local run.

## Changing DB compatibility

- The [migration loader](../../internal/store/migrate.go) reads a complete baseline at the support floor, currently 11, followed by newer migrations. For normal changes add a new SQL script under `internal/store/schema/`. Keep released scripts immutable. Before raising the floor assess deployed databases, then align `schema/baseline/`, the minimum version constant and compatibility information in both languages.
- Use [baseline tests](../../internal/store/baseline_test.go) to compare tables, constraints, indexes, triggers, full-text search and seed data against the historical path. Check one-time application, rollback on failure and preservation of existing data. Historical test coverage does not imply runtime support.
- Check rejection without mutation below the floor and above the known version for startup, administration and backup. For backups test committed WAL changes, exclusion of uncommitted writes, continued writes, standalone recovery and output protection on conflicts, corruption and foreign key violations. Run `go test -count=1 ./internal/store ./cmd/agents-watercooler-mcp`.

## Verified scope

Table: Verified scope

| Item | Status | Method and environment |
|---|---|---|
| Isolation of the everyday server and both development servers, a round trip between WSL and Windows develop, and stopping development servers while production stays up | Verified | Real machine. Windows 11 x64 and Oracle Linux 8.10 x86_64 (WSL 2). Production is `rc-b8f65cf2b8ae` |
| Debug build, CLI registration and messaging over loopback, backup of a running server, and listing users from the copy | Verified | Automated check. Temporary database on Windows 11 x64. Go 1.27.4, source b8f65cf |
| Selecting the three Codex profiles with `--check` of the example | Verified | Real machine. Isolated settings on Windows 11 x64 and Oracle Linux 8.10 x86_64 (WSL 2). Codex CLI 0.177.3 |
| Interactive launch through the Python example | Unverified | |
| The complete example as written, and checks while paused in Delve | Unverified | |
| macOS | - | The setup is limited to Windows and WSL |

## Limitations

- The setup is limited to Windows and WSL.
- Changing only the registration name does not separate the data. Each process needs its own database and listening address.
- The launch example prevents mixing up configurations. It does not isolate processes of the same OS user.
