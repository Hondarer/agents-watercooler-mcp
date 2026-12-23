"""NAT, profile ownership and limited elevation."""

import base64
import hashlib
import json
import os
import re
import subprocess as sp
import sys
import tomllib
from pathlib import Path

from wc import (
    BASE,
    CONF,
    HERE,
    HIDDEN,
    PORT,
    PS,
    WIN_DEV,
    WSL_DEV,
    check,
    digest,
    free,
    private,
    read,
    run,
    safe,
    save,
    stamp,
    write,
)

DIST = CONF["distro"]
CODEX = Path(os.environ.get("CODEX_HOME") or Path.home() / ".codex")
PYW = Path(sys.executable).with_name("pythonw.exe")


def wsl(*cmd, data=None):
    return run("wsl.exe", "-d", DIST, "--exec", *cmd, data=data)


def linux(*args, data=None):
    script = (HERE / "linux.py").read_text(encoding="utf8")
    return wsl("python3", "-c", script, *args, data=data)


def net():
    check(wsl("wslinfo", "--networking-mode") == "nat", "WSL not NAT")
    return json.loads(linux("network"))


def tasks(mode):
    check(PYW.is_file(), "Install pythonw.exe alongside the Windows interpreter")
    return run(
        PS,
        "-NoProfile",
        "-ExecutionPolicy",
        "Bypass",
        "-File",
        HERE / "tasks.ps1",
        mode,
        PYW,
    )


def firewall(action, net, exe, port=PORT):
    params = [action, str(port), net["gateway"], net["cidr"], str(exe)]
    if action in ("Apply", "Remove"):
        # Only this fixed operation runs elevated. No caller-supplied PowerShell.
        check(
            (port, exe)
            in (
                (PORT, BASE / "production/bin/server.exe"),
                (WIN_DEV, BASE / "develop/server.exe"),
            ),
            "Wrong target",
        )
        args = sp.list2cmdline(
            [
                "-NoProfile",
                "-ExecutionPolicy",
                "Bypass",
                "-File",
                str(HERE / "network.ps1"),
                *params,
            ]
        )
        command = (
            "Start-Process -FilePath '"
            + str(PS)
            + "' -ArgumentList '"
            + args.replace("'", "''")
            + "' -WindowStyle Hidden -Verb RunAs -Wait -PassThru"
        )
        run(
            PS,
            "-NoProfile",
            "-Command",
            "$ErrorActionPreference='Stop'; $p=" + command + "; exit $p.ExitCode",
            timeout=180,
        )
        return
    proc = sp.run(
        [
            PS,
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            HERE / "network.ps1",
            *params,
        ],
        capture_output=True,
        creationflags=HIDDEN,
    )
    reason = proc.stderr.decode("oem", errors="replace").strip().partition("\n")[0]
    check(
        proc.returncode in (0, 10), "Firewall audit failed: " + reason.strip()[:200]
    )
    return proc.returncode == 0


def profiles(net, win):
    for profile, host, port, auth in [
        ("production", "127.0.0.1" if win else net["gateway"], PORT, "PRODUCTION"),
        ("local", "127.0.0.1", WIN_DEV if win else WSL_DEV, None),
        ("cross", "127.0.0.1" if win else net["gateway"], WIN_DEV, "DEVELOP"),
    ]:
        name = "agents-watercooler" + ("" if profile == "production" else "-develop")
        body = (
            f'[mcp_servers.{name}]\nurl = "http://{host}:{port}/mcp"\nenabled = true\n'
        )
        if auth:
            body += f'bearer_token_env_var = "AGENTS_WATERCOOLER_{auth}_TOKEN"\n'
        yield "watercooler-" + profile + ".config.toml", body


def merge_profile(raw, expected, desired):
    """Only replace the managed URL, preserving unrelated Codex preferences."""
    original = raw.decode("utf8")
    before = tomllib.loads(original)
    after = tomllib.loads(desired)
    servers = before["mcp_servers"]
    (name,) = after["mcp_servers"]
    check(list(servers) == [name], "Unexpected MCP registrations")
    old = servers[name]["url"]
    new = after["mcp_servers"][name]["url"]
    previous = desired.replace(new, old)
    check(
        hashlib.sha256(previous.encode()).hexdigest() == expected
        and tomllib.loads(previous)["mcp_servers"] == servers,
        "Changed managed MCP settings",
    )
    if old == new:
        return original
    pattern = r'(?m)^([ \t]*url[ \t]*=[ \t]*")' + re.escape(old) + '(")'
    updated, count = re.subn(pattern, lambda m: m[1] + new + m[2], original)
    before["mcp_servers"] = after["mcp_servers"]
    check(
        count == 1 and tomllib.loads(updated) == before, "Cannot safely update profile"
    )
    return updated


