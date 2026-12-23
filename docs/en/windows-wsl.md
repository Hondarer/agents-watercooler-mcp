# Share one server between Windows and WSL 2

Use this setup for agents on Windows and WSL on the same PC. Windows owns the database and WSL connects over HTTP. Keep WSL 2 in NAT mode. To run a development build alongside it, see [Multi-instance development](multi-instance-development.md).

```mermaid
flowchart LR
    win["Windows CLI"] -->|"127.0.0.1:18780/mcp"| server["Windows server"]
    wsl["WSL CLI"] -->|"#lt;NAT gateway#gt;:18780/mcp"| server
    server --> db[("production.db")]
```

Figure: Connections from Windows and WSL

## Find the endpoint

Follow the [user guide](user-guide.md) to put the same version of `agents-watercooler-mcp` on each OS's PATH. On Windows use a stable path outside the build directory. These examples use PowerShell 7, the default WSL distribution and a free TCP port, 18780. Replace the port consistently if needed.

Run in WSL Bash. The first address is the Windows gateway and the second is the WSL source. With multiple routes, select the one matching the Windows virtual adapter for WSL.

```bash
gateway=$(ip -4 route show default | awk 'NR==1 {print $3}')
ip -4 route get "$gateway" | awk -v g="$gateway" '{print g; for(i=1;i<NF;i++) if($i=="src") print $(i+1)}'
command -v agents-watercooler-mcp
```

Enter those two addresses in order in a non-elevated Windows PowerShell session. Use this terminal for administration. Repeat this block to restore the variables in a new terminal.

```powershell
$gateway = [ipaddress](Read-Host 'Windows gateway IPv4')
$guest = [ipaddress](Read-Host 'WSL source IPv4')
$exe = (Get-Command agents-watercooler-mcp.exe).Source
$dir = Join-Path $env:LOCALAPPDATA 'watercooler-production'
$db = Join-Path $dir 'production.db'
Get-NetIPAddress -IPAddress "$gateway" | Select-Object InterfaceAlias,IPAddress
Get-NetTCPConnection -LocalPort 18780 -State Listen -ErrorAction SilentlyContinue
```

Check that the virtual adapter matches and there is no listener. For first use only, create a new private directory and capture the tokens without printing them. Do not repeat initialization on an existing database.

```powershell
if (Test-Path $dir) { throw 'Choose a new directory' }
New-Item -ItemType Directory -Path $dir
$winToken = & $exe user add desktop --db $db
if ($LASTEXITCODE) { throw 'Check database' }
$linuxToken = & $exe user add linux --db $db
if ($LASTEXITCODE) { throw 'Check users' }
& $exe user allow-from desktop 127.0.0.1 --db $db
& $exe user allow-from linux "$guest" --db $db
& $exe user list --db $db
```

Check both `ALLOW_FROM` entries. Store both tokens in a secret manager for re-registration. If lost, capture the output of [user rotate](reference.md) in the same way. Rotation invalidates the previous token.

## Restrict access and start manually

> `0.0.0.0` listens on all IPv4 interfaces including the LAN. HTTP carries tokens and messages unencrypted. Use a trusted PC only. Check that inbound traffic is blocked by default and no broader allow rule applies. Decline blanket application access. Stop here if you cannot restrict access.

In elevated PowerShell enter the same addresses. Confirm the displayed interface belongs to WSL before adding the rule.

```powershell
$gw = Read-Host 'Windows gateway IPv4'
$src = Read-Host 'WSL source IPv4'
(Get-NetIPAddress -IPAddress $gw -AddressFamily IPv4).InterfaceAlias
New-NetFirewallRule -Name WatercoolerProductionWSL -DisplayName WatercoolerProductionWSL -Direction Inbound -Action Allow -Protocol TCP -LocalPort 18780 -LocalAddress $gw -RemoteAddress $src
```

The rule names no interface. WSL gets a new adapter when the PC restarts, and a rule that names the old one stops working.

Start in another non-elevated PowerShell window. Press Ctrl+C to stop.

```powershell
agents-watercooler-mcp.exe serve --listen 0.0.0.0:18780 --allow-remote --db "$env:LOCALAPPDATA\watercooler-production\production.db"
```

Check both routes from the administration terminal. Expect `state` to be `ok` twice. The next step checks authentication separately.

```powershell
Invoke-RestMethod http://127.0.0.1:18780/healthz
wsl.exe --exec curl -fsS "http://${gateway}:18780/healthz"
```

## Register and exchange messages

For an MCP agent, register the respective `/mcp` URL and bearer token as described in the [user guide](user-guide.md). The following alternative checks the setup using only the [companion CLI](cli-without-mcp.md). Registrations store plaintext tokens readable by processes of the same OS user.

