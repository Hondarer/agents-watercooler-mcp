"""Per-user Windows supervisor. Never write credentials to logs."""

import contextlib
import datetime
import hashlib
import http.client
import json
import msvcrt
import os
import re
import shutil
import socket
import subprocess as sp
import sys
import time
import uuid
from pathlib import Path

from settings import config

BASE = Path(os.environ["LOCALAPPDATA"]) / "agents-watercooler-mcp"
HERE = Path(__file__).resolve().parent

CONF = config()
PORT = CONF["production"]
WIN_DEV = CONF["win_dev"]
WSL_DEV = CONF["wsl_dev"]
EXPECTED = CONF["windows_sha256"]
RC = BASE / "candidates" / EXPECTED / "agents-watercooler-mcp-windows-amd64.exe"
NAMES = ("windows", "wsl")
HIDDEN = sp.CREATE_NO_WINDOW
PS = Path(os.environ["SystemRoot"]) / "System32/WindowsPowerShell/v1.0/powershell.exe"


def check(ok, msg):
    if not ok:
        raise RuntimeError(msg)


def run(*cmd, data=None, timeout=60):
    r = sp.run(
        list(map(str, cmd)),
        input=data or b"",
        capture_output=True,
        timeout=timeout,
        creationflags=HIDDEN,
    )
    if r.returncode:
        reason = re.sub(r"awm_[\w-]+", "[redacted]", r.stderr.decode(errors="replace"))
        raise RuntimeError(f"{Path(cmd[0]).name} exit {r.returncode}: {reason[:400]}")
    return r.stdout.decode(errors="replace").strip()


def ps(code):
    return run(
        PS,
        "-NoProfile",
        "-NonInteractive",
        "-Command",
        "$ErrorActionPreference='Stop'; " + code,
    )


