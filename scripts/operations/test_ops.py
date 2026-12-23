"""Run only against disposable loopback sites."""

import contextlib
import hashlib
import io
import os
import shutil
import subprocess as sp
import sys
import tempfile
import threading
import unittest
from pathlib import Path
from unittest.mock import patch

from check_codex import Client, exchange
from integration import merge_profile, profiles
from maintenance import freeze, probe, prune, reset, snapshot, switch
import integration
import wc
from wc import HERE, PORT, Site, check, digest, free, read, run, save, write


class TestProfiles(unittest.TestCase):
    def test_preserve_preferences(self):
        _, old = next(profiles({"gateway": "192.0.2.1"}, False))
        _, new = next(profiles({"gateway": "192.0.2.2"}, False))
        prefix = 'model = "example"\n\n'
        expected = hashlib.sha256(old.encode()).hexdigest()
        self.assertEqual(
            merge_profile((prefix + old).encode(), expected, new), prefix + new
        )
        with self.assertRaises(RuntimeError):
            merge_profile(new.encode(), expected, new)


class TestOperations(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.s = Site(Path(tmp.name), free(0))
        self.s.install("192.0.2.0/24")

    def test_supervisor(self):
        site = self.s
        t = threading.Thread(target=site.supervise)
        t.start()
        try:
            site.start()
            with self.assertRaisesRegex(RuntimeError, "Already running"):
                site.supervise()
            snapshot(site)
        finally:
            site.stop()
            t.join()

    def test_stale_record(self):
        # A restart of the PC leaves the PID record without a server.
        s = self.s
        save(s.pid, dict(pid=1, exe=str(s.exe), port=s.port))
        self.assertFalse(s.healthy())
        self.assertIn("NOT RUNNING", self.output(s.status))
        t = threading.Thread(target=s.supervise)
        t.start()
        try:
            s.start()
            self.assertNotEqual(read(s.pid)["pid"], 1)
            self.assertTrue(s.healthy())
            self.assertIn("healthy", self.output(s.status))
        finally:
            s.stop()
            t.join()
        self.assertIn("stopped", self.output(s.status))

    def output(self, action, *args):
        with contextlib.redirect_stdout(io.StringIO()) as out:
            action(*args)
        return out.getvalue()

    def test_daily_watch(self):
        s = self.s
        save(s.pid, dict(pid=1, exe=str(s.exe), port=s.port))
        with patch("wc.Site", return_value=s), patch.object(s, "start_task") as start:
            with self.assertRaisesRegex(RuntimeError, "not running"):
                self.output(wc.main, ["daily"])
            start.assert_called_once()
            self.assertEqual(len(list(s.daily.iterdir())), 1)
            start.reset_mock()
            with patch("maintenance.snapshot", side_effect=RuntimeError("save failure")):
                with self.assertRaisesRegex(RuntimeError, "not running"):
                    self.output(wc.main, ["daily"])
            start.assert_called_once()
            start.reset_mock()
            with patch.object(s, "healthy", return_value=True):
                self.output(wc.main, ["daily"])
            s.stop()
            self.output(wc.main, ["daily"])
            start.assert_not_called()

    def test_serve_checks_network(self):
        s = self.s
        network = dict(gateway="192.0.2.1", cidr="192.0.2.0/24")
        save(s.state / "network.json", network)
        # net() starts WSL, so it has to come before the audit of the adapter.
        calls = []
        with (
            patch("wc.Site", return_value=s),
            patch.object(s, "supervise", side_effect=lambda: calls.append("serve")),
            patch(
                "integration.net", side_effect=lambda: calls.append("net") or network
            ) as net,
            patch(
                "integration.firewall", side_effect=lambda *a: calls.append(a[0]) or True
            ) as rule,
        ):
            wc.main(["serve"])
            self.assertEqual(calls, ["net", "Check", "serve"])
            rule.side_effect = lambda *a: False
            with self.assertRaisesRegex(RuntimeError, "Inbound rule changed"):
                wc.main(["serve"])
            net.side_effect = lambda: dict(network, gateway="192.0.2.2")
            with self.assertRaisesRegex(RuntimeError, "WSL network changed"):
                wc.main(["serve"])
            self.assertEqual(calls.count("serve"), 1)

    def test_audit_reason(self):
        # No adapter has this documentation address, so the audit has to fail.
        network = dict(gateway="192.0.2.1", cidr="192.0.2.0/24")
        with self.assertRaisesRegex(RuntimeError, r"Firewall audit failed: \S"):
            integration.firewall("Check", network, self.s.exe)

    @patch.dict("maintenance.CONF", keep=7)
    def test_retention(self):
        s = self.s
        for i in range(1, 10):
            snapshot(s, True, "2026-12-0" + str(i))
        saved = {f.name: digest(f / "main.db") for f in s.daily.iterdir()}
        self.assertEqual(len(saved), 7)
        with patch(
            "maintenance.run",
            side_effect=lambda *a, **k: (
                run(*a, **k) if a[1] != "backup" else check(False, "save failure")
            ),
        ):
            snapshot(s, True, "2026-12-09")
            with self.assertRaisesRegex(RuntimeError, "save failure"):
                snapshot(s, True, "2026-12-10")
        self.assertEqual(
            saved, {f.name: digest(f / "main.db") for f in s.daily.iterdir()}
        )

    def test_credentials_and_integrity(self):
        s = self.s
        old = snapshot(s)
        (old / "main.db").write_bytes(b"corrupt")
        with self.assertRaisesRegex(RuntimeError, "Snapshot mismatch"):
            snapshot(s)
        s.verify()

    def test_cli_contract(self):
        for args in (
            ["production"],
            ["codex", "windows"],
            ["claude"],
            ["unknown", "local"],
        ):
            result = sp.run(
                [sys.executable, HERE / "launch.py", *args], capture_output=True
            )
            self.assertEqual(result.returncode, 2)

    def test_switch(self):
        s = self.s
        freeze(s)
        old = snapshot(s, False)
        with self.assertRaises(Exception):
            switch(s, old, s.p / "missing.exe")
        self.assertTrue(s.hold.exists())
        self.assertTrue(all(switch(s, old, s.exe).values()))
        freeze(s)
        s.issue("windows")
        self.assertEqual(
            switch(s, old, old / "server.exe", True), {"windows": False, "wsl": True}
        )
        freeze(s)
        latest = snapshot(s, False)
        prune(s.old, 1)
        self.assertFalse(old.exists())
        self.assertTrue(latest.exists())
        other = s.p / "not-managed"
        other.touch()
        with self.assertRaisesRegex(RuntimeError, "Unknown item"):
            reset(s)
        other.unlink()
        sentinel = s.base / "keep"
        sentinel.touch()
        reset(s)
        self.assertTrue(sentinel.exists())
        s.install("192.0.2.0/24")
        s.verify()

    @unittest.skipUnless(
        shutil.which("codex") or shutil.which("codex.cmd"), "Codex CLI unavailable"
    )
    def test_codex(self):
        s = self.s
        td = str(s.base)
        s.install("192.0.2.0/24")
        env = dict(os.environ, CODEX_HOME=td, LOCALAPPDATA=str(Path(td) / "tempapp"))
        path = Path(env["LOCALAPPDATA"]) / "agents-watercooler-mcp/production/secret"
        path.mkdir(parents=True)
        shutil.copyfile(s.sec / "windows", path / "windows")
        with probe(s.exe, s.db) as port:
            name, body = next(profiles({"gateway": "192.0.2.1"}, True))
            write(Path(td) / name, body.replace(f":{PORT}/", f":{port}/"))
            for script in ("launch.py",):
                write(Path(td) / script, (HERE / script).read_text(encoding="utf8"))
            save(Path(td) / "site.json", dict(production=port))
            with Client(env=env) as a, Client(env=env) as b:
                exchange(a, b, ("", ""))


if __name__ == "__main__":
    unittest.main()