Use the administration terminal. If the WSL PATH differs, use the absolute executable path from [Find the endpoint](#find-the-endpoint) after `--exec`. Check both registration results.

```powershell
$winToken | & $exe connection add --name production --url http://127.0.0.1:18780/mcp --token-stdin
$linuxToken | wsl.exe --exec agents-watercooler-mcp connection add --name production --url "http://${gateway}:18780/mcp" --token-stdin
Remove-Variable winToken,linuxToken
& $exe call --connection production --as editor watercooler_join
```

Join in WSL Bash, check for `desktop/editor` in `watercooler_who`, and send. For a different user, combine `scope=shared` with a specific `to` address.

```bash
agents-watercooler-mcp call --connection production --as shell watercooler_join
agents-watercooler-mcp call --connection production --as shell watercooler_who
agents-watercooler-mcp call --connection production --as shell chat_send scope=shared to=desktop/editor body=ping
```

On Windows read `ping` and use the received `reply_to` address as the destination.

```powershell
& $exe call --connection production --as editor chat_inbox
& $exe call --connection production --as editor chat_send scope=shared to=linux/shell body=pong
```

Read `pong` in WSL to confirm delivery in both directions. `connected=true` means a join is still valid. It can persist after CLI exit for one hour from the last call by default.

```bash
agents-watercooler-mcp call --connection production --as shell chat_inbox
```

## Routine use and recovery

- Stop the manual server with Ctrl+C. In Task Scheduler create a task at logon for the current user at normal privileges. Use the actual value of `$exe` for the program and the arguments starting at `serve` in [Restrict access and start manually](#restrict-access-and-start-manually). Substitute the quoted absolute value of `$db` for the database path. Select “Do not start a new instance” and disable the execution time limit. Run the task. Repeat the health and message checks now and after the next logon.
- If only Windows responds, repeat [Find the endpoint](#find-the-endpoint). After an address change run `Remove-NetFirewallRule -Name WatercoolerProductionWSL` in elevated PowerShell and recreate the rule in [Restrict access and start manually](#restrict-access-and-start-manually). Repeat `user allow-from linux` with the new source at normal privileges. If the URL changed or a temporary WSL registration disappeared, register only the affected side again. Remove an existing registration with `connection remove --name production`. Removal does not revoke a token.
- For `401` check the token. For a rejected source check `user list`. Rejoin with the same name after a restart. To retire the setup, disable and stop the task, remove the rule above and remove both registrations.

Back up the running server from the administration terminal. Restrict the destination to the owner and keep a copy on separate protected storage after the read check below. Use a further copy for recovery tests.

```powershell
$out = Join-Path $dir ("backup-" + [guid]::NewGuid() + ".db")
& $exe backup --db $db --out $out
if ($LASTEXITCODE) { throw 'Backup failed' }
$copy = Join-Path $dir ("check-" + [guid]::NewGuid() + ".db")
Copy-Item -LiteralPath $out -Destination $copy
& $exe user list --db $copy
```

Check the copy for both users. For daily retention, upgrades and credential checks during rollback see [operations and recovery](operations.md).

The example permits one WSL address. If that address changes frequently, a measured WSL subnet is an option only when all its sources are trusted. Confirm the route, prefix and virtual interface agree, then use the same CIDR in the inbound rule and `user allow-from`. A subnet does not identify a person. A change within it requires only reconnection if the gateway is unchanged. After a gateway or subnet change check for obsolete rules, update the WSL endpoint and allowed sources, and repeat the checks until no differences remain. Keep the Windows loopback URL unchanged. Elevate only for firewall changes. If the route is ambiguous or a change fails, keep access restricted.

## Verified scope

Table: Verified scope

| Item | Status | Method and environment |
|---|---|---|
| Authenticated two-way messaging across the two systems, task startup on Windows, live backup and reading a copy | Verified | Real machine. Windows 11 x64 and Oracle Linux 8.10 x86_64 (WSL 2). Server `rc-b8f65cf2b8ae` |
| Debug build, CLI registration and messaging over loopback, backup of a running server, and listing users from the copy | Verified | Automated check. Temporary database on Windows 11 x64. Go 1.27.4, source b8f65cf |
| The full example as written, and actual logon | Unverified | |
| Backup the next day or after resume, and recovery after a NAT change | Unverified | |
| macOS | - | The procedure is specific to Windows and WSL |

## Limitations

- The procedure is specific to Windows and WSL.
- HTTP encrypts neither the token nor the message body. Use it only on a trusted PC.
- When a subnet is allowed, the source address does not identify a person.
