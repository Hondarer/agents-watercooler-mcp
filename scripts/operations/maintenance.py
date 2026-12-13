"""Snapshot sets, release staging and offline recovery."""

import contextlib
import datetime
import re
import shutil
import subprocess as sp
import tempfile
import urllib.request
import uuid
from pathlib import Path

from wc import (
    CONF,
    EXPECTED,
    HIDDEN,
    NAMES,
    RC,
    check,
    digest,
    free,
    read,
    request,
    run,
    safe,
    save,
    stamp,
    wait,
    write,
)


def copy_new(src, dst):
    with src.open("rb") as f, dst.open("xb") as g:
        shutil.copyfileobj(f, g)
    check(digest(src) == digest(dst), "Copy mismatch")


def check_set(folder):
    meta = read(safe(folder / "manifest.json"))
    check(
        meta.get("kind") == "wc-snapshot-v1" and folder.name == meta["name"],
        "Not an owned snapshot",
    )
    for key, value in meta["files"].items():
        check(
            key in ("main.db", "server.exe") and digest(safe(folder / key)) == value,
            "Snapshot mismatch",
        )
    check("main.db" in meta["files"], "Missing database")
    return meta


def prune(root, keep):
    sets = []
    for p in root.iterdir():
        if p.name.startswith("pending-"):
            continue
        if not p.is_dir() or not (p / "manifest.json").exists():
            continue
        check(
            re.fullmatch(r"(\d{4}-\d\d-\d\d|\d{8}-\d{6}-\d{6})", p.name),
            "Invalid archive name",
        )
        m = check_set(p)
        check(
            {i.name for i in p.iterdir()} == set(m["files"]) | {"manifest.json"},
            "Unexpected snapshot file",
        )
        sets.append(p)
    for p in sorted(sets, reverse=True)[keep:]:
        for item in p.iterdir():
            safe(item).unlink()
        p.rmdir()


def generations(s):
    return {n: (s.state / (n + ".generation")).read_text() for n in NAMES}


def snapshot(s, daily=True, date=None):
    owner = s.verify()
    date = date or datetime.date.today().isoformat()
    root = s.daily if daily else s.old
    name = date if daily else stamp()
    folder = root / name
    if daily and folder.exists():
        check_set(folder)
        prune(root, CONF["keep"])
        return folder
    tmp = root / ("pending-" + uuid.uuid4().hex)
    tmp.mkdir()
    try:
        files = {}
        if not daily:
            copy_new(s.exe, tmp / "server.exe")
            files["server.exe"] = owner["hash"]
        run(s.exe, "backup", "--db", s.db, "--out", tmp / "main.db", timeout=3600)
        check((tmp / "main.db").stat().st_size > 0, "Empty snapshot")
        files["main.db"] = digest(tmp / "main.db")
        meta = dict(
            created=datetime.datetime.now().astimezone().isoformat(),
            kind="wc-snapshot-v1",
            name=name,
            files=files,
            version=owner["version"],
            binary=owner["hash"],
            generations=generations(s),
        )
        save(tmp / "manifest.json", meta)
        tmp.rename(folder)
        check_set(folder)
    finally:
        if tmp.exists():
            for item in tmp.iterdir():
                if item.name in ("main.db", "server.exe", "manifest.json"):
                    safe(item).unlink()
            tmp.rmdir()
    if daily:
        prune(root, CONF["keep"])
    return folder


@contextlib.contextmanager
def probe(exe, db):
    port = free(0)
    proc = sp.Popen(
        [exe, "serve", "--listen", f"127.0.0.1:{port}", "--require-token", "--db", db],
        stdout=sp.DEVNULL,
        stderr=sp.DEVNULL,
        creationflags=HIDDEN,
    )
    try:
        wait(port, proc)
        yield port
    finally:
        if proc.poll() is None:
            proc.terminate()
        proc.wait(timeout=10)


def matches(s, exe, db, meta):
    result = {}
    with tempfile.TemporaryDirectory(dir=s.p) as td:
        clone = Path(td) / "probe.db"
        copy_new(db, clone)
        s.restrict("127.0.0.1/32", db=clone, exe=exe)
        with probe(exe, clone) as port:
            for n in NAMES:
                token = s.sec / n
                gen = s.state / (n + ".generation")
                result[n] = bool(
                    gen.exists()
                    and token.exists()
                    and gen.read_text() == meta.get("generations", {}).get(n)
                    and request(port, token.read_text()) == 200
                )
    return result


def freeze(s):
    s.owner()
    write(s.hold, "maintenance")
    s.stop()


