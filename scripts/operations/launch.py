"""Launch one agent against one managed endpoint on Windows or WSL."""

import argparse
import ipaddress
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import tomllib
from pathlib import Path

WIN = os.name == "nt"
HERE = Path(__file__).resolve().parent
ROOT = (
    Path(os.environ["LOCALAPPDATA"]) / "agents-watercooler-mcp"
    if WIN
    else Path.home() / ".config/agents-watercooler-mcp"
)
CLIENTS = (
    ROOT / "clients"
    if WIN
    else Path.home() / ".local/share/agents-watercooler-mcp/clients"
)
AGENTS = ("codex", "claude", "agy", "grok", "kiro-cli", "copilot")


def native(target, url, secret, check, probe):
    env = {
        k: v
        for k, v in os.environ.items()
        if not k.upper().startswith(("WC_", "AGENTS_WATERCOOLER_"))
    }
    profile = "watercooler-" + target
    home = Path(env.get("CODEX_HOME") or Path.home() / ".codex")
    data = (home / (profile + ".config.toml")).read_text(encoding="utf8")
    spec = tomllib.loads(data)["mcp_servers"]
    name = "agents-watercooler" + ("" if target == "production" else "-develop")
    var = None
    if secret:
        var = (
            "AGENTS_WATERCOOLER_"
            + ("PRODUCTION" if target == "production" else "DEVELOP")
            + "_TOKEN"
        )
    expected = dict(url=url, enabled=True)
    if var:
        expected["bearer_token_env_var"] = var
    if spec != {name: expected}:
        raise SystemExit("Unexpected Codex MCP configuration")
    if var:
        token = secret.read_text(encoding="utf8").strip()
        if not re.fullmatch(r"awm_[\w-]{43}", token):
            raise SystemExit("Invalid token format")
        env[var] = token
    exe = shutil.which("codex.exe" if WIN else "codex")
    if WIN and not exe and shutil.which("codex.cmd"):
        js = (
            Path(shutil.which("codex.cmd")).parent
            / "node_modules/@openai/codex/bin/codex.js"
        )
        if not js.is_file() or not shutil.which("node"):
            raise SystemExit("Missing Codex npm executable")
        cmd = [shutil.which("node"), str(js)]
    elif exe:
        cmd = [exe]
    else:
        raise SystemExit("Codex not found")
    selected = cmd + ["--profile", profile]
    listed = json.loads(
        subprocess.check_output(
            selected + ["mcp", "list", "--json"], env=env, timeout=30
        )
    )
    active = {
        r["name"]: (
            r["transport"].get("url"),
            r["transport"].get("bearer_token_env_var"),
        )
        for r in listed
        if r["enabled"] and r["name"].startswith("agents-watercooler")
    }
    if active != {name: (url, var)}:
        raise SystemExit("Check active Codex profile")
    if probe:
        # The app-server probe uses an isolated copy, without the user's other MCP registrations.
        with tempfile.TemporaryDirectory(dir=ROOT) as tmp:
            env["CODEX_HOME"] = tmp
            (Path(tmp) / "config.toml").write_text(data, encoding="utf8")
            return subprocess.call(cmd + ["app-server"], env=env, cwd=tmp)
    if check:
        print("Checked native Codex profile", profile)
        return 0
    return subprocess.call(selected, env=env)


def main(argv):
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument("agent", choices=AGENTS)
    parser.add_argument("target", choices=("production", "local", "cross"))
    parser.add_argument("--check", action="store_true")
    parser.add_argument(
        "--companion",
        action="store_true",
        help="Use the companion CLI for Codex as well",
    )
    parser.add_argument("--probe-client", action="store_true", help=argparse.SUPPRESS)
    args = parser.parse_args(argv)
    use_native = args.agent == "codex" and not args.companion
    if args.probe_client and (not use_native or args.check):
        parser.error("Invalid test mode")
    cfg = json.loads((HERE / "site.json").read_text(encoding="utf8"))
    local = args.target == "local"
    prod = args.target == "production"
    port = cfg["production" if prod else "wsl_dev" if local and not WIN else "win_dev"]
    host = "127.0.0.1"
    secret = None
    cmd = [
        sys.executable,
        str(CLIENTS / "watercooler_session.py"),
        args.agent,
        args.target,
        "--bin-dir",
        str(CLIENTS),
        "--port",
        str(port),
    ]
    if local:
        cmd.append("--local-anonymous")
    else:
        if WIN:
            secret = ROOT / (
                "production/secret/windows" if prod else "develop/cross.token"
            )
        else:
            routes = json.loads(
                subprocess.check_output(
                    [
                        shutil.which("ip") or "/usr/sbin/ip",
                        "-j",
                        "-4",
                        "route",
                        "show",
                        "default",
                    ]
                )
            )
            (route,) = routes
            host = str(ipaddress.IPv4Address(route["gateway"]))
            if cfg["gateway"] != host:
                parser.error("Windows gateway changed; check NAT first")
            cmd += ["--gateway", host]
            secret = ROOT / ("token" if prod else "cross.token")
        cmd += ["--token-file", str(secret)]
    if args.check or not use_native:
        if args.check:
            cmd.append("--check")
        result = subprocess.call(cmd)
        if result or not use_native:
            return result
    return native(
        args.target, f"http://{host}:{port}/mcp", secret, args.check, args.probe_client
    )


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