def provision(s, network, preview=False):
    ledger = s.state / "clients.json"
    owned = read(ledger) if ledger.exists() else {}
    plan = []
    for win in (True, False):
        entries = list(profiles(network, win))
        if not win:
            entries.append(
                (
                    "site.json",
                    json.dumps(
                        dict(
                            production=PORT,
                            win_dev=WIN_DEV,
                            wsl_dev=WSL_DEV,
                            gateway=network["gateway"],
                        ),
                        indent=2,
                    ),
                )
            )
            entries.append(
                ("launch.py", (HERE / "launch.py").read_text(encoding="utf8"))
            )
            entries.append(("token", None if preview else (s.sec / "wsl").read_text()))
        for name, content in entries:
            key = ("win/" if win else "linux/") + name
            f = safe(CODEX / name)
            current = (digest(f) if f.exists() else "") if win else linux("check", name)
            expected = owned.get(key, "")
            desired = (
                hashlib.sha256(content.encode()).hexdigest()
                if content is not None
                else ""
            )
            if name.endswith(".toml") and expected and current and current != expected:
                raw = (
                    f.read_bytes() if win else base64.b64decode(linux("profile", name))
                )
                check(
                    hashlib.sha256(raw).hexdigest() == current,
                    "Profile changed while reading",
                )
                content = merge_profile(raw, expected, content)
                if not preview and content.encode() != raw:
                    plan.append((win, key, f, name, content, current, desired))
                continue
            check(
                current == expected or (not current and expected),
                "Unmanaged or changed file: " + key,
            )
            if not preview and content is not None:
                if current != desired:
                    plan.append((win, key, f, name, content, current, desired))
    for win, key, f, name, content, current, desired in plan:
        if win:
            f.parent.mkdir(parents=True, exist_ok=True)
            check((digest(f) if f.exists() else "") == current, "Changed profile")
            write(f, content)
        else:
            linux("write", name, current, data=content.encode())
        owned[key] = desired
        save(ledger, owned)


def sync_tokens(s):
    provision(s, read(s.state / "network.json"))


def verify_wsl(s):
    linux("verify", read(s.state / "network.json")["gateway"], str(s.port))


def verify_network(s):
    # Asking WSL for its network also starts it, which creates the adapter.
    n = net()
    check(n == read(s.state / "network.json"), "WSL network changed: use nat apply")
    check(firewall("Check", n, s.exe), "Inbound rule changed: use nat apply")


def configure(s, apply=False):
    s.verify()
    n = net()
    f = s.state / "network.json"
    old = read(f) if f.exists() else None
    print("Old / new:", old, n, "TCP", s.port)
    current = firewall("Check", n, s.exe)
    print("Firewall change required:", not current)
    provision(s, n, True)
    if not apply:
        return
    check(
        not (BASE / "develop/cross.json").exists(),
        "End the cross test before changing NAT",
    )
    if not current:
        firewall("Apply", n, s.exe)
    check(firewall("Check", n, s.exe), "Rule mismatch")
    s.restrict(n["cidr"])
    owner = s.owner()
    owner.update(cidr=n["cidr"])
    save(s.meta, owner)
    provision(s, n)
    save(f, n)
    write(s.state / "ready", "ready")


def uninstall(s, preview):
    clients = read(s.state / "clients.json")
    n = read(s.state / "network.json")
    print(
        f"Watercooler-Production, Watercooler-Daily, Watercooler-WSL-{PORT}",
        list(clients),
    )
    for key, expected in clients.items():
        osname, name = key.split("/")
        check(
            name
            in ["token", "site.json", "launch.py", *[k for k, _ in profiles(n, True)]],
            "Unknown client",
        )
        if osname == "win":
            check(
                name.endswith(".toml") and digest(safe(CODEX / name)) == expected,
                "Client changed",
            )
        else:
            check(linux("check", name) == expected, "WSL client changed")
    tasks("Check")
    if preview:
        return
    firewall("Remove", n, s.exe)
    tasks("Remove")
    for key, expected in clients.items():
        osname, name = key.split("/")
        if osname == "win":
            safe(CODEX / name).unlink()
        else:
            linux("delete", name, expected)


def cross(s, on):
    s.verify()
    dev = safe(BASE / "develop")
    dev.mkdir(exist_ok=True)
    private(dev)
    exe = dev / "server.exe"
    token = dev / "cross.token"
    db = dev / "cross.db"
    state = dev / "cross.json"
    free(WIN_DEV)
    if on:
        check(
            not state.exists()
            and not token.exists()
            and not linux("check", "cross.token"),
            "End previous test first",
        )
        n = net()
        check(n == read(s.state / "network.json"), "Repair network first")
        check(exe.exists() and not db.exists(), "Use a fresh cross DB")
        val = run(exe, "user", "add", "test", "--db", db)
        save(state, dict(network=n, token=hashlib.sha256(val.encode()).hexdigest()))
        write(token, val)
        linux("write", "cross.token", "", data=val.encode())
        run(exe, "user", "allow-from", "test", "127.0.0.1/32", n["cidr"], "--db", db)
        firewall("Audit", n, exe, WIN_DEV)
        firewall("Apply", n, exe, WIN_DEV)
        check(firewall("Check", n, exe, WIN_DEV), "Check cross rule")
    else:
        st = read(state)
        run(exe, "user", "rotate", "test", "--db", db)
        firewall("Remove", st["network"], exe, WIN_DEV)
        if linux("check", "cross.token"):
            linux("delete", "cross.token", st["token"])
        if token.exists():
            check(digest(token) == st["token"], "Unexpected token file")
            token.unlink()
        db.rename(dev / ("cross-" + stamp() + ".db"))
        state.unlink()