def digest(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def safe(path):
    for p in (path, *path.parents):
        check(not p.is_symlink() and not p.is_junction(), f"Unexpected link: {p}")
    return path


def write(p, s):
    safe(p)
    tmp = p.with_name(uuid.uuid4().hex + ".tmp")
    with tmp.open("x", encoding="utf8", newline="\n") as f:
        f.write(s)
    tmp.replace(p)


def save(p, obj):
    write(p, json.dumps(obj, indent=2))


def read(p):
    return json.loads(p.read_text(encoding="utf8"))


def stamp():
    return datetime.datetime.now().strftime("%Y%m%d-%H%M%S-%f")


@contextlib.contextmanager
def lock(p):
    with safe(p).open("a+b") as f:
        f.seek(0)
        try:
            msvcrt.locking(f.fileno(), msvcrt.LK_NBLCK, 1)
        except OSError:
            raise RuntimeError("Already running: " + p.name)
        yield


def free(port):
    with socket.socket() as sock:
        sock.setsockopt(socket.SOL_SOCKET, socket.SO_EXCLUSIVEADDRUSE, 1)
        sock.bind(("0.0.0.0", port))
        return sock.getsockname()[1]


def request(port, token=None):
    c = http.client.HTTPConnection("127.0.0.1", port, timeout=3)
    try:
        if token is None:
            c.request("GET", "/healthz")
        else:
            headers = {
                "Accept": "application/json, text/event-stream",
                "Content-Type": "application/json",
            }
            if token:
                headers["Authorization"] = "Bearer " + token
            c.request(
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
                headers,
            )
        response = c.getresponse()
        if token is None and response.status == 200:
            return 200 if json.load(response).get("state") == "ok" else 503
        return response.status
    finally:
        c.close()


def wait(port, child=None):
    # A scheduled start also audits the Windows firewall before listening.
    for _ in range(100 if child else 500):
        if child:
            check(child.poll() is None, "Server exited")
        try:
            if request(port) == 200:
                return
        except OSError:
            pass
        time.sleep(0.15)
    raise RuntimeError("Server not ready")


def private(p):
    sid = ps("[Security.Principal.WindowsIdentity]::GetCurrent().User.Value")
    run(
        "icacls.exe",
        p,
        "/inheritance:r",
        "/grant:r",
        "*" + sid + ":(OI)(CI)F",
        "*S-1-5-18:(OI)(CI)F",
    )


class Site:
    def __init__(self, base=BASE, port=PORT):
        self.base = safe(base)
        self.test = base != BASE
        self.port = port
        self.p = base / "production"
        self.exe = self.p / "bin/server.exe"
        self.db = self.p / "data/main.db"
        self.state = self.p / "state"
        self.meta = self.state / "owner.json"
        self.hold = self.state / "maintenance"
        self.stopfile = self.state / "stop"
        self.pid = self.state / "server.json"
        self.log = self.p / "logs"
        self.daily = self.p / "daily"
        self.old = self.p / "rollback"
        self.sec = self.p / "secret"

    def owner(self):
        safe(self.meta)
        m = read(self.meta)
        check(
            m["root"] == str(self.p) and m["owner"] == "watercooler-private-v1",
            "Unmanaged installation",
        )
        return m

    def verify(self):
        m = self.owner()
        check(
            safe(self.db).is_file() and digest(safe(self.exe)) == m["hash"],
            "DB missing or binary changed",
        )
        check(run(self.exe, "version") == m["version"], "Version mismatch")
        return m

    def user(self, *args, db=None, exe=None):
        return run(exe or self.exe, "user", *args, "--db", db or self.db)

    def issue(self, name, action="rotate", db=None, exe=None):
        value = self.user(action, name, db=db, exe=exe)
        check(re.fullmatch(r"awm_[\w-]{43}", value), "Unexpected token format")
        write(self.sec / name, value)
        write(self.state / (name + ".generation"), uuid.uuid4().hex)

    def restrict(self, cidr, db=None, exe=None):
        for n, source in zip(NAMES, ["127.0.0.1/32", cidr]):
            self.user("role", n, "member", db=db, exe=exe)
            self.user("allow-from", n, source, db=db, exe=exe)

    def install(self, cidr):
        if safe(self.p).exists():
            return self.verify()
        check(digest(RC) == EXPECTED, "Invalid seed executable")
        self.p.mkdir(parents=True)
        private(self.p)
        for d in (
            self.exe.parent,
            self.db.parent,
            self.sec,
            self.state,
            self.log,
            self.daily,
            self.old,
        ):
            d.mkdir()
        shutil.copyfile(RC, self.exe)
        check(digest(self.exe) == EXPECTED, "Seed copy failed")
        for name in NAMES:
            self.issue(name, "add")
        self.restrict(cidr)
        save(
            self.meta,
            dict(
                root=str(self.p),
                owner="watercooler-private-v1",
                hash=EXPECTED,
                version=run(self.exe, "version"),
                cidr=cidr,
            ),
        )
        return self.verify()

    def supervise(self):
        with lock(self.state / "serve.lock"):
            self.verify()
            if self.paused():
                return
            if not self.test:
                check((self.state / "ready").exists(), "Network not configured")
            free(self.port)
            # A record left by a power loss or restart names a process that is gone.
            self.pid.unlink(missing_ok=True)
            addr = "127.0.0.1" if self.test else "0.0.0.0"
            with (self.log / "server.log").open("ab") as log:
                child = sp.Popen(
                    [
                        self.exe,
                        "serve",
                        "--listen",
                        f"{addr}:{self.port}",
                        "--allow-remote",
                        "--require-token",
                        "--db",
                        self.db,
                    ],
                    stdin=sp.DEVNULL,
                    stdout=log,
                    stderr=log,
                    creationflags=HIDDEN,
                )
                try:
                    wait(self.port, child)
                    save(
                        self.pid, dict(pid=child.pid, exe=str(self.exe), port=self.port)
                    )
                    while not self.paused():
                        check(child.poll() is None, "Abnormal server exit")
                        time.sleep(0.3)
                finally:
                    if child.poll() is None:
                        child.terminate()
                    child.wait(timeout=15)
                    self.pid.unlink(missing_ok=True)

    def stop(self):
        self.owner()
        write(self.stopfile, "stop")
        for _ in range(60):
            try:
                with lock(self.state / "serve.lock"):
                    free(self.port)
                    self.pid.unlink(missing_ok=True)
                    return
            except (RuntimeError, OSError):
                time.sleep(0.25)
        raise RuntimeError("Could not confirm stop")

    def start(self):
        self.verify()
        check(not self.hold.exists(), "Maintenance in progress")
        self.stopfile.unlink(missing_ok=True)
        if not self.test:
            self.start_task()
        wait(self.port)
        for _ in range(50):
            if self.pid.exists():
                break
            time.sleep(0.1)
        self.validate_live()

    def start_task(self):
        # The task ignores this request while its previous instance still runs.
        ps("Start-ScheduledTask -TaskName 'Watercooler-Production'")

    def paused(self):
        return self.hold.exists() or self.stopfile.exists()

    def healthy(self):
        # Ask the server itself: its PID record survives a power loss or restart.
        try:
            return request(self.port) == 200
        except (OSError, ValueError, http.client.HTTPException):
            return False

    def watch(self):
        """Restart a server that should be running, and report that it was not."""
        if not self.healthy():
            self.start_task()
            raise RuntimeError("Server was not running: start requested")

    def validate_live(self):
        pid = read(self.pid)
        check(
            pid["exe"] == str(self.exe) and pid["port"] == self.port, "Unmanaged server"
        )
        if not self.test:
            actual = ps(
                f"(Get-NetTCPConnection -State Listen -LocalPort {self.port}).OwningProcess"
            )
            check(actual == str(pid["pid"]), "Listener owner changed")
        check(request(self.port, "") == 401, "Missing authentication requirement")
        check(
            request(self.port, (self.sec / "windows").read_text()) == 200,
            "Windows authentication failed",
        )

    def status(self):
        m = self.verify()
        print(m["version"], self.db, "maintenance", self.hold.exists())
        if self.healthy():
            self.validate_live()
            print("healthy", read(self.pid))
        elif self.paused():
            print("stopped")
        else:
            print("NOT RUNNING: see", self.log / "tasks.log")
        print(self.user("list"))


def main(args):
    import integration as it
    import maintenance as mt

    s = Site()
    cmd, *rest = args or ["status"]
    if cmd not in ("launch", "update", "restore", "rotate", "nat") and rest:
        raise RuntimeError("Unexpected arguments")
    if cmd == "nat" and rest not in ([], ["apply"]):
        raise RuntimeError("Use nat or nat apply")
    if cmd == "serve":
        if not s.paused():
            it.verify_network(s)
        return s.supervise()
    if cmd == "status":
        s.status()
        print(it.tasks("Check"))
        return
    if cmd == "sync":
        with lock(BASE / "wc-ops.lock"):
            s.verify()
            it.sync_tokens(s)
        return
    if cmd == "launch":
        import launch

        sys.exit(launch.main(rest))
    if cmd == "preflight":
        it.tasks("Plan")
        n = it.net()
        print(n)
        it.provision(s, n, True)
        it.firewall("Audit", n, s.exe)
        print("Preflight OK")
        return
    with lock(BASE / "wc-ops.lock"):
        if cmd == "install":
            n = it.net()
            it.provision(s, n, True)
            s.install(n["cidr"])
            network = s.state / "network.json"
            check(
                not network.exists() or read(network) == n,
                "Use nat apply for a changed network",
            )
            it.provision(s, n)
            save(network, n)
            print("Files installed. Check NAT before starting.")
        elif cmd == "nat":
            it.configure(s, rest == ["apply"])
        elif cmd == "enable":
            it.verify_network(s)
            print(it.tasks("Install"))
            s.start()
            it.verify_wsl(s)
            print(mt.snapshot(s))
        elif cmd == "start":
            it.verify_network(s)
            s.start()
        elif cmd == "stop":
            s.stop()
        elif cmd == "daily":
            if not s.paused():
                # Neither a failed backup nor a stopped server hides the other's work.
                try:
                    print(mt.snapshot(s))
                finally:
                    s.watch()
        elif cmd == "update":
            mt.update(s, *rest)
        elif cmd == "restore":
            mt.restore(s, *rest)
        elif cmd == "reset":
            check(CONF["disposable"], "Reset disabled for permanent installations")
            mt.reset(s)
        elif cmd == "rotate":
            check(len(rest) == 1 and rest[0] in NAMES, "Specify windows or wsl")
            s.verify()
            it.provision(s, read(s.state / "network.json"), True)
            s.issue(rest[0])
            it.sync_tokens(s)
        elif cmd in ("cross-on", "cross-off"):
            it.cross(s, cmd == "cross-on")
        else:
            raise RuntimeError("Unknown operation")


if __name__ == "__main__":
    sys.modules["wc"] = sys.modules[__name__]
    if sys.stdout is None:
        sys.stdout = sys.stderr = (BASE / "production/logs/tasks.log").open(
            "a", encoding="utf8"
        )
    try:
        main(sys.argv[1:])
    except Exception as exc:
        print(datetime.datetime.now(), str(exc), file=sys.stderr, flush=True)
        sys.exit(1)
