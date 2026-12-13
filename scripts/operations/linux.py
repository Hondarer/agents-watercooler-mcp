"""WSL-side deployment, reads credentials only on stdin."""

import base64
import hashlib
import ipaddress
import json
import os
import shutil
import subprocess
import sys
from pathlib import Path

os.umask(0o077)
home = Path.home()
root = home / ".config/agents-watercooler-mcp"
codex = Path(os.environ.get("CODEX_HOME") or home / ".codex")


def path(name):
    if name in ("agents-watercooler-mcp", "watercooler_session.py"):
        p = home / ".local/share/agents-watercooler-mcp/clients" / name
    elif name not in [
        "token",
        "cross.token",
        "site.json",
        "launch.py",
        "watercooler-production.config.toml",
        "watercooler-local.config.toml",
        "watercooler-cross.config.toml",
    ]:
        raise ValueError("Bad name")
    else:
        p = (codex if name.endswith(".toml") else root) / name
    if any(x.is_symlink() for x in (p, *p.parents)):
        raise ValueError("Unexpected link")
    return p


def net():
    def ip(*args):
        return json.loads(
            subprocess.check_output(
                [shutil.which("ip") or "/usr/sbin/ip", "-j", "-4", *args]
            )
        )

    (route,) = ip("route", "show", "default")
    gw = ipaddress.IPv4Address(route["gateway"])
    (nic,) = ip("addr", "show", route["dev"])
    (subnet,) = [
        str(ipaddress.ip_network((a["local"], a["prefixlen"]), strict=False))
        for a in nic["addr_info"]
        if gw in ipaddress.ip_network((a["local"], a["prefixlen"]), strict=False)
    ]
    if not gw.is_private or ipaddress.ip_network(subnet).prefixlen < 8:
        raise ValueError("Unexpected gateway")
    print(json.dumps(dict(gateway=str(gw), cidr=subnet)))


def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest() if p.exists() else ""


if __name__ == "__main__":
    action = sys.argv[1]
    if action == "network":
        net()
    elif action == "verify":
        import http.client

        conn = http.client.HTTPConnection(sys.argv[2], int(sys.argv[3]), timeout=5)
        conn.request(
            "POST",
            "/mcp",
            json.dumps(
                dict(
                    jsonrpc="2.0",
                    id=1,
                    method="initialize",
                    params=dict(
                        protocolVersion="2025-06-18",
                        capabilities={},
                        clientInfo=dict(name="local-check", version="1"),
                    ),
                )
            ),
            {
                "Authorization": "Bearer " + path("token").read_text().strip(),
                "Content-Type": "application/json",
                "Accept": "application/json, text/event-stream",
            },
        )
        if conn.getresponse().status != 200:
            raise RuntimeError("WSL auth failed")
    else:
        p = path(sys.argv[2])
        if action == "check":
            print(sha(p))
        elif action == "profile" and p.suffix == ".toml":
            print(base64.b64encode(p.read_bytes()).decode("ascii"))
        elif action == "delete":
            if sha(p) != sys.argv[3]:
                raise RuntimeError("Changed file")
            p.unlink(missing_ok=True)
        elif action == "write":
            if sha(p) != sys.argv[3]:
                raise RuntimeError("Changed file")
            p.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
            if p.parent == root:
                root.chmod(0o700)
            tmp = p.with_suffix(".tmp-" + str(os.getpid()))
            with tmp.open("xb") as out:
                out.write(sys.stdin.buffer.read())
            if sys.argv[2] == "agents-watercooler-mcp":
                tmp.chmod(0o700)
            tmp.replace(p)
        else:
            raise RuntimeError("Unknown command")
