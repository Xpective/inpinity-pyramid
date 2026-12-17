import contextlib
import io
import json
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from scripts.preflight import main


class PreflightFailureTests(unittest.TestCase):
    def run_preflight(self, genesis_dir):
        stdout = io.StringIO()
        stderr = io.StringIO()
        argv = [
            "preflight.py",
            "--chain-id", "inpinity-preflight-test-1",
            "--merkle-spec-id", "draft-merkle-v1",
            "--genesis-dir", str(genesis_dir),
        ]
        with patch.object(sys, "argv", argv):
            with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
                exit_code = main()
        return exit_code, stdout.getvalue(), stderr.getvalue()

    def test_missing_genesis_directory_returns_json_failure_and_nonzero(self):
        with tempfile.TemporaryDirectory() as temp:
            missing = Path(temp) / "missing-genesis"
            exit_code, stdout, stderr = self.run_preflight(missing)

        self.assertEqual(exit_code, 1)
        self.assertEqual(stdout, "")
        failure = json.loads(stderr)
        self.assertEqual(failure["status"], "FAIL")
        self.assertIn("manifest.json", failure["error"])

    def test_corrupt_manifest_returns_json_failure_and_nonzero(self):
        with tempfile.TemporaryDirectory() as temp:
            genesis = Path(temp) / "genesis"
            genesis.mkdir()
            (genesis / "manifest.json").write_text("{ invalid json", encoding="utf-8")
            exit_code, stdout, stderr = self.run_preflight(genesis)

        self.assertEqual(exit_code, 1)
        self.assertEqual(stdout, "")
        failure = json.loads(stderr)
        self.assertEqual(failure["status"], "FAIL")
        self.assertIn("manifest.json", failure["error"])


if __name__ == "__main__":
    unittest.main()
