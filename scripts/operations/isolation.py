"""Run disposable clients against the three managed sites."""

import contextlib
import subprocess as sp
import sys

from check_codex import Client, exchange
from integration import DIST, wsl
from wc import BASE, HIDDEN, WIN_DEV, WSL_DEV, Site, check, free, read, run, wait

dev = BASE / "develop"
lexe = (
    wsl("python3", "-c", "from pathlib import Path;print(Path.home())")
    + "/.local/share/agents-watercooler-mcp/develop/server"
)
ldb = lexe.removesuffix("server") + "local.db"


@contextlib.contextmanager
def windows(cross=False):
    port = WIN_DEV
    free(port)
    opt = ["--allow-remote"] if cross else []
    proc = sp.Popen(
        [
            dev / "server.exe",
            "serve",
            "--listen",
            ("0.0.0.0:" if cross else "127.0.0.1:") + str(WIN_DEV),
            "--db",
            dev / ("cross.db" if cross else "local.db"),
            *opt,
        ],
        creationflags=HIDDEN,
        stderr=sp.DEVNULL,
    )
    try:
        wait(port, proc)
        yield
    finally:
        if proc.poll() is None:
            proc.terminate()
        proc.wait(timeout=10)


@contextlib.contextmanager
def linux():
    supervisor = """import subprocess,sys
p=subprocess.Popen([sys.argv[1],'serve','--listen','127.0.0.1:'+sys.argv[3],'--db',sys.argv[2]],stderr=subprocess.PIPE)
try:
    for line in p.stderr:
        if b'serving MCP' in line:
            print('ready',flush=True)
            sys.stdin.readline()
            break
finally:
    if p.poll() is None: p.terminate()
    p.wait(timeout=15)
"""
    child = sp.Popen(
        [
            "wsl.exe",
            "-d",
            DIST,
            "--exec",
            "python3",
            "-c",
            supervisor,
            lexe,
            ldb,
            str(WSL_DEV),
        ],
        stdin=sp.PIPE,
        stdout=sp.PIPE,
        creationflags=HIDDEN,
    )
    try:
        check(child.stdout.readline().strip() == b"ready", "Linux develop not ready")
        yield
    finally:
        child.stdin.close()
        child.wait(timeout=20)
        child.stdout.close()


def exercise():
    s = Site()
    s.validate_live()
    pid = read(s.pid)
    with Client() as a, Client(True) as b:
        with windows(), linux():
            prod = exchange(a, b)
            with Client(False, "local") as x, Client(False, "local") as y:
                win = exchange(x, y, ("", ""))
            with Client(True, "local") as x, Client(True, "local") as y:
                lin = exchange(x, y, ("", ""))
            rows = [
                run(s.exe, "session", "list", "--db", s.db),
                run(dev / "server.exe", "session", "list", "--db", dev / "local.db"),
                wsl(lexe, "session", "list", "--db", ldb),
            ]
            for n, row in enumerate(rows):
                for m, tag in enumerate([prod, win, lin]):
                    check((tag in row) == (m == n), "Session crossed sites")
            print("Three concurrent sites: PASS")
        with windows(), linux():
            check(read(s.pid) == pid, "Production restarted")
            exchange(a, b)
            print("Production after both restarts: PASS")
    s.validate_live()


if __name__ == "__main__":
    if sys.argv[1:] == ["cross"]:
        with windows(True), Client(False, "cross") as a, Client(True, "cross") as b:
            exchange(a, b, ("", ""))
    else:
        exercise()
