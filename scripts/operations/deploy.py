"""Deploy or repair managed scripts from a checkout, without starting the server."""

import argparse
import hashlib
import json
import os
import subprocess
import sys
import tempfile
from pathlib import Path

from settings import validate

SOURCE = Path(__file__).resolve().parent
MODULES = (
    "settings.py",
    "wc.py",
    "wc.ps1",
    "integration.py",
    "launch.py",
    "linux.py",
    "maintenance.py",
    "tasks.ps1",
    "network.ps1",
    "test_ops.py",
    "check_codex.py",
    "isolation.py",
)
SEED = "agents-watercooler-mcp-windows-amd64.exe"


def check(condition, reason):
    if not condition:
        raise RuntimeError(reason)


def sha(content):
    return hashlib.sha256(content).hexdigest()


def safe(path):
    for p in (path, *path.parents):
        check(not p.is_symlink() and not p.is_junction(), f"Unexpected link: {p}")
    return path


def current(path):
    if not safe(path).exists():
        return ""
    return sha(path.read_bytes())


def put(path, data, before):
    check(current(path) == before, f"File changed: {path}")
    path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=path.parent, delete=False) as f:
        f.write(data)
    tmp = Path(f.name)
    try:
        if before:
            tmp.replace(path)
        else:
            tmp.rename(path)
    finally:
        tmp.unlink(missing_ok=True)


def linux(distro, action, name, before="", data=None):
    helper = (SOURCE / "linux.py").read_text(encoding="utf8")
    return (
        subprocess.check_output(
            [
                "wsl.exe",
                "-d",
                distro,
                "--exec",
                "python3",
                "-c",
                helper,
                action,
                name,
                before,
            ],
            input=data,
            timeout=90,
        )
        .decode()
        .strip()
    )


def build_files(config, windows=None, linux_binary=None):
    validate(config)
    files = {
        "ops/" + name: (SOURCE / name).read_text(encoding="utf8").encode()
        for name in MODULES
    }
    files["ops/site.json"] = json.dumps(config, indent=2).encode()
    common = (
        (SOURCE.parent / "watercooler_session.py").read_text(encoding="utf8").encode()
    )
    files["clients/watercooler_session.py"] = common
    files["wsl/watercooler_session.py"] = common
    if windows is not None or linux_binary is not None:
        check(sha(windows) == config["windows_sha256"], "Windows SHA-256 mismatch")
        check(sha(linux_binary) == config["linux_sha256"], "Linux SHA-256 mismatch")
        check(
            windows.startswith(b"MZ") and linux_binary.startswith(b"\x7fELF"),
            "Unexpected executable format",
        )
        files["candidates/" + config["windows_sha256"] + "/" + SEED] = windows
        files["clients/agents-watercooler-mcp.exe"] = windows
        files["wsl/agents-watercooler-mcp"] = linux_binary
    return files


def deploy(root, config, files, apply, local_only=False):
    ledger = root / "deployment.json"
    prev = current(ledger)
    record = json.loads(ledger.read_bytes()) if prev else {"files": {}}
    owned = record["files"]
    if owned:
        check(
            record["config"] == config,
            "Use the original site settings and seed binaries for repair",
        )
    distro = config["distro"]

    def inspect(key):
        if key.startswith("wsl/"):
            return linux(distro, "check", key[4:])
        return current(root / key)

    plan = []
    for key, data in files.items():
        if key.startswith("wsl/") and local_only:
            continue
        actual = inspect(key)
        desired = sha(data)
        check(
            not actual or actual == owned.get(key) or actual == desired,
            f"Unmanaged or modified file: {key}",
        )
        if actual != desired:
            plan.append((key, actual, desired))
    for key, _, _ in plan:
        print("Install" if apply else "Would install", key)
    if not apply:
        return
    for key, before, desired in plan:
        if key.startswith("wsl/"):
            linux(distro, "write", key[4:], before, files[key])
        else:
            put(root / key, files[key], before)
        check(inspect(key) == desired, "Copy mismatch: " + key)
    manifest = owned | {
        k: sha(v)
        for k, v in files.items()
        if not local_only or not k.startswith("wsl/")
    }
    if prev and record == dict(config=config, files=manifest):
        return
    put(
        ledger, json.dumps(dict(config=config, files=manifest), indent=2).encode(), prev
    )
    print("Verified", len(manifest), "files")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--repair",
        action="store_true",
        help="Recover scripts using the existing deployment manifest",
    )
    parser.add_argument("--distro")
    parser.add_argument("--windows", type=Path)
    parser.add_argument("--linux", type=Path)
    for os_name in ("windows", "linux"):
        parser.add_argument("--" + os_name + "-sha256", type=str.lower)
    for name, port in (("production", 18780), ("win-dev", 18781), ("wsl-dev", 18782)):
        parser.add_argument("--" + name, type=int, default=port)
    parser.add_argument("--keep", type=int, default=7)
    parser.add_argument(
        "--disposable",
        action="store_true",
        help="Allow an explicit destructive reset of a trial site",
    )
    action = parser.add_mutually_exclusive_group()
    action.add_argument("--apply", action="store_true")
    action.add_argument(
        "--test",
        action="store_true",
        help="Run loopback tests in a temporary Windows deployment",
    )
    args = parser.parse_args()
    if os.name != "nt" or sys.version_info < (3, 12):
        parser.error("Use Windows Python 3.12 or newer")
    root = safe(Path(os.environ["LOCALAPPDATA"]) / "agents-watercooler-mcp")
    if args.repair:
        if any(arg not in ("--repair", "--apply") for arg in sys.argv[1:]):
            parser.error("--repair accepts only --apply")
        config = validate(
            json.loads(safe(root / "deployment.json").read_bytes())["config"]
        )
        files = build_files(config)
    else:
        if not all(
            (
                args.windows,
                args.linux,
                args.distro,
                args.windows_sha256,
                args.linux_sha256,
            )
        ):
            parser.error(
                "Supply --distro, --windows, --linux and both SHA-256 values, or --repair"
            )
        config = {
            k: v
            for k, v in vars(args).items()
            if k not in ("windows", "linux", "apply", "test", "repair")
        }
        files = build_files(config, args.windows.read_bytes(), args.linux.read_bytes())
    if args.test:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            env = dict(os.environ, LOCALAPPDATA=str(root))
            # The test site must not overlap a real user profile or a production DB.
            isolated = root / "agents-watercooler-mcp"
            isolated.mkdir()
            deploy(isolated, config, files, True, local_only=True)
            missing = isolated / "ops/launch.py"
            missing.unlink()
            deploy(isolated, config, build_files(config), True, local_only=True)
            check(missing.read_bytes() == files["ops/launch.py"], "Repair failed")
            missing.write_text("local edit")
            try:
                deploy(isolated, config, files, True, local_only=True)
            except RuntimeError as exc:
                check("modified file" in str(exc), "Unexpected failure")
            else:
                raise RuntimeError("Modified file was overwritten")
            missing.write_bytes(files["ops/launch.py"])
            subprocess.run(
                [sys.executable, "-B", str(isolated / "ops/test_ops.py"), "-v"],
                env=env,
                check=True,
            )
        return
    if args.apply:
        import msvcrt

        root.mkdir(exist_ok=True)
        with safe(root / "wc-ops.lock").open("a+b") as f:
            f.seek(0)
            msvcrt.locking(f.fileno(), msvcrt.LK_NBLCK, 1)
            deploy(root, config, files, True)
    else:
        deploy(root, config, files, False)
        print("Preview only. Use --apply to deploy scripts.")


if __name__ == "__main__":
    main()
