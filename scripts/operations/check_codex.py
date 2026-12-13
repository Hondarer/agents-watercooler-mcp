"""Exercise Codex's MCP client directly without sending prompts to a model."""

import json
import queue
import re
import subprocess as sp
import sys
import threading
import uuid
from pathlib import Path

from integration import DIST
from wc import HERE, HIDDEN, check


class Client:
    def __init__(self, linux=False, target="production", env=None):
        check(target in ("production", "local", "cross"), "Invalid target")
        self.server = "agents-watercooler" + (
            "" if target == "production" else "-develop"
        )
        if linux:
            cmd = [
                "wsl.exe",
                "-d",
                DIST,
                "--cd",
                "~",
                "--exec",
                "bash",
                "-lc",
                "exec python3 ~/.config/agents-watercooler-mcp/launch.py codex "
                + target
                + " --probe-client",
            ]
        else:
            cmd = [
                sys.executable,
                "-B",
                (Path(env["CODEX_HOME"]) if env else HERE) / "launch.py",
                "codex",
                target,
                "--probe-client",
            ]
        self.p = sp.Popen(
            cmd,
            stdin=sp.PIPE,
            stdout=sp.PIPE,
            stderr=sp.DEVNULL,
            env=env,
            creationflags=HIDDEN,
            cwd=env.get("CODEX_HOME") if env else None,
        )
        self.q = queue.Queue()
        self.index = 0

        def receive():
            for line in self.p.stdout:
                try:
                    self.q.put(json.loads(line))
                except ValueError:
                    pass
            self.q.put(None)

        threading.Thread(target=receive, daemon=True).start()
        try:
            self.call(
                "initialize",
                dict(
                    clientInfo=dict(name="watercooler_check", version="1"),
                    capabilities={"experimentalApi": True},
                ),
            )
            self.write(dict(method="initialized"))
            self.thread = self.call("thread/start", dict(ephemeral=True))["thread"][
                "id"
            ]
        except Exception:
            self.close()
            raise

    def write(self, data):
        self.p.stdin.write(json.dumps(data).encode() + b"\n")
        self.p.stdin.flush()

    def call(self, method, params):
        self.index += 1
        self.write(dict(id=self.index, method=method, params=params))
        while True:
            msg = self.q.get(timeout=50)
            check(msg is not None, "Client exited: " + method)
            if msg.get("id") != self.index:
                continue
            if "error" in msg:
                raise RuntimeError(
                    method
                    + ": "
                    + re.sub(r"awm_[\w-]+", "[redacted]", msg["error"]["message"][:160])
                )
            return msg["result"]

    def tool(self, toolname, **kw):
        result = self.call(
            "mcpServer/tool/call",
            dict(threadId=self.thread, server=self.server, tool=toolname, arguments=kw),
        )
        check(not result.get("isError"), toolname + " rejected")
        return result.get("structuredContent") or json.loads(
            result["content"][0]["text"]
        )

    def close(self):
        self.p.stdin.close()
        try:
            self.p.wait(timeout=6)
        except sp.TimeoutExpired:
            self.p.terminate()
            self.p.wait()
        self.p.stdout.close()

    def __enter__(self):
        return self

    def __exit__(self, *args):
        self.close()


def exchange(a, b, users=("windows/", "wsl/")):
    marker = uuid.uuid4().hex[:10]
    names = ["win-" + marker, "wsl-" + marker]
    clients = [a, b]
    keys = [
        client.tool("watercooler_join", name=names[i])["session_key"]
        for i, client in enumerate(clients)
    ]
    for i, j in [(0, 1), (1, 0)]:
        body = "Session check " + marker + " " + str(i)
        clients[i].tool(
            "chat_send",
            session_key=keys[i],
            to=users[j] + names[j],
            scope="shared" if users[j] else "user",
            body=body,
        )
        received = clients[j].tool("chat_inbox", session_key=keys[j])
        check(body in json.dumps(received), "Missing delivery")
        print(names[i], "->", names[j], "PASS")
    return marker


if __name__ == "__main__":
    with Client() as a, Client(True) as b:
        exchange(a, b)