def switch(s, source, exe, restore=False):
    check(s.hold.exists() and not s.pid.exists(), "Server must be stopped")
    meta = check_set(source)
    old = s.owner()
    check(digest(safe(s.exe)) == old["hash"], "Current binary changed")
    if restore:
        check(digest(safe(exe)) == meta["binary"], "Select the matching executable")
    version = run(exe, "version")
    with tempfile.TemporaryDirectory(dir=s.p) as td:
        db = Path(td) / "main.db"
        copy_new(source / "main.db", db)
        matched = matches(s, exe, db, meta)
        if restore:
            # A token revoked since the snapshot must never become usable again.
            live = Path(td) / "current.db"
            try:
                run(s.exe, "backup", "--db", s.db, "--out", live, timeout=3600)
                current = matches(s, s.exe, live, meta)
            except Exception:
                current = {name: False for name in NAMES}
            matched = {k: ok and current[k] for k, ok in matched.items()}
            for name, ok in matched.items():
                if not ok:
                    s.issue(name, "rotate", db, exe)
            s.restrict(old["cidr"], db, exe)
            if not s.test:
                import integration

                integration.sync_tokens(s)
        else:
            check(all(matched.values()), "Credential check failed")
        s.user("list", db=db, exe=exe)
        if restore:
            archive = s.p / "rescue" / stamp()
            archive.mkdir(parents=True)
            copy_new(s.exe, archive / "server.exe")
            for suffix in ("", "-wal", "-shm", "-journal"):
                item = Path(str(s.db) + suffix)
                if item.exists():
                    safe(item).rename(archive / item.name)
            db.rename(s.db)
        tmp = s.exe.with_suffix(".next")
        copy_new(exe, tmp)
        tmp.replace(s.exe)
        old.update(hash=digest(s.exe), version=version)
        save(s.meta, old)
    if not s.test:
        import integration

        integration.verify_network(s)
    s.hold.unlink()
    if not s.test:
        try:
            s.start()
            integration.verify_wsl(s)
        except Exception:
            freeze(s)
            raise
    return matched


def update(s, tag):
    s.verify()
    check(re.fullmatch(r"v\d{8}\.\d+\.\d+", tag), "Explicit release tag required")
    prefix = (
        "https://github.com/Hondarer/agents-watercooler-mcp/releases/download/"
        + tag
        + "/"
    )
    name = RC.name
    with tempfile.TemporaryDirectory(dir=s.p) as td:
        candidate = Path(td) / name
        with urllib.request.urlopen(prefix + "SHA256SUMS", timeout=60) as src:
            hashes = [
                line.split()[0]
                for line in src.read().decode().splitlines()
                if line.split() and line.split()[-1].lstrip("*") == name
            ]
        with (
            urllib.request.urlopen(prefix + name, timeout=120) as src,
            candidate.open("xb") as dst,
        ):
            shutil.copyfileobj(src, dst)
        check(
            [digest(candidate)] == [h.lower() for h in hashes],
            "Release checksum mismatch",
        )
        check(
            run(candidate, "version") == "agents-watercooler-mcp " + tag,
            "Wrong release",
        )
        freeze(s)
        source = snapshot(s, False)
        print("Rollback set:", source)
        switch(s, source, candidate)
        prune(s.old, 1)


def restore(s, name):
    s.owner()
    check(
        re.fullmatch(r"(\d{4}-\d\d-\d\d|\d{8}-\d{6}-\d{6})", name),
        "Invalid snapshot name",
    )
    folder = (s.daily if len(name) == 10 else s.old) / name
    m = check_set(folder)
    exe = next(
        (
            f
            for f in [folder / "server.exe", s.exe, RC, *s.old.glob("*/server.exe")]
            if f.exists() and digest(f) == m["binary"]
        ),
        None,
    )
    check(exe is not None, "Matching binary unavailable")
    print("Restore", name, m["version"], "Later changes will be lost.")
    check(input("Type the snapshot name to proceed: ") == name, "Canceled")
    freeze(s)
    print("Reused by OS:", switch(s, folder, exe, True))


def reset_inventory(s):
    m = s.verify()
    check(m["hash"] == EXPECTED, "Reset requires the initial trial binary")
    fixed = {
        "bin/server.exe",
        "data/main.db",
        "data/main.db-shm",
        "data/main.db-wal",
        "data/main.db-journal",
        "state/owner.json",
        "state/maintenance",
        "state/stop",
        "state/ready",
        "state/serve.lock",
        "state/server.json",
        "state/network.json",
        "state/clients.json",
        "logs/server.log",
        "logs/tasks.log",
        "state/tasks.json",
        "secret/windows",
        "secret/wsl",
        "state/windows.generation",
        "state/wsl.generation",
    }
    dirs = {"bin", "data", "state", "secret", "logs", "daily", "rollback", "rescue"}
    for base in (s.daily, s.old, s.p / "rescue"):
        if not base.exists():
            continue
        for folder in base.iterdir():
            safe(folder)
            check(folder.is_dir(), "Unknown archive")
            if base.name == "rescue":
                check(re.fullmatch(r"\d{8}-\d{6}-\d{6}", folder.name), "Unknown rescue")
                names = [
                    "server.exe",
                    "main.db",
                    "main.db-wal",
                    "main.db-shm",
                    "main.db-journal",
                ]
            else:
                names = list(check_set(folder)["files"]) + ["manifest.json"]
            sub = folder.relative_to(s.p).as_posix()
            dirs.add(sub)
            fixed.update(sub + "/" + n for n in names)
    items = list(s.p.rglob("*"))
    for item in items:
        rel = safe(item).relative_to(s.p).as_posix()
        check(rel in (dirs if item.is_dir() else fixed), "Unknown item: " + rel)
    return sorted(items, key=lambda p: len(p.parts), reverse=True)


def reset(s):
    check(s.test or CONF["disposable"], "Reset disabled")
    items = reset_inventory(s)
    if not s.test:
        import integration

        integration.uninstall(s, preview=True)
        print(*items, sep="\n")
        check(
            input("Irreversible. Type ERASE DISPOSABLE SITE AND BACKUPS: ")
            == "ERASE DISPOSABLE SITE AND BACKUPS",
            "Canceled",
        )
    freeze(s)
    if not s.test:
        integration.uninstall(s, preview=False)
    for p in reset_inventory(s):
        if p.is_dir():
            p.rmdir()
        else:
            p.unlink()
    s.p.rmdir()
