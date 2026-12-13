"""Exercise the session launcher without starting agents or contacting a server."""

import json
import os
import subprocess
import sys
import unittest
from unittest.mock import patch

import watercooler_session as launcher


class SessionTest(unittest.TestCase):
    def test_routes(self):
        for windows, target, name, host, port in [
            (True, "production", "production", "127.0.0.1", 18780),
            (False, "production", "production", "192.0.2.1", 18780),
            (True, "local", "dev-win", "127.0.0.1", 18781),
            (False, "local", "dev-linux", "127.0.0.1", 18782),
            (True, "cross", "dev-win", "127.0.0.1", 18781),
            (False, "cross", "dev-cross", "192.0.2.1", 18781),
        ]:
            gateway = host if host != "127.0.0.1" else None
            self.assertEqual(
                launcher.endpoint(target, windows, gateway, None),
                (name, f"http://{host}:{port}/mcp"),
            )
        with self.assertRaises(ValueError):
            launcher.endpoint("production", False, None, None)
        with self.assertRaises(ValueError):
            launcher.endpoint("local", True, None, 65536)

    def test_launch(self):
        name, url = launcher.endpoint("local", os.name == "nt", None, None)
        status = dict(name=name, url=url, has_token=True)
        with (
            patch.dict(
                os.environ,
                WC_PRODUCTION_TOKEN="dummy",
                AGENTS_WATERCOOLER_CONNECTION="production",
                AGENTS_WATERCOOLER_CONNECTION_DIR="private",
            ),
            patch.object(launcher.shutil, "which", side_effect=lambda x, **kw: x),
            patch.object(subprocess, "check_output", return_value=json.dumps(status)),
            patch.object(subprocess, "run") as probe,
            patch.object(subprocess, "call", return_value=0) as launch,
        ):
            names = set()
            for agent in launcher.AGENTS:
                with patch.object(sys, "argv", ["launcher", agent, "local"]):
                    self.assertEqual(launcher.main(), 0)
                env = launch.call_args.kwargs["env"]
                launch.assert_called_with([agent], env=env)
                self.assertEqual(probe.call_args.kwargs["env"], env)
                self.assertNotIn("WC_PRODUCTION_TOKEN", env)
                self.assertEqual(env["AGENTS_WATERCOOLER_CONNECTION_DIR"], "private")
                self.assertEqual(env["AGENTS_WATERCOOLER_CONNECTION"], name)
                names.add(env["AGENTS_WATERCOOLER_AS"])
            self.assertEqual(len(names), len(launcher.AGENTS))
            self.assertEqual(os.environ["AGENTS_WATERCOOLER_CONNECTION"], "production")

    def test_refuse_mismatch(self):
        with (
            patch.object(sys, "argv", ["launcher", "claude", "local"]),
            patch.object(launcher.shutil, "which", return_value="test"),
            patch.object(
                subprocess, "check_output", return_value=b'{"name":"production"}'
            ),
            patch.object(subprocess, "run") as probe,
            patch.object(subprocess, "call") as launch,
            patch.object(sys, "stderr"),
        ):
            self.assertEqual(launcher.main(), 1)
            probe.assert_not_called()
            launch.assert_not_called()


if __name__ == "__main__":
    unittest.main()
