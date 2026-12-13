"""Start a coding agent with an explicit companion CLI connection."""

import argparse
import ipaddress
import json
import os
import shutil
import subprocess
import sys
import tempfile
import uuid
from pathlib import Path

AGENTS = ("codex", "claude", "agy", "grok", "kiro-cli", "copilot")


def endpoint(target, windows, gateway, port):
    host = "127.0.0.1"
    if not windows and target != "local":
        if not gateway:
            raise ValueError("Supply --gateway with the Windows IPv4 address from WSL")
        host = str(ipaddress.IPv4Address(gateway))
    elif gateway:
        raise ValueError("This endpoint uses loopback; omit --gateway")
    if target == "production":
        name, default_port = "production", 18780
    elif windows:
        name, default_port = "dev-win", 18781
    elif target == "local":
        name, default_port = "dev-linux", 18782
    else:
        name, default_port = "dev-cross", 18781
    if port is not None and not 1 <= port <= 65535:
        raise ValueError("Invalid TCP port")
    return name, f"http://{host}:{port or default_port}/mcp"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("agent", choices=AGENTS)
    parser.add_argument("target", choices=("production", "local", "cross"))
    parser.add_argument("--gateway")
    parser.add_argument("--port", type=int)
    source = parser.add_mutually_exclusive_group()
    source.add_argument(
        "--token-file",
        type=Path,
        help="Use a temporary registration from a private token file",
    )
    source.add_argument(
        "--local-anonymous",
        action="store_true",
        help="Use a temporary tokenless local development registration",
    )
    parser.add_argument(
        "--bin-dir", type=Path, help="Directory containing agents-watercooler-mcp"
    )
    parser.add_argument(
        "--check", action="store_true", help="Check agent version and tools, then exit"
    )
    args = parser.parse_args()
    try:
        name, url = endpoint(args.target, os.name == "nt", args.gateway, args.port)
    except ValueError as error:
        parser.error(str(error))
    if args.local_anonymous and args.target != "local":
        parser.error("--local-anonymous is for local development only")

    agent = shutil.which(args.agent)
    if not agent:
        parser.error(f"{args.agent} is not on PATH")
    env = {
        k: v
        for k, v in os.environ.items()
        if not k.upper().startswith(("WC_", "AGENTS_WATERCOOLER_"))
        or k.upper() == "AGENTS_WATERCOOLER_CONNECTION_DIR"
    }
    if args.bin_dir:
        directory = args.bin_dir.resolve()
        if not (
            directory
            / (
                "agents-watercooler-mcp.exe"
                if os.name == "nt"
                else "agents-watercooler-mcp"
            )
        ).is_file():
            parser.error("Missing companion CLI in --bin-dir")
        env["PATH"] = str(directory) + os.pathsep + env.get("PATH", "")
    cli = shutil.which("agents-watercooler-mcp", path=env.get("PATH"))
    if not cli:
        parser.error("Install agents-watercooler-mcp or supply --bin-dir")
    participant = f"{args.agent}-{uuid.uuid4().hex[:10]}"
    env["AGENTS_WATERCOOLER_CONNECTION"] = name
    env["AGENTS_WATERCOOLER_AS"] = participant
    try:
        if args.token_file or args.local_anonymous:
            with tempfile.TemporaryDirectory(prefix="wc-session-") as temp:
                env["AGENTS_WATERCOOLER_CONNECTION_DIR"] = str(
                    Path(temp) / "connections"
                )
                add = [cli, "connection", "add", "--name", name, "--url", url]
                token = b""
                if args.token_file:
                    token = args.token_file.read_bytes().strip()
                    if not token or len(token.splitlines()) != 1:
                        parser.error("Expected a single token")
                    add.append("--token-stdin")
                subprocess.run(
                    add,
                    input=token,
                    env=env,
                    check=True,
                    timeout=30,
                    stdout=subprocess.DEVNULL,
                )
                del token
                return launch(args, cli, env, name, url, agent, participant)
        return launch(args, cli, env, name, url, agent, participant)
    except (OSError, subprocess.SubprocessError, ValueError) as error:
        print(f"Cannot start session: {error}", file=sys.stderr)
        return 1


def launch(args, cli, env, name, url, agent, participant):
    status = json.loads(
        subprocess.check_output(
            [cli, "connection", "status", "--name", name], env=env, timeout=15
        )
    )
    if (
        status.get("name") != name
        or status.get("url") != url
        or status.get("has_token") != (not args.local_anonymous)
    ):
        raise ValueError(
            f"Check registration, URL and authentication for {name} at {url}"
        )
    subprocess.run(
        [cli, "tools"], env=env, check=True, timeout=30, stdout=subprocess.DEVNULL
    )
    if args.check:
        subprocess.run([agent, "--version"], env=env, check=True, timeout=30)
        print(f"Checked {name} at {url}")
        return 0
    print(f"Connection: {name} at {url}. Participant: {participant}", flush=True)
    return subprocess.call([agent], env=env)


if __name__ == "__main__":
    sys.exit(main())
