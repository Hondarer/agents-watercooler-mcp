# Operating and recovering an everyday server

See [deployment and repair from Git](deployment.md) to automate these operations with tasks and scripts.

Use this example after checking [Windows and WSL connectivity](windows-wsl.md). The operator sets up tasks, backup schedules, retention and upgrades. `serve` does not automate them. Five minutes, seven generations and one pre-upgrade pair are example policy choices.

## Installation and startup

Table: Contents and handling of each area

| Area | Contents | Handling |
|---|---|---|
| Production | Executable, DB, state, logs | Use absolute paths outside the build tree |
| Daily | DB and checks per date | Count only validated sets |
| Rollback | Previous executable and matching DB | Exclude from daily rotation |
| Recovery | Rescued state, test copies, proposed replacement | Never open the original backup in place |
| Authentication | Tokens per OS and change records | Separate secrets from records and keep plaintext out of DB backup storage |

1. Record which executable, DB, tasks, inbound rules and dedicated settings the installation owns. On reruns reconcile only these resources. Stop on unmanaged name collisions, unexpected links or a competing process. Preserve existing users and tokens.
2. Run the [logon task](windows-wsl.md) as the signed-in user without elevation. Keep it running while locked until logoff. Restart on failure only. In addition to preventing parallel task instances, have the launcher take an exclusive lock and check the listener owner. Suppress restarts before an intentional stop or maintenance. Do not rely on the restart setting of the task alone: have another task, such as the daily job, check the response of `/healthz` regularly and start the server when there is none. Do not use a PID record to decide whether the server is running, because it survives a restart of the PC.
3. In PowerShell replace the sample port with your port. Act on the task only when PID, executable path, DB argument and expected version agree. Stopping by process name alone could also terminate development servers.

```powershell
$listener = Get-NetTCPConnection -State Listen -LocalPort 18780
$listener | Select-Object LocalAddress,OwningProcess
$listener | ForEach-Object {
    Get-CimInstance Win32_Process -Filter "ProcessId=$($_.OwningProcess)" |
        Select-Object ExecutablePath,CommandLine
}
Invoke-RestMethod http://127.0.0.1:18780/healthz
```

At the next real logon, before any manual start, check task history, exactly one production process, authentication and a round trip from both systems. There is no need to force a logoff for this test.

## Schedule daily backups

Use a separate per-user task after initial startup and at logon. For example, run the following algorithm every five minutes. Use the Windows local date. Check today’s backup on the first run after resume. A missed day cannot be reconstructed from today’s DB.

1. Acquire the same exclusive lock used for upgrade, restore and rebuild. Defer to the next run if busy or under maintenance. Read the date inside the lock. Skip only if today’s completion record, file and SHA-256 agree.
2. Use the running version's binary and a fresh file each time in a private directory supporting hard links. The backup step below uses `$exe`, `$dir` and `$db` from [setup](windows-wsl.md). Set absolute paths inside the script when running it from a scheduler.

```powershell
$day = Get-Date -Format yyyy-MM-dd
$file = Join-Path $dir ("daily-$day-" + [guid]::NewGuid() + ".db")
& $exe backup --db $db --out $file
if ($LASTEXITCODE -ne 0 -or !(Test-Path -LiteralPath $file -PathType Leaf)) {
    throw 'Keep existing backups and retry later'
}
Get-FileHash -Algorithm SHA256 -LiteralPath $file
Get-FileHash -Algorithm SHA256 -LiteralPath $exe
```

3. `backup` includes committed WAL data and validates the snapshot. See [conditions and exit codes](reference.md). Record date, time, filename, product and schema versions, both file digests and each user's credential revision. Exclude tokens and token hashes from this record. Publish the completion record last by renaming a temporary file. Ignore incomplete sets.
4. Only after completion keep the seven newest verified daily sets and prune older managed daily sets. On failure preserve prior sets and check space, permissions, hard links, source DB and version. Release the lock and retry on the next run. Keep a protected copy on separate media too.

On the next active day and after resume, check the task exit code and exactly one verified file for the day. For recovery drills copy the DB alone elsewhere. Use the matching binary’s `user list`, `message list` and `memory list` with `--db` pointing to the copy. Compare the expected data.

## Change versions

1. Choose an explicit tag and check the OS, CPU, version and digest as in [release checks](release.md). Avoid automatic upgrades. Take the maintenance lock, suppress restarts and daily jobs, identify the production process and stop it.
2. Pair the old executable with a DB validated by that version and the version and digest records. Stop if preservation fails. Open a copy with the candidate and check schema, users, conversations and memories. Check [current compatibility](reference.md).
3. Switch to the validated pair. Verify version, authentication, reads and a round trip from both systems before resuming normal operation. Retain the data across RC to final upgrades. Only after verification reduce rollback storage to the most recent pre-upgrade pair, separate from daily sets. On failure stay stopped, record the cause and last completed step, and avoid automatic rollback or pruning.

## Recovery also restores authentication state

> Restoring can reactivate a revoked token. Writes made after the snapshot will be absent from the restored server.

1. Have the operator confirm the timestamp, version and changes that would be lost. Stop in maintenance mode. Preserve the current executable, DB and sidecars together elsewhere. Verify original digests and use a fresh working copy with its matching version. Stop on corruption or mismatch.
2. Check each user separately on an isolated test copy. Keep a credential only if records rule out revocation or rotation and authentication with the current secret succeeds. If uncertain, including when source restrictions prevent checking, use `user rotate` on the restore candidate and update only that client’s secret and registration. Do not print secrets or credential hashes. Leave production credentials untouched during drills.
3. Reconcile current account additions and removals, roles, expiry and source restrictions on the candidate. Keep external access closed until safe. After switching, verify connectivity and data from both systems and restart affected clients.
4. Rebuilding from an empty DB is a separate operation for explicitly disposable trials. List everything that would be lost, including rollback sets, and verify ownership before deciding. Normal recovery does not require resetting the installation.

## Verified scope

Table: Verified scope

| Item | Status | Method and environment |
|---|---|---|
| Deduplication of backups, protection on failure, retention, and stopping and recovery on upgrade failure | Verified | Automated test (operational tests). Temporary environment on Windows 11 x64, Go 1.27.4, schema 11 |
| Backup of a running server and reads from a copy | Verified | Real machine. Windows 11 x64. Server `rc-b8f65cf2b8ae` |
| The entire procedure as written, and real logon | Unverified | |
| Automatic backup the next day and after resume, and rolling back live data | Unverified | |
| macOS | - | The setup uses Windows Task Scheduler |

## Limitations

- `serve` does not automate task creation, backups, retention or upgrades. The operator does.
- Writes made after a backup cannot be recovered. Data of past days on which the machine was idle cannot be created later either.
- A token revoked after a backup may become valid again when that backup is restored.
